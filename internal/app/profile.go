package app

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"browser/internal/engine"
	"browser/internal/frontend"
	"browser/internal/profile"
	"browser/internal/protocol"
)

// maxRestoredTabs matches the front-end snapshot cap. The two sides are
// independent so a hand-edited profile cannot exceed either bound.
const maxRestoredTabs = 12

// profileController is the app-owned profile surface. It owns the file, the
// lock and the save lifecycle; the front end only renders it.
type profileController struct {
	path       string
	status     frontend.ProfileState
	store      *profile.Profile
	lock       *profile.Lock
	state      profileState
	baseFields map[string]string
	info       frontend.ProfileInfo
	savedAt    time.Time
	capture    func() profileState
}

// errNoProfile is returned by actions that need an open profile.
var errNoProfile = errors.New("no profile is open")

func newProfileController(path string) *profileController {
	return &profileController{
		path:   path,
		status: frontend.ProfileOff,
	}
}

type profileState struct {
	Settings storedSettings
	Tabs     storedTabs
	History  storedHistory
}

type storedSettings struct {
	Fields   map[string]string `json:"fields,omitempty"`
	Dark     bool              `json:"dark,omitempty"`
	Zoom     int               `json:"zoom,omitempty"`
	Graphics string            `json:"graphics,omitempty"`
}

type storedTabs struct {
	Tabs   []storedTab `json:"tabs"`
	Active int         `json:"active"`
}

type storedTab struct {
	URL    string `json:"url"`
	Title  string `json:"title,omitempty"`
	Scroll int    `json:"scroll,omitempty"`
}

type storedHistory struct {
	URLs []string `json:"urls"`
}

// Config field tokens are stable names, not the numeric protocol values, so
// reordering the enum cannot change a stored profile.
var configFieldToken = map[protocol.ConfigField]string{
	protocol.ConfigNoJS:         "no-js",
	protocol.ConfigNoPDF:        "no-pdf",
	protocol.ConfigIgnoreBlocks: "ignore-blocks",
	protocol.ConfigHome:         "home",
	protocol.ConfigMemLimit:     "mem-limit",
	protocol.ConfigLayoutBudget: "layout-budget",
	protocol.ConfigTextScale:    "text-scale",
	protocol.ConfigUserAgent:    "user-agent",
	protocol.ConfigSearch:       "search",
	protocol.ConfigCerts:        "certs",
}

var tokenFlag = map[string]string{
	"no-js":         "no-js",
	"no-pdf":        "no-pdf",
	"ignore-blocks": "ignore-blocks",
	"home":          "home",
	"mem-limit":     "mem-limit",
	"layout-budget": "layout-budget",
	"text-scale":    "text-scale",
	"user-agent":    "ua",
	"search":        "search",
	"certs":         "certs",
}

// prepareProfile probes, locks and loads the profile before the terminal
// enters its normal screen. It always returns a controller unless profiles are
// disabled or no standard path can be resolved, so the header action can offer
// creation later. Failures leave the run ephemeral and never overwrite a file.
func prepareProfile(o *runOptions) *profileController {
	if o.NoProfile {
		return nil
	}
	path := o.Profile
	explicitPath := path != ""
	if path == "" {
		var ok bool
		path, ok = profile.SystemDefaultPath()
		if !ok {
			return nil
		}
	}
	c := newProfileController(path)

	fi, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if explicitPath {
				profileNotice("no profile at %q; use the profile action to create it.", path)
			}
			c.refreshInfo()
			return c
		}
		c.unavailable("cannot read the profile")
		profileNotice("cannot read profile %q: %s; this session will not be saved.", path, cleanError(err))
		return c
	}
	if !fi.Mode().IsRegular() {
		c.unavailable("not a regular file")
		profileNotice("profile %q is not a regular file; this session will not be saved.", path)
		return c
	}

	lock, err := profile.LockDir(filepath.Dir(path))
	if err != nil {
		if errors.Is(err, profile.ErrLocked) {
			c.status = frontend.ProfileBusy
			c.info.Message = "In use by another MOB3."
			profileNotice("profile %q is in use by another MOB3; this session will not be saved.", path)
		} else {
			c.unavailable("cannot use the profile")
			profileNotice("cannot use profile %q: %s; this session will not be saved.", path, cleanError(err))
		}
		return c
	}
	p, err := profile.Load(path)
	if err != nil {
		lock.Close()
		c.unavailable("cannot load the profile")
		profileNotice("cannot load profile %q: %s; this session will not be saved.", path, cleanError(err))
		return c
	}
	if p.Kind() == profile.KindProtected {
		if !unlockProfile(p) {
			lock.Close()
			c.status = frontend.ProfileLocked
			c.info.Message = "Locked for this run."
			return c
		}
	}
	st, err := readProfileState(p.Payload())
	if err != nil {
		lock.Close()
		c.unavailable("damaged profile")
		profileNotice("profile %q is damaged: %s; this session will not be saved.", path, cleanError(err))
		return c
	}
	c.store = p
	c.lock = lock
	c.state = st
	c.baseFields = copyFields(st.Settings.Fields)
	if p.Kind() == profile.KindProtected {
		c.status = frontend.ProfileUnlocked
	} else {
		c.status = frontend.ProfileUnprotected
	}
	applyProfileState(o, st)
	c.refreshInfo()
	return c
}

