package engine

import (
	"math"
	"sort"
	"time"
)

type styleEngine struct {
	ua         []Rule
	author     []Rule
	viewportPx int
	viewportH  float64
	// rootFontPx is the font size of the root element, used to resolve rem
	// lengths. It starts at the initial 16px and follows html's font-size.
	rootFontPx float64
	dark       bool
	deadline   time.Time
	abort      func() bool
	media      map[string]bool
	expired    bool
	// Rules are indexed by their rightmost compound so each element only
	// scans plausible candidates instead of the whole stylesheet.
	authorIndex  *ruleIndex
	authorBefore []Rule
	authorAfter  []Rule
	beforeIndex  *ruleIndex
	afterIndex   *ruleIndex
	matchBudget  *matchBudget
	uaBudget     *matchBudget
}

// StyleEngine is the exported name of the cascade engine.
type StyleEngine = styleEngine

// ruleIndex buckets rules by the most specific key of their rightmost
// compound. A rule lives in exactly one bucket, and every element queries all
// buckets that could contain a matching selector.
type ruleIndex struct {
	byID      map[string][]Rule
	byClass   map[string][]Rule
	byTag     map[string][]Rule
	universal []Rule
}

func indexRules(rules []Rule) *ruleIndex {
	idx := &ruleIndex{
		byID:    make(map[string][]Rule),
		byClass: make(map[string][]Rule),
		byTag:   make(map[string][]Rule),
	}
	for _, r := range rules {
		if len(r.Selector.Parts) == 0 {
			idx.universal = append(idx.universal, r)
			continue
		}
		p := r.Selector.Parts[len(r.Selector.Parts)-1]
		switch {
		case p.ID != "":
			idx.byID[p.ID] = append(idx.byID[p.ID], r)
		case len(p.Classes) > 0:
			idx.byClass[p.Classes[0]] = append(idx.byClass[p.Classes[0]], r)
		case p.Tag != "" && p.Tag != "*":
			idx.byTag[p.Tag] = append(idx.byTag[p.Tag], r)
		default:
			idx.universal = append(idx.universal, r)
		}
	}
	return idx
}

// eachCandidate visits the rule buckets an element could match without
// concatenating them into a per-element slice. A Rule is 120 bytes, and a
// large page can offer hundreds of candidates per element; copying the buckets
// for every element dominated allocation and GC during a style pass.
func eachCandidate(idx *ruleIndex, n *Node, fn func(*Rule)) {
	if idx == nil {
		return
	}
	for i := range idx.universal {
		fn(&idx.universal[i])
	}
	for i := range idx.byTag[n.Tag] {
		fn(&idx.byTag[n.Tag][i])
	}
	if id := n.Attr("id"); id != "" {
		for i := range idx.byID[id] {
			fn(&idx.byID[id][i])
		}
	}
	classes := n.ClassList()
	for i, c := range classes {
		seen := false
		for j := 0; j < i; j++ {
			if classes[j] == c {
				seen = true
				break
			}
		}
		if seen {
			continue
		}
		for k := range idx.byClass[c] {
			fn(&idx.byClass[c][k])
		}
	}
}

func newStyleEngine(author []Rule, viewportPx int) *styleEngine {
	e := &styleEngine{ua: uaRules, author: author, viewportPx: viewportPx, rootFontPx: defaultStyle().FontSize}
	e.viewportH = 24 * cellH
	e.authorIndex = indexRules(filterNormalRules(author))
	e.authorBefore = filterPseudoRules(author, "before")
	e.authorAfter = filterPseudoRules(author, "after")
	e.beforeIndex = indexRules(e.authorBefore)
	e.afterIndex = indexRules(e.authorAfter)
	e.matchBudget = &matchBudget{max: styleMatchSteps, abort: e.outOfTime}
	e.uaBudget = &matchBudget{max: defaultMatchSteps}
	return e
}

func filterNormalRules(rules []Rule) []Rule {
	out := make([]Rule, 0, len(rules))
	for _, r := range rules {
		if len(r.Selector.Parts) == 0 {
			out = append(out, r)
			continue
		}
		if r.Selector.Parts[len(r.Selector.Parts)-1].Pseudo == "" {
			out = append(out, r)
		}
	}
	return out
}

