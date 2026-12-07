package frontend

import (
	"fmt"
	"io"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// windowPainter draws one open window over a composed full-screen frame.
// Painters are kept in ascending layer order, so later windows cover earlier
// ones. Inline chrome such as the URL prompt, find bar, hints and link preview
// stays part of the base surface composition.
type windowPainter struct {
	level windowLayer
	draw  func(*chromeCanvas, protocol.State) bool
}

func (w windowPainter) layer() windowLayer { return w.level }

func (w windowPainter) paint(c *chromeCanvas, st protocol.State) bool {
	if w.draw == nil {
		return false
	}
	return w.draw(c, st)
}

// surfaceFrame is one fully composed base surface ready for terminal output.
// A page surface includes its chrome and native placements; a console surface
// replaces the page and clears visible terminal images.
type surfaceFrame struct {
	frame         protocol.Frame
	state         protocol.State
	headerRows    int
	native        bool
	placements    []protocol.Placement
	leavingNative bool
	clearGraphics bool
	repaintChrome bool
	// scrollDelta is the page-scroll movement since the previous frame. A pure
	// vertical shift uses the terminal scroll region instead of rewriting every
	// row.
	scrollDelta int
}

// Presenter writes engine frames to the terminal and keeps the row diff that
// suppresses unchanged lines. It owns the ANSI output; the engine only sends
// cell values.
type Presenter struct {
	out   io.Writer
	color bool
	gfx   *GFX

	windows       []windowPainter
	screen        protocol.Frame
	prev          []string
	lastScroll    int
	lastNative    bool
	nativeSet     bool
	state         protocol.State
	dialog        *DialogView
	selectView    *SelectView
	configView    *ConfigView
	profileView   *ProfileView
	profileStatus ProfileState
	showProfile   bool
	history       *historyView
	bookmarks     *bookmarkView
	download      *DownloadView
	upload        *UploadView
	downloads     int
	downloadShown bool
	notice        *NoticeView
	crash         *CrashView
	hint          *HintView
	promptSuggest *promptSuggestionView
	promptListed  bool
	console       *protocol.ConsoleView
	consoleUI     ConsoleUI
	consoleActive bool
	lastFrame     protocol.Frame
	hasFrame      bool
	lastOverlay   bool
	tabs          []TabView
	tabOffset     int
	asyncImages   bool
	// sixelSig identifies the sixel placements currently painted. Sixel
	// paints into the grid and cannot delete a placement, so a changed set
	// forces a full text repaint before the new images are emitted.
	sixelSig string
	// ImageRequests asks the active session to resend image bytes the cache no
	// longer holds. AttachPresenter installs it.
	ImageRequests func([]string)
}

// NewPresenter creates a presenter for one terminal. color selects SGR output;
// monochrome output keeps text attributes so links stay visible.
func NewPresenter(out io.Writer, color bool) *Presenter {
	p := &Presenter{out: out, color: color, showProfile: true}
	p.resetWindows()
	return p
}

// resetWindows restores the always-installed menu painter and drops every
// per-tab window painter.
func (p *Presenter) resetWindows() {
	p.windows = p.windows[:0]
	p.promptSuggest = nil
	p.promptListed = false
	p.windows = append(p.windows, windowPainter{
		level: layerMenu,
		draw: func(c *chromeCanvas, st protocol.State) bool {
			if st.Menu == protocol.MenuNone {
				return false
			}
			DrawMenu(c, st)
			return true
		},
	})
}

// setWindow replaces the painter at one layer. Painters stay sorted from the
// base surface upwards so a later window paints over an earlier one.
func (p *Presenter) setWindow(w windowPainter) {
	p.removeWindow(w.level)
	at := len(p.windows)
	for i := range p.windows {
		if p.windows[i].level > w.level {
			at = i
			break
		}
	}
	p.windows = append(p.windows, windowPainter{})
	copy(p.windows[at+1:], p.windows[at:])
	p.windows[at] = w
}

func (p *Presenter) removeWindow(level windowLayer) {
	for i := range p.windows {
		if p.windows[i].level != level {
			continue
		}
		copy(p.windows[i:], p.windows[i+1:])
		p.windows = p.windows[:len(p.windows)-1]
		return
	}
}

// setViewWindow installs or removes a window painter for one view.
func (p *Presenter) setViewWindow(level windowLayer, open bool, draw func(*chromeCanvas, protocol.State)) {
	if !open {
		p.removeWindow(level)
		return
	}
	p.setWindow(windowPainter{level: level, draw: func(c *chromeCanvas, st protocol.State) bool {
		draw(c, st)
		return true
	}})
}

// paintWindows draws every open built-in window over a composed base frame.
func (p *Presenter) paintWindows(f *protocol.Frame, st protocol.State) {
	if p == nil || f == nil || f.W <= 0 || f.H <= 0 || len(f.Cells) < f.W*f.H {
		return
	}
	c := &chromeCanvas{w: f.W, h: f.H, cells: f.Cells}
	c.noUnicode = st.NoUnicode
	for _, w := range p.windows {
		w.paint(c, st)
	}
}

// SetGraphics installs the terminal image renderer for this presenter. Modes
// without native graphics leave it nil.
func (p *Presenter) SetGraphics(mode GraphicsMode, cellW, cellH int) {
	if p == nil {
		return
	}
	if p.gfx != nil {
		if p.out != nil {
			var sb strings.Builder
			p.gfx.ResetForTab(&sb)
			if sb.Len() > 0 {
				_, _ = io.WriteString(p.out, sb.String())
			}
		}
		p.gfx.Stop()
	}
	p.gfx = NewGFXRenderer(mode, cellW, cellH)
	if p.gfx != nil && p.asyncImages {
		p.gfx.EnableAsync()
	}
	p.prev = nil
	p.sixelSig = ""
	p.nativeSet = false
	p.lastNative = false
}

// EnableAsyncImages lets the image renderer decode, scale and encode off the
// presentation goroutine. The session loop wakes on ImageWake and refreshes.
func (p *Presenter) EnableAsyncImages() {
	if p == nil {
		return
	}
	p.asyncImages = true
	if p.gfx != nil {
		p.gfx.EnableAsync()
	}
}

// ImageWake reports that a prepared image is ready to place.
func (p *Presenter) ImageWake() <-chan struct{} {
	if p == nil || p.gfx == nil {
		return nil
	}
	return p.gfx.ImageWake()
}

// ClearGraphics removes placements this presenter has shown. Call it before
// leaving the alternate screen.
func (p *Presenter) ClearGraphics(sb *strings.Builder) {
	if p.gfx != nil {
		p.gfx.Clear(sb)
	}
}

// Reset forces the next frame to repaint every row. It is used by tests and by
// callers that have written over the screen out of band.
func (p *Presenter) Reset() { p.prev = nil }

// ResetForTab prepares the shared presenter for a tab switch. Native
// placements from the old tab are removed, all overlay pointers are cleared and
// the cached frame is dropped so the new tab repaints from scratch.
func (p *Presenter) ResetForTab() {
	if p == nil {
		return
	}
	if p.gfx != nil && p.out != nil {
		var sb strings.Builder
		p.gfx.ResetForTab(&sb)
		if sb.Len() > 0 {
			_, _ = io.WriteString(p.out, sb.String())
		}
	}
	p.prev = nil
	p.lastFrame = protocol.Frame{}
	p.hasFrame = false
	p.lastScroll = 0
	p.lastNative = false
	p.nativeSet = false
	p.state = protocol.State{}
	p.dialog = nil
	p.selectView = nil
	p.configView = nil
	p.profileView = nil
	p.history = nil
	p.download = nil
	p.notice = nil
	p.crash = nil
	p.hint = nil
	p.console = nil
	p.consoleActive = false
	p.lastOverlay = false
	p.sixelSig = ""
	p.screen = protocol.Frame{}
	p.resetWindows()
}

// SetTabs installs the tab-bar labels. A change forces a repaint because the
// toolbar row is composed from the presenter's cached state.
func (p *Presenter) SetTabs(tabs []TabView) {
	if p == nil || tabsEqual(p.tabs, tabs) {
		return
	}
	p.tabs = append(p.tabs[:0], tabs...)
	p.prev = nil
}

// SetTabOffset selects the first visible tab when the strip has to scroll.
func (p *Presenter) SetTabOffset(offset int) {
	if p == nil || p.tabOffset == offset {
		return
	}
	p.tabOffset = offset
	p.prev = nil
}

func tabsEqual(a, b []TabView) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// SetState stores the chrome snapshot. Normal frames are composed from it when
// State.FrontendChrome is set.
// SetDialog installs or clears the modal dialog layer. The next Present or
// Refresh composes it over the content frame.
func (p *Presenter) SetDialog(d *DialogView) {
	p.dialog = d
	p.setViewWindow(layerDialog, d != nil, func(c *chromeCanvas, st protocol.State) {
		DrawDialog(c, st, d)
	})
	p.prev = nil
}

// SetSelect installs or clears the page select popup.
func (p *Presenter) SetSelect(v *SelectView) {
	p.selectView = v
	p.setViewWindow(layerSelect, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawSelect(c, st, v)
	})
	p.prev = nil
}

