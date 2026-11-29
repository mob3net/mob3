package engine

import (
	"github.com/grafana/sobek"
)

func (j *jsRuntime) nodeArray(nodes []*Node) sobek.Value {
	vals := make([]interface{}, 0, len(nodes))
	for _, n := range nodes {
		vals = append(vals, j.wrap(n))
	}
	return j.vm.NewArray(vals...)
}

// liveNodeCollection exposes children/childNodes as a live array-like
// collection. A snapshot may be valid for static markup, but libraries move
// children in a loop such as `while (collection[0]) parent.appendChild(collection[0])`;
// with a snapshot that loop never advances.
func (j *jsRuntime) liveNodeCollection(n *Node, elements bool) sobek.Value {
	target := j.vm.NewObject()
	list := func() []*Node {
		if n == nil {
			return nil
		}
		if elements {
			return elementChildren(n)
		}
		return n.Children
	}
	handler := &sobek.ProxyTrapConfig{
		Get: func(_ *sobek.Object, property string, _ sobek.Value) sobek.Value {
			switch property {
			case "length":
				return j.vm.ToValue(len(list()))
			case "item":
				return j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
					kids := list()
					index := int(call.Argument(0).ToInteger())
					if index < 0 || index >= len(kids) {
						return sobek.Null()
					}
					return j.wrap(kids[index])
				})
			}
			return nil
		},
		GetIdx: func(_ *sobek.Object, index int, _ sobek.Value) sobek.Value {
			kids := list()
			if index < 0 || index >= len(kids) {
				return sobek.Undefined()
			}
			return j.wrap(kids[index])
		},
		HasIdx: func(_ *sobek.Object, index int) bool {
			return index >= 0 && index < len(list())
		},
		GetSym: func(_ *sobek.Object, sym *sobek.Symbol, _ sobek.Value) sobek.Value {
			if sym != sobek.SymIterator {
				return nil
			}
			return j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
				index := 0
				iterator := j.vm.NewObject()
				iterator.Set("next", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
					kids := list()
					result := j.vm.NewObject()
					if index >= len(kids) {
						result.Set("done", j.vm.ToValue(true))
						result.Set("value", sobek.Undefined())
						return result
					}
					result.Set("done", j.vm.ToValue(false))
					result.Set("value", j.wrap(kids[index]))
					index++
					return result
				}))
				return iterator
			})
		},
	}
	return j.vm.ToValue(j.vm.NewProxy(target, handler))
}

func (j *jsRuntime) setInnerHTML(n *Node, html string) {
	html, ok := j.domText(html)
	if !ok {
		return
	}
	// Script and style content is raw text: assigning a string containing `<`
	// must not start a tag. Bundlers usually set textContent, but consent
	// stubs and older loaders use innerHTML on a script element, where parsing
	// the code as markup silently deletes everything from the first `<` to the
	// next `>`.
	if n != nil && (n.Tag == "script" || n.Tag == "style") {
		if html != "" && !j.reserveDOMNode(1) {
			return
		}
		for _, c := range n.Children {
			c.Parent = nil
		}
		n.Children = nil
		if html != "" {
			n.Children = append(n.Children, &Node{Type: TextNode, Text: html, Parent: n})
		}
		j.markDirty()
		return
	}
	wrapper := ParseHTML("<html><body>" + html + "</body></html>")
	body := wrapper.FindFirst("body")
	if body != nil && !j.reserveDOMNode(countNodes(body)) {
		return
	}
	for _, c := range n.Children {
		c.Parent = nil
	}
	n.Children = nil
	if body != nil {
		for _, c := range body.Children {
			c.Parent = n
			n.Children = append(n.Children, c)
		}
	}
	j.markDirty()
}
