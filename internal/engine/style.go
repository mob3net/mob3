package engine

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// MaxTextScale is the largest kitty text scale.
const MaxTextScale = maxTextScale

const (
	// baseCellW/baseCellH are the normal CSS pixels per terminal cell. Text
	// metrics use them directly so glyph widths and line heights do not change
	// with zoom.
	baseCellW = 8.0
	baseCellH = 16.0

	// maxTextScale is the largest glyph scale the kitty text-sizing protocol
	// accepts for the s parameter.
	maxTextScale = 7
)

// Style is a computed style. Lengths remain unresolved so percentages can be
// resolved against the containing block during layout.
type Style struct {
	// Vars carries inherited CSS custom properties used by var(). The map is
	// shared with the parent style and replaced with a private copy on the
	// first custom property an element declares itself, so a page that defines
	// thousands of properties on :root does not copy them into every element.
	Vars           map[string]string
	varsOwned      bool
	Display        string
	Hidden         bool
	HiddenExplicit bool
	// PointerEvents is "auto" or "none". It inherits, so a child can restore
	// pointer targeting with an explicit auto.
	PointerEvents string
	// TextOverflow is "clip" or "ellipsis" for a clipped single-line box.
	// OverflowWrap and WordBreak are inherited line-breaking hints.
	TextOverflow string
	OverflowWrap string
	WordBreak    string
	// TransformX/Y hold the summed translate() offsets. They are a visual
	// shift for positioned boxes, not part of flow. Percentages resolve
	// against the box's own size.
	TransformX      Length
	TransformY      Length
	Color           Color
	Background      Color
	BackgroundImage string
	// BackgroundGradient is a parsed CSS linear/radial gradient painted behind
	// the box content. It is nil when no gradient is present.
	BackgroundGradient *BackgroundGradient
	BackgroundSize     string // "cover", "contain", "stretch", or "" (auto)
	BackgroundPosX     float64
	BackgroundPosY     float64
	FontSize           float64
	Bold               bool
	Italic             bool
	Underline          bool
	Strike             bool
	TextTransform      string
	TextAlign          string
	VerticalAlign      string
	TextIndent         Length
	WhiteSpace         string
	Content            string
	ContentSet         bool
	LineClamp          int
	LineHeight         float64 // multiplier
	Margin             [4]Length
	Padding            [4]Length
	Border             [4]Length
	BorderStyle        [4]bool
	BorderColor        Color
	Width              Length
	Height             Length
	MinWidth           Length
	MaxWidth           Length
	MinHeight          Length
	MaxHeight          Length
	BoxSizing          string
	ListStyle          string
	Overflow           string
	Position           string
	Float              string
	Clear              string
	Top                Length
	Right              Length
	Bottom             Length
	Left               Length
	Clip               string
	FlexDir            string
	FlexWrap           string
	JustifyContent     string
	AlignItems         string
	AlignSelf          string
	Order              int
	FlexGrow           float64
	FlexShrink         float64
	FlexBasis          Length
	FlexBasisSet       bool
	Gap                Length
	RowGap             Length
	ColumnCount        int
	ColumnWidth        Length
	GridCols           string
	GridRows           string
	GridAreas          string
	GridArea           string
	GridColumn         string
	GridRow            string
	GridAutoFlow       string
	JustifyItems       string
	JustifySelf        string
	ObjectFit          string
	ObjectPosX         float64
	ObjectPosY         float64
	AspectRatio        float64
	// ZIndex is the z-index of a positioned box; 0 is auto.
	ZIndex int
}

func parseObjectPosition(v string, st *Style) {
	fields := SplitFields(strings.ToLower(strings.TrimSpace(v)))
	if len(fields) == 0 {
		return
	}
	parse := func(s string) (float64, bool) {
		switch s {
		case "left", "top":
			return 0, true
		case "center":
			return 0.5, true
		case "right", "bottom":
			return 1, true
		}
		if strings.HasSuffix(s, "%") {
			if f, err := strconv.ParseFloat(strings.TrimSuffix(s, "%"), 64); err == nil {
				if f < 0 {
					f = 0
				}
				if f > 100 {
					f = 100
				}
				return f / 100, true
			}
		}
		return 0, false
	}
	x, xok := parse(fields[0])
	if len(fields) == 1 {
		if fields[0] == "top" || fields[0] == "bottom" {
			st.ObjectPosX, st.ObjectPosY = 0.5, x
			return
		}
		if xok {
			st.ObjectPosX = x
		}
		return
	}
	y, yok := parse(fields[1])
	if xok {
		st.ObjectPosX = x
	}
	if yok {
		st.ObjectPosY = y
	}
}

func parseAspectRatio(v string, st *Style) {
	v = strings.ToLower(strings.TrimSpace(v))
	if strings.HasPrefix(v, "auto") {
		v = strings.TrimSpace(strings.TrimPrefix(v, "auto"))
	}
	if v == "" {
		return
	}
	if i := strings.IndexByte(v, '/'); i >= 0 {
		w, err1 := strconv.ParseFloat(strings.TrimSpace(v[:i]), 64)
		h, err2 := strconv.ParseFloat(strings.TrimSpace(v[i+1:]), 64)
		if err1 == nil && err2 == nil && w > 0 && h > 0 {
			st.AspectRatio = w / h
		}
		return
	}
	if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 {
		st.AspectRatio = f
	}
}

// TextScale is the visual size multiplier used by terminal text sizing. Runs
// at the base 16px font have scale 1; 24px rounds to 2, 40px to 3, and so on.
// It is the unzoomed scale; callers apply layoutZoom for the session.
func (s *Style) TextScale() int {
	if s == nil || s.FontSize < 20 {
		return 1
	}
	n := int(math.Round(s.FontSize / baseCellH))
	if n < 1 {
		n = 1
	}
	if n > 4 {
		n = 4
	}
	return n
}

// bigTextScale returns the glyph scale for st at a zoom factor. The font's own
// size sets the base scale and zoom multiplies it, so headings grow with the
// zoom while base-size text remains one cell. Kitty accepts scale 1-7.
func bigTextScale(st *Style, zoom float64) int {
	if st == nil {
		return 1
	}
	base := st.TextScale()
	if base <= 1 {
		return 1
	}
	if zoom <= 0 {
		zoom = 1
	}
	n := int(math.Round(float64(base) * zoom))
	if n < 1 {
		n = 1
	}
	if n > maxTextScale {
		n = maxTextScale
	}
	return n
}

// LineHeightCells returns the height of a line box in terminal rows.
func (s *Style) LineHeightCells() int {
	lh := s.LineHeight
	if lh <= 0 {
		lh = 1
	}
	h := int(math.Floor(s.FontSize * lh / baseCellH))
	if h < 1 {
		h = 1
	}
	return h
}

