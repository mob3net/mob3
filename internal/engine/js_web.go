package engine

import (
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/grafana/sobek"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// parseJSON returns a native JavaScript value. Building it through JSON.parse
// keeps arrays and objects extensible; converting a Go map/slice with ToValue
// would expose Go-backed values that reject properties such as lottie's
// internal __used marker.
func (j *jsRuntime) parseJSON(text string) (sobek.Value, error) {
	jsonObj, ok := j.vm.Get("JSON").(*sobek.Object)
	if !ok {
		return nil, errors.New("JSON.parse is unavailable")
	}
	parse, ok := sobek.AssertFunction(jsonObj.Get("parse"))
	if !ok {
		return nil, errors.New("JSON.parse is unavailable")
	}
	return parse(jsonObj, j.vm.ToValue(text))
}

// newURL implements a subset of the WHATWG URL object.
func (j *jsRuntime) newURL(input string, base sobek.Value) *sobek.Object {
	var u *url.URL
	var err error
	if base == nil || sobek.IsNull(base) || sobek.IsUndefined(base) {
		u, err = url.Parse(input)
		if err == nil && u.Scheme == "" {
			err = errBadSVG
		}
	} else {
		bu, e := url.Parse(base.String())
		if e != nil {
			err = e
		} else {
			u, err = bu.Parse(input)
		}
	}
	if err != nil || u == nil {
		// Include the offending value so a page that builds URLs from missing
		// config reports something actionable in the console.
		bad := input
		if len(bad) > 120 {
			bad = bad[:120] + "…"
		}
		panic(j.vm.NewTypeError("Invalid URL: " + bad))
	}
	o := j.vm.NewObject()
	_ = o.Set("href", u.String())
	_ = o.Set("protocol", u.Scheme+":")
	_ = o.Set("host", u.Host)
	_ = o.Set("hostname", u.Hostname())
	_ = o.Set("port", u.Port())
	path := u.Path
	if path == "" {
		path = "/"
	}
	_ = o.Set("pathname", path)
	_ = o.Set("search", prefixQuery(u.RawQuery))
	_ = o.Set("hash", prefixHash(u.Fragment))
	_ = o.Set("origin", protocol.OriginOf(u).String())
	_ = o.Set("username", u.User.Username())
	pw, _ := u.User.Password()
	_ = o.Set("password", pw)
	_ = o.Set("searchParams", j.urlSearchParamsValue(u.RawQuery))
	_ = o.Set("toString", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value { return j.vm.ToValue(u.String()) }))
	_ = o.Set("toJSON", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value { return j.vm.ToValue(u.String()) }))
	return o
}

func (j *jsRuntime) urlSearchParamsValue(query string) *sobek.Object {
	return j.newURLSearchParams(j.vm.ToValue(strings.TrimPrefix(query, "?")))
}

func (j *jsRuntime) newURLSearchParams(init sobek.Value) *sobek.Object {
	vals := url.Values{}
	if init != nil && !sobek.IsNull(init) && !sobek.IsUndefined(init) {
		if s, ok := init.Export().(string); ok {
			s = strings.TrimPrefix(s, "?")
			if parsed, err := url.ParseQuery(s); err == nil {
				vals = parsed
			}
		} else if obj, ok := init.(*sobek.Object); ok {
			for _, key := range obj.Keys() {
				v := obj.Get(key)
				if v == nil || sobek.IsUndefined(v) || sobek.IsNull(v) {
					continue
				}
				vals.Add(key, v.String())
			}
		}
	}
	o := j.vm.NewObject()
	_ = o.Set("append", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		vals.Add(call.Argument(0).String(), call.Argument(1).String())
		return sobek.Undefined()
	}))
	_ = o.Set("set", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		vals.Set(call.Argument(0).String(), call.Argument(1).String())
		return sobek.Undefined()
	}))
	_ = o.Set("delete", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		vals.Del(call.Argument(0).String())
		return sobek.Undefined()
	}))
	_ = o.Set("has", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		_, ok := vals[call.Argument(0).String()]
		return j.vm.ToValue(ok)
	}))
	_ = o.Set("get", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		v, ok := vals[call.Argument(0).String()]
		if !ok || len(v) == 0 {
			return sobek.Null()
		}
		return j.vm.ToValue(v[0])
	}))
	_ = o.Set("getAll", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		v := vals[call.Argument(0).String()]
		arr := make([]interface{}, 0, len(v))
		for _, s := range v {
			arr = append(arr, s)
		}
		return j.vm.NewArray(arr...)
	}))
	_ = o.Set("keys", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		arr := make([]interface{}, 0, len(vals))
		for k := range vals {
			arr = append(arr, k)
		}
		return j.vm.NewArray(arr...)
	}))
	_ = o.Set("values", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		var arr []interface{}
		for _, vs := range vals {
			for _, v := range vs {
				arr = append(arr, v)
			}
		}
		return j.vm.NewArray(arr...)
	}))
	_ = o.Set("forEach", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		fn, ok := sobek.AssertFunction(call.Argument(0))
		if !ok {
			return sobek.Undefined()
		}
		for k, vs := range vals {
			for _, v := range vs {
				fn(sobek.Undefined(), j.vm.ToValue(v), j.vm.ToValue(k), o)
			}
		}
		return sobek.Undefined()
	}))
	entriesArray := func() *sobek.Object {
		keys := make([]string, 0, len(vals))
		for k := range vals {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		arr := make([]interface{}, 0, len(keys))
		for _, k := range keys {
			for _, v := range vals[k] {
				arr = append(arr, j.vm.NewArray(k, v))
			}
		}
		return j.vm.NewArray(arr...)
	}
	_ = o.Set("entries", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		return entriesArray()
	}))
	_ = o.SetSymbol(sobek.SymIterator, j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		arr := entriesArray()
		fn, ok := sobek.AssertFunction(arr.Get("values"))
		if !ok {
			return sobek.Undefined()
		}
		it, _ := fn(arr)
		return it
	}))
	_ = o.Set("sort", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		keys := make([]string, 0, len(vals))
		for k := range vals {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		sorted := make(url.Values, len(vals))
		for _, k := range keys {
			sorted[k] = vals[k]
		}
		vals = sorted
		return sobek.Undefined()
	}))
	_ = o.Set("toString", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		return j.vm.ToValue(vals.Encode())
	}))
	j.accessor(o, "size", func() sobek.Value {
		return j.vm.ToValue(len(vals))
	}, nil)
	return o
}

