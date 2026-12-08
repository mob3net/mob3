package engine

import (
	"image"
	"math"
	"sort"
	"strings"
	"time"
)

type FragKind int

const (
	FragFill FragKind = iota
	FragText
	FragImage
	// FragGradient paints a parsed CSS gradient background behind box content.
	FragGradient
	// FragLink is an invisible box for an empty anchor, so overlay links that
	// cover a whole card remain clickable and focusable.
	FragLink
	// FragFrame is the reserved, never-loaded box of an iframe. It paints like
	// a fill but is excluded from page-background inference.
	FragFrame
	// FragRule draws a collapsed table border as box-drawing glyphs instead of
	// a filled cell. Horizontal rules carry their glyph run in Text; vertical
	// rules repeat their glyph over H rows.
	FragRule
)

// Rect is a terminal-cell rectangle.
type Rect struct {
	X, Y, W, H int
}

// LinkInfo describes one navigable link and the cells it occupies.
type LinkInfo struct {
	Node  *Node
	Href  string
	Rects []Rect
	Index int
}

// Frag is a paint primitive produced by layout, in document coordinates
// (row 0 is the top of the page).
type Frag struct {
	Kind  FragKind
	X, Y  int
	W, H  int
	Color Color
	Text  string
	Style *Style
	Node  *Node
	Img   image.Image
	Crop  image.Rectangle
	// Gradient is the parsed background gradient for FragGradient.
	Gradient *BackgroundGradient
	// Background marks a CSS background image painted behind the box content.
	// It is always drawn as half-block art so text stays visible above it.
	Background bool
	Link       *LinkInfo
	// Fixed marks a viewport-anchored fragment. Y is recalculated on scroll
	// from FixedY (the viewport row) plus the browser scroll offset.
	Fixed  bool
	FixedY int
	// Sticky marks a fragment of a position:sticky box, as a 1-based sticky
	// group. Y is recalculated on scroll from StickyBaseY plus the group's
	// clamp against its containing block.
	Sticky      int
	StickyBaseY int
	// Z is the paint layer inherited from the nearest positioned box with a
	// z-index. 0 keeps tree order.
	Z int
	// Paint names the nearest positioned ancestor the fragment belongs to, or
	// nil for plain in-flow content. Positioned boxes paint in tree order
	// within a z-index layer, so an absolute background that comes before a
	// relative sibling must not cover it.
	Paint *Node
	// SoftWrap marks the last text fragment of a visual line that continues in
	// the same block on the next row. Copy joins the next line instead of
	// inserting a paragraph break. WrapSpace records that the break replaced a
	// word space rather than splitting a word or a preformatted line.
	SoftWrap  bool
	WrapSpace bool
}

// Layout is the result of styling and layout.
type Layout struct {
	Width int
	// BackgroundsOff paints CSS background images as a neutral placeholder
	// instead of their pixels, without rebuilding the layout.
	BackgroundsOff bool
	Height         int
	Frags          []Frag
	Links          []*LinkInfo
	Styles         map[*Node]*Style
	PageBG         Color
	Body           *Node
	HTML           *Node
	// Boxes holds border-box rectangles for laid-out block elements. Hover and
	// click hit testing falls back to them when the pointer is over padding or
	// background rather than a text fragment.
	Boxes map[*Node]Rect
	// engine is the style engine that produced Styles, kept so a script
	// measurement of an element created after this layout can recompute that
	// element's style without rebuilding the page.
	engine *styleEngine
	// stickies holds the position:sticky groups resolved after layout.
	stickies []stickyBox
	// dismisses lists the fixed and sticky boxes the x dismiss hints can
	// target, in layout order. Rectangles are pre-scroll; dismissTargets
	// applies the scroll offset and sticky shift.
	dismisses []dismissBox
	// paintOrder is the fragment paint sequence when z-index applies or a
	// positioned fragment must keep tree order against an absolute one.
	paintOrder []int
	// hasAbsolute and hasRelative record that the page mixes those positioning
	// modes, which is the only case where the flow-order paint sequence puts
	// an absolute box above a later relative sibling.
	hasAbsolute, hasRelative bool

	// Truncated reports that a resource or time limit stopped layout early.
	Truncated bool
	// Stopped reports that the user stopped the page while layout was running.
	Stopped bool

	// Cursor is the cell of the focused input/textarea caret, in document
	// coordinates. It is drawn as an overlay, not part of the text.
	Cursor    Rect
	HasCursor bool

	// fixedScroll tracks the scroll offset already applied to fixed fragments.
	fixedScroll  int
	fixedApplied bool
}

// LayoutBudget bundles the style/layout safety limits. A zero Time, Frags or
// Rows value disables that individual limit.
type LayoutBudget struct {
	Name  string
	Time  time.Duration
	Frags int
	Rows  int

	// abort is an in-engine cooperative stop signal used by page-stop. It is
	// unexported so CLI/config copies cannot accidentally carry a closure.
	abort func() bool
}

var DefaultLayoutBudget = LayoutBudget{Name: "standard", Time: 2 * time.Second, Frags: 250000, Rows: 200000}

// maxLayoutSpan bounds one resolved box dimension in terminal cells. It is far
// larger than any real terminal but keeps a crafted CSS length from reaching a
// huge border, table or justify allocation before the fragment budget applies.
const maxLayoutSpan = 1 << 16

func clampLayoutSpan(v int) int {
	if v > maxLayoutSpan {
		return maxLayoutSpan
	}
	if v < -maxLayoutSpan {
		return -maxLayoutSpan
	}
	return v
}

var layoutBudgetPresets = map[string]LayoutBudget{
	"low":      {Name: "low", Time: time.Second, Frags: 100000, Rows: 80000},
	"standard": DefaultLayoutBudget,
	"high":     {Name: "high", Time: 5 * time.Second, Frags: 1000000, Rows: 1000000},
	"none":     {Name: "none"},
}

// ParseLayoutBudget resolves a preset name. Several spellings of "none" are
// accepted so the flag is forgiving at the command line.
func ParseLayoutBudget(name string) (LayoutBudget, bool) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "low":
		return layoutBudgetPresets["low"], true
	case "standard", "", "default":
		return layoutBudgetPresets["standard"], true
	case "high":
		return layoutBudgetPresets["high"], true
	case "none", "no-limit", "nolimit", "off", "unlimited":
		return layoutBudgetPresets["none"], true
	}
	return LayoutBudget{}, false
}

