package engine

import (
	"math"
	"strconv"
)

// Rule direction bits used to pick a box-drawing junction glyph.
const (
	ruleUp = 1 << iota
	ruleDown
	ruleLeft
	ruleRight
)

// ruleGlyph returns the light box-drawing glyph for a junction mask.
func ruleGlyph(mask int) rune {
	if NoUnicode() {
		switch mask {
		case ruleUp | ruleDown:
			return '|'
		case ruleLeft | ruleRight:
			return '-'
		case ruleUp, ruleDown:
			return '|'
		case ruleLeft, ruleRight:
			return '-'
		default:
			return '+'
		}
	}
	switch mask {
	case ruleUp | ruleDown | ruleLeft | ruleRight:
		return '┼'
	case ruleUp | ruleLeft | ruleRight:
		return '┴'
	case ruleDown | ruleLeft | ruleRight:
		return '┬'
	case ruleUp | ruleDown | ruleRight:
		return '├'
	case ruleUp | ruleDown | ruleLeft:
		return '┤'
	case ruleDown | ruleRight:
		return '┌'
	case ruleDown | ruleLeft:
		return '┐'
	case ruleUp | ruleRight:
		return '└'
	case ruleUp | ruleLeft:
		return '┘'
	case ruleUp | ruleDown:
		return '│'
	case ruleLeft | ruleRight:
		return '─'
	case ruleUp, ruleDown:
		return '│'
	case ruleLeft, ruleRight:
		return '─'
	default:
		return '─'
	}
}

// ruleMask returns the directions a box-drawing glyph connects. Single-line
// glyphs expand to their full axis so a later rule can merge them into a
// junction.
func ruleMask(r rune) uint8 {
	switch r {
	case '|':
		return ruleUp | ruleDown
	case '-':
		return ruleLeft | ruleRight
	case '+':
		return ruleUp | ruleDown | ruleLeft | ruleRight
	case '│':
		return ruleUp | ruleDown
	case '─':
		return ruleLeft | ruleRight
	case '┌':
		return ruleDown | ruleRight
	case '┐':
		return ruleDown | ruleLeft
	case '└':
		return ruleUp | ruleRight
	case '┘':
		return ruleUp | ruleLeft
	case '├':
		return ruleUp | ruleDown | ruleRight
	case '┤':
		return ruleUp | ruleDown | ruleLeft
	case '┬':
		return ruleDown | ruleLeft | ruleRight
	case '┴':
		return ruleUp | ruleLeft | ruleRight
	case '┼':
		return ruleUp | ruleDown | ruleLeft | ruleRight
	}
	return 0
}

// table lays out a display:table subtree with a collapsed one-cell grid drawn
// as box-drawing rules. growColumns adds extra cells to columns in proportion
// to their remaining max-content slack, so a wide data column grows more than a
// short label one.
func growColumns(cols, caps []int, extra int) {
	if extra <= 0 || len(cols) == 0 {
		return
	}
	weights := make([]int, len(cols))
	sum := 0
	for i := range cols {
		slack := caps[i] - cols[i]
		if slack < 0 {
			slack = 0
		}
		weights[i] = slack
		sum += slack
	}
	assigned := 0
	for i, w := range weights {
		add := extra / len(cols)
		if sum > 0 {
			add = extra * w / sum
		}
		if i == len(weights)-1 {
			add = extra - assigned
		}
		cols[i] += add
		assigned += add
	}
}

// distributeSpan raises the columns of a spanning cell so their total reaches
// target, splitting the deficit in proportion to their current widths.
func distributeSpan(cols []int, col, span, target int) {
	if span < 1 || col < 0 || col >= len(cols) {
		return
	}
	end := col + span
	if end > len(cols) {
		end = len(cols)
	}
	sum := 0
	for i := col; i < end; i++ {
		sum += cols[i]
	}
	if sum >= target {
		return
	}
	deficit := target - sum
	weights := append([]int(nil), cols[col:end]...)
	assigned := 0
	for i, w := range weights {
		add := 0
		if sum > 0 {
			add = deficit * w / sum
		} else {
			add = deficit / len(weights)
		}
		if i == len(weights)-1 {
			add = deficit - assigned
		}
		cols[col+i] += add
		assigned += add
	}
}