func (j *jsRuntime) storageObject(view protocol.Storage) *sobek.Object {
	if view == nil {
		view = newPrivateStorageView()
	}
	quota := func() {
		panic(j.vm.NewTypeError("QuotaExceededError: storage limit exceeded"))
	}
	o := j.vm.NewObject()
	_ = o.Set("getItem", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		if v, ok := view.Get(call.Argument(0).String()); ok {
			return j.vm.ToValue(v)
		}
		return sobek.Null()
	}))
	_ = o.Set("setItem", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		if err := view.Set(call.Argument(0).String(), call.Argument(1).String()); err != nil {
			quota()
		}
		return sobek.Undefined()
	}))
	_ = o.Set("removeItem", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		view.Delete(call.Argument(0).String())
		return sobek.Undefined()
	}))
	_ = o.Set("clear", j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		view.Clear()
		return sobek.Undefined()
	}))
	_ = o.Set("key", j.vm.ToValue(func(call sobek.FunctionCall) sobek.Value {
		i := int(call.Argument(0).ToInteger())
		keys := view.Keys()
		if i < 0 || i >= len(keys) {
			return sobek.Null()
		}
		return j.vm.ToValue(keys[i])
	}))
	j.accessor(o, "length", func() sobek.Value { return j.vm.ToValue(view.Len()) }, nil)

	// Web Storage also exposes each key as a named property. Use a proxy so
	// `storage.key = value`, `storage.key` and `delete storage.key` share the
	// same area as getItem/setItem/removeItem.
	proxy := j.vm.NewProxy(o, &sobek.ProxyTrapConfig{
		Get: func(target *sobek.Object, property string, _ sobek.Value) sobek.Value {
			if v := target.Get(property); v != nil && !sobek.IsUndefined(v) {
				return v
			}
			if v, ok := view.Get(property); ok {
				return j.vm.ToValue(v)
			}
			return sobek.Undefined()
		},
		Set: func(target *sobek.Object, property string, value sobek.Value, _ sobek.Value) bool {
			if v := target.Get(property); v != nil && !sobek.IsUndefined(v) {
				return true // built-in method/accessor names keep precedence
			}
			if err := view.Set(property, value.String()); err != nil {
				quota()
			}
			return true
		},
		Has: func(target *sobek.Object, property string) bool {
			if v := target.Get(property); v != nil && !sobek.IsUndefined(v) {
				return true
			}
			_, ok := view.Get(property)
			return ok
		},
		DeleteProperty: func(_ *sobek.Object, property string) bool {
			view.Delete(property)
			return true
		},
	})
	return j.vm.ToValue(proxy).(*sobek.Object)
}

// documentWrite appends a parsed HTML fragment to the body. During the load
// phase any scripts in the fragment are queued ahead of the remaining parser
// scripts. After load, write implies open, which replaces the document.
func (j *jsRuntime) documentWrite(html string, newline bool) {
	if newline {
		html += "\n"
	}
	if j.page == nil || j.page.Root == nil {
		return
	}
	if j.loadDone && !j.docOpen {
		j.documentOpen()
	}
	if strings.TrimSpace(html) == "" {
		return
	}
	target := j.documentBody()
	if target == nil {
		target = j.page.Root
	}
	wrapper := ParseHTML("<html><body>" + html + "</body></html>")
	body := wrapper.FindFirst("body")
	if body == nil {
		return
	}
	var scripts []Script
	if j.loadStarted && !j.loadDone {
		scripts = j.collectWrittenScripts(body)
	}
	for _, c := range body.Children {
		c.Parent = target
		target.Children = append(target.Children, c)
	}
	if len(scripts) > 0 {
		j.pendingWriteScripts = append(j.pendingWriteScripts, scripts...)
	}
	j.markDirty()
}

// documentOpen replaces the document with an empty html/head/body tree, the
// minimal form of document.open. Timers and listeners keep running.
func (j *jsRuntime) documentOpen() {
	if j == nil || j.page == nil || j.page.Root == nil {
		return
	}
	root := j.page.Root
	for _, c := range root.Children {
		c.Parent = nil
	}
	html := &Node{Type: ElementNode, Tag: "html", Parent: root}
	head := &Node{Type: ElementNode, Tag: "head", Parent: html}
	body := &Node{Type: ElementNode, Tag: "body", Parent: html}
	html.Children = []*Node{head, body}
	root.Children = []*Node{html}
	j.docOpen = true
	j.page.Title = ""
	j.page.Author = nil
	j.page.SeedParsedStyles()
	if !j.loadDone {
		j.loadScripts = nil
		j.loadIndex = 0
		j.pendingWriteScripts = nil
	}
	if j.titleSet != nil {
		j.titleSet("")
	}
	j.markDirty()
}