func defaultStyle() *Style {
	return &Style{
		Display:        "inline",
		Color:          activePalette.PageFG,
		FontSize:       16,
		TextAlign:      "left",
		LineHeight:     1,
		WhiteSpace:     "normal",
		BoxSizing:      "content-box",
		ListStyle:      "disc",
		FlexShrink:     1,
		BorderColor:    activePalette.Border,
		ObjectPosX:     0.5,
		ObjectPosY:     0.5,
		BackgroundPosX: 0.5,
		BackgroundPosY: 0.5,
		PointerEvents:  "auto",
		TextOverflow:   "clip",
		OverflowWrap:   "normal",
		WordBreak:      "normal",
	}
}

func inheritStyle(parent *Style) *Style {
	st := defaultStyle()
	if parent != nil {
		st.Color = parent.Color
		st.FontSize = parent.FontSize
		st.Bold = parent.Bold
		st.Italic = parent.Italic
		st.Underline = parent.Underline
		st.Strike = parent.Strike
		st.TextTransform = parent.TextTransform
		st.TextAlign = parent.TextAlign
		st.WhiteSpace = parent.WhiteSpace
		st.LineHeight = parent.LineHeight
		st.ListStyle = parent.ListStyle
		st.Hidden = parent.Hidden
		st.PointerEvents = parent.PointerEvents
		st.OverflowWrap = parent.OverflowWrap
		st.WordBreak = parent.WordBreak
		st.BorderColor = parent.BorderColor
		// Custom properties are inherited by sharing the parent's map; a
		// declaration on this element replaces it with a private copy (see
		// applyDecl), which keeps large :root token sets cheap.
		st.Vars = parent.Vars
	}
	return st
}

// setPair applies a logical start/end shorthand to two physical sides. MOB3
// only lays out horizontal-tb text, so inline maps to left/right and block to
// top/bottom.
func setPair(dst *[4]Length, start, end int, fields []string, fontPx float64) {
	if len(fields) == 0 {
		return
	}
	first := ParseLength(fields[0], fontPx)
	second := first
	if len(fields) > 1 {
		second = ParseLength(fields[1], fontPx)
	}
	dst[start], dst[end] = first, second
}

func setSides(dst *[4]Length, fields []string, fontPx float64) {
	if len(fields) == 0 {
		return
	}
	ls := make([]Length, len(fields))
	for i, f := range fields {
		ls[i] = ParseLength(f, fontPx)
	}
	switch len(ls) {
	case 1:
		dst[0], dst[1], dst[2], dst[3] = ls[0], ls[0], ls[0], ls[0]
	case 2:
		dst[0], dst[2] = ls[0], ls[0]
		dst[1], dst[3] = ls[1], ls[1]
	case 3:
		dst[0] = ls[0]
		dst[1], dst[3] = ls[1], ls[1]
		dst[2] = ls[2]
	default:
		dst[0], dst[1], dst[2], dst[3] = ls[0], ls[1], ls[2], ls[3]
	}
}

// insetSide returns the offset field for a side index in top, right, bottom,
// left order.
func (st *Style) insetSide(i int) *Length {
	switch i {
	case 0:
		return &st.Top
	case 1:
		return &st.Right
	case 2:
		return &st.Bottom
	default:
		return &st.Left
	}
}

// setInsetSides applies the inset, inset-block and inset-inline shorthands.
// The order names the sides the shorthand writes in value order: all four for
// inset (top, right, bottom, left) and the start/end pair for the logical
// forms. Layout stays left-to-right, so inline-start is left and block-start
// is top.
func setInsetSides(st *Style, fields []string, order []int) {
	if len(fields) == 0 {
		return
	}
	if len(order) == 2 {
		first := ParseLength(fields[0], st.FontSize)
		second := first
		if len(fields) > 1 {
			second = ParseLength(fields[1], st.FontSize)
		}
		*st.insetSide(order[0]) = first
		*st.insetSide(order[1]) = second
		return
	}
	var sides [4]Length
	setSides(&sides, fields, st.FontSize)
	for i, side := range order {
		*st.insetSide(side) = sides[i]
	}
}

// parseTransformTranslate records the translate() offsets from a transform
// list. Each axis takes the last function that sets it, which covers the common
// centring pattern and avoids adding mismatched units.
func parseTransformTranslate(v string, fontPx float64, x, y *Length) {
	for {
		open := strings.IndexByte(v, '(')
		if open < 0 {
			return
		}
		name := strings.TrimSpace(v[:open])
		end := matchingParen(v, open)
		if end < 0 {
			return
		}
		inner := v[open+1 : end]
		args := SplitFields(inner)
		if strings.Contains(inner, ",") {
			args = SplitTopLevel(inner, ',')
		}
		for i := range args {
			args[i] = strings.TrimSpace(args[i])
		}
		switch name {
		case "translate":
			if len(args) > 0 {
				*x = ParseLength(args[0], fontPx)
			}
			if len(args) > 1 {
				*y = ParseLength(args[1], fontPx)
			}
		case "translatex":
			if len(args) > 0 {
				*x = ParseLength(args[0], fontPx)
			}
		case "translatey":
			if len(args) > 0 {
				*y = ParseLength(args[0], fontPx)
			}
		case "translate3d":
			if len(args) > 0 {
				*x = ParseLength(args[0], fontPx)
			}
			if len(args) > 1 {
				*y = ParseLength(args[1], fontPx)
			}
		}
		v = v[end+1:]
	}
}

// transformHidesContent reports whether a transform moves a box fully
// off-screen or collapses it. A negative translate below 100% is usually
// centring (translateX(-50%)), so it must not hide the element.
func transformHidesContent(v string) bool {
	for {
		open := strings.IndexByte(v, '(')
		if open < 0 {
			return false
		}
		name := strings.TrimSpace(v[:open])
		end := matchingParen(v, open)
		if end < 0 {
			return false
		}
		inner := v[open+1 : end]
		args := SplitFields(inner)
		if strings.Contains(inner, ",") {
			args = SplitTopLevel(inner, ',')
		}
		for i := range args {
			args[i] = strings.TrimSpace(args[i])
		}
		switch name {
		case "translate", "translatex", "translatey", "translate3d":
			for _, arg := range args {
				if arg == "" {
					continue
				}
				if strings.HasSuffix(arg, "%") {
					if n, err := strconv.ParseFloat(strings.TrimSuffix(arg, "%"), 64); err == nil && n <= -100 {
						return true
					}
					continue
				}
				num := arg
				for _, unit := range []string{"vmin", "vmax", "rem", "px", "em", "vh", "vw", "pt", "cm", "mm"} {
					if strings.HasSuffix(num, unit) {
						num = strings.TrimSuffix(num, unit)
						break
					}
				}
				if n, err := strconv.ParseFloat(strings.TrimSpace(num), 64); err == nil && n <= -1000 {
					return true
				}
			}
		case "scale", "scale3d":
			for _, arg := range args {
				if n, err := strconv.ParseFloat(arg, 64); err == nil && n == 0 {
					return true
				}
			}
		case "scalex", "scaley":
			if len(args) > 0 {
				if n, err := strconv.ParseFloat(args[0], 64); err == nil && n == 0 {
					return true
				}
			}
		}
		v = v[end+1:]
	}
}