// SetConfig installs or clears the settings window.
func (p *Presenter) SetConfig(v *ConfigView) {
	p.configView = v
	p.setViewWindow(layerConfig, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawConfig(c, st, v)
	})
	p.prev = nil
}

// SetProfile installs or clears the profile window.
func (p *Presenter) SetProfile(v *ProfileView) {
	if p == nil {
		return
	}
	p.profileView = v
	p.setViewWindow(layerProfile, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawProfile(c, st, v)
	})
	p.prev = nil
}

// SetProfileStatus updates the header action color and forces a chrome repaint.
func (p *Presenter) SetProfileStatus(state ProfileState) {
	if p == nil || p.profileStatus == state {
		return
	}
	p.profileStatus = state
	p.prev = nil
}

// SetProfileHidden hides the header action, for -no-profile.
func (p *Presenter) SetProfileHidden(hidden bool) {
	if p == nil {
		return
	}
	show := !hidden
	if p.showProfile == show {
		return
	}
	p.showProfile = show
	p.prev = nil
}

// SetHistory installs or clears the history popup.
func (p *Presenter) SetHistory(v *historyView) {
	p.history = v
	p.setViewWindow(layerHistory, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawHistory(c, st, v)
	})
	p.prev = nil
}

// SetBookmarks installs or clears the bookmark manager.
func (p *Presenter) SetBookmarks(v *bookmarkView) {
	p.bookmarks = v
	p.setViewWindow(layerBookmarks, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawBookmarks(c, st, v)
	})
	p.prev = nil
}

