// Package protocol defines the value types, messages and ports that cross the
// boundary between the terminal front end, the page engine and the trusted
// host.
//
// Everything here is plain data. No type in this package may refer to an engine
// node, layout, style or runtime, and no message may carry an image.Image or a
// pointer into page state. Strings and byte slices are untrusted page data:
// the receiving side must render them through its own sanitizer, never write
// them to the terminal raw. Cell runes are validated on decode for the same
// reason.
package protocol

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Version is the wire protocol version. Bump it when a message changes shape.
// 12: graphics mode and available-modes fields on State.
const Version = 12

// SessionID identifies one page session. It exists before tabs so a later tab
// front end does not need a protocol break.
type SessionID uint32

// Class separates the two directions of the stream. Commands travel from the
// front end to a session; events travel back.
type Class uint8

const (
	ClassCommand Class = 1
	ClassEvent   Class = 2
)

// Kind is a message discriminant. Command and event kinds occupy separate
// ranges so a corrupt message cannot be read as the wrong direction.
type Kind uint8

const (
	CmdInit Kind = 1 + iota
	CmdNavigate
	CmdResize
	CmdScroll
	CmdKey
	CmdMouse
	CmdApp
	CmdFind
	CmdAbort
	CmdShutdown
	CmdDialogResult
	CmdClientError
	CmdAutomation
	CmdSelectResult
	CmdModalClose
	CmdHintResult
	CmdConsoleAction
	CmdHistory
	CmdRestore
	CmdVisibility
	CmdGraphics
	CmdFollowLink
	CmdPing
	CmdConfig
	CmdImageData
	CmdLoadPDF
	CmdFileSelection
	CmdPaste
	CmdKeymap
)

const (
	EvFrame Kind = 32 + iota
	EvState
	EvLinks
	EvDialog
	EvClipboard
	EvConsole
	EvCrash
	EvFindResults
	EvDownload
	EvQuit
	EvAutomationResult
	EvSelect
	EvNotice
	EvHints
	EvConsoleView
	EvHistoryCommit
	EvOpenTab
	EvLinkPreview
	EvPong
	EvReady
	EvConfigState
	EvFileRequest
)

// Color is an RGBA cell color. Set distinguishes an unset color from black.
type Color struct {
	R, G, B, A uint8
	Set        bool
}

// Cell attribute bits.
const (
	AttrBold uint8 = 1 << iota
	AttrItalic
	AttrUnderline
	AttrStrike
	AttrReverse
)

// Cell flag bits.
const (
	// CellCont marks a cell covered by an earlier double-width rune.
	CellCont uint8 = 1 << iota
	// CellImg marks a cell painted as half-block image art.
	CellImg
	// CellSkip marks a cell covered by a scaled-text run.
	CellSkip
)

// Cell is one terminal cell of a content frame. The layout is fixed and plain
// data so the in-process transport can copy it and the socket transport can
// write it without reflection.
type Cell struct {
	R     rune
	FG    Color
	BG    Color
	Attrs uint8
	Flags uint8
	// Run is a 1-based index into Frame.Runs for the scaled-text run that
	// starts at this cell. Zero means no run.
	Run uint16
}

// ScaledRun is a kitty-style scaled text run. The front end emits the terminal
// sequence; the engine no longer carries one in a cell.
type ScaledRun struct {
	X, Y  int
	Cells int
	Scale int
	Text  string
	FG    Color
	BG    Color
	Attrs uint8
}

// RunsEqual reports whether two frames carry scaled-text runs with the same
// positions, footprint, scale and text. Cells covered by a run are skipped when
// painting, so a run that moves or changes shape needs a full repaint; a plain
// line diff would leave the old rows behind. Style-only changes are excluded:
// rewriting the run's top row replaces the whole multicell.
func RunsEqual(a, b []ScaledRun) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].X != b[i].X || a[i].Y != b[i].Y || a[i].Cells != b[i].Cells ||
			a[i].Scale != b[i].Scale || a[i].Text != b[i].Text {
			return false
		}
	}
	return true
}