type Layouter struct {
	Styles    map[*Node]*Style
	cbs       map[*Node]*cbRect
	Width     int
	frags     []Frag
	boxes     map[*Node]Rect
	dismisses []dismissBox
	bigText   bool
	zoom      float64
	truncated bool
	stopped   bool
	deadline  time.Time
	abort     func() bool
	expired   bool
	maxFrags  int
	maxRows   int
	hideFixed bool
	// noSticky lays position:sticky boxes out as normal flow, so the page view
	// option can turn stickiness off without hiding the elements.
	noSticky bool
	// stickyNodes records position:sticky boxes as they are laid out, so the
	// groups can be resolved against their final containing blocks.
	stickyNodes []*Node
	// paintZ is the z-index inherited by the box currently being laid out.
	paintZ int
	// paintZFloor is the highest z-index of a positioned ancestor that paints
	// its own background. Descendants cannot paint below that background even
	// when they create a lower-z relative layer.
	paintZFloor int
	// paintNode is the nearest positioned ancestor of the box currently being
	// laid out, stamped on its fragments for tree-order painting.
	paintNode *Node
	// hasAbsolute and hasRelative record that an absolute and a relative box
	// both produced fragments for this layout.
	hasAbsolute, hasRelative bool
	// imagesOff lays decoded images out as alt labels without clearing them,
	// so graphics mode changes can hide images without reloading the page.
	imagesOff bool
	// deferredImages reserves paint-only image boxes before the background
	// loader delivers their bitmaps, so a loaded image needs a repaint, not a
	// rebuild. Direct dump/fixture layouts leave it false.
	deferredImages bool
	// forcedImageH is a resolved percentage height for an absolutely
	// positioned image whose containing block height is known.
	forcedImageH int
	// parentH is the containing block's definite content height in cells, or 0
	// when it is indefinite. Percentage heights resolve against it; they stay
	// ignored (treated as auto) when it is 0, so `height:100%` on a logo in an
	// auto-height page cannot become the whole viewport.
	parentH int

	// cb is the padding box of the nearest positioned ancestor, used to
	// resolve absolute offsets. nil at the root, where rootCB stands in.
	cb     *cbRect
	rootCB *cbRect
	// fixedCB is the viewport rectangle used by position:fixed elements. It
	// falls back to rootCB when the viewport height is unknown (dump mode).
	fixedCB *cbRect
	// curFixed marks that the absolute box currently being laid out is inside
	// a fixed subtree, so nested absolutes stay viewport-anchored.
	curFixed bool
	// abs collects absolutely positioned boxes. They are kept out of normal
	// flow and laid out after it, so they paint above in-flow content.
	abs []*absBox
	// floats holds active floated boxes for the current flow. Inline lines
	// shorten around them and the containing flow reserves their height.
	floats []floatBox

	// cursor is the focused form caret cell, in document coordinates.
	cursor    Rect
	hasCursor bool
}

// cbRect is a containing block in document coordinates. h stays unknown until
// the ancestor's layout finishes, or the in-flow page height is known for the
// initial containing block.
type cbRect struct {
	x, y, w, h int
	knownH     bool
	// node names the box that established this containing block, when known.
	// A bottom-anchored overlay inside a clipped full-height card is pinned to
	// the viewport instead of the card's own bottom.
	node *Node
}

// absBox records an absolutely positioned element found during normal flow.
// The subtree is laid out in a second pass, once containing-block heights are
// known, then its fragments are appended above the in-flow content.
type absBox struct {
	node    *Node
	cb      *cbRect
	staticX int
	staticY int
	fixed   bool
}

// floatBox is one floated box in document coordinates. Floats shorten the
// line boxes that overlap their vertical range but stay out of normal flow.
type floatBox struct {
	side        string // "left" or "right"
	top, bottom int
	left, right int
}

// outOfTime reports whether the layout pass has exceeded its deadline. The
// flag is sticky so recursive callers unwind instead of starting new work.
func (l *Layouter) overFragLimit() bool {
	return l.maxFrags > 0 && len(l.frags) >= l.maxFrags
}

func (l *Layouter) overRowLimit(y int) bool {
	return l.maxRows > 0 && y > l.maxRows
}

func (l *Layouter) outOfTime() bool {
	if l.expired {
		return true
	}
	if l.abort != nil && l.abort() {
		l.expired = true
		l.stopped = true
		return true
	}
	if !l.deadline.IsZero() && time.Now().After(l.deadline) {
		l.expired = true
		l.truncated = true
	}
	return l.expired
}

// BuildLayout computes styles, runs block/inline layout, and gathers links.
func BuildLayout(root *Node, author []Rule, width int) *Layout {
	return BuildLayoutBig(root, author, width, false)
}

// BuildLayoutBig is BuildLayout with optional large-glyph layout. When
// bigText is true, runs larger than the base font get extra cell width and
// line height, matching the kitty text-sizing protocol.
func BuildLayoutBig(root *Node, author []Rule, width int, bigText bool) *Layout {
	return BuildLayoutDeadline(root, author, width, bigText, time.Time{})
}

// BuildLayoutDeadline is BuildLayoutBig with a cooperative time budget shared
// by style computation and layout. A zero deadline means no limit. When the
// budget runs out the returned layout is partial and Truncated is set.
func BuildLayoutDeadline(root *Node, author []Rule, width int, bigText bool, deadline time.Time) *Layout {
	return buildLayout(root, author, width, 0, bigText, false, false, false, false, false, deadline, DefaultLayoutBudget)
}

// BuildLayoutViewportDeadline is BuildLayoutDeadline with the terminal
// viewport height, so position:fixed boxes can anchor to the visible area.
func BuildLayoutViewportDeadline(root *Node, author []Rule, width, viewportH int, bigText bool, deadline time.Time) *Layout {
	return buildLayout(root, author, width, viewportH, bigText, false, false, false, false, false, deadline, DefaultLayoutBudget)
}

// BuildLayoutDarkDeadline is BuildLayoutDeadline with the dark palette applied
// to page, text, border and background colors after layout.
func BuildLayoutDarkDeadline(root *Node, author []Rule, width int, bigText bool, deadline time.Time) *Layout {
	return buildLayout(root, author, width, 0, bigText, true, false, false, false, false, deadline, DefaultLayoutBudget)
}

// BuildLayoutDarkViewportDeadline is BuildLayoutViewportDeadline with the dark
// palette applied.
func BuildLayoutDarkViewportDeadline(root *Node, author []Rule, width, viewportH int, bigText bool, deadline time.Time) *Layout {
	return buildLayout(root, author, width, viewportH, bigText, true, false, false, false, false, deadline, DefaultLayoutBudget)
}

// BuildLayoutBudgetDeadline is BuildLayoutViewportDeadline with explicit
// layout limits.
func BuildLayoutBudgetDeadline(root *Node, author []Rule, width, viewportH int, bigText, dark bool, deadline time.Time, budget LayoutBudget) *Layout {
	return BuildLayoutBudgetDeadlineOptions(root, author, width, viewportH, bigText, dark, false, deadline, budget)
}

// BuildLayoutBudgetDeadlineOptions is BuildLayoutBudgetDeadline with additional
// display switches. hideFixed removes position:fixed boxes from the result.
func BuildLayoutBudgetDeadlineOptions(root *Node, author []Rule, width, viewportH int, bigText, dark, hideFixed bool, deadline time.Time, budget LayoutBudget) *Layout {
	return buildLayout(root, author, width, viewportH, bigText, dark, hideFixed, false, false, false, deadline, budget)
}

