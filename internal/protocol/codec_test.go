package protocol

import (
	"bytes"
	"math"
	"reflect"
	"strings"
	"testing"
)

func testFrame() Frame {
	f := Frame{
		Version:    7,
		W:          4,
		H:          3,
		Cells:      make([]Cell, 12),
		Runs:       []ScaledRun{},
		Placements: []Placement{},
	}
	for i := range f.Cells {
		f.Cells[i] = Cell{R: ' ', FG: Color{R: 1, G: 2, B: 3, A: 255, Set: true}, BG: Color{Set: true}}
	}
	return f
}

func testCommands() []Command {
	return []Command{
		{Session: 1, Seq: 1, Body: Init{Width: 100, Height: 30, ContentTop: 2, ContentHeight: 27, CellW: 8, CellH: 16, Zoom: 1.25, Caps: CapColor | CapKittyText, Flags: InitNoJS}},
		{Session: 2, Seq: 2, Body: Navigate{URL: "https://example.test/a?b=c", Push: true}},
		{Session: 3, Seq: 3, Body: Resize{Width: 80, Height: 24, ContentTop: 2, ContentHeight: 21, CellW: 9, CellH: 18}},
		{Session: 4, Seq: 4, Body: Scroll{Delta: -3, To: 42, HasTo: true, Top: false, Bottom: true}},
		{Session: 5, Seq: 5, Body: Key{Token: "ctrl-c"}},
		{Session: 21, Seq: 21, Body: Paste{Text: "line one\nline two"}},
		{Session: 6, Seq: 6, Body: Mouse{X: 3, Y: 4, Button: 0, Wheel: -1, Press: true, Motion: true, Shift: true}},
		{Session: 7, Seq: 7, Body: App{Action: AppToggleDark, Arg: 2}},
		{Session: 11, Seq: 11, Body: SelectResult{ID: 9, Index: 2, Cancel: true}},
		{Session: 12, Seq: 12, Body: ModalClose{Kind: ModalDownload, Copied: true, Chars: 12}},
		{Session: 13, Seq: 13, Body: HintResult{Target: 2}},
		{Session: 15, Seq: 15, Body: ConsoleAction{Op: ConsoleWindow, Pane: 3, Start: 4, Rows: 7, Width: 80, Enter: true, Detail: true, Text: "1+1"}},
		{Session: 16, Seq: 16, Body: History{Entries: []HistoryEntry{{URL: "https://example.test/a"}, {URL: "about:help"}}, Current: 1}},
		{Session: 17, Seq: 17, Body: Restore{EntryID: 42, URL: "https://example.test/a", Scroll: 9}},
		{Session: 18, Seq: 18, Body: Visibility{Active: true}},
		{Session: 19, Seq: 19, Body: Graphics{Mode: GraphicsBlocks}},
		{Session: 20, Seq: 20, Body: FollowLink{Target: 3}},
		{Session: 8, Seq: 8, Body: Find{Scope: FindHTML, Query: "needle", Next: true, Prev: true, Close: true}},
		{Session: 9, Seq: 9, Body: Abort{Reason: "escape"}},
		{Session: 10, Seq: 10, Body: Shutdown{}},
		{Session: 10, Seq: 10, Body: Ping{ID: 99}},
		{Session: 11, Seq: 11, Body: DialogResult{ID: 77, OK: true, Text: "yes"}},
		{Session: 24, Seq: 24, Body: FileSelection{ID: 9, Token: "tok", Name: "a.bin", ContentType: "application/octet-stream", Size: 12}},
		{Session: 12, Seq: 12, Body: ClientError{Message: "invalid engine event: test"}},
		{Session: 13, Seq: 13, Body: Automation{Op: AutomationRunCommand, Name: "snapshot", Args: []byte(`{"x":1}`)}},
		{Session: 21, Seq: 21, Body: Config{Action: ConfigSet, Field: ConfigHome, Value: "about:home"}},
		{Session: 22, Seq: 22, Body: ImageData{All: true, Keys: []string{"1", "42"}}},
		{Session: 23, Seq: 23, Body: LoadPDF{Data: []byte("%PDF-1.7"), Name: "sample.pdf", Push: true}},
		{Session: 25, Seq: 25, Body: Keymap{Bindings: []KeyBinding{
			{Action: "page.scroll.lineDown", Keys: []string{"j", "down"}},
			{Action: "page.scroll.lineUp"},
		}}},
	}
}