func (l *Layouter) table(n *Node, x, y, availW int) int {
	if l.outOfTime() {
		return 0
	}
	for _, c := range layoutChildren(n) {
		if c.Type == ElementNode && c.Style != nil && c.Style.Float != "" {
			return l.flow(n, x, y, availW)
		}
	}
	if l.truncated || l.overRowLimit(y) {
		l.truncated = true
		return 0
	}
	st := n.Style
	if st == nil {
		return 0
	}
	startY := y
	if cap := childByTag(n, "caption"); cap != nil {
		y += l.block(cap, x, y, availW)
	}
	type cell struct {
		node    *Node
		col     int
		span    int
		rowSpan int
	}
	type row struct {
		cells []cell
		group int
	}
	type placedCell struct {
		node       *Node
		start, end int
		content    int
		bg         int
		h          int
		pos        int
		span       int
		y          int
	}
	var rows []row
	type spanRange struct {
		start, end int
		col, span  int
		group      int
	}
	var activeSpans []spanRange
	nextGroup := 1
	var collect func(*Node, int)
	collect = func(parent *Node, group int) {
		for _, c := range parent.Children {
			if c.Type != ElementNode || c.Style == nil || c.Style.Display == "none" {
				continue
			}
			if isOutOfFlow(c.Style) {
				l.deferAbsolute(c, x, y)
				continue
			}
			if c.Tag == "thead" || c.Tag == "tbody" || c.Tag == "tfoot" {
				nextGroup++
				collect(c, nextGroup)
				continue
			}
			if c.Tag == "tr" {
				r := row{group: group}
				ri := len(rows)
				occupied := make(map[int]bool)
				kept := activeSpans[:0]
				for _, sp := range activeSpans {
					if sp.end <= ri || sp.group != group {
						continue
					}
					kept = append(kept, sp)
					for k := 0; k < sp.span; k++ {
						occupied[sp.col+k] = true
					}
				}
				activeSpans = kept
				col := 0
				for _, cc := range c.Children {
					if cc.Type != ElementNode || cc.Style == nil || cc.Style.Display == "none" {
						continue
					}
					if cc.Tag == "td" || cc.Tag == "th" || cc.Style.Display == "table-cell" {
						span := 1
						if v := cc.Attr("colspan"); v != "" {
							if num, err := strconv.Atoi(v); err == nil && num > 0 {
								span = num
								if span > 20 {
									span = 20
								}
							}
						}
						rowSpan := 1
						if v := cc.Attr("rowspan"); v != "" {
							if num, err := strconv.Atoi(v); err == nil && num > 1 {
								rowSpan = num
								if rowSpan > 1000 {
									rowSpan = 1000
								}
							}
						}
						for {
							free := true
							for k := 0; k < span; k++ {
								if occupied[col+k] {
									free = false
									col++
									break
								}
							}
							if free {
								break
							}
						}
						for k := 0; k < span; k++ {
							occupied[col+k] = true
						}
						r.cells = append(r.cells, cell{node: cc, col: col, span: span, rowSpan: rowSpan})
						if rowSpan > 1 {
							activeSpans = append(activeSpans, spanRange{
								start: ri, end: ri + rowSpan, col: col, span: span, group: group,
							})
						}
						col += span
					}
				}
				rows = append(rows, r)
				continue
			}
			if c.Tag == "table" {
				continue
			}
			collect(c, group)
		}
	}
	collect(n, 0)
	ncols := 0
	for _, r := range rows {
		for _, c := range r.cells {
			if c.col+c.span > ncols {
				ncols = c.col + c.span
			}
		}
	}
	if ncols == 0 || len(rows) == 0 {
		// Fall back to normal block flow for empty tables.
		return l.flow(n, x, y, availW)
	}
	// A rowspan may not cross a row group. Cap each span to the group that
	// contains its starting row, then map every covered row/column to the one
	// cell that owns it. Border selection and vertical alignment both read
	// this grid.
	groupEnds := make([]int, len(rows))
	for i := 0; i < len(rows); {
		j := i + 1
		for j < len(rows) && rows[j].group == rows[i].group {
			j++
		}
		for k := i; k < j; k++ {
			groupEnds[k] = j
		}
		i = j
	}
	grid := make([][]*cell, len(rows))
	for i := range grid {
		grid[i] = make([]*cell, ncols)
	}
	for ri := range rows {
		for ci := range rows[ri].cells {
			c := &rows[ri].cells[ci]
			end := ri + c.rowSpan
			if end > groupEnds[ri] {
				end = groupEnds[ri]
			}
			if end <= ri {
				end = ri + 1
			}
			c.rowSpan = end - ri
			for rr := ri; rr < end; rr++ {
				for cc := c.col; cc < c.col+c.span && cc < ncols; cc++ {
					grid[rr][cc] = c
				}
			}
		}
	}
	cellAt := func(ri, col int) *cell {
		if ri < 0 || ri >= len(rows) || col < 0 || col >= ncols {
			return nil
		}
		return grid[ri][col]
	}
	visible := func(st *Style, side int) bool {
		return st != nil && usedBorderH(st, side, l.Width) > 0
	}
	sideColor := func(st *Style, side int) Color {
		if visible(st, side) {
			return st.BorderColor
		}
		return Color{}
	}
	cellColor := func(ri, col, side int) Color {
		c := cellAt(ri, col)
		if c == nil {
			return Color{}
		}
		return sideColor(c.node.Style, side)
	}
	tableColor := func(side int) Color { return sideColor(st, side) }
	// Table borders are drawn as shared boundary cells, so a cell's own border
	// widths must not also inflate its column's content width.
	measureCell := func(cn *Node) (int, int) {
		if cn == nil || cn.Style == nil {
			return l.measure(cn)
		}
		orig := cn.Style
		cs := *orig
		cs.Border = [4]Length{}
		cn.Style = &cs
		maxW, minW := l.measure(cn)
		cn.Style = orig
		return maxW, minW
	}
	rowOrder := make([]int, 0, len(rows))
	for ri := range rows {
		if len(rows[ri].cells) != 0 {
			rowOrder = append(rowOrder, ri)
		}
	}
	rowVerts := make([][]Color, len(rows))
	vUsed := make([]bool, ncols+1)
	for _, ri := range rowOrder {
		v := make([]Color, ncols+1)
		for b := 0; b <= ncols; b++ {
			switch {
			case b == 0:
				if c := tableColor(3); c.Set {
					v[b] = c
				} else {
					v[b] = cellColor(ri, 0, 3)
				}
			case b == ncols:
				if c := tableColor(1); c.Set {
					v[b] = c
				} else {
					v[b] = cellColor(ri, ncols-1, 1)
				}
			default:
				left := cellAt(ri, b-1)
				right := cellAt(ri, b)
				if left != nil && left.col+left.span > b {
					continue
				}
				if left != nil {
					if c := sideColor(left.node.Style, 1); c.Set {
						v[b] = c
						continue
					}
				}
				if right != nil {
					v[b] = sideColor(right.node.Style, 3)
				}
			}
		}
		rowVerts[ri] = v
		for b := 0; b <= ncols; b++ {
			if v[b].Set {
				vUsed[b] = true
			}
		}
	}
	vCells := 0
	for _, u := range vUsed {
		if u {
			vCells++
		}
	}
	type horizRule struct {
		colors []Color
		used   bool
	}
	hColor := func(k, col int) Color {
		above, below := -1, -1
		if k > 0 {
			above = rowOrder[k-1]
		}
		if k < len(rowOrder) {
			below = rowOrder[k]
		}
		if above >= 0 && below >= 0 {
			if ac, bc := cellAt(above, col), cellAt(below, col); ac != nil && ac == bc {
				return Color{}
			}
		}
		switch {
		case k == 0:
			if c := tableColor(0); c.Set {
				return c
			}
			return cellColor(below, col, 0)
		case k == len(rowOrder):
			if c := cellColor(above, col, 2); c.Set {
				return c
			}
			return tableColor(2)
		default:
			if c := cellColor(above, col, 2); c.Set {
				return c
			}
			return cellColor(below, col, 0)
		}
	}
	hb := make([]horizRule, len(rowOrder)+1)
	for k := range hb {
		colors := make([]Color, ncols)
		used := false
		for c := 0; c < ncols; c++ {
			colors[c] = hColor(k, c)
			if colors[c].Set {
				used = true
			}
		}
		hb[k] = horizRule{colors: colors, used: used}
	}
	colMin := make([]int, ncols)
	colW := make([]int, ncols)
	colPct := make([]float64, ncols)
	hasPct := false
	type spanCell struct {
		col, span int
		pref, min int
	}
	var spans []spanCell
	for _, r := range rows {
		for _, c := range r.cells {
			if c.col >= ncols {
				continue
			}
			pref, min := measureCell(c.node)
			if c.span == 1 {
				if pref > colW[c.col] {
					colW[c.col] = pref
				}
				if min > colMin[c.col] {
					colMin[c.col] = min
				}
			} else {
				spans = append(spans, spanCell{col: c.col, span: c.span, pref: pref, min: min})
			}
			// Legacy table cells carry width hints. They size the column, not
			// the cell's content box, so percentage/fixed widths must be folded
			// into the column targets below.
			if st := c.node.Style; c.span == 1 && st != nil && st.Width.Set && !st.Width.IsAuto() {
				if st.Width.U == UnitPercent {
					hasPct = true
					for k := 0; k < c.span && c.col+k < ncols; k++ {
						if st.Width.V > colPct[c.col+k] {
							colPct[c.col+k] = st.Width.V
						}
					}
				} else {
					w := st.Width.ResolveH(availW, st.FontSize)
					per := (w + c.span - 1) / c.span
					for k := 0; k < c.span && c.col+k < ncols; k++ {
						if per > colW[c.col+k] {
							colW[c.col+k] = per
						}
						if per > colMin[c.col+k] {
							colMin[c.col+k] = per
						}
					}
				}
			}
		}
	}
	// A spanning cell constrains the sum of its columns, not each column
	// individually. Distribute any deficit in proportion to the existing
	// non-spanning widths so one wide colspan row cannot force every column to
	// an equal, oversized share.
	for _, sc := range spans {
		distributeSpan(colMin, sc.col, sc.span, sc.min)
		distributeSpan(colW, sc.col, sc.span, sc.pref)
	}
	for i := range colW {
		if colMin[i] < 1 {
			colMin[i] = 1
		}
		if colW[i] < colMin[i] {
			colW[i] = colMin[i]
		}
		if colW[i] < 3 {
			colW[i] = 3
		}
	}
	// The block layout already resolved a declared table width (percentage,
	// fixed or calc) against the containing block and passed the result as
	// availW. Resolving it again here halved percentage widths a second time
	// (`width:50%` used 25% of the container). hasWidth only decides whether
	// the columns expand back to the declared target.
	tableTarget := availW
	hasWidth := st.Width.Set && !st.Width.IsAuto()
	// Percentage columns resolve against the table width, so a table using
	// them fills the available width and lets the auto columns take the rest.
	if hasPct {
		caps := append([]int(nil), colW...)
		inner := tableTarget - vCells
		if inner < 1 {
			inner = 1
		}
		// Auto columns keep their min-content width first; percentage columns
		// then share what remains, normalised when their declared percentages
		// add up to more than 100%.
		autoSum, pctSum := 0, 0
		for i := 0; i < ncols; i++ {
			if colPct[i] > 0 {
				pctSum += int(math.Round(colPct[i]))
			} else {
				autoSum += colMin[i]
			}
		}
		remaining := inner - autoSum
		if remaining < 1 {
			remaining = 1
		}
		for i := 0; i < ncols; i++ {
			if colPct[i] > 0 {
				w := 1
				if pctSum > 0 {
					w = int(math.Round(float64(remaining) * colPct[i] / float64(pctSum)))
				}
				if w < colMin[i] {
					w = colMin[i]
				}
				if w < 1 {
					w = 1
				}
				colW[i] = w
			} else {
				colW[i] = colMin[i]
				if colW[i] < 1 {
					colW[i] = 1
				}
			}
		}
		// Absorb integer rounding so the table uses exactly the target width.
		assigned := 0
		for _, w := range colW {
			assigned += w
		}
		for assigned > inner {
			widest := 0
			for i := range colW {
				if colW[i] > colW[widest] {
					widest = i
				}
			}
			if colW[widest] <= 1 {
				break
			}
			colW[widest]--
			assigned--
		}
		if assigned < inner {
			growColumns(colW, caps, inner-assigned)
		}
		// The percentage layout now becomes the minimum, so the shrink pass
		// below cannot replace it with unnormalised min-content widths.
		copy(colMin, colW)
	}
	total := vCells
	for _, w := range colW {
		total += w
	}
	if total > tableTarget {
		avail := tableTarget - vCells
		if avail < 1 {
			avail = 1
		}
		sum := 0
		minSum := 0
		for i := range colW {
			sum += colW[i]
			minSum += colMin[i]
		}
		switch {
		case minSum >= avail:
			// Even the min-content widths do not fit (common in nested navbox
			// tables). Scale columns down proportionally instead of letting the
			// table overflow the page.
			assigned := 0
			for i := range colW {
				w := 0
				if minSum > 0 {
					w = avail * colMin[i] / minSum
				}
				if w < 1 {
					w = 1
				}
				colW[i] = w
				assigned += w
			}
			for assigned > avail {
				widest := 0
				for i := range colW {
					if colW[i] > colW[widest] {
						widest = i
					}
				}
				if colW[widest] <= 1 {
					break
				}
				colW[widest]--
				assigned--
			}
			for i := 0; assigned < avail; i = (i + 1) % len(colW) {
				colW[i]++
				assigned++
			}
		case sum > avail:
			budget := avail - minSum
			slackSum := sum - minSum
			caps := append([]int(nil), colW...)
			assigned := 0
			for i := range colW {
				slack := caps[i] - colMin[i]
				add := 0
				if slackSum > 0 {
					add = budget * slack / slackSum
				}
				if add > slack {
					add = slack
				}
				colW[i] = colMin[i] + add
				assigned += colW[i]
			}
			for leftover := avail - assigned; leftover > 0; leftover-- {
				grew := false
				for i := range colW {
					if colW[i] < caps[i] {
						colW[i]++
						grew = true
						break
					}
				}
				if !grew {
					break
				}
			}
		}
		total = vCells
		for _, w := range colW {
			total += w
		}
	}
	// A declared width (notably width:100%) also expands a narrower table.
	if hasWidth || hasPct {
		avail := tableTarget - vCells
		if avail < 1 {
			avail = 1
		}
		sum := 0
		for _, w := range colW {
			sum += w
		}
		if sum < avail {
			extra := avail - sum
			weights := append([]int(nil), colW...)
			assigned := 0
			for i, w := range weights {
				add := 0
				if sum > 0 {
					add = extra * w / sum
				} else {
					add = extra / len(weights)
				}
				if i == len(weights)-1 {
					add = extra - assigned
				}
				colW[i] += add
				assigned += add
			}
		}
	}
	tableW := vCells
	for _, w := range colW {
		tableW += w
	}
	// Legacy <center> maps to an inherited text-align; a narrow table is
	// centered (or right-aligned) inside its containing block.
	if tableW < availW {
		switch st.TextAlign {
		case "center":
			x += (availW - tableW) / 2
		case "right":
			x += availW - tableW
		}
	}
	colX := make([]int, ncols)
	boundaryX := make([]int, ncols+1)
	for i := range boundaryX {
		boundaryX[i] = -1
	}
	cursor := x
	for b := 0; b <= ncols; b++ {
		if vUsed[b] {
			boundaryX[b] = cursor
			cursor++
		}
		if b < ncols {
			colX[b] = cursor
			cursor += colW[b]
		}
	}
	tableW = cursor - x
	if tableW < 0 {
		tableW = 0
	}
	if tableW > maxLayoutSpan {
		tableW = maxLayoutSpan
	}
	glyphs := make([]rune, tableW)
	colors := make([]Color, tableW)
	drawRule := func(k int, above, below []Color, ruleY int) {
		clear(glyphs)
		clear(colors)
		hr := hb[k]
		for c := 0; c < ncols; c++ {
			if !hr.colors[c].Set {
				continue
			}
			start := colX[c] - x
			for p := start; p < start+colW[c] && p < tableW; p++ {
				glyphs[p] = uiRune('─', '-')
				colors[p] = hr.colors[c]
			}
		}
		for b := 0; b <= ncols; b++ {
			if !vUsed[b] {
				continue
			}
			p := boundaryX[b] - x
			if p < 0 || p >= tableW {
				continue
			}
			mask := 0
			var upC, downC, leftC, rightC Color
			if above != nil && above[b].Set {
				upC = above[b]
				mask |= ruleUp
			}
			if below != nil && below[b].Set {
				downC = below[b]
				mask |= ruleDown
			}
			if b > 0 && hr.colors[b-1].Set {
				leftC = hr.colors[b-1]
				mask |= ruleLeft
			}
			if b < ncols && hr.colors[b].Set {
				rightC = hr.colors[b]
				mask |= ruleRight
			}
			if mask == 0 {
				continue
			}
			glyphs[p] = ruleGlyph(mask)
			switch {
			case upC.Set:
				colors[p] = upC
			case downC.Set:
				colors[p] = downC
			case leftC.Set:
				colors[p] = leftC
			default:
				colors[p] = rightC
			}
		}
		l.addRuleRuns(x, ruleY, glyphs, colors)
	}
	rowH := make([]int, len(rowOrder))
	rowTop := make([]int, len(rowOrder))
	for i := range rowH {
		rowH[i] = 1
	}
	cellWidth := func(c *cell) int {
		cw := 0
		for k := 0; k < c.span && c.col+k < ncols; k++ {
			cw += colW[c.col+k]
		}
		for b := c.col + 1; b < c.col+c.span && b < ncols; b++ {
			if vUsed[b] {
				cw++
			}
		}
		return cw
	}
	layoutCell := func(c *cell, pos, rowY, span int) placedCell {
		cw := cellWidth(c)
		orig := c.node.Style
		cs := *orig
		cs.Border = [4]Length{}
		// The column width already carries any cell width hint; applying
		// it again to the content box would shrink the content to a
		// fraction of its own column.
		cs.Width = Length{}
		// Table content must not paint outside its cell; nowrap link lists
		// and oversized inline content would otherwise spill across the
		// grid lines.
		cs.Overflow = "hidden"
		c.node.Style = &cs
		start := len(l.frags)
		h := l.block(c.node, colX[c.col], rowY, cw)
		// A cell's own background fill belongs to the cell box, not to its
		// vertically aligned content. Cell borders are suppressed because the
		// table draws the collapsed grid.
		contentStart, bg := start, -1
		if start < len(l.frags) && Opaque(orig.Background) {
			if f := &l.frags[start]; f.Kind == FragFill && f.Color == orig.Background {
				contentStart++
				bg = start
			}
		}
		c.node.Style = orig
		return placedCell{
			node: c.node, start: start, end: len(l.frags), content: contentStart,
			bg: bg, h: h, pos: pos, span: span,
		}
	}
	computeRowTop := func() {
		cur := y
		if hb[0].used {
			cur++
		}
		for oi := range rowOrder {
			rowTop[oi] = cur
			cur += rowH[oi]
			if hb[oi+1].used {
				cur++
			}
		}
	}
	var placed []placedCell
	curY := y
	if hb[0].used {
		curY++
	}
	// Lay out ordinary cells first. A rowspan cell is laid out afterwards,
	// once the rows it covers have their natural heights, and any deficit is
	// added to the last row in the span.
	for oi := range rowOrder {
		ri := rowOrder[oi]
		rowY := curY
		rowH[oi] = 1
		for ci := range rows[ri].cells {
			c := &rows[ri].cells[ci]
			if c.col >= ncols || c.rowSpan > 1 {
				continue
			}
			pc := layoutCell(c, oi, rowY, 1)
			pc.y = rowY
			if pc.h > rowH[oi] {
				rowH[oi] = pc.h
			}
			placed = append(placed, pc)
		}
		curY += rowH[oi]
		if hb[oi+1].used {
			curY++
		}
	}
	for oi := range rowOrder {
		ri := rowOrder[oi]
		for ci := range rows[ri].cells {
			c := &rows[ri].cells[ci]
			if c.col >= ncols || c.rowSpan <= 1 {
				continue
			}
			computeRowTop()
			span := c.rowSpan
			if oi+span > len(rowOrder) {
				span = len(rowOrder) - oi
			}
			if span < 1 {
				span = 1
			}
			pc := layoutCell(c, oi, rowTop[oi], span)
			pc.y = rowTop[oi]
			placed = append(placed, pc)
			spanH := 0
			for k := 0; k < span; k++ {
				spanH += rowH[oi+k]
			}
			if pc.h > spanH {
				rowH[oi+span-1] += pc.h - spanH
			}
		}
	}
	computeRowTop()
	for _, pc := range placed {
		span := pc.span
		if span < 1 {
			span = 1
		}
		spanH := 0
		for k := 0; k < span && pc.pos+k < len(rowH); k++ {
			spanH += rowH[pc.pos+k]
		}
		rowShift := rowTop[pc.pos] - pc.y
		if rowShift != 0 {
			touched := make(map[*Node]struct{}, pc.end-pc.start+1)
			if pc.node != nil {
				touched[pc.node] = struct{}{}
			}
			for i := pc.start; i < pc.end; i++ {
				f := &l.frags[i]
				if !f.Fixed {
					f.Y += rowShift
				}
				if f.Node != nil {
					touched[f.Node] = struct{}{}
				}
			}
			// Boxes are hit-test geometry for hover and clicks. They were
			// recorded at the provisional row position, so a rowspan that
			// moves this row must move them too.
			for n := range touched {
				if box, ok := l.boxes[n]; ok {
					box.Y += rowShift
					l.boxes[n] = box
				}
			}
		}
		if pc.bg >= 0 && span > 1 {
			l.frags[pc.bg].H = spanH
		}
		align := tableCellOffset(pc.node.Style.VerticalAlign, spanH-pc.h)
		if align != 0 {
			for i := pc.content; i < pc.end; i++ {
				if !l.frags[i].Fixed {
					l.frags[i].Y += align
				}
			}
		}
		if l.hasCursor && l.cursor.Y >= pc.y && l.cursor.Y < pc.y+pc.h {
			l.cursor.Y += rowShift + align
		}
	}
	// Vertical lines cover the content rows only; a used horizontal
	// boundary carries the matching junction glyphs in its rule row.
	for oi := range rowOrder {
		ri := rowOrder[oi]
		verts := rowVerts[ri]
		for b := 0; b <= ncols; b++ {
			if vUsed[b] && verts[b].Set {
				l.addRule(boundaryX[b], rowTop[oi], 1, rowH[oi], uiGlyph("│", "|"), verts[b])
			}
		}
	}
	curY = y
	if hb[0].used {
		drawRule(0, nil, rowVerts[rowOrder[0]], curY)
		curY++
	}
	for oi := range rowOrder {
		ri := rowOrder[oi]
		curY += rowH[oi]
		bot := oi + 1
		var below []Color
		if bot < len(rowOrder) {
			below = rowVerts[rowOrder[bot]]
		}
		if hb[bot].used {
			drawRule(bot, rowVerts[ri], below, curY)
			curY++
		}
	}
	tableH := curY - y
	return (y - startY) + tableH
}