// BuildLayoutBudgetDeadlineImages is BuildLayoutBudgetDeadlineOptions with
// noSticky and imagesOff switches. noSticky lays position:sticky boxes out as
// normal flow; imagesOff lays decoded images out as their alt labels without
// reloading the page, matching a load with images disabled.
func BuildLayoutBudgetDeadlineImages(root *Node, author []Rule, width, viewportH int, bigText, dark, hideFixed, noSticky, imagesOff bool, deadline time.Time, budget LayoutBudget) *Layout {
	return buildLayout(root, author, width, viewportH, bigText, dark, hideFixed, noSticky, imagesOff, false, deadline, budget)
}

func buildLayout(root *Node, author []Rule, width, viewportH int, bigText, dark, hideFixed, noSticky, imagesOff, deferredImages bool, deadline time.Time, budget LayoutBudget) *Layout {
	if width < 1 {
		width = 1
	}
	if budget.Time <= 0 {
		deadline = time.Time{}
	}
	engine := newStyleEngineDeadline(author, CSSWidthPx(width), deadline)
	engine.abort = budget.abort
	if viewportH > 0 {
		engine.SetViewportHeight(float64(viewportH) * cellH)
	}
	engine.SetDark(dark)
	styles := engine.ComputeAll(root)
	l := &Layouter{Styles: styles, Width: width, bigText: bigText, zoom: layoutZoom, hideFixed: hideFixed, noSticky: noSticky, imagesOff: imagesOff, deferredImages: deferredImages, deadline: deadline, abort: budget.abort, maxFrags: budget.Frags, maxRows: budget.Rows, boxes: make(map[*Node]Rect), cbs: make(map[*Node]*cbRect)}
	l.rootCB = &cbRect{w: width}
	if viewportH > 0 {
		l.fixedCB = &cbRect{w: width, h: viewportH, knownH: true}
	} else {
		l.fixedCB = l.rootCB
	}
	if engine.Expired() {
		if budget.abort != nil && budget.abort() {
			l.stopped = true
		} else {
			l.truncated = true
		}
	}
	html := root.FindFirst("html")
	if html != nil {
		l.block(html, 0, 0, width)
	} else {
		l.flow(root, 0, 0, width)
	}
	// Absolute boxes resolve against the in-flow page height when they have no
	// positioned ancestor, so record it before laying them out.
	inFlowHeight := 0
	for i := range l.frags {
		f := &l.frags[i]
		if f.Y+f.H > inFlowHeight {
			inFlowHeight = f.Y + f.H
		}
		if f.Kind == FragText && f.Y+1 > inFlowHeight {
			inFlowHeight = f.Y + 1
		}
	}
	l.rootCB.h = inFlowHeight
	l.rootCB.knownH = true
	l.finalizeAbsolute()
	height := 0
	for i := range l.frags {
		f := &l.frags[i]
		if f.Fixed {
			continue
		}
		if f.Y+f.H > height {
			height = f.Y + f.H
		}
		if f.Kind == FragText && f.Y+1 > height {
			height = f.Y + 1
		}
	}
	body := root.FindFirst("body")
	if body == nil && html != nil {
		body = html.FindFirst("body")
	}
	pageBG := activePalette.PageBG
	explicitBG := false
	if body != nil && body.Style != nil && Opaque(body.Style.Background) {
		pageBG = body.Style.Background
		explicitBG = true
	} else if html != nil && html.Style != nil && Opaque(html.Style.Background) {
		pageBG = html.Style.Background
		explicitBG = true
	}
	if !explicitBG {
		// Sites sometimes paint their background on a full-page wrapper or
		// use a gradient the engine cannot parse. Use the largest opaque fill
		// covering most of the first viewport as the page background.
		if c, ok := FallbackPageBackground(l.frags, width, viewportH, height); ok {
			pageBG = c
		}
	}
	stickies := l.resolveStickies()
	for i := range stickies {
		if len(l.dismisses) >= maxDismissBoxes {
			break
		}
		n := stickies[i].node
		if n == nil {
			continue
		}
		r, ok := l.boxes[n]
		if !ok || r.W < 3 || r.H < 1 {
			continue
		}
		l.dismisses = append(l.dismisses, dismissBox{node: n, rect: r, sticky: i + 1})
	}
	out := &Layout{
		Width: width, Height: height, Frags: l.frags, Styles: styles,
		PageBG: pageBG, Body: body, HTML: html, Truncated: l.truncated, Stopped: l.stopped,
		Cursor: l.cursor, HasCursor: l.hasCursor, Boxes: l.boxes,
		engine: engine, stickies: stickies, dismisses: l.dismisses,
		hasAbsolute: l.hasAbsolute, hasRelative: l.hasRelative,
	}
	out.buildPaintOrder()
	out.buildLinks()
	// A page that already renders a dark background is using its own dark
	// theme (or responded to prefers-color-scheme); keep its palette. The
	// post-layout remap remains the fallback for light pages.
	if dark && !IsDarkColor(out.PageBG) {
		ApplyDarkLayout(out)
	}
	return out
}

func (l *Layouter) addFill(x, y, w, h int, c Color) {
	if l.outOfTime() {
		return
	}
	if w <= 0 || h <= 0 || !c.Set || c.A == 0 {
		return
	}
	w = min(w, maxLayoutSpan)
	h = min(h, maxLayoutSpan)
	if l.overFragLimit() || l.overRowLimit(y) {
		l.truncated = true
		return
	}
	l.frags = append(l.frags, Frag{Kind: FragFill, X: x, Y: y, W: w, H: h, Color: c})
}

// addRule appends a collapsed table border. Horizontal rules carry their exact
// glyph run in Text; vertical rules use a one-cell width and repeat their glyph
// over H rows. Rules stay out of FragText so find and selection ignore them.
func (l *Layouter) addRule(x, y, w, h int, text string, c Color) {
	if l.outOfTime() {
		return
	}
	if w <= 0 || h <= 0 || !c.Set || c.A == 0 {
		return
	}
	w = min(w, maxLayoutSpan)
	h = min(h, maxLayoutSpan)
	if l.overFragLimit() || l.overRowLimit(y) {
		l.truncated = true
		return
	}
	l.frags = append(l.frags, Frag{Kind: FragRule, X: x, Y: y, W: w, H: h, Text: text, Color: c})
}

