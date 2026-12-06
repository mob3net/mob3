package engine

import (
	"fmt"
	"runtime/metrics"
	"strings"

	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// displayState is the focus, hover, reader and palette view state.
type displayState struct {
	Focus        int
	Hover        int
	HoverNode    *Node
	HoverX       int
	HoverY       int
	HoverComplex []Rule
	PageHasHover bool
	// Reader mode renders an extracted article document instead of the page.
	Reader            bool
	ReaderRoot        *Node
	ReaderSavedScroll int
	BigText           bool
	BigTextBlocked    bool
	// Dark mode remaps the rendered page palette.
	Dark bool
	// NoUnicode marks the front end to use ASCII chrome and form widgets.
	NoUnicode bool
}

func (b *Session) zoomBadge() string {
	return " " + zoomPercentLabel(Zoom()) + " "
}

func (b *Session) pageFG() Color { return b.PageFG() }
func (b *Session) pageBG() Color { return b.PageBG() }

func (b *Session) paintInputSelection(g *Grid, top, bottom int) {
	n := b.Forms.InputFocus
	if !b.Forms.InputSelectAll || n == nil || b.Layout == nil {
		return
	}
	selBG := activePalette.PageSelectionBG
	selFG := activePalette.PageSelectionFG
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Kind != FragText || f.Node != n || f.W < 4 {
			continue
		}
		y := f.Y - b.Scroll + top
		if y < top || y >= bottom || y >= g.H {
			continue
		}
		for x := f.X + 2; x < f.X+f.W-2; x++ {
			if x < 0 || x >= g.W {
				continue
			}
			cell := &g.Cells[y*g.W+x]
			if cell.Img {
				continue
			}
			cell.BG = selBG
			if cell.R != ' ' && cell.R != 0 {
				cell.FG = selFG
			}
		}
	}
}

// paintInputCursor draws the caret over a focused input or textarea.
func (b *Session) paintInputCursor(g *Grid, top, bottom int) {
	if b.Layout == nil || !b.Layout.HasCursor || b.Forms.InputSelectAll {
		return
	}
	r := b.Layout.Cursor
	x, y := r.X, r.Y-b.Scroll+top
	if x < 0 || x >= g.W || y < top || y >= bottom {
		return
	}
	ch := g.Cells[y*g.W+x].R
	if ch == 0 || textwidth.RuneWidth(ch) != 1 {
		ch = ' '
	}
	g.Put(x, y, ch, &Style{Bold: true}, activePalette.SelectionBG, activePalette.White)
}

func (b *Session) draw() {
	if b.NoDraw {
		return
	}
	w := b.Width
	if w < 1 {
		w = 1
	}
	if b.consoleOpen {
		if b.window.valid && b.sessionOut != nil {
			b.emitConsoleView()
		}
		return
	}
	// Kitty scaled text is composited by the terminal above the cell grid, so
	// a modal cannot hide a large heading that runs across it. Rebuild the page
	// without scaled text while a modal or popup is open, and restore it when
	// the overlay closes.
	if b.Layout != nil && b.scaledTextWanted() != b.ScaledLayout {
		b.rebuild()
	}
	// Deferred image batches keep their layout until the viewport can see them.
	b.applyPendingImageLayout()
	fg, bg := b.pageFG(), b.pageBG()
	contentH := b.contentRect().Height
	if contentH < 1 {
		contentH = 1
	}
	cg := ReuseGrid(b.contentGrid, w, contentH, fg, bg)
	b.contentGrid = cg
	var placements []ImagePlacement
	var collect *[]ImagePlacement
	// While hints are shown, draw images as half-block art instead of native
	// inline graphics so the hint letters are painted above them. Inline image
	// protocols are composited by the terminal after the text grid.
	if b.inlineImagesEnabled() {
		collect = &placements
	}
	if b.Layout != nil {
		b.Layout.SetFixedScroll(b.Scroll)
	}
	// A native image placement or scaled text run is composited above the cell
	// grid, so anything under the keyboard caret must stay in the cell grid or
	// it would hide the caret.
	var overlays []Rect
	if b.Selection.Mode != SelectionOff {
		overlays = b.Selection.OverlayRects()
	}
	paintLayout(cg, b.Layout, b.Scroll, 0, contentH, b.focusedLink(), fg, collect, b.BigText, overlays)
	b.paintControlFocus(cg, 0, contentH)
	b.paintInputSelection(cg, 0, contentH)
	b.paintInputCursor(cg, 0, contentH)
	b.paintSelection(cg, 0, contentH)
	b.paintFindPage(cg, 0, contentH)
	if w >= 2 {
		// Overflowing content (wide nowrap blocks, absolute boxes) may still
		// reach the terminal edge. Keep the reserved scrollbar column blank.
		cg.ClearGlyphs(w-1, 0, 1, contentH)
	}
	b.presentContent(cg, placements)
}

