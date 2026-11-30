package engine

import (
	"strings"

	"github.com/grafana/sobek"
)

// runInsertedStylesheet loads a <link rel=stylesheet> inserted through a DOM
// method and queues its load event. The fetch and parse happen immediately so
// the next layout uses the rules; the event itself is queued because Vite's
// preload helper attaches its load listener after appendChild returns.
func (j *jsRuntime) runInsertedStylesheet(n *Node) {
	if j == nil || j.page == nil || n == nil || n.Tag != "link" {
		return
	}
	rel := strings.ToLower(strings.TrimSpace(n.Attr("rel")))
	if !strings.Contains(rel, "stylesheet") || strings.TrimSpace(n.Attr("href")) == "" {
		return
	}
	if !j.scriptConnected(n) {
		return
	}
	if j.host != nil && !j.host.InsertStylesheet(n) {
		return
	}
	j.fireNodeEventLater(n, "load")
}

// fireNodeEventLater dispatches a DOM event after the current script returns,
// so listeners registered right after an insertion see it.
func (j *jsRuntime) fireNodeEventLater(n *Node, typ string) {
	fn := j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		j.FireNodeEvent(n, typ)
		return sobek.Undefined()
	})
	j.setTimer(sobek.FunctionCall{Arguments: []sobek.Value{fn, j.vm.ToValue(0)}}, false)
}

// insertStylesheet fetches and parses one dynamic stylesheet link into the
// author cascade. The rules are ordered after every existing author rule, as
// later stylesheets must win.
func (b *Session) insertStylesheet(n *Node) bool {
	if b == nil || b.Page == nil || n == nil {
		return false
	}
	href := strings.TrimSpace(n.Attr("href"))
	rel := strings.ToLower(strings.TrimSpace(n.Attr("rel")))
	if href == "" || !strings.Contains(rel, "stylesheet") {
		return false
	}
	if b.Page.dynamicSheets == nil {
		b.Page.dynamicSheets = make(map[*Node]string)
	}
	if prev, ok := b.Page.dynamicSheets[n]; ok && prev == href {
		return true
	}
	b.Page.dynamicSheets[n] = href
	if b.loader == nil {
		return true
	}
	base := b.Page.Base
	if base == nil {
		base = b.Page.URL
	}
	// The one-link wrapper keeps the collector from re-reading stylesheets the
	// page already has.
	wrapper := &Node{Type: DocumentNode, Children: []*Node{n}}
	rules := b.loader.CollectStylesheets(b.jsRequestContext(), wrapper, base)
	if len(rules) == 0 {
		return true
	}
	if room := maxAuthorRules - len(b.Page.Author); room < len(rules) {
		if room <= 0 {
			return true
		}
		rules = rules[:room]
	}
	order := 0
	for i := range b.Page.Author {
		if b.Page.Author[i].Order >= order {
			order = b.Page.Author[i].Order + 1
		}
	}
	for i := range rules {
		rules[i].Order = order
		order++
	}
	b.Page.Author = append(b.Page.Author, rules...)
	return true
}
