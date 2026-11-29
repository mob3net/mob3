package engine

// A page can create fixed and sticky boxes without a practical limit. Keep
// the recorded list and the visible hint set bounded; a few hundred overlays
// are already far more than a person can use.
const (
	maxDismissBoxes = 512
	maxDismissHints = 200
)

// dismissBox is one fixed or sticky element that the dismiss hint mode can
// close. rect is in layout coordinates before scroll anchoring; fixed boxes
// use viewport rows and sticky boxes use their in-flow position.
type dismissBox struct {
	node   *Node
	rect   Rect
	fixed  bool
	sticky int // 1-based index into Layout.stickies, 0 for fixed
}

// rectAt applies the current scroll offset without mutating the layout.
func (d *dismissBox) rectAt(ly *Layout, scroll int) Rect {
	r := d.rect
	switch {
	case d.fixed:
		r.Y += scroll
	case d.sticky > 0 && d.sticky <= len(ly.stickies):
		r.Y += ly.stickies[d.sticky-1].shift(scroll)
	}
	return r
}

// dismissHit is one visible fixed/sticky box offered by the x hint mode. rect
// is the visible part of the box in document coordinates.
type dismissHit struct {
	node *Node
	rect Rect
}

// dismissTargets returns every visible fixed or sticky box that can carry a
// dismiss hint. The visible rectangle is clamped to the page viewport so a
// partially scrolled box gets its label in a visible cell.
func (ly *Layout) dismissTargets(scroll, viewH, width int) []dismissHit {
	if ly == nil || viewH < 1 || width < 1 {
		return nil
	}
	viewTop, viewBottom := scroll, scroll+viewH
	var out []dismissHit
	for i := range ly.dismisses {
		if len(out) >= maxDismissHints {
			break
		}
		d := &ly.dismisses[i]
		if d.node == nil || d.node.Tag == "html" || d.node.Tag == "body" {
			continue
		}
		r := d.rectAt(ly, scroll)
		x0 := MaxInt(r.X, 0)
		x1 := MinInt(r.X+r.W, width)
		y0 := MaxInt(r.Y, viewTop)
		y1 := MinInt(r.Y+r.H, viewBottom)
		if r.W < 1 || r.H < 1 || x1 <= x0 || y1 <= y0 {
			continue
		}
		out = append(out, dismissHit{
			node: d.node,
			rect: Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0},
		})
	}
	return out
}

// dismissLabelCell picks the first free run of n cells inside rect, scanning
// rows from the top. A one-cell separator after the run keeps adjacent labels
// from reading as one two-letter hint. When the box is too crowded, the label
// falls back to its top-left cell and may overlap.
func dismissLabelCell(rect Rect, n, width int, used map[int]bool) (x, y int) {
	if rect.W < 1 || rect.H < 1 || n < 1 || width < 1 {
		return rect.X, rect.Y
	}
	for y := rect.Y; y < rect.Y+rect.H; y++ {
		for x := rect.X; x+n <= rect.X+rect.W; x++ {
			free := true
			for i := 0; i < n; i++ {
				if used[y*width+x+i] {
					free = false
					break
				}
			}
			if !free {
				continue
			}
			for i := 0; i < n; i++ {
				used[y*width+x+i] = true
			}
			if x+n < rect.X+rect.W {
				used[y*width+x+n] = true
			}
			return x, y
		}
	}
	used[rect.Y*width+rect.X] = true
	return rect.X, rect.Y
}

// removeOverlayNode detaches one element from the page and relayouts it for the
// rest of the document's lifetime. The node stays reachable from page scripts;
// only this document's tree loses it, and a reload restores it.
func (b *Session) removeOverlayNode(n *Node) {
	if n == nil || n.Parent == nil || n.Tag == "html" || n.Tag == "body" {
		return
	}
	if b.HoverNode != nil && nodeWithin(b.HoverNode, n) {
		b.setPageHover(nil)
	}
	if b.Forms.InputFocus != nil && nodeWithin(b.Forms.InputFocus, n) {
		b.Forms.ClearInputFocus()
	}
	if b.Forms.ControlFocus != nil && nodeWithin(b.Forms.ControlFocus, n) {
		b.Forms.ClearControl()
	}
	if b.selectMenu != nil && nodeWithin(b.selectMenu.node, n) {
		b.selectMenu = nil
	}
	b.clearSelection()
	b.Focus = -1

	parent := n.Parent
	kept := make([]*Node, 0, len(parent.Children))
	for _, c := range parent.Children {
		if c != n {
			kept = append(kept, c)
		}
	}
	parent.Children = kept
	n.Parent = nil

	b.rebuild()
	b.status = "Closed overlay"
}

// nodeWithin reports whether n is root or one of its descendants.
func nodeWithin(n, root *Node) bool {
	for p := n; p != nil; p = p.Parent {
		if p == root {
			return true
		}
	}
	return false
}