func filterPseudoRules(rules []Rule, pseudo string) []Rule {
	var out []Rule
	for _, r := range rules {
		if len(r.Selector.Parts) == 0 {
			continue
		}
		if r.Selector.Parts[len(r.Selector.Parts)-1].Pseudo == pseudo {
			out = append(out, r)
		}
	}
	return out
}

func newStyleEngineDeadline(author []Rule, viewportPx int, deadline time.Time) *styleEngine {
	e := newStyleEngine(author, viewportPx)
	e.deadline = deadline
	return e
}

// outOfTime reports whether the style pass has exceeded its deadline. Once
// expired, the remaining tree is only given inherited styles so layout can
// still produce a partial page without doing unbounded selector work.
func (e *styleEngine) outOfTime() bool {
	if e.expired {
		return true
	}
	if e.abort != nil && e.abort() {
		e.expired = true
		return true
	}
	if !e.deadline.IsZero() && time.Now().After(e.deadline) {
		e.expired = true
	}
	return e.expired
}

// mediaMatches caches media query evaluation for the duration of one style
// pass. The same handful of queries is otherwise re-parsed for every element
// and rule.
func (e *styleEngine) mediaMatches(query string) bool {
	if query == "" {
		return true
	}
	if v, ok := e.media[query]; ok {
		return v
	}
	v := mediaMatches(query, e.viewportPx, e.dark)
	if e.media == nil {
		e.media = make(map[string]bool)
	}
	e.media[query] = v
	return v
}

func (e *styleEngine) computeAll(root *Node) map[*Node]*Style {
	styles := make(map[*Node]*Style)
	base := defaultStyle()
	var walk func(n *Node, parent *Style)
	walk = func(n *Node, parent *Style) {
		if n.Type == DocumentNode {
			for _, c := range n.Children {
				walk(c, base)
			}
			return
		}
		if n.Type == TextNode {
			if parent != nil {
				n.Style = parent
			}
			return
		}
		st := e.nodeStyle(n, parent)
		styles[n] = st
		if len(e.authorBefore) > 0 {
			n.Before = e.computePseudo(n, st, "before")
		}
		if len(e.authorAfter) > 0 {
			n.After = e.computePseudo(n, st, "after")
		}
		closedDetails := n.Tag == "details" && !n.HasAttr("open")
		for _, c := range n.Children {
			walk(c, st)
			// A closed <details> only renders its summary. The rest of the
			// content still exists in the DOM, but must not take layout space.
			if closedDetails && c.Type == ElementNode && c.Tag != "summary" && c.Style != nil {
				c.Style.Display = "none"
			}
		}
	}
	walk(root, base)
	return styles
}

func (e *styleEngine) matchingRules(rules []Rule, n *Node, budget *matchBudget) []Rule {
	var matched []Rule
	for i, r := range rules {
		if i&63 == 0 && e.outOfTime() {
			break
		}
		if r.Media != "" && !e.mediaMatches(r.Media) {
			continue
		}
		budget.reset()
		if r.Selector.matchWith(n, budget) {
			matched = append(matched, r)
		}
	}
	return matched
}

func (e *styleEngine) applyMatching(rules []Rule, n *Node, st *Style, parent *Style, budget *matchBudget) {
	e.applyMatched(e.matchingRules(rules, n, budget), st, parent)
}

func (e *styleEngine) matchingIndex(idx *ruleIndex, n *Node) []Rule {
	return e.matchingIndexRules(idx, n)
}

// matchingIndexRules matches the indexed author rules for one element. Rules
// are read from their buckets in place; only the rules that actually match are
// copied into the result for the cascade.
func (e *styleEngine) matchingIndexRules(idx *ruleIndex, n *Node) []Rule {
	var matched []Rule
	i, stop := 0, false
	eachCandidate(idx, n, func(r *Rule) {
		if stop {
			return
		}
		if i&63 == 0 && e.outOfTime() {
			stop = true
			return
		}
		i++
		if r.Media != "" && !e.mediaMatches(r.Media) {
			return
		}
		e.matchBudget.reset()
		if r.Selector.matchWith(n, e.matchBudget) {
			matched = append(matched, *r)
		}
	})
	return matched
}