// addBlockBorder paints a block's border as box-drawing strokes. Corners are
// resolved from the sides that meet at each cell, so asymmetric borders end in
// the right junction and a plain frame reads correctly without colour. Border
// widths above one cell keep the filled-band fallback: a glyph ring cannot show
// thickness without changing the box model.
func (l *Layouter) addBlockBorder(x, y, w, h, bl, br, bt, bb int, c Color) {
	if w <= 0 || h <= 0 || !c.Set || c.A == 0 {
		return
	}
	if w > maxLayoutSpan {
		w = maxLayoutSpan
	}
	if h > maxLayoutSpan {
		h = maxLayoutSpan
	}
	// A side thicker than one cell keeps its filled band as an underlay; the
	// outer glyph ring is still drawn so the border stays visible without
	// colour.
	if bt > 1 {
		l.addFill(x, y, w, bt, c)
	}
	if bb > 1 {
		l.addFill(x, y+h-bb, w, bb, c)
	}
	if bl > 1 {
		l.addFill(x, y, bl, h, c)
	}
	if br > 1 {
		l.addFill(x+w-br, y, br, h, c)
	}
	top, bottom := bt > 0, bb > 0
	left, right := bl > 0, br > 0
	if top {
		glyphs := make([]rune, w)
		for i := range glyphs {
			mask := 0
			if i > 0 {
				mask |= ruleLeft
			}
			if i < w-1 {
				mask |= ruleRight
			}
			if i == 0 && left {
				mask |= ruleDown
			}
			if i == w-1 && right {
				mask |= ruleDown
			}
			glyphs[i] = ruleGlyph(mask)
		}
		l.addRule(x, y, w, 1, string(glyphs), c)
	}
	if bottom {
		glyphs := make([]rune, w)
		for i := range glyphs {
			mask := 0
			if i > 0 {
				mask |= ruleLeft
			}
			if i < w-1 {
				mask |= ruleRight
			}
			if i == 0 && left {
				mask |= ruleUp
			}
			if i == w-1 && right {
				mask |= ruleUp
			}
			glyphs[i] = ruleGlyph(mask)
		}
		l.addRule(x, y+h-1, w, 1, string(glyphs), c)
	}
	start, end := y, y+h-1
	if top {
		start++
	}
	if bottom {
		end--
	}
	if start > end {
		return
	}
	if left {
		l.addRule(x, start, 1, end-start+1, uiGlyph("│", "|"), c)
	}
	if right {
		l.addRule(x+w-1, start, 1, end-start+1, uiGlyph("│", "|"), c)
	}
}

// addRuleRuns appends a horizontal rule split into runs of one colour. Blank
// cells carry no glyph, so a partial border leaves the rest of the row empty.
func (l *Layouter) addRuleRuns(x, y int, glyphs []rune, colors []Color) {
	for i := 0; i < len(glyphs); {
		if glyphs[i] == 0 || glyphs[i] == ' ' || !colors[i].Set {
			i++
			continue
		}
		j := i + 1
		for j < len(glyphs) && glyphs[j] != 0 && glyphs[j] != ' ' && colors[j] == colors[i] {
			j++
		}
		l.addRule(x+i, y, j-i, 1, string(glyphs[i:j]), colors[i])
		i = j
	}
}

// setInputCursor records the focused form caret cell in document coordinates.
func (l *Layouter) setInputCursor(x, y int) {
	l.cursor = Rect{X: x, Y: y, W: 1, H: 1}
	l.hasCursor = true
}

func resolveBorderH(l Length, basis int, fontPx float64) int {
	if !l.Set {
		return 0
	}
	w := l.ResolveH(basis, fontPx)
	if l.V > 0 && w < 1 {
		w = 1
	}
	if w < 0 {
		w = 0
	}
	return w
}

func resolveBorderV(l Length, basis int, fontPx float64) int {
	if !l.Set {
		return 0
	}
	w := l.ResolveV(basis, fontPx)
	if l.V > 0 && w < 1 {
		w = 1
	}
	if w < 0 {
		w = 0
	}
	return w
}

func nonNeg(v int) int {
	if v < 0 {
		return 0
	}
	return v
}

// usedBorderH is the horizontal border width in cells. A border whose style
// is none or hidden takes no space, even when border-width is declared.
func usedBorderH(st *Style, i, basis int) int {
	if !st.BorderStyle[i] {
		return 0
	}
	return resolveBorderH(st.Border[i], basis, st.FontSize)
}

func usedBorderV(st *Style, i, basis int) int {
	if !st.BorderStyle[i] {
		return 0
	}
	return resolveBorderV(st.Border[i], basis, st.FontSize)
}

// boxWidth returns the horizontal border and padding of a box in cells.
func (l *Layouter) boxWidth(st *Style, basis int) int {
	return usedBorderH(st, 3, basis) +
		usedBorderH(st, 1, basis) +
		nonNeg(st.Padding[3].ResolveH(basis, st.FontSize)) +
		nonNeg(st.Padding[1].ResolveH(basis, st.FontSize))
}

// boxHeight returns the vertical border and padding of a box in rows.
func (l *Layouter) boxHeight(st *Style, basis int) int {
	return usedBorderV(st, 0, basis) +
		usedBorderV(st, 2, basis) +
		nonNeg(st.Padding[0].ResolveV(basis, st.FontSize)) +
		nonNeg(st.Padding[2].ResolveV(basis, st.FontSize))
}

// widthValue resolves a horizontal CSS length to a content width, applying
// border-box sizing when requested.
func (l *Layouter) widthValue(st *Style, v Length, basis int) int {
	w := v.ResolveH(basis, st.FontSize)
	if st.BoxSizing == "border-box" {
		w -= l.boxWidth(st, basis)
		if w < 0 {
			w = 0
		}
	}
	return clampLayoutSpan(w)
}

// absoluteLength reports whether l resolves without the containing block or a
// runtime viewport function, so it can be computed in CSS pixels up front.
func absoluteLength(l Length) bool {
	if !l.Set {
		return true
	}
	if l.Auto || l.Func != nil || l.U == UnitPercent {
		return false
	}
	// A calc() without a percentage term is still a definite CSS-pixel
	// length once em/rem are resolved, so border-box height accounting can
	// subtract it before rounding to rows.
	if l.Calc {
		return l.CalcPct == 0
	}
	return true
}

// boxHeightPx returns the vertical border and padding of a box in CSS pixels.
func boxHeightPx(st *Style) float64 {
	px := 0.0
	for _, side := range []int{0, 2} {
		if st.BorderStyle[side] {
			px += st.Border[side].CSSPx(st.FontSize)
		}
		px += st.Padding[side].CSSPx(st.FontSize)
	}
	return px
}

// heightValue resolves a vertical CSS length to a content height, applying
// border-box sizing when requested.
func (l *Layouter) heightValue(st *Style, v Length, basis int) int {
	// A border-box height already includes the border and padding, so take
	// them off in CSS pixels before rounding to rows. Subtracting whole rows
	// afterwards charges a full row for a 1px border, which can collapse the
	// content box (a 44px bordered search field kept one content row and drew
	// its input on the border).
	if st.BoxSizing == "border-box" && absoluteLength(v) &&
		absoluteLength(st.Border[0]) && absoluteLength(st.Border[2]) &&
		absoluteLength(st.Padding[0]) && absoluteLength(st.Padding[2]) {
		px := v.CSSPx(st.FontSize) - boxHeightPx(st)
		if px < 0 {
			px = 0
		}
		return int(math.Round(px / cellH))
	}
	h := v.ResolveV(basis, st.FontSize)
	if st.BoxSizing == "border-box" {
		h -= l.boxHeight(st, basis)
		if h < 0 {
			h = 0
		}
	}
	return clampLayoutSpan(h)
}