// collectWrittenScripts turns the script elements in a written fragment into
// load-time entries. External scripts are fetched now so they can run before
// the remaining parser scripts, approximating parser-blocking order.
func (j *jsRuntime) collectWrittenScripts(root *Node) []Script {
	if j == nil || root == nil {
		return nil
	}
	var out []Script
	total := 0
	for _, n := range root.FindAll(func(n *Node) bool {
		return n.Tag == "script" && !n.HasAttr("nomodule") && scriptTypeRuns(n.Attr("type"))
	}) {
		module := strings.EqualFold(strings.TrimSpace(n.Attr("type")), "module")
		src := strings.TrimSpace(n.Attr("src"))
		j.setScriptReadyState(n, "loading")
		if src == "" {
			code := n.TextContent()
			if strings.TrimSpace(code) == "" {
				continue
			}
			total += len(code)
			name := "inline script"
			if module {
				name = ""
			}
			out = append(out, Script{Code: code, Src: name, Node: n, Module: module, Written: true})
		} else {
			u, err := j.dynamicScriptURL(src)
			if err != nil {
				j.ReportError(err)
				j.finishWrittenScript(n, false)
				continue
			}
			code, err := j.fetchInsertedScript(u)
			if err != nil {
				j.ReportError(err)
				j.finishWrittenScript(n, false)
				continue
			}
			total += len(code)
			out = append(out, Script{Code: code, Src: u.String(), Node: n, Module: module, Written: true})
		}
		if total > maxPageResourceSize {
			break
		}
	}
	return out
}

func (j *jsRuntime) documentHTML() *Node {
	if j == nil || j.page == nil || j.page.Root == nil {
		return nil
	}
	return j.page.Root.FindFirst("html")
}

func (j *jsRuntime) documentHead() *Node {
	if html := j.documentHTML(); html != nil {
		return html.FindFirst("head")
	}
	return nil
}

func (j *jsRuntime) documentBody() *Node {
	if html := j.documentHTML(); html != nil {
		return html.FindFirst("body")
	}
	return nil
}

func (j *jsRuntime) documentTitle() *Node {
	if head := j.documentHead(); head != nil {
		return head.FindFirst("title")
	}
	return nil
}

// installFetch adds fetch plus the Headers, Request and Response constructors.
// Requests are performed synchronously under the hood, but the API is
// promise-based. Like XMLHttpRequest, fetch is limited to the page's origin.
func (j *jsRuntime) installFetch() {
	_ = j.vm.Set("__mob3NewHeaders", j.vm.ToValue(j.newHeadersObject))
	_ = j.vm.Set("__mob3NewRequest", j.vm.ToValue(j.newRequestObject))
	_ = j.vm.Set("__mob3NewResponse", j.vm.ToValue(j.newResponseObject))
	const script = `
(function () {
	const nh = globalThis.__mob3NewHeaders;
	const nr = globalThis.__mob3NewRequest;
	const ns = globalThis.__mob3NewResponse;
	function Headers(init) { return nh(init === undefined ? null : init); }
	function Request(input, init) { return nr(String(input), init === undefined ? null : init); }
	function Response(body, init) { return ns(body === undefined ? null : body, init === undefined ? null : init); }
	globalThis.Headers = Headers;
	globalThis.Request = Request;
	globalThis.Response = Response;
	delete globalThis.__mob3NewHeaders;
	delete globalThis.__mob3NewRequest;
	delete globalThis.__mob3NewResponse;
})();
`
	if _, err := j.vm.RunScript("fetch constructors", script); err != nil {
		j.ReportError(err)
	}
	_ = j.vm.Set("fetch", j.vm.ToValue(j.fetchFunc))
}