func testEvents() []Event {
	f := testFrame()
	f.Runs = []ScaledRun{{X: 0, Y: 0, Cells: 4, Scale: 2, Text: "Hi", FG: Color{Set: true}, BG: Color{Set: true}, Attrs: AttrBold}}
	f.Placements = []Placement{{Key: "k", X: 0, Y: 1, W: 2, H: 2, RowStart: 0, TotalRows: 2, Format: PlacementPNG, Data: []byte{1, 2, 3}}}
	return []Event{
		{Session: 1, Seq: 1, Body: f},
		{Session: 2, Seq: 2, Body: State{
			URL: "https://example.test/", Title: "T", Status: "ok", Loading: true,
			Progress: 50, Scroll: 3, MaxScroll: 9, Kind: PageHTML, Flags: StateDark,
			Width: 100, Height: 30, HeaderRows: 2, FrontendChrome: true,
			FooterLeft: " Ready", FooterRight: "Graphics:blocks   MEM 42MB",
			FooterLevel: FooterWarning, FooterStatusHit: true,
			PDFHint: "(S -> Download f.pdf)", PDFHintX: 3,
			PromptActive: true, PromptText: "example.com", PromptCursor: 4, PromptSelectAll: true,
			ZoomLabel: " 150% ", DownloadCount: 2, DownloadVisible: true, NoUnicode: true, FindActive: true, QuitPending: true,
			GraphicsMode: GraphicsSixel, GraphicsAvailable: 1<<GraphicsSixel | 1<<GraphicsBlocks | 1<<GraphicsNone,
		}},
		{Session: 3, Seq: 3, Body: Links{Version: 9, Items: []Link{{Index: 1, X: 0, Y: 1, W: 4, H: 1, Text: "go", Href: "/x"}}}},
		{Session: 4, Seq: 4, Body: Dialog{ID: 5, Kind: DialogPrompt, Text: "name?", Default: "x"}},
		{Session: 25, Seq: 25, Body: FileRequest{ID: 6, Accept: "image/*"}},
		{Session: 5, Seq: 5, Body: Clipboard{Text: "copied"}},
		{Session: 6, Seq: 6, Body: Console{Level: ConsoleError, Text: "boom"}},
		{Session: 7, Seq: 7, Body: Crash{Message: "contained"}},
		{Session: 9, Seq: 9, Body: FindResults{Query: "q", Current: 2, Total: 3, Rects: []Rect{{X: 1, Y: 2, W: 3, H: 1}}}},
		{Session: 10, Seq: 10, Body: Download{URL: "https://example.test/f.bin", Name: "f.bin", Command: "curl -L -o f.bin -- https://example.test/f.bin", Initiator: "https://example.test/page", PageLocal: true}},
		{Session: 11, Seq: 11, Body: Select{ID: 9, Options: []string{"One", "Two"}, Selected: 1}},
		{Session: 12, Seq: 12, Body: Notice{Title: "Notice", Message: "Body"}},
		{Session: 13, Seq: 13, Body: Hints{Mode: HintPreview, Prefix: "d", Items: []HintItem{{
			Target: 2, Label: "d", X: 1, Y: 2, W: 3, H: 1,
			Chars: []HintChar{{R: 'D', X: 1, Y: 2}}, Link: true, Href: "/next",
		}}}},
		{Session: 15, Seq: 15, Body: HistoryCommit{EntryID: 42, URL: "https://example.test/a", Scroll: 9, Push: true}},
		{Session: 16, Seq: 16, Body: OpenTab{URL: "https://example.test/new", Foreground: true}},
		{Session: 17, Seq: 17, Body: LinkPreview{URL: "https://example.test/preview", Target: 4}},
		{Session: 14, Seq: 14, Body: ConsoleView{
			Width: 80, Height: 24, Pane: 3, Tabs: []string{" JS logs (1) ", " Requests (0) "},
			Lines: []string{"[log] hi"}, Start: 4, Total: 20, Summary: "cache",
			FindCurrent: 1, FindTotal: 2, FindLine: 7, FindLineValid: true,
			Highlights: []ConsoleHighlight{{Line: 1, X: 2, W: 4, Current: true}},
		}},
		{Session: 11, Seq: 11, Body: Quit{}},
		{Session: 11, Seq: 11, Body: Pong{ID: 99}},
		{Session: 11, Seq: 11, Body: Ready{}},
		{Session: 12, Seq: 12, Body: AutomationResult{Op: AutomationSnapshot, Text: "page"}},
		{Session: 18, Seq: 18, Body: ConfigState{Values: []ConfigValue{{Field: ConfigNoJS, Value: "on"}, {Field: ConfigZoom, Value: "150"}}, Err: "rejected"}},
	}
}

