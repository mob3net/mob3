package engine

import (
	"math"
	"sort"
	"strings"
)

func (l *Layouter) flexRow(n *Node, x, y, availW int) int {
	if l.outOfTime() {
		return 0
	}
	var items []*Node
	for _, c := range layoutChildrenWithPseudo(n) {
		if c.Type == TextNode {
			if flexTextItem(c) {
				items = append(items, c)
			}
			continue
		}
		if c.Type == ElementNode && c.Style != nil && c.Style.Display != "none" {
			if isOutOfFlow(c.Style) {
				l.deferAbsolute(c, x, y)
				continue
			}
			items = append(items, c)
		}
	}
	if len(items) == 0 {
		return l.flow(n, x, y, availW)
	}
	sort.SliceStable(items, func(i, j int) bool { return flexOrder(items[i]) < flexOrder(items[j]) })
	gap := 0
	if n.Style != nil {
		gap = nonNeg(n.Style.Gap.ResolveH(availW, n.Style.FontSize))
	}
	if n.Style != nil && n.Style.FlexWrap == "wrap" {
		var lines [][]*Node
		var line []*Node
		used := 0
		for _, it := range items {
			w := l.flexItemBasis(it, availW)
			// Each length is rounded to whole cells on its own, so a row that
			// fits exactly in CSS pixels can be one cell over here (for
			// example 940px + 300px + a 20px gap in a 1260px container rounds
			// to 118 + 38 + 3 cells in a 158-cell row). Treat a one-cell
			// shortfall as fitting, as the float band does, and let the shrink
			// pass absorb the difference instead of wrapping a whole column
			// below the other.
			if len(line) > 0 && used+gap+w > availW+1 {
				lines = append(lines, line)
				line = nil
				used = 0
			}
			if len(line) > 0 {
				used += gap
			}
			line = append(line, it)
			used += w
		}
		if len(line) > 0 {
			lines = append(lines, line)
		}
		totalH := 0
		for _, ln := range lines {
			totalH += l.layFlexLine(ln, x, y+totalH, availW, gap, n.Style)
		}
		return totalH
	}
	return l.layFlexLine(items, x, y, availW, gap, n.Style)
}

// flexColumn stacks blockified children for a column flex container. Column
// flex is approximated as full-width block stacking with a vertical gap.
// justify-content start/center/end moves the stack inside a definite-height
// container; space-* values and align-items are not applied. Blockifying
// matters even for this subset: a responsive <picture> inside a column flex
// media box is a flex item, so its width/aspect-ratio must produce a block box
// instead of an inline one with no height.
func (l *Layouter) flexColumn(n *Node, x, y, availW, availH int) int {
	if l.outOfTime() {
		return 0
	}
	fragStart := len(l.frags)
	stickyStart := len(l.stickyNodes)
	var items []*Node
	for _, c := range layoutChildrenWithPseudo(n) {
		if c.Type == TextNode {
			if flexTextItem(c) {
				items = append(items, c)
			}
			continue
		}
		if c.Type != ElementNode || c.Style == nil || c.Style.Display == "none" {
			continue
		}
		if isOutOfFlow(c.Style) {
			l.deferAbsolute(c, x, y)
			continue
		}
		items = append(items, c)
	}
	if len(items) == 0 {
		return 0
	}
	// Out-of-flow children are anchored to the container, so only boxes
	// discovered while laying out the items move with the stack.
	absContentStart := len(l.abs)
	sort.SliceStable(items, func(i, j int) bool { return flexOrder(items[i]) < flexOrder(items[j]) })
	gap := 0
	if n.Style != nil {
		vBasis := int(math.Round(float64(availW) * cellW / cellH))
		gap = nonNeg(n.Style.Gap.ResolveV(vBasis, n.Style.FontSize))
	}
	heights := make([]int, len(items))
	layoutPass := func(extra []int) int {
		cur := y
		for i, it := range items {
			if i > 0 && gap > 0 {
				cur += gap
			}
			if it.Type == TextNode {
				// A direct text run is an anonymous block item, so it keeps
				// its own line box instead of joining the container's inline
				// flow.
				cur += l.inlineFlow([]*Node{it}, x, cur, availW, n.Style)
				continue
			}
			force := 0
			if extra != nil && extra[i] > 0 {
				force = heights[i] + extra[i]
			}
			if force > 0 {
				h, _ := l.blockLayout(it, x, cur, availW, force, false)
				cur += h
				continue
			}
			h := l.block(it, x, cur, availW)
			if extra == nil {
				heights[i] = h
			}
			cur += h
		}
		return cur - y
	}
	natural := layoutPass(nil)
	if natural < 0 {
		return 0
	}
	// A growing column item fills the container's remaining height. CSS
	// computes this on the main axis, and the common full-height app shell
	// (body -> main view -> content card) relies on it; laid out as plain
	// blocks, the card stays content-height and an absolutely bottom-anchored
	// progress panel sits above the viewport bottom.
	if availH > natural && n.Style != nil {
		grow := make([]float64, len(items))
		sum := 0.0
		for i, it := range items {
			if it.Type == ElementNode && it.Style != nil && it.Style.FlexGrow > 0 {
				grow[i] = it.Style.FlexGrow
				sum += grow[i]
			}
		}
		if sum > 0 {
			extra := availH - natural
			shares := make([]int, len(items))
			used := 0
			last := -1
			for i := range items {
				if grow[i] <= 0 {
					continue
				}
				shares[i] = int(math.Floor(float64(extra) * grow[i] / sum))
				used += shares[i]
				last = i
			}
			if last >= 0 && used < extra {
				shares[last] += extra - used
			}
			// Reset the first pass before laying the stretched items again.
			l.frags = l.frags[:fragStart]
			l.abs = l.abs[:absContentStart]
			l.stickyNodes = l.stickyNodes[:stickyStart]
			cursor, hasCursor := l.cursor, l.hasCursor
			natural = layoutPass(shares)
			l.cursor, l.hasCursor = cursor, hasCursor
		}
	}
	l.justifyFlexColumn(n.Style, y, availH, natural, fragStart, absContentStart, items)
	return natural
}

