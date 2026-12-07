package engine

import (
	"context"
	"html"
	"image"
	"strings"
)

// NodeType is the kind of a DOM node.
type NodeType int

const (
	DocumentNode NodeType = iota
	ElementNode
	TextNode
)

// Attr is a single HTML attribute.
type Attr struct {
	Key   string
	Value string
}

// Node is a minimal DOM node. Parsing produces a tree of Document, Element and
// Text nodes. Style is filled in by the cascade stage, Img by the loader.
type Node struct {
	Type     NodeType
	Tag      string
	Attrs    []Attr
	Text     string
	Parent   *Node
	Children []*Node

	Style *Style
	Img   image.Image

	// Before and After hold generated ::before/::after styles. Empty boxes
	// (the aspect-ratio pattern) and literal text content both participate in
	// layout.
	Before *Style
	After  *Style

	// Image load state, used by the loader and painter.
	ImgFailed bool
	ImgSrc    string

	// Editable form state.
	Value        string
	ValueSet     bool
	InputFocused bool
	InputCursor  int // byte offset of the caret while focused
	// TextareaScroll is the first visible display row of a focused or scrolled
	// textarea. Other text controls leave it at zero.
	TextareaScroll int
	// Selected file metadata for input type=file. The token names an
	// app-registered reader in the host; the engine never sees a path or bytes.
	FileName  string
	FileType  string
	FileToken string
	FileSize  int64
	// Parsed default state, restored by form.reset(). Scripts changing the
	// checked/selected attributes after parsing do not move this baseline.
	DefaultChecked  bool
	DefaultSelected bool
	// Hovered marks the pointer's element chain for CSS :hover matching.
	Hovered bool
	// Focused marks the element the user is focused on for :focus and
	// :focus-visible; FocusWithin marks it and its ancestors for :focus-within.
	Focused     bool
	FocusWithin bool

	// HTMLDialogElement state.
	DialogReturnValue string

	// Namespace is the XML namespace a createElementNS element was made in.
	// Parsed HTML elements leave it empty and are resolved from their tag.
	Namespace string

	// ShadowRoot and ShadowMode hold the detached tree made by
	// Element.attachShadow. Shadow content is not laid out or matched by page
	// selectors; ShadowMode is "open" or "closed".
	ShadowRoot *Node
	ShadowMode string

	// Cached class attribute split, reused by selector matching. The raw value
	// is kept so mutations invalidate the cache without explicit bookkeeping.
	classRaw    string
	classList   []string
	classCached bool
}

// Attr returns the value of an attribute, case-insensitively for the key.
func (n *Node) Attr(key string) string {
	if n == nil {
		return ""
	}
	for i := range n.Attrs {
		if n.Attrs[i].Key == key {
			return n.Attrs[i].Value
		}
	}
	return ""
}

// HasAttr reports whether the attribute is present.
func (n *Node) HasAttr(key string) bool {
	if n == nil {
		return false
	}
	for i := range n.Attrs {
		if n.Attrs[i].Key == key {
			return true
		}
	}
	return false
}

// ClassList splits the class attribute. The result is cached until the
// attribute value changes; selector matching calls this for every rule and
// element, so re-splitting the string there is expensive.
func (n *Node) ClassList() []string {
	if n == nil {
		return nil
	}
	v := n.Attr("class")
	if n.classCached && n.classRaw == v {
		return n.classList
	}
	n.classRaw = v
	n.classCached = true
	if v == "" {
		n.classList = nil
	} else {
		n.classList = strings.Fields(v)
	}
	return n.classList
}

// IsElement reports whether n is an element with the given tag.
func (n *Node) IsElement(tag string) bool {
	return n != nil && n.Type == ElementNode && n.Tag == tag
}