func (l *Layouter) BoxMetrics(st *Style, availW int) (ml, mr, mt, mb, bl, br, bt, bb, pl, pr, pt, pb int) {
	if availW > maxLayoutSpan {
		availW = maxLayoutSpan
	}
	if availW < -maxLayoutSpan {
		availW = -maxLayoutSpan
	}
	f := st.FontSize
	// CSS resolves percentage margins and padding vertically against the
	// containing block's width. Convert that width to a row basis so
	// `padding-bottom: 56.25%` keeps the usual 16:9 box.
	vBasis := clampLayoutSpan(int(math.Round(float64(availW) * cellW / cellH)))
	ml = clampLayoutSpan(st.Margin[3].ResolveH(availW, f))
	mr = clampLayoutSpan(st.Margin[1].ResolveH(availW, f))
	mt = clampLayoutSpan(st.Margin[0].ResolveV(vBasis, f))
	mb = clampLayoutSpan(st.Margin[2].ResolveV(vBasis, f))
	bl = clampLayoutSpan(usedBorderH(st, 3, availW))
	br = clampLayoutSpan(usedBorderH(st, 1, availW))
	bt = clampLayoutSpan(usedBorderV(st, 0, availW))
	bb = clampLayoutSpan(usedBorderV(st, 2, availW))
	pl = clampLayoutSpan(nonNeg(st.Padding[3].ResolveH(availW, f)))
	pr = clampLayoutSpan(nonNeg(st.Padding[1].ResolveH(availW, f)))
	pt = clampLayoutSpan(nonNeg(st.Padding[0].ResolveV(vBasis, f)))
	pb = clampLayoutSpan(nonNeg(st.Padding[2].ResolveV(vBasis, f)))
	return
}

func (l *Layouter) isBlock(n *Node) bool {
	if n == nil || n.Type != ElementNode || n.Style == nil {
		return false
	}
	if n.Style.Display == "none" {
		return false
	}
	if n.Style.Float != "" {
		return false
	}
	// Most controls are rendered as inline form widgets even when a stylesheet
	// gives them display:block/flex; the block path does not paint their
	// value/widget. A <button> is different: its label is ordinary child
	// content, so a block-level button (a menu item, a full-width action)
	// becomes a normal block or flex container.
	if IsFormControl(n) && !(n.Tag == "button" && blockDisplay(n.Style.Display)) {
		return false
	}
	return blockDisplay(n.Style.Display)
}

// blockDisplay reports a display value that generates a block-level box.
func blockDisplay(display string) bool {
	switch display {
	case "block", "flex", "grid", "list-item", "table", "table-row", "table-cell":
		return true
	}
	return false
}

// hasBlockDescendant reports whether an inline box contains a block-level
// descendant. Browsers split such an inline box around the block; treating the
// inline wrapper as a block keeps the descendant's grid/flex children out of
// the surrounding inline flow.
func (l *Layouter) hasBlockDescendant(n *Node) bool {
	if n == nil {
		return false
	}
	for _, c := range n.Children {
		if c.Type != ElementNode || c.Style == nil || c.Style.Display == "none" {
			continue
		}
		if l.isBlock(c) {
			return true
		}
		// An inline-block is an atomic inline box; its internal blocks do not
		// break the surrounding line.
		if c.Style.Display == "inline-block" {
			continue
		}
		if c.Style.Display == "inline" && l.hasBlockDescendant(c) {
			return true
		}
	}
	return false
}

// inlineWrapperIsBlock reports whether an inline-level wrapper must be laid
// out as a block so its block/grid/flex descendants keep their own layout.
// An inline-block with an explicit width behaves like a block container; an
// inline-block without one stays an atomic inline box (menu items, buttons).
func (l *Layouter) inlineWrapperIsBlock(n *Node) bool {
	if n == nil || n.Style == nil {
		return false
	}
	switch n.Style.Display {
	case "inline":
		return l.hasBlockDescendant(n)
	case "inline-block":
		return n.Style.Width.Set && !n.Style.Width.IsAuto() && l.hasBlockDescendant(n)
	}
	return false
}

// block lays out node n as a block at (x,y) and returns its outer height,
// including vertical margins.
func (l *Layouter) block(n *Node, x, y, availW int) int {
	// A form control blockified by a column flex container or grid item keeps
	// the inline widget path. The block path would render its children as
	// plain text and drop the widget value/glyph and the Node-tagged fragment
	// that focus, link hints and activation look for.
	if IsFormControl(n) {
		return l.inlineFlow([]*Node{n}, x, y, availW, n.Style)
	}
	h, _ := l.blockLayout(n, x, y, availW, 0, false)
	return h
}

// blockLayout is block with the border-box rectangle reported. forceContentH,
// when positive, stretches the content box to at least that height (used by
// absolutely positioned boxes with both top and bottom offsets).
func (l *Layouter) blockLayout(n *Node, x, y, availW, forceContentH int, widthResolved bool) (int, Rect) {
	return l.blockLayoutPct(n, x, y, availW, forceContentH, widthResolved, availW)
}

// dropTightBorders removes the border and padding from a border-box with a
// definite height when its content box would round to zero rows. At very small
// zoom levels a button cannot fit both a border row and its text; showing the
// text without a box is more useful than drawing a box whose label sits on the
// bottom border.
func (l *Layouter) dropTightBorders(st *Style) {
	if st == nil || st.BoxSizing != "border-box" || !st.Height.Set || st.Height.IsAuto() {
		return
	}
	if st.Height.U == UnitPercent || st.Height.CalcPct != 0 || st.Height.Func != nil {
		return
	}
	if st.Height.CSSPx(st.FontSize) <= 0 {
		return
	}
	if l.heightValue(st, st.Height, l.Width) != 0 {
		return
	}
	for i := range st.BorderStyle {
		st.BorderStyle[i] = false
	}
	for i := range st.Padding {
		st.Padding[i] = Length{}
	}
}

