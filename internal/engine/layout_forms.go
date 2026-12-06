package engine

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// Form controls use single-cell Unicode glyphs so a checkbox plus its label
// reads like a form rather than a run of ASCII brackets.
const (
	GlyphCheckboxOn  = "☑"
	GlyphCheckboxOff = "☐"
	GlyphRadioOn     = "◉"
	GlyphRadioOff    = "○"
)

func IsFormControl(n *Node) bool {
	if n == nil || n.Type != ElementNode {
		return false
	}
	switch n.Tag {
	case "input", "select", "textarea", "button":
		return true
	}
	return false
}

// IsDisabledControl reports a control that is disabled itself or belongs to a
// disabled fieldset.
func IsDisabledControl(n *Node) bool {
	if n == nil {
		return false
	}
	for p := n; p != nil; p = p.Parent {
		if p.Type != ElementNode {
			continue
		}
		if (p.Tag == "input" || p.Tag == "select" || p.Tag == "textarea" || p.Tag == "button" || p.Tag == "option") && p.HasAttr("disabled") {
			return true
		}
		if p.Tag == "fieldset" && p.HasAttr("disabled") {
			return true
		}
	}
	return false
}

// IsReadOnlyControl reports a text-like control that is not editable.
func IsReadOnlyControl(n *Node) bool {
	if n == nil {
		return false
	}
	if n.Tag == "textarea" {
		return n.HasAttr("readonly")
	}
	if n.Tag != "input" {
		return false
	}
	switch strings.ToLower(n.Attr("type")) {
	case "", "text", "search", "email", "url", "tel", "number", "password",
		"date", "datetime-local", "month", "week", "time", "color":
		return n.HasAttr("readonly")
	}
	return false
}

// MaxLength returns the maxlength limit in runes, or 0 when unrestricted.
func MaxLength(n *Node) int {
	if n == nil {
		return 0
	}
	limit, err := strconv.Atoi(strings.TrimSpace(n.Attr("maxlength")))
	if err != nil || limit < 0 {
		return 0
	}
	return limit
}

func (c *inlineCtx) addLabel(label string, st *Style, node *Node) {
	if label == "" {
		return
	}
	maxW := c.lineMaxW()
	if w := textwidth.StringWidth(label); w > maxW && maxW > 0 {
		label = textwidth.Truncate(label, maxW)
	}
	w := textwidth.StringWidth(label)
	if w < 1 {
		w = 1
	}
	c.addAtomicBox(inlineItem{
		kind: itemAtomic, w: w, h: 1, style: st, node: node,
		paint: func(x, y int) {
			c.l.addText(x, y, label, st, node)
		},
	})
}

// addLabelBox reserves the image's layout box and paints the alt label inside
// it, so a disabled or broken image keeps the space it would occupy.
func (c *inlineCtx) addLabelBox(alt string, st *Style, node *Node, w, h int) {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	labelW := w
	if w >= 2 && h >= 2 {
		labelW = MaxInt(1, w-2)
	}
	label := imageAltLabel(alt, labelW)
	dx, dy := imagePlaceholderOffset(w, h)
	c.addAtomicBox(inlineItem{
		kind: itemAtomic, w: w, h: h, style: st, node: node,
		paint: func(x, y int) {
			c.l.addImagePlaceholderBox(x, y, w, h, st, node)
			c.l.addText(x+dx, y+dy, label, st, node)
		},
	})
}

// formPalette keeps built-in pages on the default control palette even when a
// user theme is active.
func formPalette(n *Node) enginePalette {
	for p := n; p != nil; p = p.Parent {
		if strings.Contains(p.Attr("class"), "builtin-page") {
			return defaultEnginePalette
		}
	}
	return activePalette
}