// PlacementFormat identifies the encoding of Placement.Data.
type PlacementFormat uint8

const (
	PlacementPNG PlacementFormat = 1
)

// Placement is one native terminal image placement. Data is an encoded image,
// never a decoded bitmap. Data is sent once per Key in a session; later frames
// may leave it empty when the front end already has that cached image. The
// sender treats the bytes as immutable and may share cached blobs between
// frames; the front end decodes them only for terminal output, with its own
// size limits.
type Placement struct {
	Key       string
	X, Y      int
	W, H      int
	RowStart  int
	TotalRows int
	Format    PlacementFormat
	Data      []byte
}

// Rect is a content-viewport rectangle in terminal cells.
type Rect struct {
	X, Y, W, H int
}

// Link is one visible link for hints, focus and navigation. Y is relative to
// the content frame, not the terminal.
type Link struct {
	Index int
	X, Y  int
	W, H  int
	Text  string
	Href  string
}

// Frame is the engine's picture of the cells the front end should display.
// When a Chrome event with Show=true accompanies it, H is the content rectangle
// and the front end stacks the chrome header and footer above and below it.
// Otherwise the frame is a full-screen fallback for an overlay or the console.
type Frame struct {
	// Version changes whenever the link metadata for this frame changes.
	Version    uint32
	W, H       int
	Cells      []Cell
	Runs       []ScaledRun
	Placements []Placement
}

// PageKind lets the front end label the footer without knowing the engine.
type PageKind uint8

const (
	PageHTML PageKind = iota + 1
	PagePDF
	PageAbout
	PageError
	PageDownload
)

// State flag bits.
const (
	StateDark uint32 = 1 << iota
	StateReader
	StateJSError
	StateModuleError
	StateHover
	StateImages
	StateBigText
	StateLoopStopped
	// StateNativeImages reports that the engine is writing terminal-native
	// image placements itself, so the front end must leave those frames alone.
	StateNativeImages
	// StateBusy reports that a timer or frame callback is due soon, so the
	// front end keeps its liveness probe armed until the engine reports idle.
	StateBusy
	// StateKeyboardSelection reports that the engine is in caret or range
	// mode, so the front end must route h/l to it instead of switching tabs.
	StateKeyboardSelection
	// StateJSDisabled reports that scripting is off for this tab.
	StateJSDisabled
)

// MenuKind identifies a front-end-owned choice window.
type MenuKind uint8

const (
	MenuNone MenuKind = iota
	MenuView
	MenuZoom
	MenuGraphics
)

// ViewFlags carries the page-view switch states shown in the view window.
const (
	ViewFlagFixed uint32 = 1 << iota
	ViewFlagSticky
	ViewFlagBackgrounds
	ViewFlagImagesOverText
)

// ViewPrefs is the browser-wide page-view preference set. Its bits are stable
// across the front end and each engine tab.
type ViewPrefs uint8

const (
	ViewPrefFixed ViewPrefs = 1 << iota
	ViewPrefSticky
	ViewPrefBackgrounds
	ViewPrefDegradeImages
)

// DefaultViewPrefs shows fixed and sticky elements, paints backgrounds and
// degrades images when page text or chrome would cover them.
const DefaultViewPrefs = ViewPrefFixed | ViewPrefSticky | ViewPrefBackgrounds | ViewPrefDegradeImages

// FooterLevel classifies the footer status colour.
type FooterLevel uint8

const (
	FooterNormal FooterLevel = iota
	FooterWarning
	FooterError
	FooterSuccess
)