// blockLayoutPct is blockLayout with a separate basis for percentage lengths.
// A flex or grid item's used width is the slot the line assigned it, but its
// percentage margins, padding, borders and min/max sizes resolve against the
// container's content box, as in CSS.
func (l *Layouter) blockLayoutPct(n *Node, x, y, availW, forceContentH int, widthResolved bool, pctW int) (int, Rect) {
	if l.outOfTime() {
		return 0, Rect{}
	}
	l.dropTightBorders(n.Style)
	if l.truncated || l.overRowLimit(y) {
		l.truncated = true
		return 0, Rect{}
	}
	st := n.Style
	if st == nil || st.Display == "none" {
		return 0, Rect{}
	}
	if availW < 1 {
		availW = 1
	}
	if pctW < 1 {
		pctW = 1
	}
	availW = clampLayoutSpan(availW)
	pctW = clampLayoutSpan(pctW)
	parentCB := l.cb
	fragStart := len(l.frags)
	absStart := len(l.abs)
	prevPaintZ := l.paintZ
	prevPaintZFloor := l.paintZFloor
	prevPaintNode := l.paintNode
	if IsPositionedStyle(st) {
		l.paintNode = n
		if st.ZIndex != 0 {
			l.paintZ = st.ZIndex
			if st.ZIndex > l.paintZFloor && (Opaque(st.Background) || st.BackgroundGradient != nil || (n.Img != nil && pixelsBackground(n, st))) {
				l.paintZFloor = st.ZIndex
			}
		}
	}
	stickyGroup := 0
	if !l.noSticky && st.Position == "sticky" && offsetSet(st.Top) && !l.nestedSticky(n) {
		l.stickyNodes = append(l.stickyNodes, n)
		stickyGroup = len(l.stickyNodes)
	}
	ml, mr, mt, mb, bl, br, bt, bb, pl, pr, pt, pb := l.BoxMetrics(st, pctW)
	contentW := availW - ml - mr - bl - br - pl - pr
	if !widthResolved {
		if st.Width.Set && !st.Width.IsAuto() {
			w := l.widthValue(st, st.Width, pctW)
			if w >= 0 {
				// A percentage or calc() width resolves against the containing
				// block, so only let it shrink the box: a padded Width:100%
				// box keeps its content inside the parent. An absolute width
				// (a fixed desktop canvas, a wide sidebar) is used as declared
				// even when it is wider than the parent, so the box overflows
				// to the right as it does in a browser instead of collapsing
				// to the terminal width and reflowing the whole page.
				if st.Width.Calc || lengthHasPercent(st.Width) {
					if w < contentW {
						contentW = w
					}
				} else {
					contentW = w
				}
			}
		}
		if st.MaxWidth.Set && !st.MaxWidth.IsAuto() {
			if w := l.widthValue(st, st.MaxWidth, pctW); w < contentW {
				contentW = w
			}
		}
		if st.MinWidth.Set && !st.MinWidth.IsAuto() {
			if w := l.widthValue(st, st.MinWidth, pctW); w > contentW {
				contentW = w
			}
		}
	}
	if contentW < 0 {
		contentW = 0
	}
	contentW = clampLayoutSpan(contentW)
	// Distribute space left over by width/max-width constraints into auto
	// margins, so `margin:0 auto` centers the box like a normal browser.
	if leftover := availW - ml - mr - bl - br - pl - pr - contentW; leftover > 0 {
		lAuto := st.Margin[3].Auto
		rAuto := st.Margin[1].Auto
		switch {
		case lAuto && rAuto:
			ml += leftover / 2
			mr += leftover - leftover/2
		case lAuto:
			ml += leftover
		case rAuto:
			mr += leftover
		}
	}
	boxX := x + ml
	top := y + mt
	contentX := boxX + bl + pl
	contentY := top + bt + pt
	boxW := clampLayoutSpan(bl + pl + contentW + pr + br)

	// A positioned box is a containing block for its absolutely positioned
	// descendants. Its height is filled in once the content has been laid out.
	positioned := st.Position == "relative" || st.Position == "absolute" || st.Position == "fixed"
	var newCB *cbRect
	if positioned {
		newCB = &cbRect{x: boxX + bl, y: top + bt, w: pl + contentW + pr, node: n}
		l.cb = newCB
		if l.cbs != nil {
			l.cbs[n] = newCB
		}
		defer func() { l.cb = parentCB }()
	}

	bgIndex := -1
	if Opaque(st.Background) {
		l.addFill(boxX, top, boxW, 1, st.Background)
		bgIndex = len(l.frags) - 1
	}
	// A CSS background image paints behind the box's content, so the fragment
	// is added before any child fragments. Its height is filled in once the
	// block's total height is known.
	bgImgIndex := -1
	if !l.imagesOff && n.Tag != "img" && n.Tag != "svg" && pixelsBackground(n, st) && (n.Img != nil || (l.deferredImages && !n.ImgFailed)) {
		l.frags = append(l.frags, Frag{Kind: FragImage, X: boxX, Y: top, W: boxW, H: 1, Img: n.Img, Node: n, Background: true})
		bgImgIndex = len(l.frags) - 1
	}
	bgGradIndex := -1
	if st.BackgroundGradient != nil && paintsBackground(n, st) {
		l.frags = append(l.frags, Frag{Kind: FragGradient, X: boxX, Y: top, W: boxW, H: 1, Gradient: st.BackgroundGradient, Node: n})
		bgGradIndex = len(l.frags) - 1
	}
	clipStart := len(l.frags)

	// A definite height (declared, percentage against a known parent, min-height
	// or a forced box) is the containing block height children resolve their own
	// percentage heights against. Auto-height boxes stay indefinite.
	pctBasis := l.parentH
	if pctBasis <= 0 && n.Tag == "html" && l.fixedCB != nil && l.fixedCB.knownH {
		// The root's 100% is the initial containing block, i.e. the viewport.
		pctBasis = l.fixedCB.h
	}
	defContentH := -1
	if st.Height.Set && !st.Height.IsAuto() {
		if !lengthHasPercent(st.Height) {
			defContentH = l.heightValue(st, st.Height, availW)
		} else if pctBasis > 0 {
			defContentH = l.heightValue(st, st.Height, pctBasis)
		}
	}
	// min-height is a floor, not a definite height: percentage heights in
	// children must not resolve against it (that would cap a 100%-height
	// wrapper chain at the min-height and clip the page).
	if forceContentH > defContentH {
		defContentH = forceContentH
	}
	prevParentH := l.parentH
	l.parentH = defContentH

	var contentH int
	switch {
	case n.Tag == "img":
		contentH = l.blockImage(n, contentX, contentY, contentW)
	case n.Tag == "svg":
		contentH = l.blockSVG(n, contentX, contentY, contentW)
	case n.Tag == "iframe":
		// The browsing context is never loaded, so the fallback children are
		// not laid out. The placeholder box is painted after the block's
		// width, height and min/max constraints are final.
		contentH = 0
	case st.Display == "table" || (n.Tag == "table" && st.Display == "block"):
		// A block-level <table> still generates an anonymous table box around
		// its rows and cells. Scroll wrappers set display:block on wide tables
		// so the page can overflow; treating that as ordinary block flow would
		// stack every cell vertically.
		contentH = l.table(n, contentX, contentY, contentW)
	case (st.Display == "flex" || st.Display == "inline-flex") && st.FlexDir == "column":
		contentH = l.flexColumn(n, contentX, contentY, contentW, defContentH)
	case st.Display == "grid":
		contentH = l.grid(n, contentX, contentY, contentW)
	case st.Display == "flex" || st.Display == "inline-flex":
		contentH = l.flexRow(n, contentX, contentY, contentW)
	default:
		if hasColumns(st) {
			contentH = l.multiColumn(n, contentX, contentY, contentW)
		} else {
			contentH = l.flow(n, contentX, contentY, contentW)
		}
	}
	l.parentH = prevParentH
	if st.LineClamp > 0 && st.Overflow == "hidden" {
		// Approximate -webkit-line-clamp: keep at most N text lines inside the
		// block and let following content move up accordingly.
		maxH := st.LineClamp * l.lineH(st)
		if maxH < 1 {
			maxH = 1
		}
		if contentH > maxH {
			l.trimFrags(contentY+maxH, fragStart)
			contentH = maxH
		}
	}
	if n.Tag != "img" && n.Tag != "svg" && st.AspectRatio > 0 && (!st.Height.Set || st.Height.IsAuto()) {
		h := int(math.Round(float64(contentW) * float64(cellW) / (st.AspectRatio * float64(cellH))))
		if h > contentH {
			contentH = h
		}
	}
	naturalH := contentH
	if st.Height.Set && !st.Height.IsAuto() {
		// An explicit height is the used height, not a minimum: overflowing
		// children may paint outside the box unless overflow clips them.
		// A percentage resolves against the containing block's content height
		// when that is definite; otherwise it stays auto.
		if !lengthHasPercent(st.Height) {
			contentH = l.heightValue(st, st.Height, availW)
		} else if pctBasis > 0 {
			contentH = l.heightValue(st, st.Height, pctBasis)
		}
		// A short inline-flex button is one text line plus its border rows.
		// Rounding a 32px control height to two content rows would otherwise
		// make a one-line button four rows tall in the terminal.
		if st.Display == "inline-flex" && naturalH <= l.lineH(st) && contentH > naturalH && contentH <= 2 {
			contentH = l.lineH(st)
		}
	}
	if st.MaxHeight.Set && !st.MaxHeight.IsAuto() {
		if !lengthHasPercent(st.MaxHeight) {
			if h := l.heightValue(st, st.MaxHeight, availW); h < contentH {
				contentH = h
			}
		} else if pctBasis > 0 {
			if h := l.heightValue(st, st.MaxHeight, pctBasis); h < contentH {
				contentH = h
			}
		}
	}
	if st.MinHeight.Set && !st.MinHeight.IsAuto() {
		if !lengthHasPercent(st.MinHeight) {
			if h := l.heightValue(st, st.MinHeight, availW); h > contentH {
				contentH = h
			}
		} else if pctBasis > 0 {
			if h := l.heightValue(st, st.MinHeight, pctBasis); h > contentH {
				contentH = h
			}
		}
	}
	if forceContentH > contentH {
		contentH = forceContentH
	}
	if n.Tag == "iframe" {
		contentH = l.blockIFrame(n, st, contentX, contentY, contentW, contentH)
	}
	// An overflow container clips its descendants to its content box. This
	// matters for scrollable panels: a child's max-height must not let its
	// overflowing text paint over following content. The root html/body is
	// the exception: their overflow applies to the viewport, which MOB3 scrolls
	// as the document, so clipping them at the root height would make every
	// page ending in `html{overflow-y:scroll}` unscrollable.
	if st.Overflow != "" && n.Tag != "html" && n.Tag != "body" {
		l.clipFragments(clipStart, Rect{
			X: boxX + bl,
			Y: top + bt,
			W: pl + contentW + pr,
			H: pt + contentH + pb,
		}, st.TextOverflow == "ellipsis")
	}
	if newCB != nil {
		newCB.h = pt + contentH + pb
		newCB.knownH = true
	}
	if st.Display == "list-item" {
		if marker := listMarker(st, n); marker != "" {
			ms := *st
			ms.Underline = false
			ms.Color = st.Color
			mw := l.textWidth(marker, &ms)
			mx := contentX - mw - 1
			if mx < 0 {
				mx = 0
			}
			l.addText(mx, contentY, marker, &ms, n)
		}
	}
	totalH := clampLayoutSpan(bt + pt + contentH + pb + bb)
	if bgIndex >= 0 {
		l.frags[bgIndex].H = totalH
	}
	if bgImgIndex >= 0 {
		f := &l.frags[bgImgIndex]
		f.H = totalH
		f.Crop = backgroundCrop(f.Img, boxW, totalH, st)
	}
	if bgGradIndex >= 0 {
		l.frags[bgGradIndex].H = totalH
	}
	if bl+br+bt+bb > 0 &&
		st.Display != "table" && !(n.Tag == "table" && st.Display == "block") {
		bc := st.BorderColor
		if !bc.Set {
			bc = activePalette.Border
		}
		l.addBlockBorder(boxX, top, boxW, totalH, bl, br, bt, bb, bc)
	}
	// Relative offsets move the box and its painted subtree without affecting
	// siblings. Shift the containing block it establishes as well, so nested
	// absolute descendants follow.
	rx, ry := 0, 0
	if st.Position == "relative" {
		dx, dy := l.relativeOffset(st, parentCB)
		if dx != 0 || dy != 0 {
			rx, ry = dx, dy
			for i := fragStart; i < len(l.frags); i++ {
				l.frags[i].X += dx
				l.frags[i].Y += dy
			}
			if newCB != nil {
				newCB.x += dx
				newCB.y += dy
			}
			for i := absStart; i < len(l.abs); i++ {
				l.abs[i].staticX += dx
				l.abs[i].staticY += dy
			}
		}
	}
	if st.Position != "fixed" {
		l.boxes[n] = Rect{X: boxX + rx, Y: top + ry, W: boxW, H: totalH}
	}
	if stickyGroup != 0 {
		// Mark the fragments laid out for this box, including its background
		// and border fills, so they move together when scrolling.
		for i := fragStart; i < len(l.frags); i++ {
			f := &l.frags[i]
			if f.Fixed || f.Sticky != 0 {
				continue
			}
			f.Sticky = stickyGroup
			f.StickyBaseY = f.Y
		}
	}
	if z := l.paintZ; z != 0 {
		// The nearest explicitly positioned ancestor wins, so a nested
		// z-indexed box keeps its own layer instead of the outer one.
		for i := fragStart; i < len(l.frags); i++ {
			if l.frags[i].Z == 0 {
				l.frags[i].Z = z
			}
		}
	}
	if floor := l.paintZFloor; floor != 0 {
		// A positioned box paints its background below its whole subtree.
		// A nested relative layer with a lower z-index must still sit above
		// that background, or a white card background can cover its own text.
		for i := fragStart; i < len(l.frags); i++ {
			if l.frags[i].Z < floor {
				l.frags[i].Z = floor
			}
		}
	}
	if IsPositionedStyle(st) {
		// Nested positioned boxes stamped their own fragments already, so
		// only the plain content of this subtree takes this box's layer.
		for i := fragStart; i < len(l.frags); i++ {
			if l.frags[i].Paint == nil {
				l.frags[i].Paint = n
			}
		}
		if st.Position == "relative" && len(l.frags) > fragStart {
			l.hasRelative = true
		}
	}
	l.paintZ = prevPaintZ
	l.paintZFloor = prevPaintZFloor
	l.paintNode = prevPaintNode
	return mt + totalH + mb, Rect{X: boxX, Y: top, W: boxW, H: totalH}
}