// SetDownload installs or clears the download curl hint.
// SetDownloads updates the header indicator. active is the number of running
// downloads; visible keeps the badge once the manager has any entry.
func (p *Presenter) SetDownloads(active int, visible bool) {
	if p == nil || (p.downloads == active && p.downloadShown == visible) {
		return
	}
	p.downloads = active
	p.downloadShown = visible
	p.state.DownloadCount = active
	p.state.DownloadVisible = visible
	_ = p.Refresh()
}

func (p *Presenter) SetDownload(v *DownloadView) {
	p.download = v
	p.setViewWindow(layerDownload, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawDownload(c, st, v)
	})
	p.prev = nil
}

// SetUpload installs or clears the local-file selector.
func (p *Presenter) SetUpload(v *UploadView) {
	p.upload = v
	p.setViewWindow(layerDownload, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawUpload(c, st, v)
	})
	p.prev = nil
}

// SetNotice installs or clears the informational notice.
func (p *Presenter) SetNotice(v *NoticeView) {
	p.notice = v
	p.setViewWindow(layerNotice, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawNotice(c, st, v)
	})
	p.prev = nil
}

// SetCrash installs or clears the dead-tab error view. It is above every
// window because a stopped session has no other window left open.
func (p *Presenter) SetCrash(v *CrashView) {
	p.crash = v
	p.setViewWindow(layerCrash, v != nil, func(c *chromeCanvas, st protocol.State) {
		DrawCrash(c, st, v)
	})
	p.prev = nil
}

// SetHint installs or clears the link-hint overlay.
func (p *Presenter) SetHint(v *HintView) {
	p.hint = v
	p.prev = nil
}

