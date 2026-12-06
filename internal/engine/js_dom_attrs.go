package engine

import (
	"strconv"
	"strings"

	"github.com/grafana/sobek"
)

func (j *jsRuntime) attributeObject(n *Node, a Attr) *sobek.Object {
	o := j.vm.NewObject()
	_ = o.Set("name", a.Key)
	_ = o.Set("nodeName", a.Key)
	_ = o.Set("localName", a.Key)
	_ = o.Set("value", a.Value)
	_ = o.Set("nodeValue", a.Value)
	_ = o.Set("specified", true)
	_ = o.Set("namespaceURI", sobek.Null())
	_ = o.Set("ownerElement", j.wrap(n))
	return o
}

// namedAttrKey returns the property browsers expose on a NamedNodeMap for an
// attribute name. Numeric names and "length" are reserved by the array that
// backs the map.
func namedAttrKey(name string) (string, bool) {
	if name == "" || strings.EqualFold(name, "length") {
		return "", false
	}
	for i := 0; i < len(name); i++ {
		if name[i] < '0' || name[i] > '9' {
			return strings.ToLower(name), true
		}
	}
	return "", false
}

// attrMapSplice removes one attribute object from a live attributes array and
// shortens it. React's hydration clears attributes with a `while (attrs.length)
// removeAttributeNode(attrs[0])` loop, so the collection must shrink with each
// removal or the loop never ends.
func (j *jsRuntime) attrMapSplice(m *sobek.Object, attr sobek.Value) bool {
	if m == nil || attr == nil {
		return false
	}
	length, ok := jsSafeObjectLength(m, maxJSCollectionEntries)
	if !ok {
		return false
	}
	want := ""
	if obj := jsObject(attr); obj != nil {
		if nv := obj.Get("name"); nv != nil {
			want = nv.String()
		}
	}
	for i := 0; i < length; i++ {
		v := m.Get(strconv.Itoa(i))
		match := v != nil && v.SameAs(attr)
		if !match && want != "" {
			if obj := jsObject(v); obj != nil {
				if nv := obj.Get("name"); nv != nil {
					match = strings.EqualFold(nv.String(), want)
				}
			}
		}
		if !match {
			continue
		}
		if key, ok := namedAttrKey(want); ok {
			_ = m.Delete(key)
		}
		for k := i; k < length-1; k++ {
			_ = m.Set(strconv.Itoa(k), m.Get(strconv.Itoa(k+1)))
		}
		_ = m.Set("length", length-1)
		return true
	}
	return false
}

// attributesObject returns a NamedNodeMap-like array over the element's
// attributes. It is rebuilt on each access; removeAttributeNode also shrinks
// the array React holds, so its hydration loop terminates.
func (j *jsRuntime) attributesObject(n *Node) *sobek.Object {
	vals := make([]interface{}, len(n.Attrs))
	for i := range n.Attrs {
		obj := j.attributeObject(n, n.Attrs[i])
		vals[i] = obj
	}
	m := j.vm.NewArray(vals...)
	j.attrMaps[n] = m
	// Browsers expose each attribute as a named property as well as an index,
	// so support probes read attrs.onsubmit instead of attrs.getNamedItem().
	for i := range n.Attrs {
		if key, ok := namedAttrKey(n.Attrs[i].Key); ok {
			_ = m.Set(key, vals[i])
		}
	}
	at := func(idx int) sobek.Value {
		v := m.Get(strconv.Itoa(idx))
		if v == nil {
			return sobek.Null()
		}
		return v
	}
	j.method(m, "item", func(call sobek.FunctionCall) sobek.Value {
		idx := int(call.Argument(0).ToInteger())
		count, ok := jsSafeObjectLength(m, maxJSCollectionEntries)
		if ok && idx >= 0 && idx < count {
			return at(idx)
		}
		return sobek.Null()
	})
	j.method(m, "getNamedItem", func(call sobek.FunctionCall) sobek.Value {
		name := call.Argument(0).String()
		count, ok := jsSafeObjectLength(m, maxJSCollectionEntries)
		if !ok {
			return sobek.Null()
		}
		for i := 0; i < count; i++ {
			obj := jsObject(at(i))
			if obj == nil {
				continue
			}
			if nv := obj.Get("name"); nv != nil && strings.EqualFold(nv.String(), name) {
				return obj
			}
		}
		return sobek.Null()
	})
	j.method(m, "removeNamedItem", func(call sobek.FunctionCall) sobek.Value {
		name := call.Argument(0).String()
		count, ok := jsSafeObjectLength(m, maxJSCollectionEntries)
		if !ok {
			return sobek.Null()
		}
		for i := 0; i < count; i++ {
			obj := jsObject(at(i))
			if obj == nil {
				continue
			}
			nv := obj.Get("name")
			if nv == nil || !strings.EqualFold(nv.String(), name) {
				continue
			}
			RemoveAttr(n, nv.String())
			j.attrMapSplice(m, obj)
			j.markDirty()
			return obj
		}
		return sobek.Null()
	})
	j.method(m, "setNamedItem", func(call sobek.FunctionCall) sobek.Value {
		attr := jsObject(call.Argument(0))
		if attr == nil {
			return sobek.Null()
		}
		name := attr.Get("name")
		value := attr.Get("value")
		if name == nil || value == nil {
			return sobek.Null()
		}
		j.setAttr(n, name.String(), value.String())
		if !j.attrMapSplice(m, attr) {
			length, _ := jsSafeObjectLength(m, maxJSCollectionEntries)
			_ = m.Set(strconv.Itoa(length), attr)
			_ = m.Set("length", length+1)
		}
		if key, ok := namedAttrKey(name.String()); ok {
			_ = m.Set(key, attr)
		}
		j.markDirty()
		return sobek.Null()
	})
	return m
}