func (j *jsRuntime) fetchFunc(call sobek.FunctionCall) sobek.Value {
	p, resolve, reject := j.vm.NewPromise()
	fail := func(msg string) sobek.Value {
		_ = reject(j.vm.NewTypeError(msg))
		return j.vm.ToValue(p)
	}
	failAbort := func() sobek.Value {
		_ = reject(j.abortError())
		return j.vm.ToValue(p)
	}
	input := call.Argument(0)
	init := jsObject(call.Argument(1))
	target := ""
	method := "GET"
	var body []byte
	var bodyType string
	headers := map[string][]string{}
	mode := "cors"
	if ro := jsObject(input); ro != nil {
		if u := ro.Get("url"); u != nil && !sobek.IsUndefined(u) && !sobek.IsNull(u) && u.String() != "" {
			target = u.String()
			if m := ro.Get("method"); m != nil && !sobek.IsUndefined(m) && m.String() != "" {
				method = m.String()
			}
			if h := ro.Get("headers"); h != nil && !sobek.IsUndefined(h) && !sobek.IsNull(h) {
				headers = j.parseHeaders(h)
			}
			if b := ro.Get("body"); b != nil && !sobek.IsUndefined(b) && !sobek.IsNull(b) {
				data, typ, e := j.requestBody(b)
				if e != nil {
					return fail(e.Error())
				}
				body, bodyType = data, typ
			}
			if v := ro.Get("mode"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) && v.String() != "" {
				mode = v.String()
			}
		} else {
			// A URL object has no request fields; stringify it the way the
			// RequestInfo conversion does.
			target = input.String()
			if target == "" || target == "[object Object]" {
				return fail("Failed to parse URL")
			}
		}
	} else {
		target = input.String()
	}
	if init != nil {
		if m := init.Get("method"); m != nil && !sobek.IsUndefined(m) && m.String() != "" {
			method = m.String()
		}
		if h := init.Get("headers"); h != nil && !sobek.IsUndefined(h) && !sobek.IsNull(h) {
			headers = j.parseHeaders(h)
		}
		if b := init.Get("body"); b != nil && !sobek.IsUndefined(b) && !sobek.IsNull(b) {
			data, typ, e := j.requestBody(b)
			if e != nil {
				return fail(e.Error())
			}
			body, bodyType = data, typ
		}
		if v := init.Get("mode"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) && v.String() != "" {
			mode = v.String()
		}
		if sig := jsObject(init.Get("signal")); sig != nil && j.eventFlag(sig, "aborted") {
			return failAbort()
		}
	}
	base := j.page.Base
	if base == nil {
		base = j.page.URL
	}
	var u *url.URL
	var err error
	if base != nil {
		u, err = base.Parse(target)
	} else {
		u, err = url.Parse(target)
	}
	if err != nil || u == nil {
		return fail("Failed to parse URL")
	}
	if j.page == nil || j.page.URL == nil {
		return fail("Cross-origin fetch blocked")
	}
	method = strings.ToUpper(method)
	mode = strings.ToLower(strings.TrimSpace(mode))
	if mode == "" {
		mode = "cors"
	}
	switch mode {
	case "cors", "no-cors", "same-origin":
	default:
		return fail("Invalid fetch mode: " + mode)
	}
	crossOrigin := !sameOrigin(u, j.page.URL)
	if mode == "same-origin" && crossOrigin {
		return fail("Cross-origin fetch blocked")
	}
	reqHeaders := make(map[string]string, len(headers))
	for k, vs := range headers {
		if len(vs) > 0 {
			reqHeaders[canonicalHeaderKey(k)] = strings.Join(vs, ", ")
		}
	}
	status, data, ctype, respHeaders, final, err := j.HTTPXHR("fetch", method, u, body, bodyType, reqHeaders, mode == "no-cors")
	if err != nil {
		return fail(err.Error())
	}
	if mode == "no-cors" && crossOrigin {
		_ = resolve(j.responseValue(&fetchResponse{typ: "opaque"}))
		return j.vm.ToValue(p)
	}
	finalURL := u.String()
	if final != nil {
		finalURL = final.String()
	}
	_ = resolve(j.responseValue(&fetchResponse{
		status:     status,
		text:       statusText(status),
		url:        finalURL,
		ctype:      ctype,
		headers:    respHeaders,
		data:       data,
		redirected: final != nil && final.String() != u.String(),
	}))
	return j.vm.ToValue(p)
}

type fetchResponse struct {
	typ        string
	status     int
	text       string
	url        string
	ctype      string
	headers    map[string][]string
	data       []byte
	redirected bool
}

func (j *jsRuntime) responseValue(st *fetchResponse) *sobek.Object {
	o := j.vm.NewObject()
	used := false
	_ = o.Set("status", st.status)
	_ = o.Set("statusText", st.text)
	_ = o.Set("ok", st.status >= 200 && st.status <= 299)
	_ = o.Set("url", st.url)
	_ = o.Set("redirected", st.redirected)
	typ := st.typ
	if typ == "" {
		typ = "basic"
	}
	_ = o.Set("type", typ)
	_ = o.Set("headers", j.headersValue(st.headers))
	j.accessor(o, "bodyUsed", func() sobek.Value { return j.vm.ToValue(used) }, nil)
	bodyText := j.host.DecodeBody(st.data, st.ctype)
	consume := func() bool {
		if used {
			return false
		}
		used = true
		return true
	}
	j.method(o, "text", func(sobek.FunctionCall) sobek.Value {
		if !consume() {
			return j.rejectedPromise(j.vm.NewTypeError("Body has already been consumed"))
		}
		return j.resolvedPromise(bodyText)
	})
	j.method(o, "json", func(sobek.FunctionCall) sobek.Value {
		if !consume() {
			return j.rejectedPromise(j.vm.NewTypeError("Body has already been consumed"))
		}
		v, err := j.parseJSON(string(st.data))
		if err != nil {
			return j.rejectedPromise(j.vm.NewTypeError("Invalid JSON: " + err.Error()))
		}
		return j.resolvedPromise(v)
	})
	j.method(o, "arrayBuffer", func(sobek.FunctionCall) sobek.Value {
		if !consume() {
			return j.rejectedPromise(j.vm.NewTypeError("Body has already been consumed"))
		}
		return j.resolvedPromise(j.vm.NewArrayBuffer(append([]byte(nil), st.data...)))
	})
	j.method(o, "blob", func(sobek.FunctionCall) sobek.Value {
		if !consume() {
			return j.rejectedPromise(j.vm.NewTypeError("Body has already been consumed"))
		}
		blob := j.vm.NewObject()
		_ = blob.Set("type", st.ctype)
		_ = blob.Set("size", len(st.data))
		j.method(blob, "text", func(sobek.FunctionCall) sobek.Value {
			return j.resolvedPromise(bodyText)
		})
		j.method(blob, "arrayBuffer", func(sobek.FunctionCall) sobek.Value {
			return j.resolvedPromise(j.vm.NewArrayBuffer(append([]byte(nil), st.data...)))
		})
		return j.resolvedPromise(blob)
	})
	j.method(o, "clone", func(sobek.FunctionCall) sobek.Value {
		cp := *st
		cp.data = append([]byte(nil), st.data...)
		return j.responseValue(&cp)
	})
	return o
}