// offsetSet reports whether a positioned offset is a real length rather than
// auto or unset.
func offsetSet(l Length) bool {
	return l.Set && !l.Auto
}

// relativeOffset resolves top/left/right/bottom for a relatively positioned
// box into a visual translation. Left wins over right and top over bottom,
// matching CSS for left-to-right text.
func (l *Layouter) relativeOffset(st *Style, cb *cbRect) (int, int) {
	w, h := l.Width, 0
	if cb != nil {
		w = cb.w
		if cb.knownH {
			h = cb.h
		}
	}
	dx, dy := 0, 0
	if offsetSet(st.Left) {
		dx = st.Left.ResolveH(w, st.FontSize)
	} else if offsetSet(st.Right) {
		dx = -st.Right.ResolveH(w, st.FontSize)
	}
	if offsetSet(st.Top) {
		dy = st.Top.ResolveV(h, st.FontSize)
	} else if offsetSet(st.Bottom) {
		dy = -st.Bottom.ResolveV(h, st.FontSize)
	}
	return dx, dy
}

// isOutOfFlow reports whether a box is absolutely or fixed positioned.
func isOutOfFlow(st *Style) bool {
	return st != nil && (st.Position == "absolute" || st.Position == "fixed")
}

const (
	itemWord inlineItemKind = iota
	itemSpace
	itemAtomic
)

