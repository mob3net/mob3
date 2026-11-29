package engine

import (
	"strconv"
	"strings"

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

// nodeListIterator returns the default array iterator over a live node list.
func (j *jsRuntime) nodeListIterator(list func() []*Node) sobek.Value {
	return j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		index := 0
		iterator := j.vm.NewObject()
		_ = iterator.Set("next", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
			nodes := list()
			result := j.vm.NewObject()
			if index >= len(nodes) {
				_ = result.Set("done", j.vm.ToValue(true))
				_ = result.Set("value", sobek.Undefined())
				return result
			}
			_ = result.Set("done", j.vm.ToValue(false))
			_ = result.Set("value", j.wrap(nodes[index]))
			index++
			return result
		}))
		return iterator
	})
}

// namedNodeCollection exposes a live array-like collection with index, length,
// item(), namedItem() and named property access by name or id. groupNames
// returns a RadioNodeList-style group for duplicate names (form.elements);
// document-level collections return the first match.
func (j *jsRuntime) namedNodeCollection(list func() []*Node, groupNames bool) sobek.Value {
	target := j.vm.NewObject()
	itemAt := func(nodes []*Node, i int) sobek.Value {
		if i < 0 || i >= len(nodes) {
			return sobek.Null()
		}
		return j.wrap(nodes[i])
	}
	handler := &sobek.ProxyTrapConfig{
		Get: func(_ *sobek.Object, property string, _ sobek.Value) sobek.Value {
			switch property {
			case "length":
				return j.vm.ToValue(len(list()))
			case "item":
				return j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
					return itemAt(list(), int(call.Argument(0).ToInteger()))
				})
			case "namedItem":
				return j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
					return j.namedCollectionItem(namedNodes(list(), call.Argument(0).String()), groupNames)
				})
			}
			if i, err := strconv.Atoi(property); err == nil && strconv.Itoa(i) == property {
				return itemAt(list(), i)
			}
			if matches := namedNodes(list(), property); len(matches) > 0 {
				return j.namedCollectionItem(matches, groupNames)
			}
			return nil
		},
		GetIdx: func(_ *sobek.Object, index int, _ sobek.Value) sobek.Value {
			return itemAt(list(), index)
		},
		HasIdx: func(_ *sobek.Object, index int) bool {
			return index >= 0 && index < len(list())
		},
		GetSym: func(_ *sobek.Object, sym *sobek.Symbol, _ sobek.Value) sobek.Value {
			if sym != sobek.SymIterator {
				return nil
			}
			return j.nodeListIterator(list)
		},
	}
	return j.vm.ToValue(j.vm.NewProxy(target, handler))
}

func namedNodes(nodes []*Node, name string) []*Node {
	if name == "" {
		return nil
	}
	var out []*Node
	for _, n := range nodes {
		if n == nil {
			continue
		}
		if AttrValue(n, "name") == name || AttrValue(n, "id") == name {
			out = append(out, n)
		}
	}
	return out
}

func (j *jsRuntime) namedCollectionItem(nodes []*Node, group bool) sobek.Value {
	if len(nodes) == 0 {
		return sobek.Null()
	}
	if len(nodes) == 1 || !group {
		return j.wrap(nodes[0])
	}
	return j.namedNodeGroup(nodes)
}

// namedNodeGroup is the RadioNodeList-style result for duplicate names in a
// form. Its value is the checked radio/checkbox value and can be assigned to
// check the matching control.
func (j *jsRuntime) namedNodeGroup(nodes []*Node) sobek.Value {
	list := func() []*Node { return nodes }
	target := j.vm.NewObject()
	itemAt := func(i int) sobek.Value {
		if i < 0 || i >= len(nodes) {
			return sobek.Null()
		}
		return j.wrap(nodes[i])
	}
	handler := &sobek.ProxyTrapConfig{
		Get: func(_ *sobek.Object, property string, _ sobek.Value) sobek.Value {
			switch property {
			case "length":
				return j.vm.ToValue(len(nodes))
			case "item":
				return j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
					return itemAt(int(call.Argument(0).ToInteger()))
				})
			case "value":
				return j.vm.ToValue(namedGroupValue(nodes))
			}
			if i, err := strconv.Atoi(property); err == nil && strconv.Itoa(i) == property {
				return itemAt(i)
			}
			return nil
		},
		Set: func(_ *sobek.Object, property string, value sobek.Value, _ sobek.Value) bool {
			if property == "value" {
				setNamedGroupValue(nodes, value.String())
				j.markDirty()
			} else {
				_ = target.Set(property, value)
			}
			return true
		},
		GetIdx: func(_ *sobek.Object, index int, _ sobek.Value) sobek.Value {
			return itemAt(index)
		},
		HasIdx: func(_ *sobek.Object, index int) bool {
			return index >= 0 && index < len(nodes)
		},
		GetSym: func(_ *sobek.Object, sym *sobek.Symbol, _ sobek.Value) sobek.Value {
			if sym != sobek.SymIterator {
				return nil
			}
			return j.nodeListIterator(list)
		},
	}
	return j.vm.ToValue(j.vm.NewProxy(target, handler))
}

func isCheckableControl(n *Node) bool {
	if n == nil || n.Tag != "input" {
		return false
	}
	switch strings.ToLower(strings.TrimSpace(n.Attr("type"))) {
	case "radio", "checkbox":
		return true
	}
	return false
}

func namedGroupValue(nodes []*Node) string {
	for _, n := range nodes {
		if isCheckableControl(n) && n.HasAttr("checked") {
			if v := InputValue(n); v != "" {
				return v
			}
			return "on"
		}
	}
	return ""
}

func setNamedGroupValue(nodes []*Node, value string) {
	for _, n := range nodes {
		if !isCheckableControl(n) {
			continue
		}
		v := InputValue(n)
		if v == "" {
			v = "on"
		}
		if v != value {
			continue
		}
		SetAttr(n, "checked", "")
		if strings.EqualFold(strings.TrimSpace(n.Attr("type")), "radio") {
			for _, other := range nodes {
				if other != n && isCheckableControl(other) && strings.EqualFold(strings.TrimSpace(other.Attr("type")), "radio") {
					RemoveAttr(other, "checked")
				}
			}
		}
		return
	}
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