// justifyFlexColumn moves a column's items inside a definite-height container
// for justify-content. Only start, center and end apply; space-between,
// space-around and space-evenly stay at the start instead of guessing at the
// distribution. The whole stack moves by one offset, so boxes, deferred
// absolute positions and sticky baselines move with their fragments.
func (l *Layouter) justifyFlexColumn(st *Style, y, availH, natural, fragStart, absStart int, items []*Node) {
	if st == nil || natural <= 0 || availH <= natural {
		return
	}
	delta := 0
	switch st.JustifyContent {
	case "center":
		delta = (availH - natural) / 2
	case "end":
		delta = availH - natural
	}
	if delta <= 0 {
		return
	}
	for i := fragStart; i < len(l.frags); i++ {
		f := &l.frags[i]
		if f.Fixed {
			// Viewport-anchored chrome keeps its own position.
			continue
		}
		f.Y += delta
		if f.Sticky != 0 {
			f.StickyBaseY += delta
		}
	}
	for i := absStart; i < len(l.abs); i++ {
		if !l.abs[i].fixed {
			l.abs[i].staticY += delta
		}
	}
	for _, it := range items {
		if it.Type == ElementNode {
			l.shiftNodeBoxes(it, 0, delta)
		}
	}
	if l.hasCursor && l.cursor.Y >= y && l.cursor.Y < y+natural {
		l.cursor.Y += delta
	}
}

// shiftNodeBoxes moves the laid-out boxes of a node subtree by dx cells and dy
// rows. Absolute boxes are laid out at their static position and then shifted
// to the resolved edge, so their descendants' hit boxes must move too.
func (l *Layouter) shiftNodeBoxes(n *Node, dx, dy int) {
	if r, ok := l.boxes[n]; ok {
		r.X += dx
		r.Y += dy
		l.boxes[n] = r
	}
	for _, c := range n.Children {
		l.shiftNodeBoxes(c, dx, dy)
	}
}

// flexTextItem reports whether a direct text run becomes an anonymous flex
// item. A run that is only collapsible whitespace generates no item.
func flexTextItem(n *Node) bool {
	if n == nil || n.Style == nil || n.Style.Hidden {
		return false
	}
	if n.Style.WhiteSpace == "pre" {
		return n.Text != ""
	}
	return strings.Trim(n.Text, " \t\n\r\f") != ""
}

// flexOrder returns an item's order value. Anonymous text items use 0 and
// keep their document position through the stable sort.
func flexOrder(n *Node) int {
	if n == nil || n.Type == TextNode || n.Style == nil {
		return 0
	}
	return n.Style.Order
}

