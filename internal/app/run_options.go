package app

import (
	"net/http"
	"net/url"
	"strconv"

	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/theme"
)

// runOptions is the validated command-line surface handed to one run.
type runOptions struct {
	Dump, PNG      bool
	Width, Height  int
	PDFPage        int
	PDFPageLabel   string
	PDFFile        string
	PDFData        []byte
	PDFName        string
	NoFileTransfer bool
	NoColor        bool
	Color          bool
	UA, Certs      string
	Cookies        []*http.Cookie
	CookieURL      *url.URL
	Search         string
	Graphics       string
	NoJS, NoPDF    bool
	NoUnicode      bool
	Reader, Dark   bool
	IgnoreBlocks   bool
	Home           string
	TextScale      string
	MemLimit       int
	LayoutBudget   string
	Zoom           string
	Toolbar        string
	Process        string
	MCP            bool
	Target         string

	// Profile holds the -profile path (empty means the standard location),
	// NoProfile disables probing and saving, Explicit records the flags the
	// user set, and TargetSet records a positional URL.
	Profile   string
	NoProfile bool
	Explicit  map[string]bool
	TargetSet bool

	// Theme is the active palette. ThemeJSON is the raw document to write back
	// to the profile; empty leaves an existing section untouched.
	Theme     theme.Theme
	ThemeJSON string

	// Keys is the effective user keymap and KeysJSON is the document to write
	// back; empty means the built-in bindings.
	Keys     *keymap.Map
	KeysName string
	KeysJSON string

	// ViewPrefs is the browser-wide page-view preference set.
	ViewPrefs protocol.ViewPrefs
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

// workerArgs prefixes the resolved session settings to an engine worker's CLI
// arguments. The child never reads the profile, so the parent has to pass the
// values it restored; the user's original arguments follow and still win.
func workerArgs(o runOptions, args []string) []string {
	resolved := []string{
		"-no-js=" + strconv.FormatBool(o.NoJS),
		"-no-pdf=" + strconv.FormatBool(o.NoPDF),
		"-no-unicode=" + strconv.FormatBool(o.NoUnicode),
		"-dark=" + strconv.FormatBool(o.Dark),
		"-home=" + o.Home,
		"-search=" + o.Search,
		"-ua=" + o.UA,
		"-text-scale=" + o.TextScale,
		"-zoom=" + o.Zoom,
	}
	return append(resolved, args...)
}

// cleanError keeps page- or URL-derived error text out of the terminal's
// control, bidi and zero-width sequences.
func cleanError(err error) string {
	if err == nil {
		return ""
	}
	return protocol.StripControls(err.Error())
}