func (j *jsRuntime) resolvedPromise(v interface{}) sobek.Value {
	p, resolve, _ := j.vm.NewPromise()
	_ = resolve(v)
	return j.vm.ToValue(p)
}

func (j *jsRuntime) rejectedPromise(v interface{}) sobek.Value {
	p, _, reject := j.vm.NewPromise()
	_ = reject(v)
	return j.vm.ToValue(p)
}

func (j *jsRuntime) headersValue(h map[string][]string) *sobek.Object {
	m := make(map[string][]string, len(h))
	for k, vs := range h {
		m[strings.ToLower(k)] = append([]string(nil), vs...)
	}
	return j.headersObject(m)
}

func (j *jsRuntime) headersObject(m map[string][]string) *sobek.Object {
	o := j.vm.NewObject()
	j.headerObjs[o] = m
	lower := func(v sobek.Value) string { return strings.ToLower(strings.TrimSpace(v.String())) }
	j.method(o, "get", func(call sobek.FunctionCall) sobek.Value {
		vs := m[lower(call.Argument(0))]
		if len(vs) == 0 {
			return sobek.Null()
		}
		return j.vm.ToValue(strings.Join(vs, ", "))
	})
	j.method(o, "has", func(call sobek.FunctionCall) sobek.Value {
		_, ok := m[lower(call.Argument(0))]
		return j.vm.ToValue(ok)
	})
	j.method(o, "set", func(call sobek.FunctionCall) sobek.Value {
		m[lower(call.Argument(0))] = []string{call.Argument(1).String()}
		return sobek.Undefined()
	})
	j.method(o, "append", func(call sobek.FunctionCall) sobek.Value {
		k := lower(call.Argument(0))
		m[k] = append(m[k], call.Argument(1).String())
		return sobek.Undefined()
	})
	j.method(o, "delete", func(call sobek.FunctionCall) sobek.Value {
		delete(m, lower(call.Argument(0)))
		return sobek.Undefined()
	})
	j.method(o, "getSetCookie", func(sobek.FunctionCall) sobek.Value {
		return j.vm.ToValue(m["set-cookie"])
	})
	j.method(o, "forEach", func(call sobek.FunctionCall) sobek.Value {
		fn, ok := sobek.AssertFunction(call.Argument(0))
		if !ok {
			return sobek.Undefined()
		}
		for _, k := range sortedHeaderKeys(m) {
			j.call(fn, o, j.vm.ToValue(strings.Join(m[k], ", ")), j.vm.ToValue(k), o)
		}
		return sobek.Undefined()
	})
	j.method(o, "keys", func(sobek.FunctionCall) sobek.Value {
		keys := sortedHeaderKeys(m)
		return j.vm.ToValue(keys)
	})
	j.method(o, "values", func(sobek.FunctionCall) sobek.Value {
		var vals []string
		for _, k := range sortedHeaderKeys(m) {
			vals = append(vals, strings.Join(m[k], ", "))
		}
		return j.vm.ToValue(vals)
	})
	j.method(o, "entries", func(sobek.FunctionCall) sobek.Value {
		out := j.vm.NewArray()
		for i, k := range sortedHeaderKeys(m) {
			_ = out.Set(strconv.Itoa(i), j.vm.NewArray(k, strings.Join(m[k], ", ")))
		}
		return out
	})
	return o
}

func jsArrayLength(o *sobek.Object) int {
	if o == nil {
		return 0
	}
	n, ok := jsSafeObjectLength(o, maxJSCollectionEntries)
	if !ok {
		return 0
	}
	return n
}