// computePseudo builds a generated ::before/::after box when its rule sets
// content. An empty string produces the aspect-ratio box; a literal string
// carries text; functional values were already rejected while parsing.
func (e *styleEngine) computePseudo(n *Node, parent *Style, pseudo string) *Style {
	idx := e.beforeIndex
	if pseudo == "after" {
		idx = e.afterIndex
	}
	matched := e.matchingPseudo(idx, n, pseudo)
	if len(matched) == 0 {
		return nil
	}
	st := inheritStyle(parent)
	e.applyMatched(matched, st, parent)
	e.resolveStyleUnits(st)
	if !st.ContentSet || st.Display == "none" || st.Hidden {
		return nil
	}
	return st
}

func (e *styleEngine) matchingPseudo(idx *ruleIndex, n *Node, pseudo string) []Rule {
	var matched []Rule
	i, stop := 0, false
	eachCandidate(idx, n, func(r *Rule) {
		if stop {
			return
		}
		if i&63 == 0 && e.outOfTime() {
			stop = true
			return
		}
		i++
		if r.Media != "" && !e.mediaMatches(r.Media) {
			return
		}
		e.matchBudget.reset()
		if r.Selector.matchPseudoWith(n, pseudo, e.matchBudget) {
			matched = append(matched, *r)
		}
	})
	return matched
}

func (e *styleEngine) applyMatched(matched []Rule, st, parent *Style) {
	applyMatchedSorted(matched, st, parent, false, declCustom, e.outOfTime)
	applyMatchedSorted(matched, st, parent, true, declCustom, e.outOfTime)
	applyMatchedSorted(matched, st, parent, false, declNormal, e.outOfTime)
	applyMatchedSorted(matched, st, parent, true, declNormal, e.outOfTime)
}

// applyMatchedSorted applies one declaration class from a matched rule list.
// Custom properties for every winning rule are applied before any normal
// declaration, so an inline custom property can feed a class rule's var()
// even though the class rule matched first. Sorting the same slice for each
// pass avoids a per-element copy of the matched rules.
func applyMatchedSorted(matched []Rule, st, parent *Style, important bool, pass declPass, abort func() bool) {
	sortMatchedRules(matched, important)
	applyMatchedPass(matched, st, parent, important, pass, abort)
}

func applyMatchedPass(matched []Rule, st, parent *Style, important bool, pass declPass, abort func() bool) {
	base := parentSize(parent)
	for _, r := range matched {
		applyDeclsPass(st, r.Decls, parent, important, base, pass, abort)
	}
}

func sortMatchedRules(matched []Rule, important bool) {
	if len(matched) == 0 {
		return
	}
	sort.SliceStable(matched, func(i, j int) bool {
		a, b := matched[i], matched[j]
		if la, lb := layerPriority(a.Layer, important), layerPriority(b.Layer, important); la != lb {
			return la < lb
		}
		for k := 0; k < 3; k++ {
			if a.Selector.Spec[k] != b.Selector.Spec[k] {
				return a.Selector.Spec[k] < b.Selector.Spec[k]
			}
		}
		return a.Order < b.Order
	})
}

// layerPriority orders rules for the cascade. Higher values win; the slice is
// sorted ascending and applied in order, so the highest priority is last.
func layerPriority(layer int, important bool) int {
	if important {
		if layer == 0 {
			return math.MinInt
		}
		return -layer
	}
	if layer == 0 {
		return math.MaxInt
	}
	return layer
}