// flexItemBasis returns the base width used to decide where wrapped flex rows
// break.
func (l *Layouter) flexItemBasis(it *Node, availW int) int {
	if it == nil {
		return 1
	}
	if it.Type == TextNode {
		base, _ := l.measure(it)
		return MaxInt(1, base)
	}
	st := it.Style
	if st == nil {
		return 1
	}
	ml, mr, _, _, bl, br, _, _, pl, pr, _, _ := l.BoxMetrics(st, availW)
	extra := ml + mr + bl + br + pl + pr
	base := 0
	switch {
	case st.FlexBasisSet:
		base = l.widthValue(st, st.FlexBasis, availW)
	case st.Width.Set && !st.Width.IsAuto():
		base = l.widthValue(st, st.Width, availW)
	case st.FlexGrow > 0:
		base = 0
	default:
		// measure returns the border-box max-content width, including padding
		// and border. Adding the full box metrics again made padded pills and
		// buttons count their padding twice, so a 23-cell topic tag measured 35
		// cells and wrapped one per row in the sidebar.
		base, _ = l.measure(it)
		extra = ml + mr
	}
	if base < 0 {
		base = 0
	}
	return MaxInt(1, base+extra)
}

// layFlexLine sizes and lays out one flex row.
func (l *Layouter) layFlexLine(items []*Node, x, y, availW, gap int, base *Style) int {
	if len(items) == 0 {
		return 0
	}
	totalAvail := availW - gap*(len(items)-1)
	if totalAvail < len(items) {
		totalAvail = len(items)
	}
	widths := make([]int, len(items))
	grow := make([]float64, len(items))
	maxTotals := make([]int, len(items))
	fixed := 0
	growTotal := 0.0
	for i, it := range items {
		if it.Type == TextNode {
			// Text items have no box of their own; their width comes from the
			// run's max-content size and they never grow.
			mw, _ := l.measure(it)
			if mw < 1 {
				mw = 1
			}
			widths[i] = mw
			fixed += mw
			continue
		}
		st := it.Style
		ml, mr, _, _, bl, br, _, _, pl, pr, _, _ := l.BoxMetrics(st, availW)
		extra := ml + mr + bl + br + pl + pr
		maxTotals[i] = l.flexMaxTotal(st, extra, availW)
		switch {
		case st.FlexBasisSet:
			basis := l.widthValue(st, st.FlexBasis, availW)
			if basis < 0 {
				basis = 0
			}
			widths[i] = l.clampFlexWidth(st, basis+extra, extra, availW)
			if widths[i] < 1 {
				widths[i] = 1
			}
			fixed += widths[i]
			if st.FlexGrow > 0 {
				grow[i] = st.FlexGrow
				growTotal += st.FlexGrow
			}
		case st.Width.Set && !st.Width.IsAuto():
			w := l.clampFlexWidth(st, l.widthValue(st, st.Width, availW)+extra, extra, availW)
			if w < 1 {
				w = 1
			}
			widths[i] = w
			fixed += w
			if st.FlexGrow > 0 {
				grow[i] = st.FlexGrow
				growTotal += st.FlexGrow
			}
		case st.FlexGrow > 0:
			grow[i] = st.FlexGrow
			growTotal += st.FlexGrow
		default:
			mw, _ := l.measure(it)
			// measure already includes padding and border; only margins remain.
			w := l.clampFlexWidth(st, mw+ml+mr, extra, availW)
			if w < 1 {
				w = 1
			}
			widths[i] = w
			fixed += w
		}
	}
	if growTotal > 0 {
		distributeGrow(widths, grow, maxTotals, totalAvail-fixed)
	}
	mins := make([]int, len(items))
	for i, it := range items {
		if it.Type == TextNode {
			_, mi := l.measure(it)
			mins[i] = MaxInt(1, mi)
			continue
		}
		st := it.Style
		ml, mr, _, _, bl, br, _, _, pl, pr, _, _ := l.BoxMetrics(st, availW)
		extra := ml + mr + bl + br + pl + pr
		_, mi := l.measure(it)
		minExtra := ml + mr
		// The automatic minimum size of a flex item is the smaller of its
		// min-content size and a definite specified width. Without that clamp
		// a full-width section containing a nowrap ticker forces the whole
		// flex line to the ticker's min-content width, which can push the rest
		// of the page thousands of cells off-screen.
		if st != nil && st.Width.Set && !st.Width.IsAuto() {
			if spec := l.widthValue(st, st.Width, availW); spec >= 0 && spec < mi {
				mi = spec
				minExtra = extra
			}
		}
		mins[i] = MaxInt(1, mi+minExtra)
		// A flex item is still bounded by its min/max widths. Bootstrap-style
		// columns use max-width:75%, and a wide descendant (a carousel stage
		// with an inline pixel width) would otherwise inflate the item's
		// min-content and force the whole column far past the row.
		maxTotal, minTotal := 0, 0
		hasMin := false
		if st != nil {
			if st.MaxWidth.Set && !st.MaxWidth.IsAuto() {
				if w := l.widthValue(st, st.MaxWidth, availW); w >= 0 {
					maxTotal = w + extra
				}
			}
			if st.MinWidth.Set && !st.MinWidth.IsAuto() {
				if w := l.widthValue(st, st.MinWidth, availW); w >= 0 {
					minTotal = w + extra
					hasMin = true
				}
			}
		}
		if hasMin {
			if minTotal < 1 {
				minTotal = 1
			}
			if widths[i] < minTotal {
				widths[i] = minTotal
			}
			// A specified min-width replaces the automatic min-content floor,
			// in both directions: min-width:1px lets a wide table shrink for a
			// side pane, and min-width:100% stops a carousel slide from
			// shrinking to a fraction of the track. The floor used by the
			// shrink pass must therefore be minTotal, not the min-content size.
			mins[i] = minTotal
		}
		if maxTotal > 0 {
			// min-width wins when the two conflict, as in CSS.
			if minTotal > maxTotal {
				maxTotal = minTotal
			}
			if widths[i] > maxTotal {
				widths[i] = maxTotal
			}
			if mins[i] > maxTotal {
				mins[i] = maxTotal
			}
		}
		if widths[i] < mins[i] {
			widths[i] = mins[i]
		}
	}
	total := 0
	for i := range widths {
		if widths[i] < 1 {
			widths[i] = 1
		}
		total += widths[i]
	}
	if total > totalAvail && total > 0 {
		// Shrink in proportion to each item's flex-shrink factor and its slack
		// above the min-content width. A `flex-shrink:0` item (carousel slides,
		// fixed toolbars) keeps its size and overflows instead of collapsing.
		deficit := total - totalAvail
		for pass := 0; pass < 8 && deficit > 0; pass++ {
			weight := 0.0
			for i, it := range items {
				if shrink := flexShrinkOf(it); shrink > 0 {
					if slack := widths[i] - mins[i]; slack > 0 {
						weight += float64(slack) * shrink
					}
				}
			}
			if weight == 0 {
				break
			}
			removed := 0
			for i, it := range items {
				if deficit <= 0 {
					break
				}
				shrink := flexShrinkOf(it)
				slack := widths[i] - mins[i]
				if shrink <= 0 || slack <= 0 {
					continue
				}
				take := int(float64(deficit) * float64(slack) * shrink / weight)
				if take < 1 {
					take = 1
				}
				if take > slack {
					take = slack
				}
				if take > deficit {
					take = deficit
				}
				widths[i] -= take
				deficit -= take
				removed += take
			}
			if removed == 0 {
				break
			}
		}
	}
	used := gap * (len(items) - 1)
	for _, w := range widths {
		used += w
	}
	free := availW - used
	if free < 0 {
		free = 0
	}
	// Auto margins absorb the free space before justify-content does.
	autoL := make([]int, len(items))
	autoR := make([]int, len(items))
	autoCount := 0
	for _, it := range items {
		if it.Type == TextNode || it.Style == nil {
			continue
		}
		if it.Style.Margin[3].Auto {
			autoCount++
		}
		if it.Style.Margin[1].Auto {
			autoCount++
		}
	}
	if free > 0 && autoCount > 0 {
		per := free / autoCount
		for i, it := range items {
			if it.Type == TextNode || it.Style == nil {
				continue
			}
			if it.Style.Margin[3].Auto {
				autoL[i] = per
			}
			if it.Style.Margin[1].Auto {
				autoR[i] = per
			}
		}
		free = 0
	}
	startX := x
	extraGap := 0
	justify := ""
	if base != nil {
		justify = base.JustifyContent
	}
	n := len(items)
	switch justify {
	case "end":
		startX += free
	case "center":
		startX += free / 2
	case "between":
		if n > 1 {
			extraGap = free / (n - 1)
		}
	case "around":
		unit := free / MaxInt(1, n)
		startX += unit / 2
		extraGap = unit
	case "evenly":
		unit := free / (n + 1)
		startX += unit
		extraGap = unit
	}

	starts := make([]int, n)
	heights := make([]int, n)
	maxH := 0
	xx := startX
	for i, it := range items {
		xx += autoL[i]
		basis := MaxInt(1, widths[i])
		starts[i] = len(l.frags)
		var h int
		if it.Type == TextNode {
			h = l.inlineFlow([]*Node{it}, xx, y, basis, base)
		} else if flexItemBlockified(it) {
			// Flex items are blockified: inline, inline-block, inline-flex and
			// inline-grid all become block containers, so their width and block
			// descendants apply. Keeping an inline-block item inline flattened
			// every block inside it into one inline flow, so grid columns and
			// card boxes lost their layout.
			// The flex line already resolved this item's width, including
			// percentages and grow/shrink; do not apply Width again inside
			// block layout or the box drifts from its assigned slot.
			h, _ = l.blockLayoutPct(it, xx, y, basis, 0, true, availW)
		} else {
			h = l.inlineFlow([]*Node{it}, xx, y, basis, base)
		}
		heights[i] = h
		if h > maxH {
			maxH = h
		}
		xx += widths[i] + gap + extraGap + autoR[i]
	}
	align := ""
	if base != nil {
		align = base.AlignItems
	}
	if align == "center" || align == "end" {
		for i, start := range starts {
			end := len(l.frags)
			if i+1 < len(starts) {
				end = starts[i+1]
			}
			dy := 0
			if align == "center" {
				dy = (maxH - heights[i]) / 2
			} else {
				dy = maxH - heights[i]
			}
			if dy > 0 {
				for j := start; j < end; j++ {
					l.frags[j].Y += dy
				}
			}
		}
	}
	return maxH
}

