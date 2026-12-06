package app

import "github.com/mob3net/mob3/v7/internal/protocol"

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
}

func onOff(v bool) string {
	if v {
		return "on"
	}
	return "off"
}

// cleanError keeps page- or URL-derived error text out of the terminal's
// control, bidi and zero-width sequences.
func cleanError(err error) string {
	if err == nil {
		return ""
	}
	return protocol.StripControls(err.Error())
}