func (c *profileController) unavailable(message string) {
	if c == nil {
		return
	}
	c.status = frontend.ProfileUnavailable
	c.info.Path = c.path
	c.info.Message = message
}

func (c *profileController) refreshInfo() {
	if c == nil {
		return
	}
	c.info.Path = c.path
	c.info.Size = 0
	if fi, err := os.Stat(c.path); err == nil && fi.Mode().IsRegular() {
		c.info.Size = fi.Size()
		if c.savedAt.IsZero() {
			c.info.Saved = fi.ModTime().Format("15:04")
		}
	}
	if !c.savedAt.IsZero() {
		c.info.Saved = c.savedAt.Format("15:04")
	}
}

func (c *profileController) State() frontend.ProfileState {
	if c == nil {
		return frontend.ProfileOff
	}
	return c.status
}

func (c *profileController) Info() frontend.ProfileInfo {
	if c == nil {
		return frontend.ProfileInfo{}
	}
	return c.info
}

func (c *profileController) Create(password []byte) error {
	if c == nil {
		return errNoProfile
	}
	if c.status != frontend.ProfileOff {
		return errors.New("a profile already exists")
	}
	if c.capture == nil {
		return errors.New("the session is not ready")
	}
	lock, err := profile.LockDir(filepath.Dir(c.path))
	if err != nil {
		if errors.Is(err, profile.ErrLocked) {
			c.status = frontend.ProfileBusy
			c.info.Message = "In use by another MOB3."
		} else {
			c.unavailable("cannot use the profile")
		}
		return err
	}
	payload := profile.NewPayload()
	if err := c.applySections(payload, c.capture()); err != nil {
		lock.Close()
		return err
	}
	p, err := profile.Create(c.path, payload, password)
	if err != nil {
		lock.Close()
		switch {
		case errors.Is(err, profile.ErrWeakPassword):
			// Keep the off state so the user can retry.
		case errors.Is(err, profile.ErrExists):
			c.status = frontend.ProfileUnavailable
			c.info.Message = "A profile appeared; restart to unlock it."
		default:
			c.unavailable("cannot create the profile")
		}
		return err
	}
	c.store = p
	c.lock = lock
	if len(password) > 0 {
		c.status = frontend.ProfileUnlocked
	} else {
		c.status = frontend.ProfileUnprotected
	}
	c.info.Message = ""
	c.savedAt = time.Now()
	c.refreshInfo()
	return nil
}

func (c *profileController) SaveNow() error {
	if c == nil || c.store == nil {
		return errNoProfile
	}
	if c.capture == nil {
		return errors.New("the session is not ready")
	}
	if err := c.applySections(c.store.Payload(), c.capture()); err != nil {
		return err
	}
	if err := c.store.Save(); err != nil {
		return err
	}
	c.savedAt = time.Now()
	c.refreshInfo()
	return nil
}

func (c *profileController) SetPassword(current, next []byte) error {
	if c == nil || c.store == nil {
		return errNoProfile
	}
	if err := c.store.SetPassword(current, next); err != nil {
		return err
	}
	c.status = frontend.ProfileUnlocked
	c.savedAt = time.Now()
	c.refreshInfo()
	return nil
}

func (c *profileController) RemovePassword(current []byte) error {
	if c == nil || c.store == nil {
		return errNoProfile
	}
	if err := c.store.RemovePassword(current); err != nil {
		return err
	}
	c.status = frontend.ProfileUnprotected
	c.savedAt = time.Now()
	c.refreshInfo()
	return nil
}

// applySections refreshes every saved section from the live session.
func (c *profileController) applySections(p *profile.Payload, st profileState) error {
	if p == nil {
		return profile.ErrCorrupt
	}
	settings := st.Settings
	settings.Fields = mergeFields(c.baseFields, st.Settings.Fields)
	if err := p.Set("settings", 1, settings); err != nil {
		return err
	}
	c.baseFields = settings.Fields
	if err := p.Set("tabs", 1, st.Tabs); err != nil {
		return err
	}
	if err := p.Set("history", 1, st.History); err != nil {
		return err
	}
	return nil
}

// saveOnExit writes the session when a profile was created or unlocked.
func (c *profileController) saveOnExit() error {
	if c == nil || c.store == nil {
		return nil
	}
	return c.SaveNow()
}