// measureFlexContent returns the intrinsic content width of a flex container.
// A row sums item outer widths (and gaps); a column takes the widest item.
// This is used for inline-flex, where measure otherwise sees block children
// and falls back to the widest one.
func (l *Layouter) measureFlexContent(n *Node, st *Style, pad int) (int, int) {
	var items []*Node
	for _, c := range layoutChildrenWithPseudo(n) {
		if c.Type == TextNode {
			items = append(items, c)
			continue
		}
		if c.Type != ElementNode || c.Style == nil || c.Style.Display == "none" || isOutOfFlow(c.Style) {
			continue
		}
		items = append(items, c)
	}
	if len(items) == 0 {
		return pad, pad
	}
	gap := 0
	if st.Gap.Set {
		gap = nonNeg(st.Gap.ResolveH(l.Width, st.FontSize))
	}
	if st.FlexDir == "column" {
		maxW, minW := 0, 0
		for _, c := range items {
			mw, mi := l.measure(c)
			if c.Style != nil {
				ml, mr, _, _, _, _, _, _, _, _, _, _ := l.BoxMetrics(c.Style, l.Width)
				mw += ml + mr
				mi += ml + mr
			}
			if mw > maxW {
				maxW = mw
			}
			if mi > minW {
				minW = mi
			}
		}
		return maxW + pad, minW + pad
	}
	maxW, minW := 0, 0
	for i, c := range items {
		mw, mi := l.measure(c)
		if c.Style != nil {
			ml, mr, _, _, _, _, _, _, _, _, _, _ := l.BoxMetrics(c.Style, l.Width)
			mw += ml + mr
			mi += ml + mr
		}
		if i > 0 {
			maxW += gap
			minW += gap
		}
		maxW += mw
		minW += mi
	}
	return maxW + pad, minW + pad
}