func (c *inlineCtx) addForm(n *Node, st *Style) {
	if n.Tag == "textarea" {
		c.addTextarea(n, st)
		return
	}
	if n.Tag == "select" && n.HasAttr("multiple") {
		c.addMultiSelect(n, st)
		return
	}
	label := FormLabel(n)
	if label == "" {
		return
	}
	editable := IsTextInput(n)
	maxW := c.lineMaxW()
	if !editable && st.Width.Set && !st.Width.IsAuto() {
		// A fixed-width icon button must not overflow its slot just because
		// its text label is wider than the CSS width.
		if target := st.Width.ResolveH(maxW, st.FontSize); target > 0 && target < maxW {
			maxW = target
		}
	}
	if w := textwidth.StringWidth(label); w > maxW && maxW > 0 {
		if isActionControl(n) {
			// A clipped "But" or "Butto" is worse than a compact marker.
			if maxW >= 3 {
				label = uiGlyph("[·]", "[.]")
			} else {
				label = uiGlyph("·", ".")
			}
		} else {
			label = textwidth.Truncate(label, maxW)
		}
	}
	w := textwidth.StringWidth(label)
	if w < 1 {
		w = 1
	}
	// A text-like control stretches its widget to an explicit CSS width, or to
	// the width allocated by a flex row (used by the home search box).
	if editable {
		target := 0
		switch {
		case st.FlexGrow > 0:
			target = maxW
		case st.Width.Set && !st.Width.IsAuto():
			target = st.Width.ResolveH(maxW, st.FontSize)
		}
		if target > w {
			w = MinInt(target, maxW)
			if strings.HasSuffix(label, "]") {
				pad := w - textwidth.StringWidth(label)
				label = label[:len(label)-1] + strings.Repeat(" ", pad) + "]"
			}
		}
	}
	// A text field with an explicit CSS height gets a multi-row box, with its
	// text below a floating label instead of on the same row. Other controls
	// keep the compact one-row widget.
	h := 1
	if editable {
		h = formControlRows(st)
	}
	textY := 0
	if h > 1 {
		textY = h / 2
	}
	disabled := IsDisabledControl(n)
	readOnly := IsReadOnlyControl(n)
	c.addAtomicBox(inlineItem{
		kind: itemAtomic, w: w, h: h, style: st, node: n,
		paint: func(x, y int) {
			pal := formPalette(n)
			bg := pal.ControlBG
			fg := pal.ControlFG
			paintStyle := st
			cl := *st
			cl.Bold = true
			switch {
			case disabled:
				bg = pal.ControlDisabledBG
				fg = pal.ControlDisabledFG
			case readOnly:
				bg = pal.ControlReadOnlyBG
				fg = pal.ControlReadOnlyFG
			case n.InputFocused && IsRangeInput(n):
				bg = pal.ControlCheckedBG
				fg = pal.ControlCheckedFG
			case editable:
				if n.InputFocused {
					bg = pal.ControlCheckedBG
					fg = pal.ControlCheckedFG
				} else {
					bg = pal.ControlSelectedBG
					fg = pal.ControlSelectedFG
				}
			}
			if !disabled && !readOnly && strings.EqualFold(n.Attr("type"), "color") {
				if swatch, ok := ParseColor(InputValue(n), Color{}); ok && swatch.Set && swatch.A > 0 {
					bg = swatch
					fg = ReadableFG(pal.PageFG, bg)
					if n.InputFocused {
						cl.Bold = true
					}
				}
			}
			cl.Color = fg
			cl.Background = bg
			paintStyle = &cl
			c.l.addFill(x, y, w, h, bg)
			if h > 1 {
				// Make the whole box hit-testable; the text fragment alone
				// covers one row inside a tall field.
				c.l.frags = append(c.l.frags, Frag{
					Kind: FragText, X: x, Y: y, W: w, H: h, Style: st, Node: n,
				})
			}
			c.l.addText(x, y+textY, label, paintStyle, n)
			if col, ok := InputCursorOffset(n, label); ok {
				c.l.setInputCursor(x+2+col, y+textY)
			}
		},
	})
}

// formControlRows maps an explicit CSS height to terminal rows for a text-like
// input. Percentage heights need a definite containing block, so they keep the
// one-row widget. The cap bounds a page-controlled height.
func formControlRows(st *Style) int {
	const maxFormRows = 16
	if st == nil || !st.Height.Set || st.Height.U == UnitPercent {
		return 1
	}
	rows := st.Height.ResolveV(0, st.FontSize)
	if rows < 1 {
		return 1
	}
	if rows > maxFormRows {
		return maxFormRows
	}
	return rows
}