func TestCommandRoundTrip(t *testing.T) {
	for _, in := range testCommands() {
		msg, err := AppendCommand(nil, in, DefaultLimits)
		if err != nil {
			t.Fatalf("%T: encode: %v", in.Body, err)
		}
		out, rest, err := DecodeCommand(msg, DefaultLimits)
		if err != nil {
			t.Fatalf("%T: decode: %v", in.Body, err)
		}
		if len(rest) != 0 {
			t.Fatalf("%T: %d trailing bytes", in.Body, len(rest))
		}
		if !reflect.DeepEqual(in, out) {
			t.Fatalf("%T round trip:\n in: %#v\nout: %#v", in.Body, in, out)
		}
	}
}

func TestEventRoundTrip(t *testing.T) {
	for _, in := range testEvents() {
		msg, err := AppendEvent(nil, in, DefaultLimits)
		if err != nil {
			t.Fatalf("%T: encode: %v", in.Body, err)
		}
		out, rest, err := DecodeEvent(msg, DefaultLimits)
		if err != nil {
			t.Fatalf("%T: decode: %v", in.Body, err)
		}
		if len(rest) != 0 {
			t.Fatalf("%T: %d trailing bytes", in.Body, len(rest))
		}
		if !reflect.DeepEqual(in, out) {
			t.Fatalf("%T round trip:\n in: %#v\nout: %#v", in.Body, in, out)
		}
	}
}