// flexShrinkOf returns an item's flex-shrink factor. The computed style
// defaults to 1, so only an explicit `flex-shrink:0` (or `flex: … 0 …`)
// prevents an item from shrinking.
func flexShrinkOf(n *Node) float64 {
	if n == nil || n.Type == TextNode || n.Style == nil {
		return 1
	}
	return n.Style.FlexShrink
}

// flexItemBlockified reports whether a flex item is laid out as a block
// container. Flex items are blockified, so every inline-level display becomes
// block-level and its block descendants keep their own layout. Form controls
// stay on the inline widget path the block path cannot paint.
func flexItemBlockified(n *Node) bool {
	if n == nil || n.Style == nil || IsFormControl(n) {
		return false
	}
	switch n.Style.Display {
	case "block", "flex", "inline-flex", "grid", "list-item", "table", "table-row", "table-cell",
		"inline", "inline-block":
		return true
	}
	return false
}

// clampFlexWidth applies an item's min-width/max-width to a border-box width.
// This must happen before free space is distributed: a `flex-basis:100%` item
// capped by `max-width` otherwise consumes the whole row and leaves the
// growing sibling nothing to fill.
func (l *Layouter) clampFlexWidth(st *Style, w, extra, availW int) int {
	if st == nil {
		return w
	}
	minTotal, maxTotal := 0, 0
	if st.MinWidth.Set && !st.MinWidth.IsAuto() {
		if v := l.widthValue(st, st.MinWidth, availW); v >= 0 {
			minTotal = v + extra
		}
	}
	if st.MaxWidth.Set && !st.MaxWidth.IsAuto() {
		if v := l.widthValue(st, st.MaxWidth, availW); v >= 0 {
			maxTotal = v + extra
		}
	}
	if maxTotal > 0 {
		if minTotal > maxTotal {
			maxTotal = minTotal
		}
		if w > maxTotal {
			w = maxTotal
		}
	}
	if minTotal > 0 && w < minTotal {
		w = minTotal
	}
	return w
}