// addMultiSelect renders a <select multiple> as an always-visible list box.
// Every option occupies its own row and keeps the option node, so a click can
// toggle precisely that option rather than cycling the whole control.
func (c *inlineCtx) addMultiSelect(n *Node, st *Style) {
	opts := SelectOptions(n)
	if len(opts) == 0 {
		c.addLabel("[ multi-select ]", st, n)
		return
	}
	labels := make([]string, len(opts))
	boxW := 0
	for i, opt := range opts {
		mark := checkboxMark(false) + " "
		if opt.HasAttr("selected") {
			mark = checkboxMark(true) + " "
		}
		labels[i] = mark + OptionLabel(opt)
		if w := textwidth.StringWidth(labels[i]); w > boxW {
			boxW = w
		}
	}
	if c.maxW > 0 && boxW > c.maxW {
		boxW = c.maxW
	}
	if boxW < 10 {
		boxW = 10
		if c.maxW > 0 && boxW > c.maxW {
			boxW = c.maxW
		}
	}
	if boxW < 1 {
		boxW = 1
	}
	for i := range labels {
		labels[i] = textwidth.Truncate(labels[i], boxW)
	}
	c.addAtomicBox(inlineItem{
		kind: itemAtomic, w: boxW, h: len(opts), style: st, node: n,
		paint: func(x, y int) {
			pal := formPalette(n)
			for i, opt := range opts {
				bg := pal.ControlBG
				fg := pal.ControlFG
				rowStyle := st
				if opt.HasAttr("selected") {
					bg = pal.ControlSelectedBG
					cl := *st
					cl.Color = fg
					rowStyle = &cl
				}
				c.l.addFill(x, y+i, boxW, 1, bg)
				c.l.addText(x, y+i, labels[i], rowStyle, opt)
			}
		},
	})
}

// addTextarea renders a textarea as a multi-row editable widget. Its first row
// uses the same bracketed style as a text input; the extra rows make the
// control visibly taller than a single-line field.
func (c *inlineCtx) addTextarea(n *Node, st *Style) {
	label := FormLabel(n)
	if label == "" {
		return
	}
	boxW := textwidth.StringWidth(label)
	if c.maxW > 0 && boxW > c.maxW {
		boxW = c.maxW
	}
	if boxW < 8 {
		boxW = 8
	}
	rows, cursorRow, cursorCol, hasCursor := TextareaLayoutFor(n, boxW)
	editable := IsTextInput(n)
	c.addAtomicBox(inlineItem{
		kind: itemAtomic, w: boxW, h: len(rows), style: st, node: n,
		paint: func(x, y int) {
			pal := formPalette(n)
			bg := pal.ControlBG
			paintStyle := st
			if editable {
				cl := *st
				cl.Bold = true
				if n.InputFocused {
					bg = pal.ControlCheckedBG
					cl.Color = pal.ControlCheckedFG
				} else {
					bg = pal.ControlSelectedBG
					cl.Color = pal.ControlSelectedFG
				}
				cl.Background = bg
				paintStyle = &cl
			}
			for i, row := range rows {
				c.l.addFill(x, y+i, boxW, 1, bg)
				c.l.addText(x, y+i, row, paintStyle, n)
			}
			if hasCursor && n.InputFocused {
				c.l.setInputCursor(x+2+cursorCol, y+cursorRow)
			}
		},
	})
}

// TextareaLayoutFor formats the visible rows of a textarea and the focused
// caret cell within the box.
func TextareaLayoutFor(n *Node, boxW int) (rows []string, cursorRow, cursorCol int, hasCursor bool) {
	inner := boxW - 3
	if inner < 1 {
		inner = 1
	}
	lines, cursorRow, cursorCol, hasCursor := textareaLinesCursor(n, inner)
	h := textareaVisibleRows(n, len(lines))
	scroll := textareaScrollFor(n, cursorRow, hasCursor, len(lines), h)
	out := make([]string, h)
	for i := range out {
		line := ""
		if idx := scroll + i; idx >= 0 && idx < len(lines) {
			line = lines[idx]
		}
		out[i] = "[ " + textwidth.Pad(textwidth.Truncate(line, inner), inner) + "]"
	}
	cursorRow -= scroll
	if cursorRow < 0 || cursorRow >= h {
		hasCursor = false
	}
	if cursorCol >= inner {
		cursorCol = inner - 1
	}
	if cursorCol < 0 {
		cursorCol = 0
	}
	return out, cursorRow, cursorCol, hasCursor
}

