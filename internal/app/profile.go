package app

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"browser/internal/engine"
	"browser/internal/frontend"
	"browser/internal/profile"
	"browser/internal/protocol"
)

// maxRestoredTabs matches the front-end snapshot cap. The two sides are
// independent so a hand-edited profile cannot exceed either bound.
const maxRestoredTabs = 12

// profileRun is one loaded profile held open for the interactive run.
type profileRun struct {
	store *profile.Profile
	lock  *profile.Lock
	state profileState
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
// enters its normal screen. Any failure leaves the run ephemeral and prints one
// notice; it never overwrites the file.
func prepareProfile(o *runOptions) *profileRun {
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
	fi, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if explicitPath {
				profileNotice("no profile at %q; this session will not be saved.", path)
			}
			return nil
		}
		profileNotice("cannot read profile %q: %s; this session will not be saved.", path, cleanError(err))
		return nil
	}
	if !fi.Mode().IsRegular() {
		profileNotice("profile %q is not a regular file; this session will not be saved.", path)
		return nil
	}

	lock, err := profile.LockDir(filepath.Dir(path))
	if err != nil {
		if errors.Is(err, profile.ErrLocked) {
			profileNotice("profile %q is in use by another MOB3; this session will not be saved.", path)
		} else {
			profileNotice("cannot use profile %q: %s; this session will not be saved.", path, cleanError(err))
		}
		return nil
	}
	p, err := profile.Load(path)
	if err != nil {
		lock.Close()
		profileNotice("cannot load profile %q: %s; this session will not be saved.", path, cleanError(err))
		return nil
	}
	if p.Kind() == profile.KindProtected {
		if !unlockProfile(p) {
			lock.Close()
			return nil
		}
	}
	st, err := readProfileState(p.Payload())
	if err != nil {
		lock.Close()
		profileNotice("profile %q is damaged: %s; this session will not be saved.", path, cleanError(err))
		return nil
	}
	applyProfileState(o, st)
	return &profileRun{store: p, lock: lock, state: st}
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