// flexMaxTotal returns an item's max-width as a border-box total, or 0 when it
// is not set.
func (l *Layouter) flexMaxTotal(st *Style, extra, availW int) int {
	if st == nil || !st.MaxWidth.Set || st.MaxWidth.IsAuto() {
		return 0
	}
	w := l.widthValue(st, st.MaxWidth, availW)
	if w < 0 {
		return 0
	}
	return w + extra
}

// distributeGrow hands free space to growing items without pushing any of them
// past its max-width. Space an item cannot take is redistributed to the others,
// so a `max-width` column does not silently swallow the row's leftover space.
// Every item's share is computed from the same free-space total; decrementing
// it per item made the first items absorb more and left later ones narrow.
func distributeGrow(widths []int, grow []float64, maxTotals []int, remaining int) {
	for pass := 0; pass < 8 && remaining > 0; pass++ {
		totalGrow := 0.0
		for i := range widths {
			if grow[i] <= 0 {
				continue
			}
			if maxTotals[i] > 0 && widths[i] >= maxTotals[i] {
				continue
			}
			totalGrow += grow[i]
		}
		if totalGrow == 0 {
			return
		}
		budget := remaining
		added := 0
		for i := range widths {
			if budget <= 0 {
				break
			}
			if grow[i] <= 0 {
				continue
			}
			if maxTotals[i] > 0 && widths[i] >= maxTotals[i] {
				continue
			}
			share := int(float64(remaining) * grow[i] / totalGrow)
			if share > budget {
				share = budget
			}
			if maxTotals[i] > 0 && widths[i]+share > maxTotals[i] {
				share = maxTotals[i] - widths[i]
			}
			if share <= 0 {
				continue
			}
			widths[i] += share
			budget -= share
			added += share
		}
		if added == 0 {
			// Rounding can leave fewer free cells than there are growing items,
			// so every proportional share truncates to zero. Hand the remainder
			// out one cell per item in turn instead of letting the first item
			// absorb it, then stop when no item can take another cell.
			for budget > 0 {
				progressed := false
				for i := range widths {
					if budget <= 0 {
						break
					}
					if grow[i] <= 0 {
						continue
					}
					if maxTotals[i] > 0 && widths[i] >= maxTotals[i] {
						continue
					}
					widths[i]++
					budget--
					added++
					progressed = true
				}
				if !progressed {
					break
				}
			}
			if added == 0 {
				return
			}
		}
		remaining = budget
	}
}

// DistributeGrow distributes extra width over flex items.
func DistributeGrow(widths []int, grow []float64, maxTotals []int, remaining int) {
	distributeGrow(widths, grow, maxTotals, remaining)
}