// tableCellOffset returns the vertical shift for a table cell whose content is
// shorter than its row. Browsers center td/th content by default, so an empty
// vertical-align behaves like middle.
func tableCellOffset(align string, extra int) int {
	if extra <= 0 {
		return 0
	}
	switch align {
	case "bottom", "text-bottom":
		return extra
	case "top", "baseline", "text-top", "sub", "super":
		return 0
	default:
		return extra / 2
	}
}

func childByTag(n *Node, tag string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Type == ElementNode && c.Tag == tag {
			return c
		}
	}
	return nil
}

// isBlockTable reports whether n generates a table box owned by the table
// layout. Such a box must avoid floats; an ordinary block keeps the full
// container width and only its line boxes shorten around them.
func isBlockTable(n *Node) bool {
	if n == nil || n.Style == nil || n.Style.Float != "" {
		return false
	}
	return n.Style.Display == "table" || (n.Tag == "table" && n.Style.Display == "block")
}

// tableMinWidth returns the smallest border-box width the table can take,
// including padding, borders and margins. It decides whether the table fits in
// a float band or has to move below the float.
func (l *Layouter) tableMinWidth(n *Node) int {
	if n == nil || n.Style == nil {
		return 0
	}
	minW := 0
	if isBlockTable(n) {
		minW = l.tableMinContent(n)
	} else {
		_, minW = l.measure(n)
	}
	pad, _ := l.paddingH(n)
	st := n.Style
	ml := nonNeg(st.Margin[3].ResolveH(l.Width, st.FontSize))
	mr := nonNeg(st.Margin[1].ResolveH(l.Width, st.FontSize))
	return minW + pad + ml + mr
}