// SetPromptSuggestions installs or clears the URL dropdown. The pointer is
// updated in place while the dropdown stays open, so changing the highlighted
// row does not force a full repaint.
func (p *Presenter) SetPromptSuggestions(v *promptSuggestionView) {
	if p == nil {
		return
	}
	open := v != nil && len(v.entries) > 0
	p.promptSuggest = v
	if open == p.promptListed {
		return
	}
	p.promptListed = open
	if open {
		p.setWindow(windowPainter{level: layerPrompt, draw: func(c *chromeCanvas, st protocol.State) bool {
			if p.promptSuggest == nil {
				return false
			}
			DrawPromptSuggestions(c, st, p.promptSuggest)
			return true
		}})
		return
	}
	p.removeWindow(layerPrompt)
	p.prev = nil
}

func (p *Presenter) SetState(st protocol.State) {
	// State comes from the engine. Clamp before it can size a frame or canvas,
	// matching the protocol frame limit rather than trusting the sender.
	if st.Width > protocol.DefaultLimits.MaxFrameWidth {
		st.Width = protocol.DefaultLimits.MaxFrameWidth
	}
	if st.Height > protocol.DefaultLimits.MaxFrameHeight {
		st.Height = protocol.DefaultLimits.MaxFrameHeight
	}
	if p.state.FrontendChrome != st.FrontendChrome ||
		p.state.HeaderRows != st.HeaderRows ||
		p.state.Width != st.Width || p.state.Height != st.Height {
		p.prev = nil
	}
	st.DownloadCount = p.downloads
	st.DownloadVisible = p.downloadShown
	p.state = st
}

// overlayOpen reports whether a front-end window covers the page. Native
// terminal images composite above the cell grid, so they must not be placed
// beneath a menu, popup or modal; the engine draws them as half-block art while
// the window is open.
func (p *Presenter) overlayOpen() bool {
	return p.state.Menu != protocol.MenuNone || p.dialog != nil ||
		p.selectView != nil || p.configView != nil || p.history != nil ||
		p.bookmarks != nil || p.download != nil || p.upload != nil ||
		p.notice != nil || p.crash != nil || p.hint != nil ||
		p.promptListed
}

// Refresh re-presents the last frame with the current state. It is used when
// the front end changes a chrome-only value (such as a local quit prompt)
// without receiving a new engine frame.
func (p *Presenter) Refresh() error {
	if p == nil {
		return nil
	}
	if p.consoleActive && p.console != nil {
		return p.PresentConsole(p.console, p.consoleUI)
	}
	if p.hasFrame {
		native := p.lastNative
		// A dead tab cannot ask the engine to replace native images with
		// half-block art, so stop placing them and clear the old placements.
		if p.crash != nil {
			native = false
		}
		return p.Present(p.lastFrame, p.lastScroll, native)
	}
	// Defensive clamp in case a state bypassed SetState.
	w := p.state.Width
	if w > protocol.DefaultLimits.MaxFrameWidth {
		w = protocol.DefaultLimits.MaxFrameWidth
	}
	height := p.state.Height
	if height > protocol.DefaultLimits.MaxFrameHeight {
		height = protocol.DefaultLimits.MaxFrameHeight
	}
	if !p.state.FrontendChrome || w <= 0 || p.state.HeaderRows <= 0 ||
		height <= p.state.HeaderRows+1 {
		return nil
	}
	// A modal can arrive before the first page frame. Compose it over a blank
	// content rectangle so the download/notice/dialog is still visible.
	h := height - p.state.HeaderRows - 1
	f := protocol.Frame{W: w, H: h, Cells: make([]protocol.Cell, w*h)}
	// A tab switch presents this placeholder while the target engine answers
	// the visibility change. It must follow the target's palette, or dark mode
	// flashes a full white page for a frame.
	bg := activePalette.Canvas.Light
	if p.state.Flags&protocol.StateDark != 0 {
		bg = activePalette.Canvas.Dark
	}
	for i := range f.Cells {
		f.Cells[i] = protocol.Cell{R: ' ', BG: bg}
	}
	native := p.state.Flags&protocol.StateNativeImages != 0
	if p.crash != nil {
		native = false
	}
	return p.Present(f, p.state.Scroll, native)
}

// cloneFrameCells copies the cell buffer so front-end overlays can paint
// without mutating the base frame retained for the next Refresh.
func cloneFrameCells(f protocol.Frame) protocol.Frame {
	cells := make([]protocol.Cell, len(f.Cells))
	copy(cells, f.Cells)
	f.Cells = cells
	return f
}