// State is the small, trusted snapshot the chrome needs. The engine sends it
// when something changes; it is never derived from page text without the front
// end sanitizing it.
type State struct {
	URL, Title, Status string
	Loading            bool
	Progress           uint8
	Scroll, MaxScroll  int
	Kind               PageKind
	Flags              uint32

	// Geometry and chrome fields are filled for normal content frames. When
	// FrontendChrome is true the front end draws the header and footer from
	// this snapshot; the engine fallback still composes chrome for direct
	// callers, tests and while a focused page form keeps keys engine-side.
	Width, Height, HeaderRows int
	FrontendChrome            bool
	FooterLeft, FooterRight   string
	FooterLevel               FooterLevel
	FooterStatusHit           bool
	PDFHint                   string
	PDFHintX                  int
	PromptActive              bool
	PromptText                string
	PromptCursor              int
	PromptSelectAll           bool
	ZoomLabel                 string
	DownloadCount             int
	DownloadVisible           bool
	NoUnicode                 bool
	FindActive                bool
	FindText                  string
	FindCursor                int
	FindCurrent, FindTotal    int
	Menu                      MenuKind
	MenuIndex                 int
	MenuTop                   int
	ViewFlags                 uint32
	ZoomPercent               int
	// GraphicsMode is the active image protocol and GraphicsAvailable is a
	// bitmask of the modes this session may switch to (1 << mode).
	GraphicsMode      GraphicsMode
	GraphicsAvailable uint8
	QuitPending       bool
	// KeysEngine is true while the engine owns key interpretation: a prompt,
	// find bar, console, menu, dialog, form field, link hint or page input is
	// active. The front end sends every key through when it is set.
	KeysEngine bool
}

// Limits bounds every variable-size field on decode. A hostile engine must not
// be able to make the front end allocate or paint without a cap.
type Limits struct {
	MaxMessageBytes int
	MaxFrameWidth   int
	MaxFrameHeight  int
	MaxCells        int
	MaxRuns         int
	MaxLinks        int
	MaxPlacements   int
	MaxTextBytes    int
	MaxImageBytes   int
}

// DefaultLimits are the working caps for the in-process transport.
var DefaultLimits = Limits{
	MaxMessageBytes: 16 << 20,
	MaxFrameWidth:   1024,
	MaxFrameHeight:  1024,
	MaxCells:        1 << 20,
	MaxRuns:         1<<16 - 1,
	MaxLinks:        1 << 14,
	MaxPlacements:   1 << 12,
	MaxTextBytes:    1 << 20,
	MaxImageBytes:   8 << 20,
}

func (l Limits) normalized() Limits {
	d := DefaultLimits
	if l.MaxMessageBytes <= 0 {
		l.MaxMessageBytes = d.MaxMessageBytes
	}
	if l.MaxFrameWidth <= 0 {
		l.MaxFrameWidth = d.MaxFrameWidth
	}
	if l.MaxFrameHeight <= 0 {
		l.MaxFrameHeight = d.MaxFrameHeight
	}
	if l.MaxCells <= 0 {
		l.MaxCells = d.MaxCells
	}
	if l.MaxRuns <= 0 {
		l.MaxRuns = d.MaxRuns
	}
	if l.MaxLinks <= 0 {
		l.MaxLinks = d.MaxLinks
	}
	if l.MaxPlacements <= 0 {
		l.MaxPlacements = d.MaxPlacements
	}
	if l.MaxTextBytes <= 0 {
		l.MaxTextBytes = d.MaxTextBytes
	}
	if l.MaxImageBytes <= 0 {
		l.MaxImageBytes = d.MaxImageBytes
	}
	return l
}