// nodeStyle computes one element's style against its parent's, exactly as the
// full pass does. A node with no inheritance payload bypasses the cascade when
// the style pass is out of time, matching computeAll.
func (e *styleEngine) nodeStyle(n *Node, parent *Style) *Style {
	st := inheritStyle(parent)
	if !e.outOfTime() {
		e.applyMatching(e.ua, n, st, parent, e.uaBudget)
		ApplyPresentationAttrs(n, st)
		author := e.matchingIndex(e.authorIndex, n)
		var inline []Declaration
		if s := n.Attr("style"); s != "" {
			inline = ParseDeclarations(s)
		}
		base := parentSize(parent)
		// Every custom property, including inline overrides, is in place before
		// any normal declaration expands var(). An inline `--pane-width` must be
		// visible to a class rule's `width:var(--pane-width)`.
		applyMatchedSorted(author, st, parent, false, declCustom, e.outOfTime)
		applyDeclsPass(st, inline, parent, false, base, declCustom, e.outOfTime)
		applyMatchedSorted(author, st, parent, true, declCustom, e.outOfTime)
		applyDeclsPass(st, inline, parent, true, base, declCustom, e.outOfTime)
		applyMatchedSorted(author, st, parent, false, declNormal, e.outOfTime)
		applyDeclsPass(st, inline, parent, false, base, declNormal, e.outOfTime)
		applyMatchedSorted(author, st, parent, true, declNormal, e.outOfTime)
		applyDeclsPass(st, inline, parent, true, base, declNormal, e.outOfTime)
	}
	e.resolveStyleUnits(st)
	if st.BorderColor.Set && st.BorderColor.A == 0 {
		// A transparent border is invisible in a terminal and should not
		// reserve a whole cell row or column around a small badge.
		for i := range st.BorderStyle {
			st.BorderStyle[i] = false
		}
	}
	if n.Tag == "html" && st.FontSize > 0 {
		// rem on the root element itself uses the initial font size; rem in
		// the rest of the document follows the root's computed size.
		e.rootFontPx = st.FontSize
	}
	if clipHidesContent(st.Clip) {
		st.Display = "none"
	}
	// Common screen-reader-only pattern: a 1px clipped box. Rendering it
	// would produce one character per line, so hide it.
	if st.Overflow == "hidden" && st.Width.Set && st.Width.U == UnitPX && st.Width.V <= 1 &&
		st.Height.Set && st.Height.U == UnitPX && st.Height.V <= 1 {
		st.Display = "none"
	}
	if (n.Tag == "body" || n.Tag == "html") && st.Hidden {
		// Treat body/html visibility:hidden as the common anti-FOUC guard
		// that scripts remove; the rest of the document is already being
		// rendered, so inheriting it would only hide fixed chrome.
		st.Hidden = false
	}
	n.Style = st
	return st
}

// computeNode computes the style of one element on demand, walking from the
// document root down so inherited values and ancestor selectors match a full
// pass. It is used when script measurement or getComputedStyle asks about an
// element created after the last layout.
func (e *styleEngine) computeNode(n *Node) *Style {
	if n == nil {
		return nil
	}
	if n.Type == TextNode {
		if n.Parent != nil {
			return n.Parent.Style
		}
		return nil
	}
	var chain []*Node
	for x := n; x != nil && x.Type != DocumentNode; x = x.Parent {
		chain = append(chain, x)
	}
	parent := defaultStyle()
	for i := len(chain) - 1; i >= 0; i-- {
		parent = e.nodeStyle(chain[i], parent)
	}
	return n.Style
}

// NewStyleEngine builds the cascade engine for one layout pass.
func NewStyleEngine(author []Rule, viewportPx int) *StyleEngine {
	return newStyleEngine(author, viewportPx)
}

// NewStyleEngineDeadline is NewStyleEngine with a cooperative deadline.
func NewStyleEngineDeadline(author []Rule, viewportPx int, deadline time.Time) *StyleEngine {
	return newStyleEngineDeadline(author, viewportPx, deadline)
}

// DefaultStyle returns the style an element starts from.
func DefaultStyle() *Style { return defaultStyle() }

// SetViewportHeight sets the CSS-pixel viewport height for this pass.
func (e *StyleEngine) SetViewportHeight(h float64) { e.viewportH = h }

// SetDark selects the dark color-scheme media query.
func (e *StyleEngine) SetDark(dark bool) { e.dark = dark }

// ComputeAll computes styles for the whole tree.
func (e *StyleEngine) ComputeAll(root *Node) map[*Node]*Style { return e.computeAll(root) }

// ComputeNode computes one element on demand.
func (e *StyleEngine) ComputeNode(n *Node) *Style { return e.computeNode(n) }

// Expired reports whether the style/layout deadline was reached.
func (e *StyleEngine) Expired() bool { return e.expired }