// composePageFrame stacks the page chrome around a content frame and paints
// every open window over it. It reports false when the frame does not match the
// current chrome geometry, leaving the caller to present the content alone.
func (p *Presenter) composePageFrame(content protocol.Frame) (protocol.Frame, int, bool) {
	st := p.state
	if !st.FrontendChrome || st.Width != content.W || st.HeaderRows <= 0 ||
		st.Height != content.H+st.HeaderRows+1 {
		return content, 0, false
	}
	layout := layoutChromeWithTabs(st, p.tabs, p.tabOffset, p.showProfile, profileColor(p.profileStatus))
	if len(layout.Header) != st.Width*st.HeaderRows || len(layout.Footer) != st.Width {
		return content, 0, false
	}
	if p.screen.W != st.Width || p.screen.H != st.Height ||
		len(p.screen.Cells) != st.Width*st.Height {
		p.screen = protocol.Frame{W: st.Width, H: st.Height, Cells: make([]protocol.Cell, st.Width*st.Height)}
	}
	full := p.screen
	full.Version = content.Version
	full.Runs = content.Runs
	full.Placements = content.Placements
	copy(full.Cells[:st.HeaderRows*st.Width], layout.Header)
	copy(full.Cells[st.HeaderRows*st.Width:(st.HeaderRows+content.H)*st.Width], content.Cells)
	copy(full.Cells[(st.Height-1)*st.Width:], layout.Footer)
	p.paintWindows(&full, st)
	p.screen = full
	return full, st.HeaderRows, true
}

// Present writes one frame. scroll is the page scroll offset; native reports
// that the engine is writing terminal-native image placements itself, so the
// presenter must leave the screen alone. A scroll, native-mode or size change
// forces a full repaint.
func (p *Presenter) Present(f protocol.Frame, scroll int, native bool) error {
	if p == nil || p.out == nil || f.W <= 0 || f.H <= 0 {
		return nil
	}
	if p.consoleActive {
		p.consoleActive = false
		p.console = nil
		p.prev = nil
	}
	if !p.nativeSet {
		p.lastNative = native
		p.nativeSet = true
		p.prev = nil
	}
	leavingNative := p.lastNative && !native
	if native != p.lastNative {
		p.lastNative = native
		p.prev = nil
	}
	scrollDelta := 0
	if p.prev != nil && scroll != p.lastScroll {
		scrollDelta = scroll - p.lastScroll
	}
	p.lastScroll = scroll
	// Cells covered by a scaled run are skipped when a row is painted, so a
	// moved or resized run must repaint the whole screen instead of leaving the
	// old glyphs and the text they covered in place. A layout reflow (images
	// arriving, a hover rebuild) can move runs without changing the scroll.
	if !protocol.RunsEqual(p.lastFrame.Runs, f.Runs) {
		p.prev = nil
	}
	if over := p.overlayOpen(); over != p.lastOverlay {
		p.lastOverlay = over
		p.prev = nil
	}
	p.lastFrame = f
	p.hasFrame = true
	if p.state.FrontendChrome {
		DrawScrollBarFrame(&f, p.state)
	}
	if p.hint != nil {
		// Apply hints to a copy: lastFrame is the clean base for the next
		// Refresh, which must not repaint a stale hint from the previous prefix.
		f = cloneFrameCells(f)
		ApplyHints(&f, p.hint, p.color)
	}
	placements := f.Placements
	headerRows := 0
	if full, rows, ok := p.composePageFrame(f); ok {
		f = full
		headerRows = rows
	}
	if headerRows > 0 && len(placements) > 0 {
		shifted := make([]protocol.Placement, len(placements))
		copy(shifted, placements)
		for i := range shifted {
			shifted[i].Y += headerRows
		}
		placements = shifted
	}
	err := p.presentSurface(surfaceFrame{
		frame: f, state: p.state, headerRows: headerRows, repaintChrome: true,
		native: native, placements: placements, leavingNative: leavingNative,
		scrollDelta: scrollDelta,
	})
	p.flushMissingImages()
	return err
}

func (p *Presenter) flushMissingImages() {
	if p == nil || p.gfx == nil || p.ImageRequests == nil {
		return
	}
	if keys := p.gfx.TakeMissing(); len(keys) > 0 {
		p.ImageRequests(keys)
	}
}