// presentContent hands the content rectangle to the front end, or writes it
// directly when no presentation session is active (tests and automation).
func (b *Session) presentContent(content *Grid, placements []ImagePlacement) {
	b.frameBuf = toProtocolFrameInto(&b.frameBuf, content, 0)
	b.frameBuf.Placements = b.ProtocolPlacements(b.frameBuf.Placements[:0], placements, content.W, content.H)
	b.frameReady = true
}

// footerModel computes the footer text, level and width once for the
// protocol.State snapshot the front end draws from.
type footerModel struct {
	left, right, pdfHint string
	pdfHintX             int
	avail                int
	level                statusLevel
	statusHit            bool
}

func (b *Session) footerModel() footerModel {
	w := b.Width
	consoleW := 2
	reserve := 0
	if w >= 6 {
		reserve = consoleW + 2
	}
	rightBudget := w/2 - reserve - footerGap
	if rightBudget < 1 {
		rightBudget = 1
	}
	rightText := b.footerRight(rightBudget)
	avail := w - textwidth.StringWidth(rightText) - reserve - footerGap
	if avail < 0 {
		avail = 0
	}
	leftText := b.footerLeft()
	status := b.status
	if b.pageStopped {
		leftText = " Page stopped"
		status = "Page stopped"
	}
	pdfHint, pdfHintX := "", -1
	if leftText == " Ready" && b.Page != nil && b.Page.PDF != nil {
		if text, hint, cell, ok := b.pdfFooterLine(avail); ok {
			leftText, pdfHint, pdfHintX = text, hint, cell
		}
	}
	level := statusNormal
	statusHit := false
	if b.HintConfirm {
		level = statusWarning
	} else if status != "" && (b.quitPending || b.hoveredLink() == nil) {
		level = statusLevelFor(status)
	}
	if status != "" && !b.HintConfirm && !b.quitPending && b.hoveredLink() == nil {
		if level == statusWarning || level == statusError {
			statusHit = true
		}
	}
	return footerModel{
		left: leftText, right: rightText, pdfHint: pdfHint, pdfHintX: pdfHintX,
		avail: avail, level: level, statusHit: statusHit,
	}
}

func (b *Session) scrollPercent() int { return b.ScrollPercent(b.viewportHeight()) }

type statusLevel int

const (
	statusNormal statusLevel = iota
	statusWarning
	statusError
	statusSuccess
)

// statusLevelFor classifies footer status text so warnings and errors stand
// out without every caller having to tag its message.
func statusLevelFor(s string) statusLevel {
	switch {
	case strings.HasPrefix(s, "Error:"),
		strings.HasPrefix(s, "Invalid URL:"),
		s == "Invalid form action",
		s == "Copy failed":
		return statusError
	case strings.HasPrefix(s, "Copied "):
		return statusSuccess
	case s == moduleFailedStatus,
		s == layoutTruncatedStatus,
		s == "Page stopped",
		s == quitConfirmText,
		strings.HasPrefix(s, "Form: "),
		strings.HasPrefix(s, "Site blocked"),
		strings.HasPrefix(s, "HTTP "),
		strings.HasPrefix(s, "Redirect loop stopped"),
		strings.HasPrefix(s, "Blocked local file navigation"),
		strings.HasPrefix(s, "Reader mode:"),
		strings.HasPrefix(s, "External protocol:"),
		s == "JavaScript links are not supported",
		s == "Invalid JavaScript URL",
		s == "JavaScript history navigation is not supported":
		return statusWarning
	}
	return statusNormal
}

func (b *Session) footerLeft() string {
	if (b.HintConfirm || b.quitPending) && b.status != "" {
		return " " + b.status
	}
	if li := b.hoveredLink(); li != nil {
		return " → " + b.resolveHref(li.Href)
	}
	if b.status != "" {
		return " " + b.status
	}
	if li := b.focusedLink(); li != nil {
		return " → " + b.resolveHref(li.Href)
	}
	if b.DeferredImages && b.ImageTotal > 0 {
		return fmt.Sprintf(" Loading images %d/%d", b.ImageDone, b.ImageTotal)
	}
	return " Ready"
}

const (
	// footerGap keeps blank cells between the left status/link text and the
	// right-aligned footer state.
	footerGap = 3
)

func padFooterLabel(s string, width int) string {
	for textwidth.StringWidth(s) < width {
		s += " "
	}
	return s
}

func (b *Session) readerStatusText() string {
	if b.Reader {
		return padFooterLabel("Reader:on", len("Reader:off"))
	}
	return "Reader:off"
}

func (b *Session) darkStatusText() string {
	if b.Dark {
		return padFooterLabel("Dark:on", len("Dark:off"))
	}
	return "Dark:off"
}

func (b *Session) jsStatusText() string {
	if b.jsErr {
		return "JavaScript:Err"
	}
	if b.NoJS {
		return "JavaScript:off"
	}
	return padFooterLabel("JavaScript:on", len("JavaScript:off"))
}