// Close releases the profile lock. It is safe to call more than once.
func (c *profileController) Close() {
	if c == nil || c.lock == nil {
		return
	}
	c.lock.Close()
	c.lock = nil
}

// unlockProfile prompts up to three times. Esc or Ctrl-C skips the profile.
func unlockProfile(p *profile.Profile) bool {
	for attempt := 0; attempt < 3; attempt++ {
		pass, ok := promptPassword("Profile password (Esc to skip): ")
		if !ok {
			profileNotice("continuing without a profile.")
			return false
		}
		err := p.Unlock(pass)
		for i := range pass {
			pass[i] = 0
		}
		if err == nil {
			return true
		}
		if errors.Is(err, profile.ErrWrongPassword) {
			profileNotice("wrong password or damaged profile.")
			continue
		}
		profileNotice("cannot unlock profile: %s", cleanError(err))
		return false
	}
	profileNotice("too many attempts; continuing without a profile.")
	return false
}

func profileNotice(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "mob3: "+format+"\n", args...)
}

func readProfileState(p *profile.Payload) (profileState, error) {
	var st profileState
	if p == nil {
		return st, profile.ErrUnlockRequired
	}
	ignored := make(map[string]bool, len(p.Ignored))
	for _, id := range p.Ignored {
		ignored[id] = true
	}
	if !ignored["settings"] {
		if _, err := p.Decode("settings", &st.Settings); err != nil {
			return st, err
		}
	}
	if !ignored["tabs"] {
		if _, err := p.Decode("tabs", &st.Tabs); err != nil {
			return st, err
		}
	}
	if !ignored["history"] {
		if _, err := p.Decode("history", &st.History); err != nil {
			return st, err
		}
	}
	st.Settings = normalizeSettings(st.Settings)
	st.Tabs = normalizeTabs(st.Tabs)
	st.History = normalizeHistory(st.History)
	return st, nil
}

func normalizeSettings(st storedSettings) storedSettings {
	if len(st.Fields) > 0 {
		fields := make(map[string]string, len(st.Fields))
		for token, value := range st.Fields {
			if _, ok := tokenFlag[token]; !ok {
				continue
			}
			fields[token] = cleanText(value, 4096)
		}
		st.Fields = fields
	}
	return st
}

func copyFields(src map[string]string) map[string]string {
	if len(src) == 0 {
		return nil
	}
	dst := make(map[string]string, len(src))
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// mergeFields keeps stored settings that this run did not change and lets a
// live config-window change win.
func mergeFields(base, changes map[string]string) map[string]string {
	if len(base) == 0 && len(changes) == 0 {
		return nil
	}
	out := make(map[string]string, len(base)+len(changes))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range changes {
		out[k] = v
	}
	return out
}

func normalizeTabs(st storedTabs) storedTabs {
	out := storedTabs{Active: -1}
	valid := make([]storedTab, 0, len(st.Tabs))
	for i, tab := range st.Tabs {
		if len(valid) >= 1000 {
			break
		}
		if !restorableURL(tab.URL) {
			continue
		}
		if i == st.Active {
			out.Active = len(valid)
		}
		scroll := tab.Scroll
		if scroll < 0 {
			scroll = 0
		}
		if scroll > 1_000_000 {
			scroll = 1_000_000
		}
		valid = append(valid, storedTab{
			URL:    tab.URL,
			Title:  cleanText(tab.Title, 200),
			Scroll: scroll,
		})
	}
	if len(valid) > maxRestoredTabs {
		start := 0
		if out.Active >= 0 {
			start = out.Active - maxRestoredTabs/2
		}
		if start < 0 {
			start = 0
		}
		if start+maxRestoredTabs > len(valid) {
			start = len(valid) - maxRestoredTabs
		}
		valid = valid[start : start+maxRestoredTabs]
		out.Active -= start
	}
	out.Tabs = valid
	if out.Active < 0 || out.Active >= len(out.Tabs) {
		if len(out.Tabs) > 0 {
			out.Active = 0
		}
	}
	return out
}

func normalizeHistory(st storedHistory) storedHistory {
	start := 0
	if len(st.URLs) > 500 {
		start = len(st.URLs) - 500
	}
	out := storedHistory{URLs: make([]string, 0, len(st.URLs)-start)}
	for _, u := range st.URLs[start:] {
		if restorableURL(u) {
			out.URLs = append(out.URLs, u)
		}
	}
	return out
}

// applyProfileState applies saved values only where the user did not pass the
// matching flag on this invocation.
func applyProfileState(o *runOptions, st profileState) {
	if !o.Explicit["dark"] {
		o.Dark = st.Settings.Dark
	}
	if !o.Explicit["zoom"] && st.Settings.Zoom >= 25 && st.Settings.Zoom <= 200 {
		o.Zoom = strconv.Itoa(st.Settings.Zoom)
	}
	if !o.Explicit["graphics"] {
		if g := normalizeGraphics(st.Settings.Graphics); g != "" {
			o.Graphics = g
		}
	}
	for token, value := range st.Settings.Fields {
		flagName, ok := tokenFlag[token]
		if !ok || o.Explicit[flagName] {
			continue
		}
		applyStoredField(o, token, value)
	}
}

func applyStoredField(o *runOptions, token, value string) {
	switch token {
	case "no-js", "no-pdf", "ignore-blocks":
		on, ok := storedOnOff(value)
		if !ok {
			return
		}
		switch token {
		case "no-js":
			o.NoJS = on
		case "no-pdf":
			o.NoPDF = on
		case "ignore-blocks":
			o.IgnoreBlocks = on
		}
	case "home":
		value = strings.TrimSpace(value)
		if value == "" {
			value = "about:home"
		}
		o.Home = value
	case "mem-limit":
		mb, err := strconv.Atoi(strings.TrimSpace(value))
		if err == nil && mb >= 0 {
			o.MemLimit = mb
		}
	case "layout-budget":
		if budget, ok := engine.ParseLayoutBudget(value); ok {
			o.LayoutBudget = budget.Name
		}
	case "text-scale":
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "off", "none", "false":
			o.TextScale = "off"
		case "auto", "on", "true", "":
			o.TextScale = "auto"
		}
	case "user-agent":
		o.UA = value
	case "search":
		o.Search = value
	case "certs":
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "system", "embedded":
			o.Certs = strings.ToLower(strings.TrimSpace(value))
		}
	}
}

