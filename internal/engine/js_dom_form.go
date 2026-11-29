package engine

import (
	"strings"

	"github.com/grafana/sobek"
)

// initDialogObject adds the HTMLDialogElement subset pages use to open and
// dismiss dialogs. MOB3 does not paint a modal backdrop, but tracking the open
// state keeps the UA dialog rules and close events working.
func (j *jsRuntime) initDialogObject(o *sobek.Object, n *Node) {
	j.accessor(o, "open", func() sobek.Value {
		return j.vm.ToValue(n.HasAttr("open"))
	}, func(v sobek.Value) {
		if v.ToBoolean() {
			j.setAttr(n, "open", "")
		} else {
			RemoveAttr(n, "open")
		}
		j.markDirty()
	})
	j.accessor(o, "returnValue", func() sobek.Value {
		return j.vm.ToValue(n.DialogReturnValue)
	}, func(v sobek.Value) {
		n.DialogReturnValue = v.String()
	})
	open := func(sobek.FunctionCall) sobek.Value {
		j.setAttr(n, "open", "")
		j.markDirty()
		return sobek.Undefined()
	}
	j.method(o, "show", open)
	j.method(o, "showModal", open)
	j.method(o, "close", func(call sobek.FunctionCall) sobek.Value {
		if !n.HasAttr("open") {
			return sobek.Undefined()
		}
		if v := call.Argument(0); !sobek.IsUndefined(v) && !sobek.IsNull(v) {
			n.DialogReturnValue = v.String()
		}
		RemoveAttr(n, "open")
		j.markDirty()
		j.FireNodeEvent(n, "close")
		return sobek.Undefined()
	})
}

func (j *jsRuntime) initFormObject(o *sobek.Object, n *Node) {
	j.accessor(o, "elements", func() sobek.Value {
		return j.namedNodeCollection(func() []*Node { return formControlNodes(n) }, true)
	}, nil)
	j.method(o, "submit", func(sobek.FunctionCall) sobek.Value {
		j.host.QueueFormSubmit(n)
		return sobek.Undefined()
	})
	j.method(o, "reset", func(sobek.FunctionCall) sobek.Value {
		j.host.ResetForm(n, false)
		j.markDirty()
		return sobek.Undefined()
	})
	j.method(o, "requestSubmit", func(call sobek.FunctionCall) sobek.Value {
		var submitter *Node
		if arg := call.Argument(0); !sobek.IsUndefined(arg) && !sobek.IsNull(arg) {
			submitter = j.unwrap(arg)
			if submitter == nil || !isSubmitButton(submitter) || NearestForm(submitter) != n {
				panic(j.vm.NewTypeError("requestSubmit: submitter is not a submit button for this form"))
			}
		}
		j.host.RequestFormSubmit(n, submitter)
		j.markDirty()
		return sobek.Undefined()
	})
	j.accessor(o, "action", func() sobek.Value {
		return j.vm.ToValue(j.formAction(n))
	}, func(v sobek.Value) {
		j.setAttr(n, "action", v.String())
		j.markDirty()
	})
	j.accessor(o, "method", func() sobek.Value {
		return j.vm.ToValue(formMethodName(n))
	}, func(v sobek.Value) {
		method := strings.ToLower(strings.TrimSpace(v.String()))
		if method != "post" && method != "dialog" {
			method = "get"
		}
		j.setAttr(n, "method", method)
		j.markDirty()
	})
	j.accessor(o, "target", func() sobek.Value {
		return j.vm.ToValue(AttrValue(n, "target"))
	}, func(v sobek.Value) {
		j.setAttr(n, "target", v.String())
		j.markDirty()
	})
}

// formAction resolves a form's action against the document base, as
// HTMLFormElement.action does. An empty action is the current document URL.
func (j *jsRuntime) formAction(n *Node) string {
	action := strings.TrimSpace(n.Attr("action"))
	if j.page == nil {
		return action
	}
	base := j.page.Base
	if base == nil {
		base = j.page.URL
	}
	if base == nil {
		return action
	}
	if action == "" {
		return base.String()
	}
	if u, err := base.Parse(action); err == nil {
		return u.String()
	}
	return action
}

// formMethodName normalizes the method attribute, defaulting to "get".
func formMethodName(n *Node) string {
	switch strings.ToLower(strings.TrimSpace(n.Attr("method"))) {
	case "post":
		return "post"
	case "dialog":
		return "dialog"
	default:
		return "get"
	}
}