// cycleGraphics switches full graphics -> blocks -> none -> full, skipping
// modes the terminal does not support.
func (b *Session) cycleGraphics() {
	if len(b.graphicsModes) == 0 {
		return
	}
	next := b.graphicsMode
	for i, mode := range b.graphicsModes {
		if mode == b.graphicsMode {
			next = b.graphicsModes[(i+1)%len(b.graphicsModes)]
			break
		}
	}
	b.setGraphicsMode(next)
}

// SetGraphicsMode applies a browser-wide graphics mode to this session. An
// unknown value is ignored rather than persisted.
func (b *Session) SetGraphicsMode(mode GraphicsMode) {
	if mode < GraphicsAuto || mode > GraphicsSixel {
		return
	}
	b.setGraphicsMode(mode)
}

func (b *Session) setGraphicsMode(mode GraphicsMode) {
	if mode == b.graphicsMode {
		return
	}
	b.graphicsMode = mode
	b.ImagesPaused = false
	b.sentPlacements = nil
	hideImages := mode == GraphicsNone
	if b.loader != nil {
		b.loader.NoImages = hideImages
	}
	// Rebuild the page in the new mode instead of reloading it. Decoded images
	// stay on the page; layout hides them when images are off, and a page
	// loaded with images disabled fetches them here when they are turned on.
	if b.Page != nil && b.Page.Root != nil {
		if !hideImages && b.loader != nil {
			b.loader.LoadInlineSVGs(b.Page.Root)
			if !b.loader.DeferImageLoad {
				b.refreshImages()
			}
		}
		b.rebuild()
	}
}

// graphicsStatusText reports the resolved graphics mode: auto is shown as the
// protocol actually in use.
func (b *Session) graphicsStatusText() string {
	mode := "none"
	switch {
	case b.loader != nil && b.loader.NoImages:
		mode = "none"
	case b.nativeGraphicsEnabled():
		active := b.graphicsMode
		if active == GraphicsAuto {
			active = b.nativeGraphicsMode()
		}
		switch active {
		case GraphicsITerm:
			mode = "iterm"
		case GraphicsSixel:
			mode = "sixel"
		default:
			mode = "kitty"
		}
	default:
		mode = "blocks"
	}
	return "Graphics:" + mode
}

// graphicsFooterText pads the mode label so none, kitty, blocks and iterm all
// occupy the same footer width. Trailing spaces keep the column aligned without
// adding visible filler characters.
func (b *Session) graphicsFooterText() string {
	return padFooterLabel(b.graphicsStatusText(), len("Graphics:blocks"))
}

// graphicsAvailableMask encodes the modes the graphics menu may offer.
func (b *Session) graphicsAvailableMask() uint8 {
	var mask uint8
	for _, mode := range b.graphicsModes {
		if mode >= GraphicsAuto && mode <= GraphicsSixel {
			mask |= 1 << uint(mode)
		}
	}
	return mask
}

// footerRight builds the right-aligned footer text: graphics and JS state,
// dark and reader state, resident memory and the scroll percentage. When the
// width is too small, state is removed in priority order: memory first, then
// reader, dark and the JS state; the graphics mode is kept longest because it
// is the mode indicator and a click target.
func (b *Session) footerRight(width int) string {
	parts := []string{
		b.graphicsFooterText(),
		b.jsStatusText(),
		b.darkStatusText(),
		b.readerStatusText(),
		b.usage.footer(),
	}
	keep := []bool{true, true, true, true, true}
	drop := []int{4, 3, 2, 1, 0}
	for {
		visible := make([]string, 0, len(parts))
		for i, part := range parts {
			if keep[i] {
				visible = append(visible, part)
			}
		}
		candidate := strings.Join(visible, "   ")
		if textwidth.StringWidth(candidate) <= width || len(drop) == 0 {
			return candidate
		}
		keep[drop[0]] = false
		drop = drop[1:]
	}
}

// procUsage tracks the browser's memory footprint for the footer.
type procUsage struct {
	rss uint64
}

func (u *procUsage) sample() {
	u.rss = processRSS()
}

// footer returns the compact footer readout.
func (u procUsage) footer() string {
	return fmt.Sprintf("MEM %dMB", (u.rss+(1<<19))>>20)
}

// processRSS returns Go's total mapped memory. MOB3 reads no proc files, so
// this is the closest process-wide figure available without a filesystem read.
// runtime/metrics is used instead of runtime.ReadMemStats because the latter
// stops the world; a periodic STW scan of a large page heap otherwise shows up
// as a repeated scroll hitch.
var processMemSample = []metrics.Sample{{Name: "/memory/classes/total:bytes"}}

func processRSS() uint64 {
	metrics.Read(processMemSample)
	if processMemSample[0].Value.Kind() == metrics.KindUint64 {
		return processMemSample[0].Value.Uint64()
	}
	return 0
}