// textareaVisibleRows is the height of a textarea widget: at least two rows,
// at most twelve, and never shorter than its rows attribute when set.
func textareaVisibleRows(n *Node, total int) int {
	h := total
	if rows := textareaRows(n); rows > h {
		h = rows
	}
	if h < 2 {
		h = 2
	}
	if h > 12 {
		h = 12
	}
	return h
}

// textareaScrollFor keeps the caret inside the visible textarea window and
// clamps a preserved scroll offset after an edit.
func textareaScrollFor(n *Node, cursorRow int, hasCursor bool, total, height int) int {
	maxScroll := total - height
	if maxScroll < 0 {
		maxScroll = 0
	}
	scroll := n.TextareaScroll
	if scroll < 0 {
		scroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	if hasCursor {
		if cursorRow < scroll {
			scroll = cursorRow
		}
		if cursorRow >= scroll+height {
			scroll = cursorRow - height + 1
		}
	}
	if scroll < 0 {
		scroll = 0
	}
	if scroll > maxScroll {
		scroll = maxScroll
	}
	n.TextareaScroll = scroll
	return scroll
}

// maxTextareaDisplayRows bounds one textarea scan before the visible window is
// sliced out. The edit path caps values far below this.
const maxTextareaDisplayRows = 4096

// maxTextareaScanRunes bounds the expanded text considered for a very wide
// widget or a script-set value far past the normal edit cap.
const maxTextareaScanRunes = 1 << 20

// textareaLines splits a textarea value into display rows, wrapping long lines
// to width. The scan is bounded so a large value stays cheap; the caller slices
// the visible window out of the result.
func textareaLines(n *Node, width int) []string {
	lines, _, _, _ := textareaLinesCursor(n, width)
	return lines
}

// textareaLinesCursor is textareaLines plus the caret's row and cell column.
func textareaLinesCursor(n *Node, width int) (out []string, cursorRow, cursorCol int, hasCursor bool) {
	txt := InputValue(n)
	cur := n.InputCursor
	hasCursor = n.InputFocused
	if txt == "" && !n.InputFocused {
		txt = n.Attr("placeholder")
		hasCursor = false
	}
	txt, cur = normalizeTextCursor(txt, cur)
	if width < 1 {
		width = 1
	}
	// Keep the scan bounded even for a script-set value far past the edit cap.
	scan := width*maxTextareaDisplayRows + maxTextareaDisplayRows
	if scan > maxTextareaScanRunes {
		scan = maxTextareaScanRunes
	}
	txt = textwidth.Truncate(txt, scan)
	if hasCursor {
		if cur > len(txt) {
			hasCursor = false
		} else {
			cur = len(ExpandTabs(txt[:cur]))
		}
	}
	txt = ExpandTabs(txt)
	var b strings.Builder
	w := 0
	row := 0
	found := false
	flush := func() {
		out = append(out, b.String())
		b.Reset()
		w = 0
		row = len(out)
	}
	for i, r := range txt {
		if len(out) >= maxTextareaDisplayRows {
			break
		}
		atCursor := hasCursor && !found && i == cur
		if atCursor {
			cursorRow, cursorCol = row, w
			found = true
		}
		if r == '\n' {
			flush()
			continue
		}
		rw := textwidth.RuneWidth(r)
		if rw == 0 {
			b.WriteRune(r)
			continue
		}
		if w+rw > width && w > 0 {
			flush()
			if atCursor {
				cursorRow, cursorCol = row, w
			}
		}
		b.WriteRune(r)
		w += rw
	}
	if len(out) < maxTextareaDisplayRows {
		out = append(out, b.String())
	}
	if hasCursor && !found {
		if cur <= len(txt) && row < len(out) {
			cursorRow, cursorCol = row, w
			found = true
		}
	}
	if len(out) == 0 {
		out = []string{""}
	}
	return out, cursorRow, cursorCol, hasCursor && found
}

// normalizeTextCursor normalises CRLF/CR newlines while keeping the caret at
// the same logical position.
func normalizeTextCursor(s string, cur int) (string, int) {
	if cur < 0 {
		cur = 0
	}
	if cur > len(s) {
		cur = len(s)
	}
	before := strings.ReplaceAll(strings.ReplaceAll(s[:cur], "\r\n", "\n"), "\r", "\n")
	full := strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	return full, len(before)
}

// textareaRows reads the HTML rows attribute, clamped to the supported range.
func textareaRows(n *Node) int {
	rows, err := strconv.Atoi(strings.TrimSpace(n.Attr("rows")))
	if err != nil || rows < 2 {
		return 0
	}
	if rows > 12 {
		rows = 12
	}
	return rows
}

// SelectOptions returns every option below a select, including those nested in
// optgroup elements.
func SelectOptions(n *Node) []*Node {
	if n == nil {
		return nil
	}
	return n.FindAll(func(x *Node) bool { return x.Tag == "option" })
}

// OptionLabel is the visible text of an option, falling back to its value.
func OptionLabel(opt *Node) string {
	if opt == nil {
		return ""
	}
	label := strings.TrimSpace(opt.TextContent())
	if label == "" {
		label = strings.TrimSpace(opt.Attr("value"))
	}
	return label
}

// OptionValue is the value submitted for an option. Options without a value
// use their visible text, matching HTML.
func OptionValue(opt *Node) string {
	if opt == nil {
		return ""
	}
	if v := opt.Attr("value"); v != "" {
		return v
	}
	return strings.TrimSpace(opt.TextContent())
}

// SelectedOptionValues returns the submitted values of a multi-select in
// document order.
func SelectedOptionValues(n *Node) []string {
	var values []string
	for _, opt := range SelectOptions(n) {
		if opt.HasAttr("selected") && !IsDisabledControl(opt) {
			values = append(values, OptionValue(opt))
		}
	}
	return values
}

// RangeParams resolves the min/max/step/value of a range input using the HTML
// defaults.
func RangeParams(n *Node) (min, max, step, value float64) {
	min, max, step, value = 0, 100, 1, 0
	if v, err := strconv.ParseFloat(strings.TrimSpace(n.Attr("min")), 64); err == nil {
		min = v
	}
	if v, err := strconv.ParseFloat(strings.TrimSpace(n.Attr("max")), 64); err == nil {
		max = v
	}
	if max < min {
		max = min
	}
	if v, err := strconv.ParseFloat(strings.TrimSpace(n.Attr("step")), 64); err == nil && v > 0 {
		step = v
	}
	value = min + (max-min)/2
	if n.ValueSet {
		if v, err := strconv.ParseFloat(strings.TrimSpace(n.Value), 64); err == nil {
			value = v
		}
	} else if v, err := strconv.ParseFloat(strings.TrimSpace(n.Attr("value")), 64); err == nil {
		value = v
	}
	if value < min {
		value = min
	}
	if value > max {
		value = max
	}
	return min, max, step, value
}

func FormatRangeNumber(v float64) string {
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func rangeValueString(n *Node) string {
	_, _, _, value := RangeParams(n)
	return FormatRangeNumber(value)
}

// rangeLabel draws a compact slider with the current value.
func rangeLabel(n *Node) string {
	min, max, _, value := RangeParams(n)
	const barW = 16
	pos := 0
	if max > min {
		pos = int(math.Round((value - min) / (max - min) * float64(barW-1)))
	}
	if pos < 0 {
		pos = 0
	}
	if pos >= barW {
		pos = barW - 1
	}
	var bar strings.Builder
	fill, empty := uiGlyph("█", "#"), uiGlyph("░", "-")
	for i := 0; i < barW; i++ {
		if i <= pos {
			bar.WriteString(fill)
		} else {
			bar.WriteString(empty)
		}
	}
	return "[ - " + bar.String() + " " + rangeValueString(n) + " + ]"
}

// InputValue returns the current editable value of a form control.
func InputValue(n *Node) string {
	if n == nil {
		return ""
	}
	if n.ValueSet {
		return n.Value
	}
	if n.Tag == "option" {
		return OptionValue(n)
	}
	if n.Tag == "select" {
		var first string
		for _, opt := range SelectOptions(n) {
			if IsDisabledControl(opt) {
				continue
			}
			val := OptionValue(opt)
			if first == "" {
				first = val
			}
			if opt.HasAttr("selected") {
				return val
			}
		}
		return first
	}
	if n.Tag == "textarea" {
		return strings.TrimSpace(n.TextContent())
	}
	if n.Tag == "input" {
		switch strings.ToLower(n.Attr("type")) {
		case "range":
			return rangeValueString(n)
		case "color":
			if v := n.Attr("value"); v != "" {
				return v
			}
			return "#000000"
		}
	}
	return n.Attr("value")
}

// inputDisplayCells is the widest text window shown inside a focused input.
const inputDisplayCells = 40

// inputTextDisplay returns the text shown inside a text-like input and the
// cell column of the caret within that text. A focused value scrolls so the
// caret stays visible; unfocused values simply truncate at the right edge.
func inputTextDisplay(n *Node, typ string) (string, int, bool) {
	display, _, cursorCol, hasCursor := inputTextWindow(n, typ)
	return display, cursorCol, hasCursor
}

// inputTextWindow is inputTextDisplay with the rune index where the visible
// value starts, so a click can be mapped back into the value.
func inputTextWindow(n *Node, typ string) (display string, start, cursorCol int, hasCursor bool) {
	val := InputValue(n)
	passwordMask := uiGlyph("•", "*")
	if !n.InputFocused {
		if val == "" {
			val = n.Attr("placeholder")
		}
		if typ == "password" {
			val = strings.Repeat(passwordMask, utf8.RuneCountInString(val))
		}
		if val == "" {
			val = strings.Repeat(" ", 10)
		}
		if w := textwidth.StringWidth(val); w > inputDisplayCells {
			val = textwidth.Truncate(val, inputDisplayCells)
		}
		return val, 0, 0, false
	}
	cur := n.InputCursor
	if cur < 0 {
		cur = 0
	}
	if cur > len(val) {
		cur = len(val)
	}
	if typ == "password" {
		before := utf8.RuneCountInString(val[:cur])
		val = strings.Repeat(passwordMask, utf8.RuneCountInString(val))
		cur = len(strings.Repeat(passwordMask, before))
	}
	runes := []rune(val)
	curRune := utf8.RuneCountInString(val[:cur])
	if curRune > len(runes) {
		curRune = len(runes)
	}
	// Leave one cell for the caret itself and one for a leading ellipsis.
	limit := inputDisplayCells - 1
	start = curRune
	used := 0
	for start > 0 {
		rw := textwidth.RuneWidth(runes[start-1])
		if used+rw > limit {
			break
		}
		used += rw
		start--
	}
	used = 0
	for i := start; i < curRune; i++ {
		used += textwidth.RuneWidth(runes[i])
	}
	end := curRune
	for end < len(runes) {
		rw := textwidth.RuneWidth(runes[end])
		if used+rw > limit {
			break
		}
		used += rw
		end++
	}
	display = string(runes[start:end])
	cursorCol = textwidth.StringWidth(string(runes[start:curRune]))
	if start > 0 {
		display = "…" + display
		cursorCol++
	}
	return display, start, cursorCol, true
}

// inputClickOffset maps a click at one content cell of an input to a byte
// offset in its value, using the same visible window as inputTextDisplay.
func inputClickOffset(n *Node, typ string, rel int) int {
	if !n.InputFocused && InputValue(n) == "" {
		return 0 // placeholder only
	}
	display, start, _, hasCursor := inputTextWindow(n, typ)
	runes := []rune(display)
	prefix := 0
	if hasCursor && start > 0 {
		prefix = 1
	}
	idx, cell := 0, 0
	for idx < len(runes) {
		rw := textwidth.RuneWidth(runes[idx])
		if rw == 0 {
			idx++
			continue
		}
		if cell >= rel || cell+rw > rel {
			break
		}
		cell += rw
		idx++
	}
	if idx < prefix {
		idx = prefix
	}
	value := []rune(InputValue(n))
	valueIdx := start + idx - prefix
	if valueIdx < 0 {
		valueIdx = 0
	}
	if valueIdx > len(value) {
		valueIdx = len(value)
	}
	return len(string(value[:valueIdx]))
}

// textareaClickOffset maps a click in a visible textarea row and content cell
// to a byte offset in its value.
func textareaClickOffset(n *Node, width, row, col int) int {
	txt := InputValue(n)
	if txt == "" && !n.InputFocused {
		return 0 // placeholder only
	}
	txt, _ = normalizeTextCursor(txt, 0)
	line, cell := 0, 0
	for i, r := range txt {
		switch r {
		case '\n':
			if line == row {
				return i
			}
			line++
			cell = 0
			continue
		case '\t':
			spaces := 4 - cell%4
			for k := 0; k < spaces; k++ {
				if cell+1 > width && cell > 0 {
					line++
					cell = 0
				}
				if line == row && cell >= col {
					return i
				}
				cell++
			}
			continue
		}
		rw := textwidth.RuneWidth(r)
		if rw == 0 {
			continue
		}
		if cell+rw > width && cell > 0 {
			line++
			cell = 0
		}
		if line == row && cell >= col {
			return i
		}
		cell += rw
	}
	return len(txt)
}

// formClickOffset maps a document-cell click to a caret byte offset for a text
// input or textarea.
func formClickOffset(layout *Layout, n *Node, x, docY int) (int, bool) {
	if layout == nil || n == nil || !IsTextInput(n) {
		return 0, false
	}
	var frags []*Frag
	for i := range layout.Frags {
		f := &layout.Frags[i]
		if f.Kind == FragText && f.Node == n {
			frags = append(frags, f)
		}
	}
	if len(frags) == 0 {
		return 0, false
	}
	if n.Tag == "textarea" {
		baseY := frags[0].Y
		for _, f := range frags[1:] {
			if f.Y < baseY {
				baseY = f.Y
			}
		}
		var target *Frag
		for _, f := range frags {
			if f.Y == docY {
				target = f
				break
			}
		}
		if target == nil {
			return 0, false
		}
		if x < target.X || x >= target.X+target.W {
			return 0, false
		}
		row := docY - baseY
		if row < 0 {
			return 0, false
		}
		row += n.TextareaScroll
		inner := target.W - 3
		if inner < 1 {
			inner = 1
		}
		rel := x - (target.X + 2)
		if rel < 0 {
			rel = 0
		}
		return textareaClickOffset(n, inner, row, rel), true
	}
	var target *Frag
	for _, f := range frags {
		if docY >= f.Y && docY < f.Y+f.H {
			target = f
			break
		}
	}
	if target == nil {
		return 0, false
	}
	if x < target.X || x >= target.X+target.W {
		return 0, false
	}
	rel := x - (target.X + 2)
	if rel < 0 {
		rel = 0
	}
	return inputClickOffset(n, strings.ToLower(n.Attr("type")), rel), true
}

// InputCursorOffset returns the caret column within a formatted input label.
func InputCursorOffset(n *Node, label string) (int, bool) {
	if n == nil || n.Tag != "input" || !n.InputFocused {
		return 0, false
	}
	typ := strings.ToLower(n.Attr("type"))
	switch typ {
	case "hidden", "checkbox", "radio", "submit", "button", "reset", "file", "image", "range":
		return 0, false
	}
	_, col, ok := inputTextDisplay(n, typ)
	if !ok {
		return 0, false
	}
	if max := textwidth.StringWidth(label) - 4; col > max {
		col = max
	}
	if col < 0 {
		col = 0
	}
	return col, true
}

func FormLabel(n *Node) string {
	switch n.Tag {
	case "input":
		typ := strings.ToLower(n.Attr("type"))
		val := InputValue(n)
		switch typ {
		case "hidden":
			return ""
		case "checkbox":
			if n.HasAttr("checked") {
				return checkboxMark(true)
			}
			return checkboxMark(false)
		case "radio":
			if n.HasAttr("checked") {
				return radioMark(true)
			}
			return radioMark(false)
		case "submit", "button", "reset":
			if val == "" {
				switch typ {
				case "reset":
					val = "Reset"
				case "button":
					val = "Button"
				default:
					val = "Submit"
				}
			}
			return "[ " + val + " ]"
		case "file":
			if n.FileName != "" {
				return "[ " + n.FileName + " ]"
			}
			return "[ Choose File ]"
		case "image":
			return "[ image button ]"
		case "range":
			return rangeLabel(n)
		case "password":
			display, _, _ := inputTextDisplay(n, typ)
			minW := 16
			if w := textwidth.StringWidth(display); w < minW {
				display += strings.Repeat(" ", minW-w)
			}
			return "[ " + display + " ]"
		default:
			display, _, _ := inputTextDisplay(n, typ)
			minW := 16
			if typ == "search" {
				minW = 30
			}
			if w := textwidth.StringWidth(display); w < minW {
				display += strings.Repeat(" ", minW-w)
			}
			return "[ " + display + " ]"
		}
	case "select":
		var chosen string
		for _, opt := range SelectOptions(n) {
			if IsDisabledControl(opt) {
				continue
			}
			if chosen == "" {
				chosen = strings.TrimSpace(opt.TextContent())
			}
			if opt.HasAttr("selected") {
				chosen = strings.TrimSpace(opt.TextContent())
				break
			}
		}
		if chosen == "" {
			chosen = "select"
		}
		return "[ " + chosen + " " + uiGlyph("▾", "v") + " ]"
	case "textarea":
		txt := textwidth.Truncate(InputValue(n), 80)
		if txt == "" && !n.InputFocused {
			txt = n.Attr("placeholder")
		}
		if i := strings.IndexByte(txt, '\n'); i >= 0 {
			txt = txt[:i]
		}
		if txt == "" {
			txt = strings.Repeat(" ", 10)
		}
		if w := textwidth.StringWidth(txt); w < 30 {
			txt += strings.Repeat(" ", 30-w)
		}
		if w := textwidth.StringWidth(txt); w > 40 {
			txt = textwidth.Truncate(txt, 40)
		}
		return "[ " + txt + " ]"
	case "button":
		txt := strings.TrimSpace(VisibleText(n))
		if txt == "" {
			switch strings.ToLower(strings.TrimSpace(n.Attr("type"))) {
			case "reset":
				txt = "Reset"
			case "button":
				txt = "Button"
			default:
				txt = "Submit"
			}
		}
		return "[ " + txt + " ]"
	}
	return ""
}

// isActionControl reports a button or an action input, which use the compact
// marker when the full label does not fit.
func isActionControl(n *Node) bool {
	if n == nil || n.Type != ElementNode {
		return false
	}
	if n.Tag == "button" {
		return true
	}
	if n.Tag != "input" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(n.Attr("type"))) {
	case "submit", "button", "reset":
		return true
	}
	return false
}

// IsTextInput is used by form layout.
func IsTextInput(n *Node) bool {
	if n == nil || n.Type != ElementNode || IsDisabledControl(n) || IsReadOnlyControl(n) {
		return false
	}
	if n.Tag == "textarea" {
		return true
	}
	if n.Tag != "input" {
		return false
	}
	switch strings.ToLower(n.Attr("type")) {
	case "", "text", "search", "email", "url", "tel", "number", "password",
		"date", "datetime-local", "month", "week", "time", "color":
		return true
	}
	return false
}

// IsRangeInput is used by form layout.
func IsRangeInput(n *Node) bool {
	return n != nil && n.Type == ElementNode && n.Tag == "input" &&
		strings.EqualFold(strings.TrimSpace(n.Attr("type")), "range") &&
		!IsDisabledControl(n)
}

func NearestForm(n *Node) *Node {
	for p := n; p != nil; p = p.Parent {
		if p.Tag == "form" {
			return p
		}
	}
	return nil
}

func IsFileInput(n *Node) bool {
	if n == nil || n.Type != ElementNode || n.Tag != "input" || IsDisabledControl(n) {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(n.Attr("type")), "file")
}