func isBorderStyle(s string) bool {
	switch strings.ToLower(s) {
	case "none", "hidden", "solid", "dashed", "dotted", "double",
		"groove", "ridge", "inset", "outset":
		return true
	}
	return false
}

type declPass uint8

const (
	declCustom declPass = iota
	declNormal
)

// applyDeclsPass applies one declaration class. Custom properties from every
// matched rule and the inline style must be applied before any declaration
// that uses them, not just before the declarations in the same block: an
// inline `--pane-width` override has to be visible to a class rule's
// `width:var(--pane-width)` even though that rule was applied first.
func applyDeclsPass(st *Style, decls []Declaration, parent *Style, important bool, fontBase float64, pass declPass, abort func() bool) {
	for _, d := range decls {
		if d.Important != important {
			continue
		}
		if strings.HasPrefix(d.Prop, "--") != (pass == declCustom) {
			continue
		}
		applyDeclWithAbort(st, d.Prop, d.Value, parent, abort)
	}
}

func applyDecls(st *Style, decls []Declaration, parent *Style, important bool, fontBase float64) {
	// Custom properties must be available before declarations that use them,
	// even when the var() reference appears earlier in the same block.
	applyDeclsPass(st, decls, parent, important, fontBase, declCustom, nil)
	applyDeclsPass(st, decls, parent, important, fontBase, declNormal, nil)
}

func applyDecl(st *Style, prop, val string, parent *Style) {
	applyDeclWithAbort(st, prop, val, parent, nil)
}