// TextContent concatenates the text below n.
func (n *Node) TextContent() string {
	if n == nil {
		return ""
	}
	if n.Type == TextNode {
		return n.Text
	}
	var b strings.Builder
	var walk func(*Node)
	walk = func(x *Node) {
		for _, c := range x.Children {
			if c.Type == TextNode {
				b.WriteString(c.Text)
			} else {
				walk(c)
			}
		}
	}
	walk(n)
	return b.String()
}

// FindFirst returns the first descendant element with the given tag.
func (n *Node) FindFirst(tag string) *Node {
	if n == nil {
		return nil
	}
	for _, c := range n.Children {
		if c.Type != ElementNode {
			continue
		}
		if c.Tag == tag {
			return c
		}
		if f := c.FindFirst(tag); f != nil {
			return f
		}
	}
	return nil
}

// FindAll returns all descendant elements matching fn in document order.
func (n *Node) FindAll(fn func(*Node) bool) []*Node {
	var out []*Node
	var walk func(*Node)
	walk = func(x *Node) {
		for _, c := range x.Children {
			if c.Type != ElementNode {
				continue
			}
			if fn(c) {
				out = append(out, c)
			}
			walk(c)
		}
	}
	if n != nil {
		walk(n)
	}
	return out
}

var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

var rawTextElements = map[string]bool{
	"script": true, "style": true, "title": true, "textarea": true,
	"xmp": true, "plaintext": true,
}

var blockClosersP = map[string]bool{
	"address": true, "article": true, "aside": true, "blockquote": true,
	"details": true, "div": true, "dl": true, "fieldset": true,
	"figcaption": true, "figure": true, "footer": true, "form": true,
	"h1": true, "h2": true, "h3": true, "h4": true, "h5": true, "h6": true,
	"header": true, "hr": true, "main": true, "nav": true, "ol": true,
	"p": true, "pre": true, "section": true, "table": true, "ul": true,
}

type htmlParser struct {
	s     string
	i     int
	root  *Node
	stack []*Node
	// pOpen is the stack index of the open <p>, or -1. Tracking it keeps the
	// implicit-close check O(1) instead of scanning the whole open stack for
	// every block element.
	pOpen int
	// text accumulates adjacent text chunks so a long run of ignored markup
	// does not copy the same growing string once per chunk.
	text       []string
	textParent *Node
	ctx        context.Context
	nextCheck  int
	stopped    bool
}

// maxParseDepth caps how deep the open-element stack grows. Browsers cap DOM
// depth the same way; it also bounds the per-tag stack scans below.
const maxParseDepth = 512

const MaxParseDepth = maxParseDepth

// ParseHTML parses an HTML document into a DOM tree. It is deliberately
// forgiving: unknown tags become plain elements and unmatched end tags are
// dropped.
func ParseHTML(src string) *Node {
	return parseHTML(src, nil)
}

// ParseHTMLContext parses an HTML document with a cancellation/deadline. A
// stopped parse returns the partial tree built so far.
func ParseHTMLContext(ctx context.Context, src string) *Node {
	return parseHTML(src, ctx)
}

func parseHTML(src string, ctx context.Context) *Node {
	src = strings.ReplaceAll(src, "\r\n", "\n")
	src = strings.ReplaceAll(src, "\r", "\n")
	src = strings.ReplaceAll(src, "\x00", "")
	p := &htmlParser{s: src, pOpen: -1, ctx: ctx}
	p.root = &Node{Type: DocumentNode}
	p.stack = []*Node{p.root}
	for p.i < len(p.s) {
		if p.checkStop() {
			break
		}
		if p.s[p.i] == '<' && p.parseMarkup() {
			continue
		}
		p.parseText()
	}
	p.flushText()
	return p.root
}

// checkStop polls the parse context every few kilobytes so a long document
// does not run to completion after the load was cancelled.
func (p *htmlParser) checkStop() bool {
	if p.ctx == nil || p.stopped || p.i < p.nextCheck {
		return p.stopped
	}
	p.nextCheck = p.i + 8192
	if p.ctx.Err() != nil {
		p.stopped = true
	}
	return p.stopped
}