// presentSurface writes one composed base surface and its row diff. Page and
// console surfaces share this path; the flags select native placements, the
// image clear used by the console, and whether native placements just ended.
func (p *Presenter) presentSurface(sf surfaceFrame) error {
	lines := EncodeFrame(sf.frame, p.color, !p.color)
	if len(lines) != sf.frame.H {
		return nil
	}
	needClear := p.prev == nil || len(p.prev) != len(lines)
	if p.gfx != nil && p.gfx.Mode() == GraphicsSixel {
		sig := sixelPlacementSignature(sf.placements)
		if sig != p.sixelSig {
			p.sixelSig = sig
			needClear = true
		}
		if sf.leavingNative || sf.clearGraphics {
			needClear = true
		}
	}
	if needClear {
		p.prev = make([]string, len(lines))
	}
	scrollShift, scrollRegion := 0, false
	if !needClear {
		scrollShift, scrollRegion = p.scrollShift(sf, lines)
	}
	var sb strings.Builder
	if sf.leavingNative && p.gfx != nil {
		p.gfx.Clear(&sb)
	}
	if (sf.native || sf.clearGraphics) && p.gfx != nil {
		p.gfx.BeginFrame(&sb)
	}
	if needClear {
		if (sf.native || sf.clearGraphics) && p.gfx != nil {
			p.gfx.ClearScreen(&sb)
		} else {
			sb.WriteString("\x1b[2J")
		}
	}
	if scrollRegion {
		p.applyScroll(&sb, sf, scrollShift, lines)
	}
	for i := range lines {
		if p.prev[i] == lines[i] &&
			!(sf.repaintChrome && p.chromeRow(i, len(lines), sf.headerRows)) {
			continue
		}
		fmt.Fprintf(&sb, "\x1b[%d;1H", i+1)
		sb.WriteString(lines[i])
		if !p.color {
			// Monochrome lines are trimmed, so clear any longer previous cell
			// run left on the row.
			sb.WriteString("\x1b[K")
		}
		p.prev[i] = lines[i]
	}
	if sf.native && p.gfx != nil && !p.overlayOpen() {
		p.gfx.PlaceAll(&sb, sf.placements)
	}
	if sb.Len() == 0 {
		return nil
	}
	// Sixel has to be cleared and repainted around scrolling. Bracket the
	// whole frame in a synchronized update so terminals that support DECSET
	// 2026 present the clear, text and images atomically instead of flickering
	// through the intermediate states. Other terminals ignore the mode.
	if p.gfx != nil && p.gfx.Mode() == GraphicsSixel {
		if _, err := io.WriteString(p.out, "\x1b[?2026h"); err != nil {
			return err
		}
		if _, err := io.WriteString(p.out, sb.String()); err != nil {
			_, _ = io.WriteString(p.out, "\x1b[?2026l")
			return err
		}
		_, err := io.WriteString(p.out, "\x1b[?2026l")
		return err
	}
	_, err := io.WriteString(p.out, sb.String())
	return err
}

// lineNeedsPaint marks a row whose terminal contents were moved or exposed by
// a scroll region and must be written even when the new line is empty.
const lineNeedsPaint = "\x00"

// scrollShift reports a pure vertical frame shift and returns the number of
// terminal rows to scroll. Chrome rows stay outside the region; fixed, sticky
// or scaled content that no longer matches falls back to the normal row diff.
func (p *Presenter) scrollShift(sf surfaceFrame, lines []string) (int, bool) {
	if sf.scrollDelta == 0 || p.prev == nil || len(p.prev) != len(lines) {
		return 0, false
	}
	if sf.native || sf.leavingNative || sf.clearGraphics ||
		len(sf.frame.Runs) > 0 || p.overlayOpen() || p.hint != nil {
		return 0, false
	}
	top := sf.headerRows
	bottom := len(lines)
	if sf.headerRows > 0 {
		bottom--
	}
	if top < 0 {
		top = 0
	}
	if bottom > len(lines) {
		bottom = len(lines)
	}
	delta := sf.scrollDelta
	if top >= bottom || delta >= bottom-top || -delta >= bottom-top {
		return 0, false
	}
	overlap, matches := 0, 0
	if delta > 0 {
		for i := top; i+delta < bottom; i++ {
			overlap++
			if p.prev[i+delta] == lines[i] {
				matches++
			}
		}
	} else {
		for i := top - delta; i < bottom; i++ {
			overlap++
			if p.prev[i+delta] == lines[i] {
				matches++
			}
		}
	}
	// A sticky header, scrollbar or async row can differ while the rest of the
	// page is still a clean shift. Scroll the bulk and repaint those rows.
	if overlap == 0 || matches == 0 || matches*2 < overlap {
		return 0, false
	}
	return delta, true
}