func (j *jsRuntime) classListObject(n *Node) *sobek.Object {
	o := j.vm.NewObject()
	if j.domTokenListProto != nil {
		_ = o.SetPrototype(j.domTokenListProto)
	}
	get := func() []string { return n.ClassList() }
	put := func(list []string) {
		j.setAttr(n, "class", strings.Join(list, " "))
		j.markDirty()
	}
	j.accessor(o, "value", func() sobek.Value {
		return j.vm.ToValue(strings.Join(get(), " "))
	}, func(v sobek.Value) {
		put(strings.Fields(v.String()))
	})
	j.accessor(o, "length", func() sobek.Value {
		return j.vm.ToValue(len(get()))
	}, nil)
	j.method(o, "contains", func(call sobek.FunctionCall) sobek.Value {
		name := call.Argument(0).String()
		for _, c := range get() {
			if c == name {
				return j.vm.ToValue(true)
			}
		}
		return j.vm.ToValue(false)
	})
	j.method(o, "add", func(call sobek.FunctionCall) sobek.Value {
		list := get()
		for _, arg := range call.Arguments {
			name := strings.TrimSpace(arg.String())
			if name == "" {
				continue
			}
			found := false
			for _, c := range list {
				if c == name {
					found = true
					break
				}
			}
			if !found {
				list = append(list, name)
			}
		}
		put(list)
		return sobek.Undefined()
	})
	j.method(o, "remove", func(call sobek.FunctionCall) sobek.Value {
		drop := map[string]bool{}
		for _, arg := range call.Arguments {
			drop[strings.TrimSpace(arg.String())] = true
		}
		list := get()
		out := list[:0]
		for _, c := range list {
			if !drop[c] {
				out = append(out, c)
			}
		}
		put(out)
		return sobek.Undefined()
	})
	j.method(o, "toggle", func(call sobek.FunctionCall) sobek.Value {
		name := strings.TrimSpace(call.Argument(0).String())
		if name == "" {
			return j.vm.ToValue(false)
		}
		force := call.Argument(1)
		list := get()
		has := false
		for _, c := range list {
			if c == name {
				has = true
				break
			}
		}
		remove := func() {
			out := list[:0]
			for _, c := range list {
				if c != name {
					out = append(out, c)
				}
			}
			put(out)
		}
		if !sobek.IsUndefined(force) && !sobek.IsNull(force) {
			want := force.ToBoolean()
			switch {
			case want && !has:
				put(append(list, name))
			case !want && has:
				remove()
			}
			return j.vm.ToValue(want)
		}
		if has {
			remove()
			return j.vm.ToValue(false)
		}
		put(append(list, name))
		return j.vm.ToValue(true)
	})
	return o
}