// formControlType normalizes an input, button, select or textarea type.
func formControlType(n *Node) string {
	typ := strings.ToLower(strings.TrimSpace(n.Attr("type")))
	switch n.Tag {
	case "input":
		switch typ {
		case "text", "search", "tel", "url", "email", "password", "date",
			"month", "week", "time", "datetime-local", "number", "range",
			"color", "checkbox", "radio", "file", "submit", "image", "reset",
			"button", "hidden":
			return typ
		}
		return "text"
	case "button":
		switch typ {
		case "reset", "button":
			return typ
		}
		return "submit"
	case "select":
		if n.HasAttr("multiple") {
			return "select-multiple"
		}
		return "select-one"
	case "textarea":
		return "textarea"
	}
	return ""
}

// setFormControlType applies an input or button type, normalizing invalid
// values the way the HTML IDL does. Other tags have no writable type.
func (j *jsRuntime) setFormControlType(n *Node, raw string) bool {
	typ := strings.ToLower(strings.TrimSpace(raw))
	switch n.Tag {
	case "input":
		switch typ {
		case "text", "search", "tel", "url", "email", "password", "date",
			"month", "week", "time", "datetime-local", "number", "range",
			"color", "checkbox", "radio", "file", "submit", "image", "reset",
			"button", "hidden":
		default:
			typ = "text"
		}
	case "button":
		switch typ {
		case "reset", "button":
		default:
			typ = "submit"
		}
	default:
		return false
	}
	j.setAttr(n, "type", typ)
	return true
}

// setSelectValue selects the first option matching value and clears the
// others, matching the HTML value setter.
func setSelectValue(n *Node, value string) {
	matched := false
	for _, opt := range SelectOptions(n) {
		if !matched && OptionValue(opt) == value {
			SetAttr(opt, "selected", "")
			matched = true
		} else {
			RemoveAttr(opt, "selected")
		}
	}
}

// selectSelectedIndex returns the index of the first selected option, or -1.
func selectSelectedIndex(n *Node) int {
	if n == nil || n.Tag != "select" {
		return -1
	}
	for i, opt := range SelectOptions(n) {
		if opt.HasAttr("selected") {
			return i
		}
	}
	return -1
}

// setSelectSelectedIndex selects one option and clears the rest.
func setSelectSelectedIndex(n *Node, idx int) {
	for i, opt := range SelectOptions(n) {
		if i == idx {
			SetAttr(opt, "selected", "")
		} else {
			RemoveAttr(opt, "selected")
		}
	}
}

// setOptionSelected sets or clears option.selected, keeping a single-select
// list to exactly one selected option.
func setOptionSelected(n *Node, on bool) {
	if !on {
		RemoveAttr(n, "selected")
		return
	}
	SetAttr(n, "selected", "")
	if sel := NearestSelect(n); sel != nil && !sel.HasAttr("multiple") {
		for _, opt := range SelectOptions(sel) {
			if opt != n {
				RemoveAttr(opt, "selected")
			}
		}
	}
}

// formControlNodes lists the controls that belong to form, in document order.
// A control inside a nested form belongs to the nested form, not the outer one.
func formControlNodes(form *Node) []*Node {
	if form == nil {
		return nil
	}
	var out []*Node
	form.FindAll(func(n *Node) bool {
		if isListedFormControl(n) && NearestForm(n) == form {
			out = append(out, n)
		}
		return false
	})
	return out
}

func isListedFormControl(n *Node) bool {
	if n == nil || n.Type != ElementNode {
		return false
	}
	switch n.Tag {
	case "button", "fieldset", "input", "object", "output", "select", "textarea":
		return true
	}
	return false
}

// implementationObject backs document.implementation. hasFeature reports true
// for legacy feature checks (Raphael uses it for SVG detection), and
// createHTMLDocument returns a detached document for jQuery-style parsing.
func (j *jsRuntime) implementationObject() *sobek.Object {
	imp := j.vm.NewObject()
	j.method(imp, "hasFeature", func(sobek.FunctionCall) sobek.Value { return j.vm.ToValue(true) })
	j.method(imp, "createHTMLDocument", func(call sobek.FunctionCall) sobek.Value {
		return j.newDetachedDocument(call.Argument(0).String())
	})
	j.method(imp, "createDocument", func(sobek.FunctionCall) sobek.Value {
		return j.newDetachedDocument("")
	})
	return imp
}