// applyScroll moves the content region and shifts the row buffer to match. The
// rows exposed at the trailing edge are marked for painting; the untouched
// overlap is left alone.
func (p *Presenter) applyScroll(sb *strings.Builder, sf surfaceFrame, delta int, lines []string) {
	top := sf.headerRows
	bottom := len(lines)
	if sf.headerRows > 0 {
		bottom--
	}
	if top < 0 {
		top = 0
	}
	if bottom > len(lines) {
		bottom = len(lines)
	}
	fmt.Fprintf(sb, "\x1b[%d;%dr", top+1, bottom)
	if delta > 0 {
		fmt.Fprintf(sb, "\x1b[%dS", delta)
		copy(p.prev[top:bottom-delta], p.prev[top+delta:bottom])
		for i := bottom - delta; i < bottom; i++ {
			p.prev[i] = lineNeedsPaint
		}
	} else if delta < 0 {
		fmt.Fprintf(sb, "\x1b[%dT", -delta)
		copy(p.prev[top-delta:bottom], p.prev[top:bottom+delta])
		for i := top; i < top-delta; i++ {
			p.prev[i] = lineNeedsPaint
		}
	}
	// Repaint the rows that did not follow the shift, such as sticky chrome or
	// a same-frame async update.
	for i := top; i < bottom; i++ {
		if p.prev[i] != lines[i] {
			p.prev[i] = lineNeedsPaint
		}
	}
	sb.WriteString("\x1b[r")
}

// DrawScrollBarFrame paints the page scrollbar on the last content column from
// the state snapshot. The engine draws the same cells on its fallback path.
func DrawScrollBarFrame(f *protocol.Frame, st protocol.State) {
	max := st.MaxScroll
	if max <= 0 || f.W < 2 || f.H < 2 || len(f.Cells) < f.W*f.H {
		return
	}
	thumbTop, thumbH := scrollThumb(f.H, max, st.Scroll)
	track := activePalette.Scrollbar.Track
	thumb := activePalette.Scrollbar.Thumb
	for y := 0; y < f.H; y++ {
		bg := track
		if y >= thumbTop && y < thumbTop+thumbH {
			bg = thumb
		}
		c := &f.Cells[y*f.W+f.W-1]
		c.R = ' '
		c.BG = bg
		c.Flags &^= protocol.CellCont | protocol.CellSkip
		c.Run = 0
	}
}

// scrollThumb derives the page-scrollbar thumb geometry for a content height,
// maximum scroll offset and current offset. The presenter paints it and the
// mouse handler grabs it, so both must agree on the same rows.
func scrollThumb(contentH, max, scroll int) (top, size int) {
	if contentH <= 0 || max <= 0 {
		return 0, contentH
	}
	size = contentH * contentH / (contentH + max)
	if size < 1 {
		size = 1
	}
	if size > contentH {
		size = contentH
	}
	if scroll < 0 {
		scroll = 0
	}
	if scroll > max {
		scroll = max
	}
	if span := contentH - size; span > 0 {
		top = span * scroll / max
	}
	return top, size
}

// chromeRow mirrors the shell reservation while the engine still composes
// chrome: the toolbar rows are always repainted, the URL row uses normal line
// diffing so a terminal-native selection over it is not cleared, and the
// footer row is always repainted.
func (p *Presenter) chromeRow(i, height, headerRows int) bool {
	if height >= 2 && i == height-1 {
		return true
	}
	rows := headerRows
	if rows == 0 {
		switch {
		case height < 3:
		case height < 5:
			rows = 1
		default:
			rows = 2
		}
	}
	if i < 0 || i >= rows {
		return false
	}
	if rows >= 2 && i == 1 {
		return false
	}
	return true
}