func applyDeclWithAbort(st *Style, prop, val string, parent *Style, abort func() bool) {
	prop = strings.TrimSpace(prop)
	if LengthProperty(prop) && NonFiniteLength(val) {
		// An invalid scripted length (NaN/Infinity) is dropped like a browser
		// would, leaving any earlier declaration in place.
		return
	}
	if strings.HasPrefix(prop, "--") {
		// Inherited maps are shared, so copy before the first write. The flag
		// keeps a run of declarations on one element from copying repeatedly.
		if !st.varsOwned {
			own := make(map[string]string, len(st.Vars)+1)
			for k, v := range st.Vars {
				own[k] = v
			}
			st.Vars = own
			st.varsOwned = true
		}
		st.Vars[prop] = strings.TrimSpace(val)
		return
	}
	prop = strings.ToLower(prop)
	val = strings.TrimSpace(val)
	if val == "" {
		return
	}
	if strings.Contains(strings.ToLower(val), "var(") {
		expanded, ok := expandVars(val, st.Vars, 0, abort)
		if !ok {
			return
		}
		val = expanded
		if val == "" {
			return
		}
	}
	lower := strings.ToLower(val)
	// The property cases below are mirrored by supportsProperties in
	// style_supports.go, which @supports and CSS.supports() consult.
	switch prop {
	case "display":
		switch lower {
		case "none":
			st.Display = "none"
		case "block", "flow-root", "-webkit-box", "flex", "-webkit-flex", "grid", "list-item", "table",
			"table-row", "table-cell", "table-caption", "table-row-group",
			"table-header-group", "table-footer-group", "inline-block",
			"inline-flex", "-webkit-inline-flex", "inline-grid", "inline-table", "contents":
			switch lower {
			case "flow-root", "-webkit-box":
				st.Display = "block"
			case "grid":
				st.Display = "grid"
			case "flex", "-webkit-flex":
				st.Display = "flex"
			case "inline-flex", "-webkit-inline-flex":
				// Atomic inline-level flex container: it stays in the line but
				// gets its own flex layout instead of being flattened inline.
				st.Display = "inline-flex"
			case "inline-grid":
				// Inline-level grid boxes still use the atomic inline-block
				// path for now.
				st.Display = "inline-block"
			case "contents":
				st.Display = "contents"
			case "inline-table":
				st.Display = "table"
			default:
				st.Display = lower
			}
		case "inline":
			st.Display = "inline"
		default:
			// Unknown display values are ignored. A later invalid declaration
			// must not override an earlier valid one.
		}
	case "visibility":
		st.Hidden = lower == "hidden" || lower == "collapse"
	case "color":
		if c, ok := ParseColor(val, st.Color); ok {
			st.Color = c
		}
	case "background-color":
		if c, ok := ParseColor(val, st.Background); ok {
			st.Background = c
		}
	case "background-image":
		setBackgroundImageValue(st, val)
	case "background-size":
		switch lower {
		case "cover", "contain":
			st.BackgroundSize = lower
		default:
			// A percentage pair such as `100% 100%` stretches the bitmap over
			// the box; other sizes are approximated as cover.
			f := SplitFields(lower)
			if len(f) >= 1 && (strings.HasPrefix(f[0], "100%") || f[0] == "auto") && (len(f) < 2 || strings.HasPrefix(f[1], "100%") || f[1] == "auto") {
				if strings.HasPrefix(f[0], "100%") {
					st.BackgroundSize = "stretch"
				}
			}
		}
	case "background-position":
		if x, y, ok := parseBackgroundPosition(lower); ok {
			st.BackgroundPosX, st.BackgroundPosY = x, y
		}
	case "background":
		if f := SplitFields(val); len(f) > 0 {
			if lower == "none" {
				st.Background = Color{}
				st.BackgroundImage = ""
				st.BackgroundGradient = nil
				return
			}
			setBackgroundImageValue(st, val)
			switch {
			case strings.Contains(lower, "cover"):
				st.BackgroundSize = "cover"
			case strings.Contains(lower, "contain"):
				st.BackgroundSize = "contain"
			}
			for i := len(f) - 1; i >= 0; i-- {
				if c, ok := ParseColor(f[i], st.Color); ok && !strings.Contains(strings.ToLower(f[i]), "url(") {
					st.Background = c
					break
				}
			}
		}
	case "font-size":
		if sz, ok := ParseFontSize(val, parentSize(parent)); ok {
			if sz < 1 {
				sz = 1
			}
			st.FontSize = sz
		}
	case "font-weight":
		switch lower {
		case "bold", "bolder":
			st.Bold = true
		case "normal", "lighter":
			st.Bold = false
		default:
			if n, err := strconv.Atoi(lower); err == nil {
				st.Bold = n >= 600
			}
		}
	case "font-style":
		st.Italic = lower == "italic" || lower == "oblique"
	case "font":
		fields := SplitFields(val)
		for _, f := range fields {
			fl := strings.ToLower(f)
			switch {
			case fl == "bold" || fl == "bolder":
				st.Bold = true
				continue
			case fl == "italic" || fl == "oblique":
				st.Italic = true
				continue
			case fl == "normal" || fl == "small-caps" || fl == "lighter":
				continue
			}
			// A bare 100..900 token is a font-weight, not a pixel size.
			if n, err := strconv.Atoi(fl); err == nil && n >= 100 && n <= 900 && n%100 == 0 {
				continue
			}
			sizePart := f
			lh := ""
			if j := strings.IndexByte(sizePart, '/'); j >= 0 {
				lh = sizePart[j+1:]
				sizePart = sizePart[:j]
			}
			if sz, ok := ParseFontSize(sizePart, parentSize(parent)); ok {
				st.FontSize = sz
				if lh != "" {
					if f, err := strconv.ParseFloat(strings.TrimSpace(lh), 64); err == nil && FiniteNumber(f) {
						st.LineHeight = math.Max(0.5, f)
					} else if l := ParseLength(lh, st.FontSize); l.Set {
						st.LineHeight = math.Max(0.5, l.CSSPx(st.FontSize)/st.FontSize)
					}
				}
				break
			}
		}
	case "line-height":
		if lower == "normal" {
			st.LineHeight = 1.2
			break
		}
		if f, err := strconv.ParseFloat(lower, 64); err == nil {
			st.LineHeight = math.Max(0.5, f)
			return
		}
		if l := ParseLength(val, st.FontSize); l.Set {
			if l.U == UnitPercent {
				st.LineHeight = l.V / 100
			} else {
				st.LineHeight = l.CSSPx(st.FontSize) / st.FontSize
			}
			if st.LineHeight < 0.5 {
				st.LineHeight = 0.5
			}
		}
	case "text-align":
		switch lower {
		case "left", "right", "center", "justify":
			st.TextAlign = lower
		}
	case "vertical-align":
		switch lower {
		case "top", "middle", "bottom", "baseline", "sub", "super", "text-top", "text-bottom":
			st.VerticalAlign = lower
		}
	case "text-indent":
		st.TextIndent = ParseLength(val, st.FontSize)
	case "text-transform":
		switch lower {
		case "uppercase", "lowercase", "capitalize", "none":
			st.TextTransform = lower
		}
	case "content":
		text, ok := parseContentValue(val)
		st.Content = text
		st.ContentSet = ok
	case "text-decoration", "text-decoration-line":
		f := SplitFields(lower)
		none := false
		underline, strike := false, false
		for _, x := range f {
			switch x {
			case "none":
				none = true
			case "underline":
				underline = true
			case "line-through":
				strike = true
			}
		}
		if none {
			st.Underline, st.Strike = false, false
		} else {
			st.Underline, st.Strike = underline, strike
		}
	case "white-space":
		switch lower {
		case "pre", "pre-wrap", "pre-line":
			st.WhiteSpace = "pre"
		case "nowrap":
			st.WhiteSpace = "nowrap"
		default:
			st.WhiteSpace = "normal"
		}
	case "margin":
		setSides(&st.Margin, SplitFields(val), st.FontSize)
	case "margin-top":
		st.Margin[0] = ParseLength(val, st.FontSize)
	case "margin-right":
		st.Margin[1] = ParseLength(val, st.FontSize)
	case "margin-bottom":
		st.Margin[2] = ParseLength(val, st.FontSize)
	case "margin-left":
		st.Margin[3] = ParseLength(val, st.FontSize)
	case "margin-inline":
		setPair(&st.Margin, 3, 1, SplitFields(val), st.FontSize)
	case "margin-block":
		setPair(&st.Margin, 0, 2, SplitFields(val), st.FontSize)
	case "margin-inline-start":
		st.Margin[3] = ParseLength(val, st.FontSize)
	case "margin-inline-end":
		st.Margin[1] = ParseLength(val, st.FontSize)
	case "margin-block-start":
		st.Margin[0] = ParseLength(val, st.FontSize)
	case "margin-block-end":
		st.Margin[2] = ParseLength(val, st.FontSize)
	case "padding":
		setSides(&st.Padding, SplitFields(val), st.FontSize)
	case "padding-top":
		st.Padding[0] = ParseLength(val, st.FontSize)
	case "padding-right":
		st.Padding[1] = ParseLength(val, st.FontSize)
	case "padding-bottom":
		st.Padding[2] = ParseLength(val, st.FontSize)
	case "padding-left":
		st.Padding[3] = ParseLength(val, st.FontSize)
	case "padding-inline":
		setPair(&st.Padding, 3, 1, SplitFields(val), st.FontSize)
	case "padding-block":
		setPair(&st.Padding, 0, 2, SplitFields(val), st.FontSize)
	case "padding-inline-start":
		st.Padding[3] = ParseLength(val, st.FontSize)
	case "padding-inline-end":
		st.Padding[1] = ParseLength(val, st.FontSize)
	case "padding-block-start":
		st.Padding[0] = ParseLength(val, st.FontSize)
	case "padding-block-end":
		st.Padding[2] = ParseLength(val, st.FontSize)
	case "border":
		applyBorderShorthand(st, val, []int{0, 1, 2, 3})
	case "border-top":
		applyBorderShorthand(st, val, []int{0})
	case "border-right":
		applyBorderShorthand(st, val, []int{1})
	case "border-bottom":
		applyBorderShorthand(st, val, []int{2})
	case "border-left":
		applyBorderShorthand(st, val, []int{3})
	case "border-width":
		applyBorderWidth(st, SplitFields(val), []int{0, 1, 2, 3})
	case "border-top-width":
		applyBorderWidth(st, []string{val}, []int{0})
	case "border-right-width":
		applyBorderWidth(st, []string{val}, []int{1})
	case "border-bottom-width":
		applyBorderWidth(st, []string{val}, []int{2})
	case "border-left-width":
		applyBorderWidth(st, []string{val}, []int{3})
	case "border-color":
		applyBorderColor(st, SplitFields(val), []int{0, 1, 2, 3})
	case "border-top-color":
		applyBorderColor(st, []string{val}, []int{0})
	case "border-right-color":
		applyBorderColor(st, []string{val}, []int{1})
	case "border-bottom-color":
		applyBorderColor(st, []string{val}, []int{2})
	case "border-left-color":
		applyBorderColor(st, []string{val}, []int{3})
	case "border-style":
		applyBorderStyleFields(st, SplitFields(lower), []int{0, 1, 2, 3})
	case "border-top-style":
		applyBorderStyleFields(st, []string{lower}, []int{0})
	case "border-right-style":
		applyBorderStyleFields(st, []string{lower}, []int{1})
	case "border-bottom-style":
		applyBorderStyleFields(st, []string{lower}, []int{2})
	case "border-left-style":
		applyBorderStyleFields(st, []string{lower}, []int{3})
	case "width":
		if lower == "auto" || lower == "fit-content" || lower == "max-content" || lower == "min-content" {
			st.Width = Length{}
		} else {
			st.Width = ParseLength(val, st.FontSize)
		}
	case "height":
		if lower == "auto" {
			st.Height = Length{}
		} else {
			st.Height = ParseLength(val, st.FontSize)
		}
	case "min-width":
		if lower == "auto" {
			st.MinWidth = Length{}
		} else {
			st.MinWidth = ParseLength(val, st.FontSize)
		}
	case "max-width":
		if lower == "none" || lower == "auto" {
			st.MaxWidth = Length{}
		} else {
			st.MaxWidth = ParseLength(val, st.FontSize)
		}
	case "min-height":
		if lower == "auto" {
			st.MinHeight = Length{}
		} else {
			st.MinHeight = ParseLength(val, st.FontSize)
		}
	case "max-height":
		if lower == "none" || lower == "auto" {
			st.MaxHeight = Length{}
		} else {
			st.MaxHeight = ParseLength(val, st.FontSize)
		}
	case "box-sizing":
		switch lower {
		case "border-box":
			st.BoxSizing = "border-box"
		case "content-box":
			st.BoxSizing = "content-box"
		case "inherit":
			// box-sizing is not inherited, but the usual reset
			// `html{box-sizing:border-box} *{box-sizing:inherit}` relies on
			// this keyword to copy the root's value down the tree.
			if parent != nil {
				st.BoxSizing = parent.BoxSizing
			}
		}
	case "list-style", "list-style-type":
		for _, f := range SplitFields(lower) {
			switch f {
			case "disc", "circle", "square", "decimal", "decimal-leading-zero",
				"lower-alpha", "upper-alpha", "lower-latin", "upper-latin",
				"lower-roman", "upper-roman", "none":
				st.ListStyle = f
			}
		}
	case "flex-direction":
		switch lower {
		case "column", "column-reverse":
			st.FlexDir = "column"
		default:
			st.FlexDir = "row"
		}
	case "flex-wrap":
		switch lower {
		case "nowrap", "no-wrap":
			st.FlexWrap = "nowrap"
		case "wrap", "wrap-reverse":
			st.FlexWrap = "wrap"
		}
	case "justify-content":
		switch lower {
		case "flex-end", "end", "right":
			st.JustifyContent = "end"
		case "center":
			st.JustifyContent = "center"
		case "space-between":
			st.JustifyContent = "between"
		case "space-around":
			st.JustifyContent = "around"
		case "space-evenly":
			st.JustifyContent = "evenly"
		default:
			st.JustifyContent = "start"
		}
	case "align-items":
		switch lower {
		case "center":
			st.AlignItems = "center"
		case "flex-end", "end", "bottom":
			st.AlignItems = "end"
		case "stretch", "normal":
			st.AlignItems = "stretch"
		default:
			st.AlignItems = "start"
		}
	case "align-self":
		switch lower {
		case "auto":
			st.AlignSelf = ""
		case "center":
			st.AlignSelf = "center"
		case "flex-end", "end", "bottom":
			st.AlignSelf = "end"
		case "stretch", "normal":
			st.AlignSelf = "stretch"
		default:
			st.AlignSelf = "start"
		}
	case "order":
		if n, err := strconv.Atoi(lower); err == nil {
			st.Order = n
		}
	case "flex-flow":
		for _, f := range SplitFields(lower) {
			switch f {
			case "column", "column-reverse":
				st.FlexDir = "column"
			case "row", "row-reverse":
				st.FlexDir = "row"
			case "wrap", "wrap-reverse":
				st.FlexWrap = "wrap"
			}
		}
	case "flex-grow":
		if f, err := strconv.ParseFloat(lower, 64); err == nil && FiniteNumber(f) && f > 0 {
			st.FlexGrow = f
		}
	case "flex":
		fields := SplitFields(lower)
		if len(fields) > 0 {
			if f, err := strconv.ParseFloat(fields[0], 64); err == nil && FiniteNumber(f) {
				if f > 0 {
					st.FlexGrow = f
				}
				if len(fields) >= 3 {
					if s, err := strconv.ParseFloat(fields[1], 64); err == nil && FiniteNumber(s) {
						st.FlexShrink = s
					}
					if l := ParseLength(fields[2], st.FontSize); l.Set {
						st.FlexBasis = l
						st.FlexBasisSet = true
					}
				}
			} else if l := ParseLength(fields[0], st.FontSize); l.Set {
				st.FlexBasis = l
				st.FlexBasisSet = true
			}
		}
	case "flex-basis":
		if l := ParseLength(val, st.FontSize); l.Set {
			st.FlexBasis = l
			st.FlexBasisSet = true
		}
	case "flex-shrink":
		if f, err := strconv.ParseFloat(lower, 64); err == nil && FiniteNumber(f) && f >= 0 {
			st.FlexShrink = f
		}
	case "gap", "column-gap", "grid-column-gap":
		if l := ParseLength(val, st.FontSize); l.Set {
			st.Gap = l
		}
	case "row-gap", "grid-row-gap":
		if l := ParseLength(val, st.FontSize); l.Set {
			st.RowGap = l
		}
	case "column-count":
		if n, err := strconv.Atoi(strings.TrimSpace(val)); err == nil && n > 0 {
			st.ColumnCount = n
		} else {
			st.ColumnCount = 0
		}
	case "column-width":
		if l := ParseLength(val, st.FontSize); l.Set && !l.Auto {
			st.ColumnWidth = l
		} else {
			st.ColumnWidth = Length{}
		}
	case "columns":
		// The shorthand sets both longhands: an integer is the count, a
		// length is the minimum column width, and auto resets each.
		st.ColumnCount, st.ColumnWidth = 0, Length{}
		for _, part := range SplitFields(strings.ToLower(val)) {
			if part == "auto" {
				continue
			}
			if n, err := strconv.Atoi(part); err == nil && n > 0 {
				st.ColumnCount = n
				continue
			}
			if l := ParseLength(part, st.FontSize); l.Set && !l.Auto {
				st.ColumnWidth = l
			}
		}
	case "grid-template-columns":
		st.GridCols = val
	case "grid-template-rows":
		st.GridRows = val
	case "grid-template":
		// The shorthand carries rows and columns around a top-level slash, and
		// may spell the rows as quoted grid-template-areas strings. A bare
		// `none` resets all three longhands.
		if rows, cols, areas, ok := splitGridTemplate(val); ok {
			st.GridRows, st.GridCols, st.GridAreas = rows, cols, areas
		}
	case "grid-template-areas":
		st.GridAreas = val
	case "grid-area":
		// Numeric grid-area is the row/column shorthand: `1/2` is row 1,
		// column 2, and `1/1/2/3` adds the end lines. A name is an entry in
		// grid-template-areas instead.
		parts := SplitTopLevel(val, '/')
		if len(parts) == 0 {
			break
		}
		first := strings.TrimSpace(parts[0])
		if first == "" || first == "auto" || first == "span" {
			break
		}
		if _, err := strconv.Atoi(first); err == nil {
			row := first
			if len(parts) > 2 {
				if end := strings.TrimSpace(parts[2]); end != "" && end != "auto" {
					row += " / " + end
				}
			}
			st.GridRow = row
			if len(parts) > 1 {
				col := strings.TrimSpace(parts[1])
				if col != "" && col != "auto" {
					if len(parts) > 3 {
						if end := strings.TrimSpace(parts[3]); end != "" && end != "auto" {
							col += " / " + end
						}
					}
					st.GridColumn = col
				}
			}
		} else {
			st.GridArea = first
		}
	case "grid-column", "grid-column-start", "grid-column-end":
		if prop == "grid-column" {
			st.GridColumn = val
		} else if prop == "grid-column-start" {
			st.GridColumn = val + " / auto"
		}
	case "grid-row", "grid-row-start", "grid-row-end":
		if prop == "grid-row" {
			st.GridRow = val
		}
	case "grid-auto-flow":
		st.GridAutoFlow = lower
	case "justify-items":
		st.JustifyItems = gridJustifyKeyword(lower)
	case "justify-self":
		if strings.EqualFold(lower, "auto") {
			st.JustifySelf = ""
		} else {
			st.JustifySelf = gridJustifyKeyword(lower)
		}
	case "place-items":
		fields := SplitFields(lower)
		if len(fields) == 1 {
			st.JustifyItems = gridJustifyKeyword(fields[0])
			st.AlignItems = gridAlignKeyword(fields[0])
		} else if len(fields) >= 2 {
			st.JustifyItems = gridJustifyKeyword(fields[1])
			st.AlignItems = gridAlignKeyword(fields[0])
		}
	case "place-self":
		fields := SplitFields(lower)
		if len(fields) == 1 {
			st.JustifySelf = gridJustifyKeyword(fields[0])
			st.AlignSelf = gridAlignKeyword(fields[0])
		} else if len(fields) >= 2 {
			st.JustifySelf = gridJustifyKeyword(fields[1])
			st.AlignSelf = gridAlignKeyword(fields[0])
		}
	case "transform", "-webkit-transform", "-ms-transform", "-moz-transform", "-o-transform":
		// Content moved fully off-screen (common for cloned fixed navs and
		// closed drawers) should not take part in layout. Centring transforms
		// such as translate(-50%, -50%) and translateX(-50%) stay visible.
		st.TransformX, st.TransformY = Length{}, Length{}
		parseTransformTranslate(lower, st.FontSize, &st.TransformX, &st.TransformY)
		if transformHidesContent(lower) {
			st.Hidden = true
		}
	case "opacity":
		if f, err := strconv.ParseFloat(lower, 64); err == nil && f <= 0.05 {
			st.Hidden = true
		}
	case "overflow", "overflow-x", "overflow-y":
		// A shorthand such as "hidden auto" still clips both axes in a
		// terminal; only a fully visible value leaves descendants unclipped.
		if lower != "" && lower != "visible" {
			st.Overflow = "hidden"
		}
	case "line-clamp", "-webkit-line-clamp":
		if n, err := strconv.Atoi(lower); err == nil && n > 0 {
			st.LineClamp = n
		}
	case "float":
		switch lower {
		case "left", "right", "inline-start", "inline-end":
			st.Float = lower
		default:
			st.Float = ""
		}
	case "clear":
		switch lower {
		case "left", "right", "both", "inline-start", "inline-end":
			st.Clear = lower
		default:
			st.Clear = ""
		}
	case "position":
		st.Position = lower
	case "z-index":
		st.ZIndex = 0
		if v, err := strconv.Atoi(strings.TrimSpace(lower)); err == nil && v >= -10000 && v <= 10000 {
			st.ZIndex = v
		}
	case "object-fit":
		switch lower {
		case "fill", "contain", "cover", "none", "scale-down":
			st.ObjectFit = lower
		}
	case "object-position":
		parseObjectPosition(val, st)
	case "aspect-ratio":
		parseAspectRatio(val, st)
	case "top", "right", "bottom", "left":
		l := ParseLength(val, st.FontSize)
		switch prop {
		case "top":
			st.Top = l
		case "right":
			st.Right = l
		case "bottom":
			st.Bottom = l
		case "left":
			st.Left = l
		}
	case "inset":
		setInsetSides(st, SplitFields(val), []int{0, 1, 2, 3})
	case "inset-block":
		setInsetSides(st, SplitFields(val), []int{0, 2})
	case "inset-inline":
		setInsetSides(st, SplitFields(val), []int{3, 1})
	case "inset-block-start":
		st.Top = ParseLength(val, st.FontSize)
	case "inset-block-end":
		st.Bottom = ParseLength(val, st.FontSize)
	case "inset-inline-start":
		st.Left = ParseLength(val, st.FontSize)
	case "inset-inline-end":
		st.Right = ParseLength(val, st.FontSize)
	case "text-overflow":
		if lower == "ellipsis" {
			st.TextOverflow = "ellipsis"
		} else {
			st.TextOverflow = "clip"
		}
	case "overflow-wrap", "word-wrap":
		switch lower {
		case "break-word", "anywhere":
			st.OverflowWrap = lower
		default:
			st.OverflowWrap = "normal"
		}
	case "word-break":
		switch lower {
		case "break-all":
			st.WordBreak = "break-all"
		case "keep-all":
			st.WordBreak = "keep-all"
		default:
			st.WordBreak = "normal"
		}
	case "pointer-events":
		if lower == "none" {
			st.PointerEvents = "none"
		} else {
			// SVG hit-test keywords behave like auto for HTML elements.
			st.PointerEvents = "auto"
		}
	case "clip", "clip-path":
		st.Clip = lower
	}
}

