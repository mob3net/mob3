package engine

import (
	"reflect"
	"strings"
)

// tryHoverPaint updates a hovered link in place when the style change only
// affects text paint. A full hover style pass over a large page with tens of
// thousands of rules costs hundreds of milliseconds; a single anchor and its
// subtree can be restyled in a few milliseconds, so typing or scrolling does
// not freeze just to underline a link.
//
// The fast path covers the hovered anchor, its ancestors and its subtree. If
// any affected style changes layout, borders, background or a property whose
// paint is stored in a separate fragment, it returns false and the normal
// debounced rebuild handles the hover. Pseudo-element and sibling-only hover
// effects also wait for that rebuild.
func (b *Session) tryHoverPaint(old, new *Node) bool {
	if b.Layout == nil || b.Page == nil {
		return false
	}
	oldAnchor := NearestAnchor(old)
	newAnchor := NearestAnchor(new)
	if oldAnchor == nil && newAnchor == nil {
		return false
	}
	if len(b.HoverComplex) > 0 {
		var chain []*Node
		for _, root := range []*Node{old, new} {
			for p := root; p != nil; p = p.Parent {
				if p.Type == ElementNode {
					chain = append(chain, p)
				}
			}
		}
		budget := &matchBudget{max: defaultMatchSteps}
		for _, r := range b.HoverComplex {
			for _, part := range r.Selector.Parts {
				if !partUsesHover(part) {
					continue
				}
				// The hover chain has already been re-marked, so probe the
				// complex rule with :hover removed; otherwise a rule for the
				// old hover target no longer matches while the menu is closing.
				probe := partWithoutHover(part)
				for _, n := range chain {
					budget.reset()
					if probe.matchesBudget(n, budget) {
						return false
					}
				}
			}
		}
	}
	affected := make(map[*Node]struct{}, 32)
	if !collectHoverNodes(old, affected) || !collectHoverNodes(oldAnchor, affected) ||
		!collectHoverNodes(new, affected) || !collectHoverNodes(newAnchor, affected) {
		return false
	}
	if len(affected) == 0 {
		return false
	}
	oldStyles := make(map[*Node]*Style, len(affected))
	for n := range affected {
		oldStyles[n] = n.Style
	}
	eng := newStyleEngine(b.Page.Author, CSSWidthPx(b.Width))
	eng.SetViewportHeight(float64(cssHeightPx(b.viewportHeight())))
	eng.SetDark(b.Dark)
	for n := range affected {
		if n.Type == ElementNode {
			eng.ComputeNode(n)
		}
	}
	// Text nodes share their parent's computed style; point them at the new one
	// so link text fragments pick up the hover color and decoration. Form
	// widgets paint their own control surface, so their child text must keep the
	// widget's paint style instead of the control's CSS background.
	for n := range affected {
		if n.Type == TextNode && n.Parent != nil && !inFormControl(n) {
			n.Style = n.Parent.Style
		}
	}
	for n, before := range oldStyles {
		if n.Style == before {
			continue
		}
		if !paintOnlyStyleChange(before, n.Style) {
			return false
		}
	}
	for i := range b.Layout.Frags {
		n := b.Layout.Frags[i].Node
		if n == nil || inFormControl(n) {
			continue
		}
		if _, ok := affected[n]; ok {
			b.Layout.Frags[i].Style = n.Style
		}
	}
	for n, before := range oldStyles {
		if n.Style == before || before.Background == n.Style.Background {
			continue
		}
		if !b.updateHoverFill(n, before.Background, n.Style.Background) {
			return false
		}
	}
	return true
}

// updateHoverFill repaints a solid background color that changed without a
// layout pass. It updates the fill fragment covering the node's box. A new
// opaque background with no existing fill would need a new fragment in paint
// order, so it asks the caller to fall back to a full rebuild.
func (b *Session) updateHoverFill(n *Node, oldColor, newColor Color) bool {
	if n == nil || n.Type != ElementNode {
		return true
	}
	if !Opaque(newColor) {
		// Removing a background needs no fragment; the parent's paint shows
		// through. The old fill belongs to an ancestor box handled separately.
		return true
	}
	rect, ok := b.Layout.Boxes[n]
	if !ok {
		return false
	}
	found := false
	for i := range b.Layout.Frags {
		f := &b.Layout.Frags[i]
		if f.Kind != FragFill || f.X != rect.X || f.Y != rect.Y || f.W != rect.W || f.H != rect.H {
			continue
		}
		if f.Color != oldColor {
			continue
		}
		f.Color = newColor
		found = true
	}
	return found
}

func partWithoutHover(p SelPart) SelPart {
	out := p
	out.Pseudos = nil
	for _, ps := range p.Pseudos {
		name := ps
		if i := strings.IndexByte(ps, '('); i >= 0 {
			name = ps[:i]
		}
		if name != "hover" {
			out.Pseudos = append(out.Pseudos, ps)
		}
	}
	return out
}

// collectHoverNodes adds the anchor's ancestor chain and subtree. Sibling-only
// hover effects are left to the full rebuild.
func collectHoverNodes(n *Node, out map[*Node]struct{}) bool {
	if n == nil {
		return true
	}
	for p := n; p != nil; p = p.Parent {
		if p.Type == ElementNode {
			out[p] = struct{}{}
		}
	}
	var walk func(*Node)
	walk = func(x *Node) {
		if x == nil {
			return
		}
		if x.Type == ElementNode || x.Type == TextNode {
			out[x] = struct{}{}
			if len(out) > 128 {
				return
			}
		}
		for _, c := range x.Children {
			walk(c)
		}
	}
	walk(n)
	return len(out) <= 128
}

// paintOnlyStyleChange reports whether the difference between two styles only
// affects text glyph paint. Everything else (layout, borders, backgrounds,
// fonts, opacity) needs the full style and layout pass so fills and boxes stay
// consistent.
func inFormControl(n *Node) bool {
	for p := n; p != nil; p = p.Parent {
		if IsFormControl(p) {
			return true
		}
	}
	return false
}

func paintOnlyStyleChange(a, b *Style) bool {
	if a == nil || b == nil {
		return false
	}
	ca, cb := *a, *b
	ca.Color, cb.Color = Color{}, Color{}
	ca.Background, cb.Background = Color{}, Color{}
	ca.Bold, cb.Bold = false, false
	ca.Italic, cb.Italic = false, false
	ca.Underline, cb.Underline = false, false
	ca.Strike, cb.Strike = false, false
	ca.varsOwned, cb.varsOwned = false, false
	return reflect.DeepEqual(ca, cb)
}
