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

	"github.com/mob3net/mob3/v7/internal/engine"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/profile"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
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
	hostSess   *host.Session
	browser    *engine.BrowserContext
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
	Settings  storedSettings
	Tabs      storedTabs
	History   storedHistory
	Bookmarks storedBookmarks
	Cookies   storedCookies
	Storage   storedStorage
	Theme     storedTheme
	Keys      storedKeys
	View      storedView
	ViewSet   bool
}

type storedTheme struct {
	JSON string `json:"json,omitempty"`
}

type storedKeys struct {
	JSON string `json:"json,omitempty"`
}

// storedView keeps inverse defaults so an absent field means shown/enabled.
type storedView struct {
	HideFixed       bool `json:"hide_fixed,omitempty"`
	NoSticky        bool `json:"no_sticky,omitempty"`
	HideBackgrounds bool `json:"hide_backgrounds,omitempty"`
	ImagesOverText  bool `json:"images_over_text,omitempty"`
}

func (v storedView) prefs() protocol.ViewPrefs {
	prefs := protocol.DefaultViewPrefs
	if v.HideFixed {
		prefs &^= protocol.ViewPrefFixed
	}
	if v.NoSticky {
		prefs &^= protocol.ViewPrefSticky
	}
	if v.HideBackgrounds {
		prefs &^= protocol.ViewPrefBackgrounds
	}
	if v.ImagesOverText {
		prefs &^= protocol.ViewPrefDegradeImages
	}
	return prefs
}

func viewFromPrefs(prefs protocol.ViewPrefs) storedView {
	return storedView{
		HideFixed:       prefs&protocol.ViewPrefFixed == 0,
		NoSticky:        prefs&protocol.ViewPrefSticky == 0,
		HideBackgrounds: prefs&protocol.ViewPrefBackgrounds == 0,
		ImagesOverText:  prefs&protocol.ViewPrefDegradeImages == 0,
	}
}

type storedCookies struct {
	Cookies []storedCookie `json:"cookies"`
}

type storedCookie struct {
	Domain   string `json:"domain"`
	Path     string `json:"path"`
	Name     string `json:"name"`
	Value    string `json:"value"`
	HTTPOnly bool   `json:"http_only,omitempty"`
	Secure   bool   `json:"secure,omitempty"`
	HostOnly bool   `json:"host_only,omitempty"`
	SameSite int    `json:"same_site,omitempty"`
	Expires  int64  `json:"expires,omitempty"`
}

type storedStorage struct {
	Origins []storedOrigin `json:"origins"`
}

type storedOrigin struct {
	Origin string            `json:"origin"`
	Data   map[string]string `json:"data,omitempty"`
}

type storedSettings struct {
	Fields      map[string]string `json:"fields,omitempty"`
	Dark        bool              `json:"dark,omitempty"`
	Zoom        int               `json:"zoom,omitempty"`
	Graphics    string            `json:"graphics,omitempty"`
	DownloadDir string            `json:"download_dir,omitempty"`
	UploadDir   string            `json:"upload_dir,omitempty"`
}

type storedTabs struct {
	Tabs   []storedTab `json:"tabs"`
	Active int         `json:"active"`
}

type storedTab struct {
	URL    string `json:"url"`
	Title  string `json:"title,omitempty"`
	Scroll int    `json:"scroll,omitempty"`
	// Pointers distinguish an older profile that never stored these settings
	// from a tab explicitly saved with reader/scripting off.
	Reader *bool `json:"reader,omitempty"`
	NoJS   *bool `json:"no_js,omitempty"`
}

type storedHistory struct {
	URLs []string `json:"urls"`
}

type storedBookmarks struct {
	Entries []frontend.Bookmark `json:"entries"`
}

// Config field tokens are stable names, not the numeric protocol values, so
// reordering the enum cannot change a stored profile.
var configFieldToken = map[protocol.ConfigField]string{
	protocol.ConfigNoJS:      "no-js",
	protocol.ConfigNoPDF:     "no-pdf",
	protocol.ConfigHome:      "home",
	protocol.ConfigTextScale: "text-scale",
	protocol.ConfigUserAgent: "user-agent",
	protocol.ConfigSearch:    "search",
	protocol.ConfigNoUnicode: "no-unicode",
	protocol.ConfigZoom:      "zoom",
	protocol.ConfigToolbar:   "toolbar",
}