func parentSize(parent *Style) float64 {
	if parent != nil {
		return parent.FontSize
	}
	return 16
}

func applyBorderShorthand(st *Style, val string, sides []int) {
	w := Length{}
	color := Color{}
	none := false
	styled := false
	for _, f := range SplitFields(val) {
		fl := strings.ToLower(f)
		if isBorderStyle(fl) {
			styled = true
			if fl == "none" || fl == "hidden" {
				none = true
			}
			continue
		}
		if c, ok := ParseColor(f, st.BorderColor); ok {
			color = c
			continue
		}
		switch fl {
		case "thin":
			w = PX(1)
		case "medium":
			w = PX(3)
		case "thick":
			w = PX(5)
		default:
			if l := ParseLength(f, st.FontSize); l.Set {
				w = l
			}
		}
	}
	for _, i := range sides {
		if none {
			st.Border[i] = Length{}
			st.BorderStyle[i] = false
		} else {
			st.Border[i] = w
			st.BorderStyle[i] = styled
		}
	}
	if color.Set {
		st.BorderColor = color
	}
}

func applyBorderWidth(st *Style, fields []string, sides []int) {
	var widths [4]Length
	setSides(&widths, fields, st.FontSize)
	for _, i := range sides {
		st.Border[i] = widths[i]
		if len(fields) == 1 {
			st.Border[i] = widths[0]
		}
	}
}