// lengthHasPercent reports whether a length depends on a percentage basis, so
// it must only resolve against a definite containing block height.
func lengthHasPercent(v Length) bool {
	if v.Func != nil {
		return lengthFuncHasPercent(v.Func)
	}
	return v.U == UnitPercent || (v.Calc && v.CalcPct != 0)
}

func lengthFuncHasPercent(f *LengthFunc) bool {
	if f == nil {
		return false
	}
	for i := range f.Terms {
		t := &f.Terms[i]
		if t.Fn != nil {
			if lengthFuncHasPercent(t.Fn) {
				return true
			}
			continue
		}
		if t.Pct != 0 {
			return true
		}
	}
	return false
}

// IsPositionedStyle reports whether a style takes part in z-index stacking.
func IsPositionedStyle(st *Style) bool {
	if st == nil {
		return false
	}
	switch st.Position {
	case "relative", "absolute", "fixed", "sticky":
		return true
	}
	return false
}

// inheritedZ returns the z-index of the nearest positioned ancestor.
func (l *Layouter) inheritedZ(n *Node) int {
	for p := n.Parent; p != nil; p = p.Parent {
		if p.Style != nil && IsPositionedStyle(p.Style) && p.Style.ZIndex != 0 {
			return p.Style.ZIndex
		}
	}
	return 0
}

// paintPass orders the three painting phases: scrolling content, sticky
// boxes, then fixed chrome.
func paintPass(f *Frag) int {
	switch {
	case f.Fixed:
		return 2
	case f.Sticky != 0:
		return 1
	}
	return 0
}

// buildPaintOrder precomputes the paint sequence when a page uses z-index or
// mixes absolute and relative boxes. Within one phase fragments sort by
// z-index, then by the tree position of their positioned ancestor, and stable
// ties keep flow order.
func (ly *Layout) buildPaintOrder() {
	anyZ := false
	for i := range ly.Frags {
		if ly.Frags[i].Z != 0 {
			anyZ = true
			break
		}
	}
	if !anyZ && !(ly.hasAbsolute && ly.hasRelative) {
		ly.paintOrder = nil
		return
	}
	seq := ly.positionedPaintSeq()
	order := make([]int, len(ly.Frags))
	for i := range order {
		order[i] = i
	}
	sort.SliceStable(order, func(a, b int) bool {
		ia, ib := order[a], order[b]
		fa, fb := &ly.Frags[ia], &ly.Frags[ib]
		// z-index decides across positioned boxes, including fixed and sticky
		// ones. A search dropdown at z-index 70 inside the header must paint
		// above a sticky table header, not below it as a phase-first order
		// would put it.
		if fa.Z != fb.Z {
			return fa.Z < fb.Z
		}
		pa, pb := paintPass(fa), paintPass(fb)
		if pa != pb {
			return pa < pb
		}
		// Sticky bars keep tree order. Their offsets are rounded to cells, so
		// a bar can overlap a taller sticky header by a row even when CSS puts
		// it exactly below; z-sorting would let the header's border erase the
		// bar that a browser shows underneath it.
		if pa == 1 {
			return false
		}
		return seq[ia] < seq[ib]
	})
	ly.paintOrder = order
}

// positionedPaintSeq numbers positioned elements in document order so the
// paint sequence can follow the CSS positioned layer. Plain in-flow fragments
// get -1 and stay in flow order below every positioned box.
func (ly *Layout) positionedPaintSeq() []int {
	root := ly.HTML
	if root == nil {
		root = ly.Body
	}
	order := map[*Node]int{}
	next := 1
	var walk func(*Node)
	walk = func(n *Node) {
		if n.Style != nil && IsPositionedStyle(n.Style) {
			order[n] = next
			next++
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	if root != nil {
		walk(root)
	}
	seq := make([]int, len(ly.Frags))
	for i := range ly.Frags {
		if v, ok := order[ly.Frags[i].Paint]; ok {
			seq[i] = v
		} else {
			seq[i] = -1
		}
	}
	return seq
}

// ComputeNode computes the style of a script-created node on demand.
func (ly *Layout) ComputeNode(n *Node) *Style {
	if ly == nil || ly.engine == nil {
		return nil
	}
	return ly.engine.ComputeNode(n)
}

// ScrollAnchored reports whether fixed/sticky fragments were applied.
func (ly *Layout) ScrollAnchored() bool { return ly != nil && ly.fixedApplied }

// FixedScrollOffset returns the scroll the fixed fragments were applied at.
func (ly *Layout) FixedScrollOffset() int {
	if ly == nil {
		return 0
	}
	return ly.fixedScroll
}

// PaintOrder returns the z-index paint sequence, empty for tree order.
func (ly *Layout) PaintOrder() []int {
	if ly == nil {
		return nil
	}
	return ly.paintOrder
}

// StickyCount reports how many sticky groups were resolved.
func (ly *Layout) StickyCount() int {
	if ly == nil {
		return 0
	}
	return len(ly.stickies)
}