var tokenFlag = map[string]string{
	"no-js":      "no-js",
	"no-pdf":     "no-pdf",
	"home":       "home",
	"text-scale": "text-scale",
	"user-agent": "ua",
	"search":     "search",
	"no-unicode": "no-unicode",
	"zoom":       "zoom",
	"toolbar":    "toolbar",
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
	if st.Theme.JSON != "" {
		parsed, parseErr := theme.Parse([]byte(st.Theme.JSON))
		if parseErr != nil {
			profileNotice("profile %q has an invalid theme: %s; using the default.", path, cleanError(parseErr))
		} else {
			o.Theme = parsed
			o.ThemeJSON = st.Theme.JSON
		}
	}
	applyProfileState(o, st)
	c.refreshInfo()
	return c
}

// prepareMCPProfile opens an explicit, unprotected automation profile for an
// MCP session. It never probes the standard profile location, never prompts
// for a password, and holds the profile lock for the server's lifetime. A
// missing file is allowed and is created by SaveMCPProfile on demand.
func prepareMCPProfile(path string) (*profileController, error) {
	if strings.TrimSpace(path) == "" {
		return nil, errors.New("-profile requires a path with -mcp")
	}
	if def, ok := profile.SystemDefaultPath(); ok && sameProfilePath(path, def) {
		return nil, fmt.Errorf("MCP cannot use the default profile %q; pass a separate automation profile", path)
	}
	c := newProfileController(path)
	lock, err := profile.LockDir(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("cannot lock profile %q: %s", path, cleanError(err))
	}
	c.lock = lock

	fi, err := os.Stat(path)
	if errors.Is(err, os.ErrNotExist) {
		c.refreshInfo()
		return c, nil
	}
	if err != nil {
		lock.Close()
		return nil, fmt.Errorf("cannot read profile %q: %s", path, cleanError(err))
	}
	if !fi.Mode().IsRegular() {
		lock.Close()
		return nil, fmt.Errorf("profile %q is not a regular file", path)
	}
	p, err := profile.Load(path)
	if err != nil {
		lock.Close()
		return nil, fmt.Errorf("cannot load profile %q: %s", path, cleanError(err))
	}
	if p.Kind() == profile.KindProtected {
		lock.Close()
		return nil, fmt.Errorf("MCP profiles must be unprotected; %q is password protected", path)
	}
	st, err := readProfileState(p.Payload())
	if err != nil {
		lock.Close()
		return nil, fmt.Errorf("profile %q is damaged: %s", path, cleanError(err))
	}
	c.store = p
	c.state = st
	c.baseFields = copyFields(st.Settings.Fields)
	c.status = frontend.ProfileUnprotected
	c.refreshInfo()
	return c, nil
}