// applyBorderStyleFields maps the 1-4 values of a border-style declaration
// onto the selected sides. Used border widths are zero when a side is
// none/hidden, even if border-width is set later.
func applyBorderStyleFields(st *Style, fields []string, sides []int) {
	var vis [4]bool
	for i, f := range fields {
		if i >= 4 {
			break
		}
		s := strings.ToLower(f)
		vis[i] = isBorderStyle(s) && s != "none" && s != "hidden"
	}
	switch len(fields) {
	case 0:
		return
	case 1:
		vis[1], vis[2], vis[3] = vis[0], vis[0], vis[0]
	case 2:
		vis[2], vis[3] = vis[0], vis[1]
	case 3:
		vis[3] = vis[1]
	}
	for _, i := range sides {
		st.BorderStyle[i] = vis[i]
	}
}

func applyBorderColor(st *Style, fields []string, sides []int) {
	var colors [4]Color
	for i, f := range fields {
		if c, ok := ParseColor(f, st.BorderColor); ok {
			if i < 4 {
				colors[i] = c
			}
		}
	}
	switch len(fields) {
	case 1:
		if colors[0].Set {
			st.BorderColor = colors[0]
		}
	default:
		if colors[0].Set {
			st.BorderColor = colors[0]
		}
	}
	_ = sides
}