// tableMinContent returns the sum of per-column min-content widths. The
// generic measure path returns the widest row's minimum, which undercounts a
// table because columns add up; float placement needs the real sum.
func (l *Layouter) tableMinContent(n *Node) int {
	type cellInfo struct {
		col, span, min int
	}
	var rows [][]cellInfo
	var walk func(*Node)
	walk = func(parent *Node) {
		for _, c := range parent.Children {
			if c.Type != ElementNode || c.Style == nil || c.Style.Display == "none" || isOutOfFlow(c.Style) {
				continue
			}
			if c.Tag == "table" {
				continue
			}
			if c.Tag == "tr" {
				var cells []cellInfo
				col := 0
				for _, cc := range c.Children {
					if cc.Type != ElementNode || cc.Style == nil || cc.Style.Display == "none" {
						continue
					}
					if cc.Tag != "td" && cc.Tag != "th" && cc.Style.Display != "table-cell" {
						continue
					}
					span := 1
					if v := cc.Attr("colspan"); v != "" {
						if num, err := strconv.Atoi(v); err == nil && num > 0 {
							span = num
							if span > 20 {
								span = 20
							}
						}
					}
					_, min := l.measure(cc)
					cells = append(cells, cellInfo{col: col, span: span, min: min})
					col += span
				}
				rows = append(rows, cells)
				continue
			}
			walk(c)
		}
	}
	walk(n)
	ncols := 0
	for _, r := range rows {
		for _, c := range r {
			if c.col+c.span > ncols {
				ncols = c.col + c.span
			}
		}
	}
	if ncols == 0 {
		return 0
	}
	colMin := make([]int, ncols)
	var spans []cellInfo
	for _, r := range rows {
		for _, c := range r {
			if c.span == 1 {
				if c.min > colMin[c.col] {
					colMin[c.col] = c.min
				}
			} else {
				spans = append(spans, c)
			}
		}
	}
	for _, c := range spans {
		distributeSpan(colMin, c.col, c.span, c.min)
	}
	sum := 0
	for _, w := range colMin {
		if w < 1 {
			w = 1
		}
		sum += w
	}
	return sum
}

func (l *Layouter) paddingH(n *Node) (int, int) {
	if n == nil || n.Style == nil {
		return 0, 0
	}
	st := n.Style
	pl := nonNeg(st.Padding[3].ResolveH(l.Width, st.FontSize))
	pr := nonNeg(st.Padding[1].ResolveH(l.Width, st.FontSize))
	bl := usedBorderH(st, 3, l.Width)
	br := usedBorderH(st, 1, l.Width)
	return pl + pr + bl + br, 0
}