func TestStreamAppendAndTail(t *testing.T) {
	prefix := []byte{9, 8, 7}
	buf, err := AppendCommand(prefix, testCommands()[0], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf[:len(prefix)], prefix) {
		t.Fatal("append did not preserve the prefix")
	}
	buf, err = AppendCommand(buf, testCommands()[1], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	first, rest, err := DecodeCommand(buf[len(prefix):], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if first.Seq != 1 {
		t.Fatalf("first seq = %d", first.Seq)
	}
	second, rest, err := DecodeCommand(rest, DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if second.Seq != 2 {
		t.Fatalf("second seq = %d", second.Seq)
	}
	if len(rest) != 0 {
		t.Fatalf("%d trailing bytes", len(rest))
	}
}

func TestTruncatedFrameNeverPanics(t *testing.T) {
	msg, err := AppendEvent(nil, testEvents()[0], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < len(msg); i++ {
		if _, _, err := DecodeEvent(msg[:i], DefaultLimits); err == nil {
			t.Fatalf("prefix %d decoded without error", i)
		}
	}
}

func TestWrongClassRejected(t *testing.T) {
	msg, err := AppendCommand(nil, testCommands()[0], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := DecodeEvent(msg, DefaultLimits); err == nil {
		t.Fatal("command decoded as an event")
	}
}

func TestMessageLimitEnforced(t *testing.T) {
	lim := DefaultLimits
	lim.MaxMessageBytes = 16
	if _, err := AppendCommand(nil, testCommands()[0], lim); err == nil {
		t.Fatal("oversized command encoded")
	}
	// A header claiming a large body is rejected before reading it.
	msg, err := AppendCommand(nil, testCommands()[0], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := DecodeCommand(msg, lim); err == nil {
		t.Fatal("oversized header accepted")
	}
}

func TestStringLimitEnforced(t *testing.T) {
	lim := DefaultLimits
	lim.MaxTextBytes = 4
	if _, err := AppendCommand(nil, Command{Body: Key{Token: "longer"}}, lim); err == nil {
		t.Fatal("oversized string encoded")
	}
}

func TestNonFiniteZoomRejected(t *testing.T) {
	for _, z := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if _, err := AppendCommand(nil, Command{Body: Init{Zoom: z}}, DefaultLimits); err == nil {
			t.Fatalf("zoom %v encoded", z)
		}
	}
}

func TestFrameAllowsCachedPlacementWithoutData(t *testing.T) {
	f := testFrame()
	f.Placements = []Placement{{Key: "k", X: 0, Y: 0, W: 1, H: 1, RowStart: 0, TotalRows: 1, Format: PlacementPNG}}
	if err := f.Validate(DefaultLimits); err != nil {
		t.Fatalf("cached placement rejected: %v", err)
	}
}

func TestFrameRejectsPlacementWithoutKey(t *testing.T) {
	f := testFrame()
	f.Placements = []Placement{{X: 0, Y: 0, W: 1, H: 1, RowStart: 0, TotalRows: 1, Format: PlacementPNG, Data: []byte{1}}}
	if err := f.Validate(DefaultLimits); err == nil {
		t.Fatal("placement without a key was accepted")
	}
}

func TestFrameValidation(t *testing.T) {
	cases := []struct {
		name string
		edit func(*Frame)
	}{
		{"cell count", func(f *Frame) { f.Cells = f.Cells[:len(f.Cells)-1] }},
		{"escape rune", func(f *Frame) { f.Cells[0].R = '\x1b' }},
		{"run bounds", func(f *Frame) {
			f.Runs = []ScaledRun{{X: 3, Y: 0, Cells: 4, Scale: 2, Text: "x"}}
		}},
		{"run index", func(f *Frame) { f.Cells[0].Run = 1 }},
		{"run control text", func(f *Frame) {
			f.Runs = []ScaledRun{{X: 0, Y: 0, Cells: 4, Scale: 2, Text: "\x1b[2J"}}
		}},
		{"placement bounds", func(f *Frame) {
			f.Placements = []Placement{{X: 3, Y: 2, W: 2, H: 1, Format: PlacementPNG, Data: []byte{1}}}
		}},
		{"placement format", func(f *Frame) {
			f.Placements = []Placement{{X: 0, Y: 0, W: 1, H: 1, Format: 99, Data: []byte{1}}}
		}},
		{"placement data", func(f *Frame) {
			f.Placements = []Placement{{X: 0, Y: 0, W: 1, H: 1, Format: PlacementPNG}}
		}},
		{"placement row start", func(f *Frame) {
			f.Placements = []Placement{{X: 0, Y: 0, W: 1, H: 1, RowStart: -1, TotalRows: 1, Format: PlacementPNG, Data: []byte{1}}}
		}},
		{"placement total rows", func(f *Frame) {
			f.Placements = []Placement{{X: 0, Y: 0, W: 1, H: 1, TotalRows: 0, Format: PlacementPNG, Data: []byte{1}}}
		}},
	}
	for _, tc := range cases {
		f := testFrame()
		tc.edit(&f)
		if err := f.Validate(DefaultLimits); err == nil {
			t.Fatalf("%s: frame validated", tc.name)
		}
	}
}

func TestFrameOversizeCellsRejected(t *testing.T) {
	lim := DefaultLimits
	lim.MaxCells = 4
	f := testFrame()
	if err := f.Validate(lim); err == nil {
		t.Fatal("oversized frame validated")
	}
}

func TestHintsValidate(t *testing.T) {
	good := Hints{Mode: HintPreview, Prefix: "d", Items: []HintItem{{
		Target: 2, Label: "d", X: 1, Y: 2, W: 3, H: 1,
		Chars: []HintChar{{R: 'D', X: 1, Y: 2}}, Link: true, Href: "/next",
	}}}
	if err := good.Validate(DefaultLimits); err != nil {
		t.Fatalf("valid hints rejected: %v", err)
	}
	// A link that begins above or left of the viewport, including an
	// off-screen accessibility skip link, is still a valid target.
	edge := Hints{Mode: HintFollow, Items: []HintItem{{
		Target: 1, Label: "a", X: -9999, Y: -1, W: 4, H: 10,
		Chars: []HintChar{{R: 'A', X: -9999, Y: -1}},
	}}}
	if err := edge.Validate(DefaultLimits); err != nil {
		t.Fatalf("edge hint rejected: %v", err)
	}
	bad := []Hints{
		{Mode: HintFollow, Items: []HintItem{{Target: -1}}},
		{Mode: HintFollow, Prefix: "\x1b", Items: nil},
		{Mode: HintFollow, Items: []HintItem{{Target: 0, Label: "\x1b"}}},
		{Mode: HintFollow, Items: []HintItem{{Target: 0, Href: "x\x1b"}}},
		{Mode: HintFollow, Items: []HintItem{{Target: 0, Chars: []HintChar{{R: '\x1b'}}}}},
	}
	for i, h := range bad {
		if h.Validate(DefaultLimits) == nil {
			t.Errorf("invalid hints %d validated", i)
		}
	}
}

func TestSafeRune(t *testing.T) {
	for _, r := range []rune{0, ' ', 'a', 'é', '世', '▀'} {
		if !SafeRune(r) {
			t.Fatalf("%U rejected", r)
		}
	}
	for _, r := range []rune{'\x1b', '\n', '\x7f', 0x85, 0xd800, 0x110000} {
		if SafeRune(r) {
			t.Fatalf("%U accepted", r)
		}
	}
}

func TestSafeText(t *testing.T) {
	for _, s := range []string{"", "plain", "héllo 世界", "▀▄"} {
		if !SafeText(s) {
			t.Fatalf("%q rejected", s)
		}
	}
	for _, s := range []string{"a\x1bb", "a\nb", "a\x7fb", "a\xc2\x85b"} {
		if SafeText(s) {
			t.Fatalf("%q accepted", s)
		}
	}
	if SafeText("\xff") {
		t.Fatal("invalid UTF-8 accepted")
	}
}

func TestUnknownKindRejected(t *testing.T) {
	msg, err := AppendCommand(nil, testCommands()[0], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	msg[6] = 250 // kind
	if _, _, err := DecodeCommand(msg, DefaultLimits); err == nil {
		t.Fatal("unknown kind decoded")
	}
}

func TestTrailingBodyRejected(t *testing.T) {
	msg, err := AppendCommand(nil, testCommands()[0], DefaultLimits)
	if err != nil {
		t.Fatal(err)
	}
	// Grow the declared body and append one byte, producing a well-framed
	// message with an extra body byte.
	msg = append(msg, 0)
	msg[20]++
	if _, _, err := DecodeCommand(msg, DefaultLimits); err == nil {
		t.Fatal("trailing body byte accepted")
	}
}

func TestStateTextIsCapable(t *testing.T) {
	// Long status strings are legal up to the text cap; the front end sanitizes.
	s := State{Status: strings.Repeat("x", 128)}
	if _, err := AppendEvent(nil, Event{Body: s}, DefaultLimits); err != nil {
		t.Fatal(err)
	}
}