// ApplyPresentationAttrs maps legacy HTML attributes onto the style, before
// author stylesheets so CSS can override them.
func ApplyPresentationAttrs(n *Node, st *Style) {
	if n == nil || n.Type != ElementNode {
		return
	}
	if v := n.Attr("bgcolor"); v != "" {
		if c, ok := ParseColor(v, st.Background); ok {
			st.Background = c
		}
	}
	if v := n.Attr("color"); v != "" && (n.Tag == "font" || n.Tag == "body" || n.Tag == "table" || n.Tag == "tr" || n.Tag == "td" || n.Tag == "th") {
		if c, ok := ParseColor(v, st.Color); ok {
			st.Color = c
		}
	}
	if v := n.Attr("text"); v != "" && n.Tag == "body" {
		if c, ok := ParseColor(v, st.Color); ok {
			st.Color = c
		}
	}
	if v := n.Attr("align"); v != "" && (n.Tag == "td" || n.Tag == "th" || n.Tag == "div" || n.Tag == "p" || n.Tag == "table" || n.Tag == "h1" || n.Tag == "h2" || n.Tag == "h3" || n.Tag == "h4" || n.Tag == "h5" || n.Tag == "h6") {
		switch strings.ToLower(v) {
		case "left", "right", "center":
			st.TextAlign = strings.ToLower(v)
		}
	}
	if n.HasAttr("nowrap") {
		st.WhiteSpace = "nowrap"
	}
	if v := n.Attr("width"); v != "" {
		switch n.Tag {
		case "img", "table", "td", "th", "hr", "iframe":
			if l := ParseLength(v, st.FontSize); l.Set {
				st.Width = l
			}
		}
	}
	if v := n.Attr("height"); v != "" {
		switch n.Tag {
		case "img", "table", "td", "th", "iframe":
			if l := ParseLength(v, st.FontSize); l.Set {
				st.Height = l
			}
		}
	}
	if n.Tag == "font" {
		if v := n.Attr("face"); v != "" {
			_ = v
		}
	}
}

// Custom-property expansion is bounded because a short var() chain can expand
// exponentially. A declaration that exceeds either cap is dropped, just like an
// unresolved reference.
const (
	maxVarExpandBytes          = 1 << 20
	maxVarSubstitutions        = 1 << 12
	varAbortCheckSubstitutions = 64
)

// varBudget is shared by one recursive var() expansion.
type varBudget struct {
	subs  int
	abort func() bool
}

// spend accounts for one substitution and reports whether the expansion may
// continue. The abort callback is polled periodically rather than on every
// token so a long but bounded chain still respects the style deadline.
func (b *varBudget) spend(out int) bool {
	if out > maxVarExpandBytes {
		return false
	}
	if b.abort != nil && b.subs%varAbortCheckSubstitutions == 0 && b.abort() {
		return false
	}
	b.subs++
	return b.subs <= maxVarSubstitutions
}

// expandVars substitutes var(--name[, fallback]) references using the
// inherited custom property map. It returns false for an unresolved reference
// without a fallback, which drops the declaration like an invalid CSS value.
func expandVars(value string, vars map[string]string, depth int, abort func() bool) (string, bool) {
	return expandVarsBudget(value, vars, depth, &varBudget{abort: abort})
}

func expandVarsBudget(value string, vars map[string]string, depth int, budget *varBudget) (string, bool) {
	if depth > 16 || len(value) > maxVarExpandBytes {
		return "", false
	}
	var out strings.Builder
	out.Grow(len(value))
	pos := 0
	for pos < len(value) {
		rel := indexFoldASCII(value[pos:], "var(")
		if rel < 0 {
			if out.Len()+len(value)-pos > maxVarExpandBytes {
				return "", false
			}
			out.WriteString(value[pos:])
			break
		}
		idx := pos + rel
		if out.Len()+idx-pos > maxVarExpandBytes {
			return "", false
		}
		out.WriteString(value[pos:idx])
		end := matchingParen(value, idx+3)
		if end < 0 {
			return "", false
		}
		inner := value[idx+4 : end]
		parts := SplitTopLevel(inner, ',')
		name := strings.TrimSpace(parts[0])
		repl, ok := vars[name]
		if !ok {
			if len(parts) < 2 {
				return "", false
			}
			repl = strings.TrimSpace(strings.Join(parts[1:], ","))
		}
		expanded, ok := expandVarsBudget(repl, vars, depth+1, budget)
		if !ok || !budget.spend(out.Len()+len(expanded)) {
			return "", false
		}
		out.WriteString(expanded)
		pos = end + 1
	}
	return out.String(), true
}