func (j *jsRuntime) newDetachedDocument(title string) *sobek.Object {
	html := &Node{Type: ElementNode, Tag: "html"}
	head := &Node{Type: ElementNode, Tag: "head", Parent: html}
	body := &Node{Type: ElementNode, Tag: "body", Parent: html}
	html.Children = []*Node{head, body}
	if title != "" {
		titleNode := &Node{Type: ElementNode, Tag: "title", Parent: head}
		titleNode.Children = []*Node{{Type: TextNode, Text: title, Parent: titleNode}}
		head.Children = append(head.Children, titleNode)
	}
	doc := j.vm.NewObject()
	_ = doc.Set("nodeType", 9)
	_ = doc.Set("nodeName", "#document")
	j.accessor(doc, "documentElement", func() sobek.Value { return j.wrap(html) }, nil)
	j.accessor(doc, "doctype", func() sobek.Value { return sobek.Null() }, nil)
	j.accessor(doc, "domain", func() sobek.Value { return j.vm.ToValue("") }, nil)
	j.accessor(doc, "head", func() sobek.Value { return j.wrap(head) }, nil)
	j.accessor(doc, "body", func() sobek.Value { return j.wrap(body) }, nil)
	j.accessor(doc, "defaultView", func() sobek.Value { return j.winObj }, nil)
	j.accessor(doc, "title", func() sobek.Value { return j.vm.ToValue(title) }, nil)
	_ = doc.Set("implementation", j.implementationObject())
	j.method(doc, "createElement", func(call sobek.FunctionCall) sobek.Value {
		tag := strings.ToLower(strings.TrimSpace(call.Argument(0).String()))
		if tag == "" {
			tag = "div"
		}
		return j.wrap(&Node{Type: ElementNode, Tag: tag})
	})
	j.method(doc, "createElementNS", func(call sobek.FunctionCall) sobek.Value {
		return j.wrap(&Node{
			Type:      ElementNode,
			Tag:       strings.ToLower(call.Argument(1).String()),
			Namespace: call.Argument(0).String(),
		})
	})
	j.method(doc, "createTextNode", func(call sobek.FunctionCall) sobek.Value {
		return j.wrap(j.textNode(call.Argument(0).String()))
	})
	j.method(doc, "createComment", func(call sobek.FunctionCall) sobek.Value {
		return j.wrap(j.textNode(call.Argument(0).String()))
	})
	j.method(doc, "createDocumentFragment", func(sobek.FunctionCall) sobek.Value {
		return j.wrap(&Node{Type: ElementNode, Tag: "#fragment"})
	})
	j.method(doc, "getElementById", func(call sobek.FunctionCall) sobek.Value {
		id := call.Argument(0).String()
		var found *Node
		html.FindAll(func(x *Node) bool {
			if found == nil && AttrValue(x, "id") == id {
				found = x
				return true
			}
			return false
		})
		return j.wrap(found)
	})
	j.method(doc, "getElementsByTagName", func(call sobek.FunctionCall) sobek.Value {
		tag := strings.ToLower(call.Argument(0).String())
		nodes := html.FindAll(func(x *Node) bool { return tag == "*" || x.Tag == tag })
		return j.nodeArray(nodes)
	})
	j.method(doc, "getElementsByName", func(call sobek.FunctionCall) sobek.Value {
		want := call.Argument(0).String()
		nodes := html.FindAll(func(x *Node) bool { return AttrValue(x, "name") == want })
		return j.nodeArray(nodes)
	})
	collection := func(pick func(*Node) bool) func() sobek.Value {
		return func() sobek.Value {
			return j.nodeArray(html.FindAll(pick))
		}
	}
	j.accessor(doc, "forms", func() sobek.Value {
		return j.namedNodeCollection(func() []*Node {
			return html.FindAll(func(x *Node) bool { return x.Tag == "form" })
		}, false)
	}, nil)
	j.accessor(doc, "images", collection(func(x *Node) bool { return x.Tag == "img" }), nil)
	j.accessor(doc, "links", collection(func(x *Node) bool {
		return (x.Tag == "a" || x.Tag == "area") && x.HasAttr("href")
	}), nil)
	j.accessor(doc, "anchors", collection(func(x *Node) bool {
		return x.Tag == "a" && x.HasAttr("name")
	}), nil)
	j.accessor(doc, "scripts", collection(func(x *Node) bool { return x.Tag == "script" }), nil)
	j.method(doc, "querySelector", func(call sobek.FunctionCall) sobek.Value {
		return j.wrap(j.querySelector(html, call.Argument(0).String(), true))
	})
	j.method(doc, "querySelectorAll", func(call sobek.FunctionCall) sobek.Value {
		return j.nodeArray(j.querySelectorAll(html, call.Argument(0).String(), true))
	})
	j.method(doc, "getElementsByClassName", func(call sobek.FunctionCall) sobek.Value {
		want := strings.Fields(call.Argument(0).String())
		nodes := html.FindAll(func(x *Node) bool {
			classes := x.ClassList()
			for _, w := range want {
				found := false
				for _, c := range classes {
					if c == w {
						found = true
						break
					}
				}
				if !found {
					return false
				}
			}
			return len(want) > 0
		})
		return j.nodeArray(nodes)
	})
	return doc
}