func sortedHeaderKeys(m map[string][]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (j *jsRuntime) newHeadersObject(call sobek.FunctionCall) sobek.Value {
	return j.headersObject(j.parseHeaders(call.Argument(0)))
}

func (j *jsRuntime) parseHeaders(v sobek.Value) map[string][]string {
	out := make(map[string][]string)
	if v == nil || sobek.IsUndefined(v) || sobek.IsNull(v) {
		return out
	}
	if o, ok := v.(*sobek.Object); ok {
		if m, ok := j.headerObjs[o]; ok {
			for k, vs := range m {
				out[k] = append([]string(nil), vs...)
			}
			return out
		}
		n, ok := jsSafeObjectLength(o, maxJSHeaderEntries)
		if !ok {
			return out
		}
		if n > 0 {
			for i := 0; i < n; i++ {
				if i&1023 == 0 && j.nativeAborted() {
					break
				}
				pair := jsObject(o.Get(strconv.Itoa(i)))
				if pair == nil {
					continue
				}
				keyValue, valueValue := pair.Get("0"), pair.Get("1")
				if keyValue == nil || valueValue == nil {
					continue
				}
				key := strings.ToLower(strings.TrimSpace(keyValue.String()))
				if key != "" {
					out[key] = append(out[key], valueValue.String())
				}
			}
			return out
		}
		keys := o.Keys()
		if len(keys) > maxJSHeaderEntries {
			keys = keys[:maxJSHeaderEntries]
		}
		for _, k := range keys {
			out[strings.ToLower(k)] = []string{o.Get(k).String()}
		}
	}
	return out
}

func (j *jsRuntime) newRequestObject(call sobek.FunctionCall) sobek.Value {
	input := call.Argument(0)
	init := jsObject(call.Argument(1))
	target := input.String()
	method := "GET"
	body := ""
	headers := map[string][]string{}
	mode := "cors"
	if ro := jsObject(input); ro != nil {
		if v := ro.Get("url"); v != nil && !sobek.IsUndefined(v) {
			target = v.String()
		}
		if v := ro.Get("method"); v != nil && !sobek.IsUndefined(v) && v.String() != "" {
			method = v.String()
		}
		if v := ro.Get("headers"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) {
			headers = j.parseHeaders(v)
		}
		if v := ro.Get("body"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) {
			body = v.String()
		}
		if v := ro.Get("mode"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) && v.String() != "" {
			mode = v.String()
		}
	}
	if init != nil {
		if v := init.Get("method"); v != nil && !sobek.IsUndefined(v) && v.String() != "" {
			method = v.String()
		}
		if v := init.Get("headers"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) {
			headers = j.parseHeaders(v)
		}
		if v := init.Get("body"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) {
			body = v.String()
		}
		if v := init.Get("mode"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) && v.String() != "" {
			mode = v.String()
		}
	}
	base := j.page.Base
	if base == nil {
		base = j.page.URL
	}
	if base != nil {
		if u, err := base.Parse(target); err == nil {
			target = u.String()
		}
	}
	o := j.vm.NewObject()
	_ = o.Set("url", target)
	_ = o.Set("method", strings.ToUpper(method))
	_ = o.Set("headers", j.headersObject(headers))
	_ = o.Set("body", body)
	_ = o.Set("mode", strings.ToLower(strings.TrimSpace(mode)))
	_ = o.Set("bodyUsed", false)
	j.method(o, "clone", func(sobek.FunctionCall) sobek.Value {
		cp := j.vm.NewObject()
		_ = cp.Set("url", target)
		_ = cp.Set("method", strings.ToUpper(method))
		_ = cp.Set("headers", j.headersObject(headers))
		_ = cp.Set("body", body)
		_ = cp.Set("mode", strings.ToLower(strings.TrimSpace(mode)))
		_ = cp.Set("bodyUsed", false)
		return cp
	})
	return o
}

func (j *jsRuntime) newResponseObject(call sobek.FunctionCall) sobek.Value {
	init := jsObject(call.Argument(1))
	status := 200
	statusText := ""
	headers := map[string][]string{}
	if init != nil {
		if v := init.Get("status"); v != nil && !sobek.IsUndefined(v) && v.ToInteger() != 0 {
			status = int(v.ToInteger())
		}
		statusText = jsOptionString(init, "statusText", "")
		if v := init.Get("headers"); v != nil && !sobek.IsUndefined(v) && !sobek.IsNull(v) {
			headers = j.parseHeaders(v)
		}
	}
	data := []byte(call.Argument(0).String())
	if sobek.IsUndefined(call.Argument(0)) || sobek.IsNull(call.Argument(0)) {
		data = nil
	}
	h := make(map[string][]string, len(headers))
	for k, vs := range headers {
		h[canonicalHeaderKey(k)] = vs
	}
	ctype := headerGet(h, "Content-Type")
	return j.responseValue(&fetchResponse{
		status:  status,
		text:    statusText,
		ctype:   ctype,
		headers: h,
		data:    data,
	})
}

type xhrState struct {
	obj          *sobek.Object
	method       string
	url          *url.URL
	reqHeaders   map[string]string
	resHeaders   map[string][]string
	status       int
	statusText   string
	readyState   int
	text         string
	response     sobek.Value
	ctype        string
	responseURL  string
	err          error
	responseType string
	listeners    map[string][]sobek.Value
	blocked      bool
}

func (j *jsRuntime) xmlHTTPRequestObject() *sobek.Object {
	o := j.vm.NewObject()
	st := &xhrState{obj: o, reqHeaders: make(map[string]string), listeners: make(map[string][]sobek.Value), responseType: ""}
	get := func() sobek.Value {
		if st.responseType == "json" {
			if st.response != nil {
				return st.response
			}
			var v sobek.Value
			if parsed, err := j.parseJSON(st.text); err == nil {
				v = parsed
			} else {
				v = sobek.Null()
			}
			st.response = v
			return st.response
		}
		if st.responseType == "arraybuffer" {
			if st.response != nil {
				return st.response
			}
			buf := j.vm.NewArrayBuffer([]byte(st.text))
			st.response = j.vm.ToValue(buf)
			return st.response
		}
		return j.vm.ToValue(st.text)
	}
	j.accessor(o, "readyState", func() sobek.Value { return j.vm.ToValue(st.readyState) }, nil)
	j.accessor(o, "status", func() sobek.Value { return j.vm.ToValue(st.status) }, nil)
	j.accessor(o, "statusText", func() sobek.Value { return j.vm.ToValue(st.statusText) }, nil)
	j.accessor(o, "responseText", func() sobek.Value { return j.vm.ToValue(st.text) }, nil)
	j.accessor(o, "response", func() sobek.Value { return get() }, nil)
	j.accessor(o, "responseURL", func() sobek.Value { return j.vm.ToValue(st.responseURL) }, nil)
	j.accessor(o, "responseType", func() sobek.Value { return j.vm.ToValue(st.responseType) }, func(v sobek.Value) {
		st.responseType = v.String()
		st.response = nil
	})
	j.accessor(o, "timeout", func() sobek.Value { return j.vm.ToValue(0) }, func(sobek.Value) {})
	j.accessor(o, "withCredentials", func() sobek.Value { return j.vm.ToValue(false) }, func(sobek.Value) {})
	j.accessor(o, "upload", func() sobek.Value { return j.vm.NewObject() }, nil)

	j.method(o, "open", func(call sobek.FunctionCall) sobek.Value {
		st.method = strings.ToUpper(call.Argument(0).String())
		if st.method == "" {
			st.method = "GET"
		}
		target := call.Argument(1).String()
		base := j.page.Base
		if base == nil {
			base = j.page.URL
		}
		if base != nil {
			st.url, _ = base.Parse(target)
		} else {
			st.url, _ = url.Parse(target)
		}
		st.reqHeaders = make(map[string]string)
		st.resHeaders = nil
		st.status = 0
		st.statusText = ""
		st.text = ""
		st.response = nil
		st.err = nil
		st.blocked = st.url == nil || j.page == nil || j.page.URL == nil
		st.readyState = 1
		j.fireXHR(st, "readystatechange")
		return sobek.Undefined()
	})
	j.method(o, "setRequestHeader", func(call sobek.FunctionCall) sobek.Value {
		st.reqHeaders[call.Argument(0).String()] = call.Argument(1).String()
		return sobek.Undefined()
	})
	j.method(o, "getResponseHeader", func(call sobek.FunctionCall) sobek.Value {
		if st.resHeaders == nil {
			return sobek.Null()
		}
		v := headerGet(st.resHeaders, call.Argument(0).String())
		if v == "" {
			return sobek.Null()
		}
		return j.vm.ToValue(v)
	})
	j.method(o, "getAllResponseHeaders", func(sobek.FunctionCall) sobek.Value {
		if st.resHeaders == nil {
			return j.vm.ToValue("")
		}
		var b strings.Builder
		for k, vs := range st.resHeaders {
			for _, v := range vs {
				b.WriteString(k)
				b.WriteString(": ")
				b.WriteString(v)
				b.WriteString("\r\n")
			}
		}
		return j.vm.ToValue(b.String())
	})
	j.method(o, "overrideMimeType", func(sobek.FunctionCall) sobek.Value { return sobek.Undefined() })
	j.method(o, "abort", func(sobek.FunctionCall) sobek.Value {
		st.readyState = 0
		j.fireXHR(st, "abort")
		return sobek.Undefined()
	})
	j.method(o, "addEventListener", func(call sobek.FunctionCall) sobek.Value {
		typ := call.Argument(0).String()
		st.listeners[typ] = append(st.listeners[typ], call.Argument(1))
		return sobek.Undefined()
	})
	j.method(o, "removeEventListener", func(call sobek.FunctionCall) sobek.Value {
		typ := call.Argument(0).String()
		fn := call.Argument(1)
		list := st.listeners[typ]
		out := list[:0]
		for _, v := range list {
			if !v.SameAs(fn) {
				out = append(out, v)
			}
		}
		st.listeners[typ] = out
		return sobek.Undefined()
	})
	j.method(o, "dispatchEvent", func(call sobek.FunctionCall) sobek.Value {
		ev, ok := call.Argument(0).(*sobek.Object)
		if !ok {
			return j.vm.ToValue(true)
		}
		j.dispatchXHR(st, ev)
		return j.vm.ToValue(true)
	})
	j.method(o, "send", func(call sobek.FunctionCall) sobek.Value {
		if st.url == nil || st.blocked {
			j.host.LogJS("error", "XMLHttpRequest blocked: invalid URL")
			st.readyState = 4
			st.status = 0
			st.err = errBadSVG
			j.fireXHR(st, "readystatechange")
			j.fireXHR(st, "error")
			j.fireXHR(st, "loadend")
			return sobek.Undefined()
		}
		var body []byte
		var bodyType string
		if len(call.Arguments) > 0 && !sobek.IsNull(call.Argument(0)) && !sobek.IsUndefined(call.Argument(0)) {
			data, typ, err := j.requestBody(call.Argument(0))
			if err != nil {
				st.readyState = 4
				st.status = 0
				st.err = err
				j.fireXHR(st, "readystatechange")
				j.fireXHR(st, "error")
				j.fireXHR(st, "loadend")
				return sobek.Undefined()
			}
			body, bodyType = data, typ
		}
		st.readyState = 2
		j.fireXHR(st, "readystatechange")
		st.readyState = 3
		j.fireXHR(st, "readystatechange")

		status, data, ctype, headers, final, err := j.HTTPXHR("xhr", st.method, st.url, body, bodyType, st.reqHeaders, false)
		st.readyState = 4
		if err != nil {
			st.status = 0
			st.statusText = ""
			st.err = err
			j.fireXHR(st, "readystatechange")
			j.fireXHR(st, "error")
			j.fireXHR(st, "loadend")
			return sobek.Undefined()
		}
		st.status = status
		st.statusText = statusText(status)
		st.ctype = ctype
		st.resHeaders = headers
		st.text = j.host.DecodeBody(data, ctype)
		st.response = nil
		if final != nil {
			st.responseURL = final.String()
		} else {
			st.responseURL = st.url.String()
		}
		j.fireXHR(st, "readystatechange")
		j.fireXHR(st, "load")
		j.fireXHR(st, "loadend")
		return sobek.Undefined()
	})
	return o
}

func sameOrigin(a, b *url.URL) bool {
	return protocol.SameOrigin(a, b)
}

func (j *jsRuntime) fireXHR(st *xhrState, typ string) {
	ev := j.vm.NewObject()
	_ = ev.Set("type", typ)
	j.dispatchXHR(st, ev)
}

// dispatchXHR delivers an event object to an XHR's handler property and
// listeners, with the XHR as the target.
func (j *jsRuntime) dispatchXHR(st *xhrState, ev *sobek.Object) {
	typVal := ev.Get("type")
	if typVal == nil || sobek.IsNull(typVal) || sobek.IsUndefined(typVal) {
		return
	}
	typ := typVal.String()
	if typ == "" {
		return
	}
	_ = ev.Set("target", st.obj)
	_ = ev.Set("currentTarget", st.obj)
	handler := st.obj.Get("on" + typ)
	if handler != nil && !sobek.IsNull(handler) && !sobek.IsUndefined(handler) {
		if fn, ok := sobek.AssertFunction(handler); ok {
			j.call(fn, st.obj, ev)
		}
	}
	for _, l := range st.listeners[typ] {
		if fn, ok := sobek.AssertFunction(l); ok {
			j.call(fn, st.obj, ev)
		}
	}
}

// requestBody converts a fetch/XHR body value into wire bytes. FormData is
// serialized as multipart, Blob/File values read their stored or token-backed
// bytes, and everything else stringifies like the browser's BodyInit.
func (j *jsRuntime) requestBody(v sobek.Value) ([]byte, string, error) {
	if v == nil || sobek.IsUndefined(v) || sobek.IsNull(v) {
		return nil, "", nil
	}
	if o := jsObject(v); o != nil {
		if _, ok := j.formData[o]; ok {
			return j.encodeFormData(o)
		}
		if _, ok := j.blobs[o]; ok {
			data, typ, ok := j.blobBytes(v)
			if !ok {
				return nil, "", fmt.Errorf("file is no longer available")
			}
			return data, typ, nil
		}
		if ab, ok := o.Export().(sobek.ArrayBuffer); ok {
			return append([]byte(nil), ab.Bytes()...), "", nil
		}
	}
	return []byte(v.String()), "", nil
}

func (j *jsRuntime) HTTPXHR(kind string, method string, u *url.URL, body []byte, bodyType string, reqHeaders map[string]string, noCORS bool) (status int, data []byte, ctype string, headers map[string][]string, final *url.URL, err error) {
	if len(body) > maxResourceSize {
		return 0, nil, "", nil, nil, errors.New("request body too large")
	}
	if j.page == nil || j.page.URL == nil || u == nil {
		return 0, nil, "", nil, nil, errors.New("cross-origin request blocked")
	}
	purpose := protocol.FetchXHR
	if kind == "fetch" {
		purpose = protocol.FetchFetch
	}
	req := protocol.FetchRequest{
		URL:         u.String(),
		Method:      method,
		Body:        body,
		Purpose:     purpose,
		Origin:      j.page.URL.String(),
		Credentials: true,
		NoCORS:      noCORS,
		Kind:        kind,
		PageLocal:   j.page.Local,
	}
	for k, v := range reqHeaders {
		req.Headers = append(req.Headers, protocol.Header{Name: k, Value: v})
	}
	if bodyType != "" {
		req.Headers = append(req.Headers, protocol.Header{Name: "Content-Type", Value: bodyType})
	}
	ctx := j.host.RequestContext(kind, j.page.URL, j.page.Local, u)
	// A synchronous fetch blocks the runtime: keep the script watchdog from
	// charging network time to the page and aborting a module mid-evaluation.
	j.ioActive.Store(true)
	resp, err := j.host.JSFetch(ctx, req)
	j.ioActive.Store(false)
	if err != nil {
		return 0, nil, "", nil, nil, err
	}
	headerMap := make(map[string][]string, len(resp.Headers))
	for _, h := range resp.Headers {
		key := canonicalHeaderKey(h.Name)
		headerMap[key] = append(headerMap[key], h.Value)
	}
	if resp.FinalURL != "" {
		if parsed, e := url.Parse(resp.FinalURL); e == nil {
			final = parsed
		}
	}
	if final == nil {
		final = u
	}
	return resp.Status, resp.Body, resp.ContentType, headerMap, final, nil
}

func canonicalHeaderKey(s string) string {
	b := []byte(strings.TrimSpace(s))
	upper := true
	for i, c := range b {
		switch {
		case c >= 'a' && c <= 'z':
			if upper {
				b[i] = c - ('a' - 'A')
			}
		case c == '-':
			upper = true
			continue
		}
		upper = false
	}
	return string(b)
}

func headerGet(h map[string][]string, key string) string {
	vs := h[canonicalHeaderKey(key)]
	if len(vs) == 0 {
		return ""
	}
	return strings.Join(vs, ", ")
}

func statusText(code int) string {
	switch code {
	case 200:
		return "OK"
	case 201:
		return "Created"
	case 202:
		return "Accepted"
	case 204:
		return "No Content"
	case 301:
		return "Moved Permanently"
	case 302:
		return "Found"
	case 303:
		return "See Other"
	case 304:
		return "Not Modified"
	case 307:
		return "Temporary Redirect"
	case 308:
		return "Permanent Redirect"
	case 400:
		return "Bad Request"
	case 401:
		return "Unauthorized"
	case 403:
		return "Forbidden"
	case 404:
		return "Not Found"
	case 405:
		return "Method Not Allowed"
	case 408:
		return "Request Timeout"
	case 409:
		return "Conflict"
	case 410:
		return "Gone"
	case 413:
		return "Payload Too Large"
	case 418:
		return "I'm a teapot"
	case 429:
		return "Too Many Requests"
	case 500:
		return "Internal Server Error"
	case 501:
		return "Not Implemented"
	case 502:
		return "Bad Gateway"
	case 503:
		return "Service Unavailable"
	case 504:
		return "Gateway Timeout"
	}
	return ""
}