func (p *htmlParser) top() *Node { return p.stack[len(p.stack)-1] }

func (p *htmlParser) addChild(n *Node) *Node {
	p.flushText()
	return p.appendChild(n)
}

func (p *htmlParser) appendChild(n *Node) *Node {
	if n.Type == ElementNode {
		switch n.Tag {
		case "input":
			n.DefaultChecked = n.HasAttr("checked")
		case "option":
			n.DefaultSelected = n.HasAttr("selected")
		}
	}
	parent := p.top()
	n.Parent = parent
	parent.Children = append(parent.Children, n)
	return n
}

// flushText joins the pending text run into one node beside the parent it
// started in. Joining once avoids the repeated copying that made
// `a</x>a</x>…` quadratic.
func (p *htmlParser) flushText() {
	if len(p.text) == 0 {
		return
	}
	parent := p.textParent
	if parent == nil {
		parent = p.top()
	}
	s := strings.Join(p.text, "")
	p.text = p.text[:0]
	p.textParent = nil
	n := &Node{Type: TextNode, Text: s, Parent: parent}
	parent.Children = append(parent.Children, n)
}

func (p *htmlParser) addText(s string) {
	if s == "" {
		return
	}
	parent := p.top()
	if p.textParent != parent {
		p.flushText()
		p.textParent = parent
	}
	p.text = append(p.text, s)
}

func (p *htmlParser) parseText() {
	start := p.i
	for p.i < len(p.s) && p.s[p.i] != '<' {
		if p.checkStop() {
			return
		}
		p.i++
	}
	if p.i == start {
		p.addText(string(p.s[p.i]))
		p.i++
		return
	}
	p.addText(Unescape(p.s[start:p.i]))
}

// parseMarkup consumes one markup construct. It returns false when the '<' is
// not actually the start of markup, so the caller can treat it as text.
func (p *htmlParser) parseMarkup() bool {
	if p.i+1 >= len(p.s) {
		return false
	}
	switch c := p.s[p.i+1]; {
	case c == '!':
		if strings.HasPrefix(p.s[p.i:], "<!--") {
			if j := strings.Index(p.s[p.i+4:], "-->"); j >= 0 {
				p.i += 4 + j + 3
			} else {
				p.i = len(p.s)
			}
			return true
		}
		p.skipToGT()
		return true
	case c == '?':
		p.skipToGT()
		return true
	case c == '/':
		if p.i+2 < len(p.s) && isNameStart(p.s[p.i+2]) {
			p.parseEndTag()
			return true
		}
		return false
	case isNameStart(c):
		p.parseStartTag()
		return true
	}
	return false
}

func (p *htmlParser) skipToGT() {
	if j := strings.IndexByte(p.s[p.i:], '>'); j >= 0 {
		p.i += j + 1
	} else {
		p.i = len(p.s)
	}
}