func storedOnOff(value string) (bool, bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "on", "true", "1", "yes":
		return true, true
	case "off", "false", "0", "no":
		return false, true
	}
	return false, false
}

func normalizeGraphics(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "none", "off":
		return "none"
	case "auto":
		return "auto"
	case "blocks", "block":
		return "blocks"
	case "kitty":
		return "kitty"
	case "iterm", "iterm2", "iterm-2":
		return "iterm"
	}
	return ""
}

func graphicsLabel(mode frontend.GraphicsMode) string {
	switch mode {
	case frontend.GraphicsNone:
		return "none"
	case frontend.GraphicsBlocks:
		return "blocks"
	case frontend.GraphicsKitty:
		return "kitty"
	case frontend.GraphicsITerm:
		return "iterm"
	}
	return "auto"
}

func restorableURL(raw string) bool {
	if raw == "" || len(raw) > 4096 {
		return false
	}
	if strings.IndexFunc(raw, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	switch strings.ToLower(u.Scheme) {
	case "http", "https", "about":
		return true
	}
	return false
}

func cleanText(value string, limit int) string {
	value = protocol.StripControls(strings.TrimSpace(value))
	if r := []rune(value); len(r) > limit {
		value = string(r[:limit])
	}
	return value
}

// captureProfileState turns the live session into the three stored sections.
func captureProfileState(o runOptions, loop *frontend.SessionLoop) profileState {
	var st profileState
	if loop == nil {
		return st
	}
	snap := loop.Snapshot()
	st.Settings.Dark = snap.Dark
	st.Settings.Zoom = snap.ZoomPercent
	if st.Settings.Zoom == 0 {
		if pct, ok := engine.ParseZoomPercent(o.Zoom); ok {
			st.Settings.Zoom = int(pct + 0.5)
		}
	}
	st.Settings.Graphics = graphicsLabel(snap.Graphics)
	st.Settings.Fields = make(map[string]string, len(snap.Settings)+1)
	for field, value := range snap.Settings {
		if token, ok := configFieldToken[field]; ok {
			st.Settings.Fields[token] = value
		}
	}
	// The effective scripting state includes the J toggle.
	if snap.NoJS {
		st.Settings.Fields["no-js"] = "on"
	} else {
		st.Settings.Fields["no-js"] = "off"
	}
	for _, tab := range snap.Tabs {
		st.Tabs.Tabs = append(st.Tabs.Tabs, storedTab{URL: tab.URL, Title: tab.Title, Scroll: tab.Scroll})
	}
	st.Tabs.Active = snap.Active
	st.History.URLs = append([]string(nil), snap.History...)
	return st
}

func saveProfile(p *profile.Profile, st profileState) error {
	if p == nil {
		return nil
	}
	payload := p.Payload()
	if payload == nil {
		return profile.ErrUnlockRequired
	}
	if err := payload.Set("settings", 1, st.Settings); err != nil {
		return err
	}
	if err := payload.Set("tabs", 1, st.Tabs); err != nil {
		return err
	}
	if err := payload.Set("history", 1, st.History); err != nil {
		return err
	}
	return p.Save()
}