// matchingParen returns the index of the ')' matching the '(' at open.
func matchingParen(s string, open int) int {
	if open < 0 || open >= len(s) || s[open] != '(' {
		return -1
	}
	depth := 0
	for i := open; i < len(s); i++ {
		switch s[i] {
		case '\'':
			i = skipString(s, i)
			if i >= len(s) {
				return -1
			}
		case '"':
			i = skipString(s, i)
			if i >= len(s) {
				return -1
			}
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func clipHidesContent(clip string) bool {
	clip = strings.TrimSpace(strings.ToLower(clip))
	if clip == "" {
		return false
	}
	if strings.Contains(clip, "inset(50%)") || strings.Contains(clip, "inset(100%)") {
		return true
	}
	if !strings.HasPrefix(clip, "rect(") || !strings.HasSuffix(clip, ")") {
		return false
	}
	inner := strings.TrimSpace(clip[5 : len(clip)-1])
	parts := SplitTopLevel(inner, ',')
	if len(parts) != 4 {
		return false
	}
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "auto" {
			return false
		}
		l := ParseLength(part, 16)
		if !l.Set || l.CSSPx(16) > 1 {
			return false
		}
	}
	return true
}

// backgroundURL extracts the first url(...) from a background value. Gradients
// and other functions are ignored (they are not rendered).
func backgroundURL(val string) string {
	lower := strings.ToLower(val)
	i := strings.Index(lower, "url(")
	if i < 0 {
		return ""
	}
	j := i + len("url(")
	depth := 1
	for j < len(val) && depth > 0 {
		switch val[j] {
		case '(':
			depth++
		case ')':
			depth--
		}
		if depth == 0 {
			break
		}
		j++
	}
	raw := strings.TrimSpace(val[i+len("url(") : j])
	raw = strings.TrimSpace(strings.Trim(raw, `"'`))
	return raw
}

// parseBackgroundPosition resolves background-position keywords/percentages to
// fractions of the box. One value sets x and centers y, as in CSS.
func parseBackgroundPosition(v string) (float64, float64, bool) {
	fields := SplitFields(v)
	if len(fields) == 0 {
		return 0, 0, false
	}
	axis := func(tok string) (float64, bool) {
		tok = strings.TrimSpace(tok)
		switch tok {
		case "left":
			return 0, true
		case "right":
			return 1, true
		case "top":
			return 0, true
		case "bottom":
			return 1, true
		case "center":
			return 0.5, true
		}
		if strings.HasSuffix(tok, "%") {
			if f, err := strconv.ParseFloat(strings.TrimSuffix(tok, "%"), 64); err == nil {
				return f / 100, true
			}
		}
		return 0, false
	}
	if len(fields) == 1 {
		if x, ok := axis(fields[0]); ok {
			return x, 0.5, true
		}
		return 0, 0, false
	}
	x, okX := axis(fields[0])
	y, okY := axis(fields[1])
	if !okX {
		x = 0.5
	}
	if !okY {
		y = 0.5
	}
	return x, y, okX || okY
}

// parseContentValue parses a content declaration. Only literal strings are
// supported, so url(), attr(), counter() and the quote keywords leave the
// pseudo element without generated text. Private-use codepoints are dropped
// because terminals draw icon-font glyphs as missing cells.
func parseContentValue(val string) (string, bool) {
	s := strings.TrimSpace(val)
	if s == "" || (s[0] != '"' && s[0] != '\'') {
		return "", false
	}
	var b strings.Builder
	for i := 0; i < len(s); {
		if isCSSSpace(s[i]) {
			i++
			continue
		}
		if s[i] != '"' && s[i] != '\'' {
			return "", false
		}
		text, next, ok := parseCSSString(s, i)
		if !ok {
			return "", false
		}
		b.WriteString(text)
		i = next
	}
	return filterGeneratedContent(b.String()), true
}

// parseCSSString decodes one quoted CSS string starting at s[start], returning
// the decoded text and the index just past the closing quote.
func parseCSSString(s string, start int) (string, int, bool) {
	quote := s[start]
	var b strings.Builder
	for i := start + 1; i < len(s); {
		c := s[i]
		if c == quote {
			return b.String(), i + 1, true
		}
		if c == '\n' {
			return "", 0, false
		}
		if c != '\\' {
			r, size := utf8.DecodeRuneInString(s[i:])
			b.WriteRune(r)
			i += size
			continue
		}
		i++
		if i >= len(s) {
			return "", 0, false
		}
		if s[i] == '\n' {
			// A backslash-newline is a line continuation.
			i++
			continue
		}
		if isHexDigit(s[i]) {
			v, n := 0, 0
			for i < len(s) && n < 6 && isHexDigit(s[i]) {
				d, _ := hexVal(s[i])
				v = v*16 + d
				i++
				n++
			}
			// One whitespace character after a hex escape is part of it.
			if i < len(s) && isCSSSpace(s[i]) {
				i++
			}
			if v == 0 || v > 0x10FFFF || (v >= 0xD800 && v <= 0xDFFF) {
				v = 0xFFFD
			}
			b.WriteRune(rune(v))
			continue
		}
		r, size := utf8.DecodeRuneInString(s[i:])
		b.WriteRune(r)
		i += size
	}
	return "", 0, false
}

// filterGeneratedContent removes private-use codepoints, which terminals
// render as missing glyphs. Content made only of icon-font codepoints becomes
// empty, so it keeps the empty-box behaviour instead of reserving a blank cell.
func filterGeneratedContent(s string) string {
	var b strings.Builder
	removed := false
	for _, r := range s {
		if isPrivateUseRune(r) {
			removed = true
			continue
		}
		b.WriteRune(r)
	}
	out := b.String()
	if removed && strings.TrimSpace(out) == "" {
		return ""
	}
	return out
}

func isPrivateUseRune(r rune) bool {
	return (r >= 0xE000 && r <= 0xF8FF) ||
		(r >= 0xF0000 && r <= 0xFFFFD) ||
		(r >= 0x100000 && r <= 0x10FFFD)
}

// gridJustifyKeyword normalizes a horizontal grid alignment keyword. The
// engine supports start, end, center and stretch; unknown values leave the
// item at its start edge.
func gridJustifyKeyword(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "start", "flex-start", "left":
		return "start"
	case "end", "flex-end", "right":
		return "end"
	case "center":
		return "center"
	case "stretch", "normal":
		return "stretch"
	}
	return ""
}

// gridAlignKeyword normalizes vertical item alignment for grid placement.
func gridAlignKeyword(v string) string {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "start", "flex-start", "top", "baseline":
		return "start"
	case "end", "flex-end", "bottom":
		return "end"
	case "center":
		return "center"
	case "stretch", "normal":
		return "stretch"
	}
	return ""
}

// BigTextScale is the kitty text scale for a style at the given zoom.
func BigTextScale(st *Style, zoom float64) int { return bigTextScale(st, zoom) }

// IsPrivateUseRune reports whether r is in a private-use block.
func IsPrivateUseRune(r rune) bool { return isPrivateUseRune(r) }

// ApplyDecl applies one declaration to a style.
func ApplyDecl(st *Style, prop, val string, parent *Style) { applyDecl(st, prop, val, parent) }

// ApplyDecls applies a declaration list with the cascade rules.
func ApplyDecls(st *Style, decls []Declaration, parent *Style, important bool, fontBase float64) {
	applyDecls(st, decls, parent, important, fontBase)
}

// CSSWidthPx converts terminal columns to CSS pixels at the current zoom.
func CSSWidthPx(cols int) int { return int(math.Round(float64(cols) * cellW)) }

// CSSHeightPx converts terminal rows to CSS pixels at the current zoom.
func CSSHeightPx(rows int) int { return int(math.Round(float64(rows) * cellH)) }