func isNameStart(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isNameChar(c byte) bool {
	return isNameStart(c) || c >= '0' && c <= '9' || c == '-' || c == '_' || c == ':' || c == '.'
}

func (p *htmlParser) parseEndTag() {
	p.i += 2 // "</"
	start := p.i
	for p.i < len(p.s) && isNameChar(p.s[p.i]) {
		p.i++
	}
	tag := strings.ToLower(p.s[start:p.i])
	p.skipToGT()
	p.closeTag(tag)
}

func (p *htmlParser) closeTag(tag string) {
	for i := len(p.stack) - 1; i >= 1; i-- {
		if p.stack[i].Tag == tag {
			p.truncate(i)
			return
		}
	}
}

// truncate pops the stack to n elements, keeping the p-open index in sync.
func (p *htmlParser) truncate(n int) {
	if n < 1 {
		n = 1
	}
	if n >= len(p.stack) {
		return
	}
	p.flushText()
	if p.pOpen >= n {
		p.pOpen = -1
	}
	p.stack = p.stack[:n]
}

// closeP closes the nearest open <p>, if any. Nested <p> tags are impossible
// because <p> itself is a block closer, so the tracked index needs no scan.
func (p *htmlParser) closeP() {
	if p.pOpen >= 1 {
		p.truncate(p.pOpen)
	}
}

// closeWhileTop pops only while the current top element is in tags. Unlike
// closeIfOpen it can never cross a table/list boundary, so nested structures
// keep their parent chain intact.
func (p *htmlParser) closeWhileTop(tags ...string) {
	for len(p.stack) > 1 {
		top := p.stack[len(p.stack)-1].Tag
		found := false
		for _, t := range tags {
			if top == t {
				found = true
				break
			}
		}
		if !found {
			return
		}
		p.truncate(len(p.stack) - 1)
	}
}

func (p *htmlParser) parseStartTag() {
	p.i++ // '<'
	start := p.i
	for p.i < len(p.s) && isNameChar(p.s[p.i]) {
		p.i++
	}
	tag := strings.ToLower(p.s[start:p.i])

	var attrs []Attr
	selfClose := false
	for p.i < len(p.s) {
		for p.i < len(p.s) && isSpaceByte(p.s[p.i]) {
			p.i++
		}
		if p.i >= len(p.s) {
			break
		}
		if p.s[p.i] == '>' {
			p.i++
			break
		}
		if p.s[p.i] == '/' {
			if p.i+1 < len(p.s) && p.s[p.i+1] == '>' {
				selfClose = true
				p.i += 2
				break
			}
			p.i++
			continue
		}
		// attribute name
		as := p.i
		for p.i < len(p.s) && !isSpaceByte(p.s[p.i]) && p.s[p.i] != '=' && p.s[p.i] != '>' && p.s[p.i] != '/' {
			p.i++
		}
		name := strings.ToLower(p.s[as:p.i])
		for p.i < len(p.s) && isSpaceByte(p.s[p.i]) {
			p.i++
		}
		val := ""
		if p.i < len(p.s) && p.s[p.i] == '=' {
			p.i++
			for p.i < len(p.s) && isSpaceByte(p.s[p.i]) {
				p.i++
			}
			if p.i < len(p.s) && (p.s[p.i] == '"' || p.s[p.i] == '\'') {
				q := p.s[p.i]
				p.i++
				vs := p.i
				for p.i < len(p.s) && p.s[p.i] != q {
					p.i++
				}
				val = p.s[vs:p.i]
				if p.i < len(p.s) {
					p.i++
				}
			} else {
				vs := p.i
				for p.i < len(p.s) && !isSpaceByte(p.s[p.i]) && p.s[p.i] != '>' {
					p.i++
				}
				val = p.s[vs:p.i]
			}
		}
		if name != "" {
			attrs = append(attrs, Attr{Key: name, Value: UnescapeAttr(val)})
		}
	}
	_ = selfClose

	// Raw-text elements swallow everything up to their end tag.
	if rawTextElements[tag] {
		needle := "</" + tag
		idx := indexFoldASCII(p.s[p.i:], needle)
		var content string
		if idx >= 0 {
			content = p.s[p.i : p.i+idx]
			if gt := strings.IndexByte(p.s[p.i+idx:], '>'); gt >= 0 {
				p.i += idx + gt + 1
			} else {
				p.i = len(p.s)
			}
		} else {
			content = p.s[p.i:]
			p.i = len(p.s)
		}
		if tag == "title" {
			p.addElementRaw(tag, attrs, content, true)
		} else {
			// Keep raw_text content (including script source) in the tree;
			// the UA stylesheet hides these elements from layout.
			p.addElementRaw(tag, attrs, content, false)
		}
		return
	}

	// Implicit closes for common HTML structures. These are deliberately
	// scoped to the current container so nested tables/lists survive.
	switch tag {
	case "li":
		p.closeWhileTop("p", "li")
	case "dt", "dd":
		p.closeWhileTop("p", "dt", "dd")
	case "tr":
		p.closeWhileTop("td", "th", "tr")
	case "td", "th":
		p.closeWhileTop("td", "th")
	case "thead", "tbody", "tfoot":
		p.closeWhileTop("td", "th", "tr")
	case "option":
		p.closeWhileTop("option")
	default:
		if blockClosersP[tag] {
			p.closeP()
		}
	}

	n := &Node{Type: ElementNode, Tag: tag, Attrs: attrs}
	p.addChild(n)
	if !voidElements[tag] && !selfClose && len(p.stack) < maxParseDepth {
		p.stack = append(p.stack, n)
		if tag == "p" {
			p.pOpen = len(p.stack) - 1
		}
	}
}

// indexFoldASCII reports the first byte index of needle in s, comparing ASCII
// letters case-insensitively. It scans the original string instead of a
// strings.ToLower copy because folding can change byte length for some
// characters (U+0130 and friends), which used to shift the raw-text end-tag
// position and truncate long scripts.
func indexFoldASCII(s, needle string) int {
	if needle == "" {
		return 0
	}
	for i := 0; i+len(needle) <= len(s); {
		j := strings.IndexByte(s[i:], needle[0])
		if j < 0 {
			return -1
		}
		i += j
		if len(s)-i < len(needle) {
			return -1
		}
		match := true
		for k := 0; k < len(needle); k++ {
			c := s[i+k]
			if c >= 'A' && c <= 'Z' {
				c += 'a' - 'A'
			}
			if c != needle[k] {
				match = false
				break
			}
		}
		if match {
			return i
		}
		i++
	}
	return -1
}

func (p *htmlParser) addElementRaw(tag string, attrs []Attr, content string, unescape bool) {
	n := &Node{Type: ElementNode, Tag: tag, Attrs: attrs}
	p.addChild(n)
	if content != "" {
		if unescape {
			content = Unescape(content)
		}
		c := &Node{Type: TextNode, Text: content, Parent: n}
		n.Children = append(n.Children, c)
	}
}

// partialRef reports whether the decode consumed only a prefix of a named
// reference, as it does for "&notit;" (matching "&not"). The unconsumed tail
// and the terminating semicolon remain in the result, so an attribute value
// keeps such input literal the way the HTML attribute rule requires.
func partialRef(decoded, name string) bool {
	for k := 1; k < len(name); k++ {
		if strings.HasSuffix(decoded, name[k:]+";") {
			return true
		}
	}
	return false
}

// isRefByte reports whether c can appear inside a named or numeric character
// reference. Entity names are ASCII alphanumeric; numeric references add '#'.
func isRefByte(c byte) bool {
	return c == '#' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

func isSpaceByte(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\f' || c == '\v' || c == '\r'
}

// Unescape decodes HTML character references in text through the standard
// library's full HTML5 entity table, including the legacy forms that omit the
// semicolon and the numeric replacement rules browsers apply.
func Unescape(s string) string {
	return html.UnescapeString(s)
}

// UnescapeAttr decodes attribute values and leaves bare ampersands alone: a
// query string such as "?a=1&region=2" must not turn into "?a=1®ion=2". Only
// semicolon-terminated references decode, and a named reference that decodes
// only partially, such as "&notit;", stays literal.
func UnescapeAttr(s string) string {
	if !strings.ContainsRune(s, '&') {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if s[i] != '&' {
			b.WriteByte(s[i])
			i++
			continue
		}
		j := i + 1
		for j < len(s) && j-i <= 34 && isRefByte(s[j]) {
			j++
		}
		if j > i+1 && j < len(s) && s[j] == ';' {
			ref := s[i : j+1]
			v := html.UnescapeString(ref)
			if v != ref && (s[i+1] == '#' || !partialRef(v, s[i+1:j])) {
				b.WriteString(v)
				i = j + 1
				continue
			}
		}
		b.WriteByte('&')
		i++
	}
	return b.String()
}

// EscapeHTML escapes text for error pages.
func EscapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;")
	return r.Replace(s)
}