// sameProfilePath compares two profile paths after cleaning and resolving
// symlinks where the file exists.
func sameProfilePath(a, b string) bool {
	resolve := func(p string) string {
		if abs, err := filepath.Abs(p); err == nil {
			p = abs
		}
		if real, err := filepath.EvalSymlinks(p); err == nil {
			p = real
		}
		return filepath.Clean(p)
	}
	return resolve(a) == resolve(b)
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

// LockPath is the lock file guarding the controller's profile.
func (c *profileController) LockPath() string {
	if c == nil || c.path == "" {
		return ""
	}
	return profile.LockPath(filepath.Dir(c.path))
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

// ClearCookies empties the live cookie jar and saves the empty list.
func (c *profileController) ClearCookies() error {
	if c == nil || c.store == nil {
		return errNoProfile
	}
	if c.hostSess != nil {
		c.hostSess.ClearCookies()
	}
	return c.SaveNow()
}

// ClearStorage empties localStorage and saves the empty list.
func (c *profileController) ClearStorage() error {
	if c == nil || c.store == nil {
		return errNoProfile
	}
	if c.browser != nil {
		c.browser.Storage().ClearLocal()
	}
	return c.SaveNow()
}

// Delete removes the profile file and lock, then returns the run to the
// unconfigured state. The in-memory session keeps running but is not saved.
func (c *profileController) Delete() error {
	if c == nil || c.store == nil || c.lock == nil {
		return errNoProfile
	}
	if err := os.Remove(c.path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	c.lock.Close()
	c.lock = nil
	_ = os.Remove(profile.LockPath(filepath.Dir(c.path)))
	c.store = nil
	c.status = frontend.ProfileOff
	c.state = profileState{}
	c.baseFields = nil
	c.savedAt = time.Time{}
	c.info = frontend.ProfileInfo{Path: c.path}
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
	if err := p.Set("bookmarks", 1, st.Bookmarks); err != nil {
		return err
	}
	if err := p.Set("cookies", 1, st.Cookies); err != nil {
		return err
	}
	if err := p.Set("storage", 1, st.Storage); err != nil {
		return err
	}
	// An empty JSON value leaves an existing theme section untouched, so an
	// unreadable stored theme is not silently replaced by the default.
	if st.Theme.JSON != "" {
		if err := p.Set("theme", 1, st.Theme); err != nil {
			return err
		}
	}
	// An empty keymap leaves an existing section untouched, so an unreadable
	// document is not silently replaced by the defaults.
	if st.Keys.JSON != "" {
		if err := p.Set("keys", 1, st.Keys); err != nil {
			return err
		}
	}
	if st.ViewSet {
		if err := p.Set("view", 1, st.View); err != nil {
			return err
		}
	}
	return nil
}

// captureState refreshes settings, tabs and history, then adds the host
// cookie jar and the parent storage broker.
func (c *profileController) captureState(o runOptions, loop *frontend.SessionLoop) profileState {
	st := captureProfileState(o, loop)
	stores := c.captureStores()
	st.Cookies = stores.Cookies
	st.Storage = stores.Storage
	return st
}

// captureStores snapshots only the cookie jar and localStorage, for MCP profile
// saves that must leave history, tabs and settings untouched.
func (c *profileController) captureStores() profileState {
	var st profileState
	st.Cookies = storedCookies{Cookies: make([]storedCookie, 0)}
	if c != nil && c.hostSess != nil {
		var bytes int
		for _, ck := range c.hostSess.SnapshotCookies() {
			cost := len(ck.Domain) + len(ck.Path) + len(ck.Name) + len(ck.Value) + 32
			if bytes+cost > 5<<20 {
				break
			}
			bytes += cost
			st.Cookies.Cookies = append(st.Cookies.Cookies, storedCookie{
				Domain: ck.Domain, Path: ck.Path, Name: ck.Name, Value: ck.Value,
				HTTPOnly: ck.HTTPOnly, Secure: ck.Secure, HostOnly: ck.HostOnly,
				SameSite: ck.SameSite, Expires: ck.Expires,
			})
		}
	}
	st.Storage = storedStorage{Origins: make([]storedOrigin, 0)}
	if c != nil && c.browser != nil {
		for _, entry := range c.browser.Storage().SnapshotLocal(5 << 20) {
			data := make(map[string]string, len(entry.Data))
			for k, v := range entry.Data {
				data[k] = v
			}
			st.Storage.Origins = append(st.Storage.Origins, storedOrigin{Origin: entry.Origin, Data: data})
		}
	}
	return st
}

// SaveMCPProfile writes cookies and localStorage to the explicit MCP profile.
// The file is created on the first save with the unprotected format; an
// existing profile keeps its other sections.
func (c *profileController) SaveMCPProfile() (string, error) {
	if c == nil || c.path == "" {
		return "", errors.New("no profile configured for MCP")
	}
	if c.lock == nil {
		return "", errors.New("profile lock is not held")
	}
	st := c.captureStores()
	if c.store == nil {
		p, err := profile.Create(c.path, profile.NewPayload(), nil)
		if err != nil {
			return "", fmt.Errorf("cannot create profile %q: %s", c.path, cleanError(err))
		}
		c.store = p
	}
	p := c.store.Payload()
	if err := p.Set("cookies", 1, st.Cookies); err != nil {
		return "", err
	}
	if err := p.Set("storage", 1, st.Storage); err != nil {
		return "", err
	}
	if err := c.store.Save(); err != nil {
		return "", fmt.Errorf("cannot save profile %q: %s", c.path, cleanError(err))
	}
	c.state.Cookies = st.Cookies
	c.state.Storage = st.Storage
	c.status = frontend.ProfileUnprotected
	c.savedAt = time.Now()
	c.refreshInfo()
	return fmt.Sprintf("Saved profile %s (%d cookies, %d localStorage origins)",
		c.path, len(st.Cookies.Cookies), len(st.Storage.Origins)), nil
}

// restoreStores loads cookies and localStorage before any session starts.
func (c *profileController) restoreStores() {
	if c == nil {
		return
	}
	if c.hostSess != nil {
		cookies := make([]host.StoredCookie, 0, len(c.state.Cookies.Cookies))
		for _, ck := range c.state.Cookies.Cookies {
			cookies = append(cookies, host.StoredCookie{
				Domain: ck.Domain, Path: ck.Path, Name: ck.Name, Value: ck.Value,
				HTTPOnly: ck.HTTPOnly, Secure: ck.Secure, HostOnly: ck.HostOnly,
				SameSite: ck.SameSite, Expires: ck.Expires,
			})
		}
		c.hostSess.RestoreCookies(cookies)
	}
	if c.browser != nil {
		entries := make([]engine.LocalStorageEntry, 0, len(c.state.Storage.Origins))
		for _, entry := range c.state.Storage.Origins {
			data := make(map[string]string, len(entry.Data))
			for k, v := range entry.Data {
				data[k] = v
			}
			entries = append(entries, engine.LocalStorageEntry{Origin: entry.Origin, Data: data})
		}
		c.browser.Storage().RestoreLocal(entries)
	}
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

// profileBusyNotice names the lock file another run holds.
func profileBusyNotice(lockPath string) string {
	return fmt.Sprintf("mob3: profile lock %q is in use by another instance.\n", lockPath)
}

// profilePromptNotice names the protected file before the password prompt, so
// the user can see which profile is being unlocked.
func profilePromptNotice(path string) string {
	return fmt.Sprintf("mob3: profile: %q (password protected)\n", path)
}

// unlockProfile prompts up to three times. Esc or Ctrl-C skips the profile.
func unlockProfile(p *profile.Profile) bool {
	fmt.Fprint(os.Stdout, profilePromptNotice(p.Path()))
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
	if !ignored["bookmarks"] {
		if _, err := p.Decode("bookmarks", &st.Bookmarks); err != nil {
			return st, err
		}
	}
	if !ignored["cookies"] {
		if _, err := p.Decode("cookies", &st.Cookies); err != nil {
			return st, err
		}
	}
	if !ignored["storage"] {
		if _, err := p.Decode("storage", &st.Storage); err != nil {
			return st, err
		}
	}
	if !ignored["theme"] {
		if _, err := p.Decode("theme", &st.Theme); err != nil {
			return st, err
		}
		if len(st.Theme.JSON) > theme.MaxBytes {
			st.Theme.JSON = ""
		}
	}
	if !ignored["keys"] {
		if _, err := p.Decode("keys", &st.Keys); err != nil {
			return st, err
		}
		if len(st.Keys.JSON) > keymap.MaxDocumentBytes {
			st.Keys.JSON = ""
		}
	}
	if !ignored["view"] {
		if ok, err := p.Decode("view", &st.View); err != nil {
			return st, err
		} else if ok {
			st.ViewSet = true
		}
	}
	st.Settings = normalizeSettings(st.Settings)
	st.Tabs = normalizeTabs(st.Tabs)
	st.History = normalizeHistory(st.History)
	st.Bookmarks = normalizeBookmarks(st.Bookmarks)
	st.Cookies = normalizeCookies(st.Cookies)
	st.Storage = normalizeStorage(st.Storage)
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
		var reader, noJS *bool
		if tab.Reader != nil {
			v := *tab.Reader
			reader = &v
		}
		if tab.NoJS != nil {
			v := *tab.NoJS
			noJS = &v
		}
		valid = append(valid, storedTab{
			URL:    tab.URL,
			Title:  cleanText(tab.Title, 200),
			Scroll: scroll,
			Reader: reader,
			NoJS:   noJS,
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

func normalizeBookmarks(st storedBookmarks) storedBookmarks {
	start := 0
	if len(st.Entries) > 500 {
		start = len(st.Entries) - 500
	}
	out := storedBookmarks{Entries: make([]frontend.Bookmark, 0, len(st.Entries)-start)}
	for _, entry := range st.Entries[start:] {
		if !restorableURL(entry.URL) {
			continue
		}
		out.Entries = append(out.Entries, frontend.Bookmark{
			URL:   entry.URL,
			Title: cleanText(entry.Title, 200),
		})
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

const (
	maxStoredCookies        = 1024
	maxStoredCookieValue    = 4096
	maxStoredStorageOrigins = 256
	maxStoredStorageKeys    = 10_000
	maxStoredOriginBytes    = 5 << 20
)

func normalizeCookies(st storedCookies) storedCookies {
	if len(st.Cookies) == 0 {
		return storedCookies{}
	}
	out := storedCookies{Cookies: make([]storedCookie, 0, len(st.Cookies))}
	for _, c := range st.Cookies {
		if len(out.Cookies) >= maxStoredCookies {
			break
		}
		if c.Domain == "" || c.Name == "" {
			continue
		}
		c.Domain = cleanText(c.Domain, 255)
		c.Path = cleanText(c.Path, 1024)
		c.Name = cleanText(c.Name, 256)
		c.Value = cleanCookieValue(c.Value)
		if c.Domain == "" || c.Name == "" {
			continue
		}
		if c.Expires < 0 {
			c.Expires = 0
		}
		if c.SameSite < 0 || c.SameSite > 4 {
			c.SameSite = 0
		}
		out.Cookies = append(out.Cookies, c)
	}
	return out
}

func cleanCookieValue(value string) string {
	value = protocol.StripControls(value)
	if len(value) > maxStoredCookieValue {
		value = value[:maxStoredCookieValue]
	}
	return value
}

func normalizeStorage(st storedStorage) storedStorage {
	if len(st.Origins) == 0 {
		return storedStorage{}
	}
	out := storedStorage{Origins: make([]storedOrigin, 0, len(st.Origins))}
	for _, entry := range st.Origins {
		if len(out.Origins) >= maxStoredStorageOrigins {
			break
		}
		origin, ok := protocol.ParseOrigin(entry.Origin)
		if !ok || origin.IsOpaque() {
			continue
		}
		data := make(map[string]string)
		var size int64
		keys := 0
		for k, v := range entry.Data {
			if k == "" || keys >= maxStoredStorageKeys {
				continue
			}
			k = protocol.StripControls(k)
			v = protocol.StripControls(v)
			if k == "" {
				continue
			}
			cost := int64(len(k) + len(v))
			if size+cost > maxStoredOriginBytes {
				break
			}
			data[k] = v
			size += cost
			keys++
		}
		if len(data) == 0 {
			continue
		}
		out.Origins = append(out.Origins, storedOrigin{Origin: origin.String(), Data: data})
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
			if !frontend.GraphicsSupported(frontend.ParseGraphicsMode(g)) {
				g = "auto"
			}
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
	if st.Keys.JSON != "" {
		if parsed, err := keymap.Parse([]byte(st.Keys.JSON)); err == nil {
			o.Keys = parsed.Map
			o.KeysName = parsed.Document.Name
			o.KeysJSON = st.Keys.JSON
		}
	}
	if st.ViewSet {
		o.ViewPrefs = st.View.prefs()
	}
}

func applyStoredField(o *runOptions, token, value string) {
	switch token {
	case "no-js", "no-pdf", "no-unicode":
		on, ok := storedOnOff(value)
		if !ok {
			return
		}
		switch token {
		case "no-js":
			o.NoJS = on
		case "no-pdf":
			o.NoPDF = on
		case "no-unicode":
			o.NoUnicode = on
		}
	case "home":
		value = strings.TrimSpace(value)
		if value == "" {
			value = "about:home"
		}
		o.Home = value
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
	case "zoom":
		if pct, err := strconv.Atoi(strings.TrimSpace(value)); err == nil && pct >= 25 && pct <= 200 {
			o.Zoom = strconv.Itoa(pct)
		}
	case "toolbar":
		if mode := strings.ToLower(strings.TrimSpace(value)); mode == "full" || mode == "minimal" {
			o.Toolbar = mode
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
	case "sixel":
		return "sixel"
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
	case frontend.GraphicsSixel:
		return "sixel"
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
	st.Theme.JSON = loop.ThemeJSON
	if st.Theme.JSON == "" {
		st.Theme.JSON = o.ThemeJSON
	}
	st.Keys.JSON = loop.KeysJSON
	if st.Keys.JSON == "" {
		st.Keys.JSON = o.KeysJSON
	}
	st.View = viewFromPrefs(loop.CurrentViewPrefs())
	st.ViewSet = true
	st.Settings.Dark = snap.Dark
	st.Settings.Zoom = snap.ZoomPercent
	if st.Settings.Zoom == 0 {
		if pct, ok := engine.ParseZoomPercent(o.Zoom); ok {
			st.Settings.Zoom = int(pct + 0.5)
		}
	}
	if pct, err := strconv.Atoi(strings.TrimSpace(snap.Settings[protocol.ConfigZoom])); err == nil && pct >= 25 && pct <= 200 {
		st.Settings.Zoom = pct
	}
	st.Settings.Graphics = graphicsLabel(snap.Graphics)
	if loop.Downloads != nil {
		st.Settings.DownloadDir = loop.Downloads.Directory()
	}
	if loop.Uploads != nil {
		st.Settings.UploadDir = loop.Uploads.Directory()
	}
	st.Settings.Fields = make(map[string]string, len(snap.Settings))
	for field, value := range snap.Settings {
		if token, ok := configFieldToken[field]; ok {
			st.Settings.Fields[token] = value
		}
	}
	for _, tab := range snap.Tabs {
		reader, noJS := tab.Reader, tab.NoJS
		st.Tabs.Tabs = append(st.Tabs.Tabs, storedTab{
			URL: tab.URL, Title: tab.Title, Scroll: tab.Scroll,
			Reader: &reader, NoJS: &noJS,
		})
	}
	st.Tabs.Active = snap.Active
	st.History.URLs = append([]string{}, snap.History...)
	st.Bookmarks.Entries = append([]frontend.Bookmark(nil), snap.Bookmarks...)
	return st
}