// Validate checks a frame against the limits and the terminal-safety rules.
func (f Frame) Validate(lim Limits) error {
	lim = lim.normalized()
	if f.W < 0 || f.H < 0 || f.W > lim.MaxFrameWidth || f.H > lim.MaxFrameHeight {
		return fmt.Errorf("protocol: frame size %dx%d out of range", f.W, f.H)
	}
	if f.W > 0 && f.H > lim.MaxCells/f.W {
		return fmt.Errorf("protocol: frame has too many cells")
	}
	if len(f.Cells) != f.W*f.H {
		return fmt.Errorf("protocol: frame has %d cells, want %d", len(f.Cells), f.W*f.H)
	}
	if len(f.Runs) > lim.MaxRuns {
		return fmt.Errorf("protocol: too many scaled runs")
	}
	for i, r := range f.Runs {
		if r.X < 0 || r.Y < 0 || r.Cells <= 0 || r.Scale < 2 || r.Scale > 32 {
			return fmt.Errorf("protocol: run %d has invalid placement", i)
		}
		if r.X+r.Cells > f.W || r.Y >= f.H {
			return fmt.Errorf("protocol: run %d is outside the frame", i)
		}
		if len(r.Text) > lim.MaxTextBytes {
			return fmt.Errorf("protocol: run %d text is too long", i)
		}
		if !SafeText(r.Text) {
			return fmt.Errorf("protocol: run %d text contains a control character", i)
		}
	}
	if len(f.Placements) > lim.MaxPlacements {
		return fmt.Errorf("protocol: too many placements")
	}
	for i, p := range f.Placements {
		if p.Key == "" {
			return fmt.Errorf("protocol: placement %d has no key", i)
		}
		if p.W <= 0 || p.H <= 0 || p.X < 0 || p.Y < 0 || p.X+p.W > f.W || p.Y+p.H > f.H {
			return fmt.Errorf("protocol: placement %d is outside the frame", i)
		}
		if p.RowStart < 0 || p.TotalRows <= 0 || p.RowStart >= p.TotalRows {
			return fmt.Errorf("protocol: placement %d has invalid source rows", i)
		}
		if p.Format != PlacementPNG {
			return fmt.Errorf("protocol: placement %d has unknown format", i)
		}
		if len(p.Data) > lim.MaxImageBytes {
			return fmt.Errorf("protocol: placement %d has oversized image data", i)
		}
	}
	for i, c := range f.Cells {
		if !SafeRune(c.R) {
			return fmt.Errorf("protocol: cell %d has unsafe rune %U", i, c.R)
		}
		if int(c.Run) > len(f.Runs) {
			return fmt.Errorf("protocol: cell %d refers to missing run %d", i, c.Run)
		}
	}
	return nil
}

// StripControls removes terminal control characters from untrusted text so a
// status, console or crash line cannot carry an escape sequence. It also drops
// the invisible bidi and zero-width formatting characters that can reorder or
// hide chrome text (a URL or title spoof); ZWJ and ZWNJ stay because they carry
// emoji and cursive-joining semantics.
func StripControls(s string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || (r >= 0x7f && r < 0xa0) || isDisplayFormat(r) {
			return -1
		}
		return r
	}, s)
}

func isDisplayFormat(r rune) bool {
	switch r {
	case 0x00ad, // soft hyphen
		0x061c,         // Arabic letter mark
		0x180e,         // Mongolian vowel separator
		0x200b,         // zero-width space
		0x200e,         // left-to-right mark
		0x200f,         // right-to-left mark
		0x2028, 0x2029, // line/paragraph separator
		0x202a, 0x202b, 0x202c, 0x202d, 0x202e, // bidi embedding/override
		0x2060, 0x2061, 0x2062, 0x2063, 0x2064, // word joiner and invisible operators
		0x2066, 0x2067, 0x2068, 0x2069, // bidi isolates
		0x206a, 0x206b, 0x206c, 0x206d, 0x206e, 0x206f, // deprecated format controls
		0xfeff: // zero-width no-break space / BOM
		return true
	}
	return false
}

// SafeRune reports whether a rune may be painted as page text. Control
// characters are rejected so a frame can never carry an escape sequence.
func SafeRune(r rune) bool {
	if r == 0 {
		return true
	}
	if !utf8.ValidRune(r) {
		return false
	}
	if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) {
		return false
	}
	return true
}

// SafeText reports whether s is valid UTF-8 with no control characters. It is
// used for scaled text, which the front end places directly into a terminal
// escape sequence.
func SafeText(s string) bool {
	if !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if !SafeRune(r) {
			return false
		}
	}
	return true
}
