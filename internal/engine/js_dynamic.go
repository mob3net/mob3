package engine

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/grafana/sobek"
)

// handleInsertedScript runs a <script> element inserted through a DOM method.
// Inline scripts run at insertion, as browsers do; an external script is
// queued as a task because browsers load and execute it asynchronously. The
// delay also lets the rest of a streamed document finish before a module
// bootstrap runs.
func (j *jsRuntime) handleInsertedScript(n *Node) {
	if j == nil || n == nil || n.Tag != "script" {
		return
	}
	if strings.TrimSpace(n.Attr("src")) == "" {
		j.runInsertedScript(n)
		return
	}
	fn := j.vm.ToValue(func(sobek.FunctionCall) sobek.Value {
		j.runInsertedScript(n)
		return sobek.Undefined()
	})
	j.setTimer(sobek.FunctionCall{Arguments: []sobek.Value{fn, j.vm.ToValue(0)}}, false)
}

// runInsertedScript executes a <script> element that was inserted into the
// document after parsing. Browsers leave scripts created through innerHTML
// inert but run ones a DOM method inserts, which is how many applications
// bootstrap their module graph. The element must already be connected to the
// document; insertion into a detached subtree does not run it.
func (j *jsRuntime) runInsertedScript(n *Node) {
	if j == nil || j.page == nil || n == nil || n.Tag != "script" {
		return
	}
	if j.stopped || j.stopScripts.Load() || n.HasAttr("nomodule") {
		return
	}
	if j.dynScripts >= jsMaxScripts {
		return
	}
	if !scriptTypeRuns(n.Attr("type")) || !j.scriptConnected(n) {
		return
	}
	module := strings.EqualFold(strings.TrimSpace(n.Attr("type")), "module")
	j.dynScripts++
	prevScript := j.currentScript
	defer func() { j.currentScript = prevScript }()
	if node, ok := j.wrap(n).(*sobek.Object); ok && !module {
		j.currentScript = node
	} else {
		j.currentScript = nil
	}
	src := strings.TrimSpace(n.Attr("src"))
	if src == "" {
		code := n.TextContent()
		if strings.TrimSpace(code) == "" {
			return
		}
		if module {
			if err := j.runModule(Script{Code: code, Module: true}); err != nil {
				j.ReportError(err)
				j.moduleErr = true
			}
			return
		}
		if _, err := j.RunCode("inline script", code); err != nil {
			j.ReportError(err)
		}
		return
	}
	u, err := j.dynamicScriptURL(src)
	if err != nil {
		j.ReportError(err)
		return
	}
	if module {
		if j.modules == nil {
			j.modules = newJSModuleLoader(j)
		}
		rec, err := j.modules.loadURL(u, u.String(), 0)
		if err != nil {
			j.ReportError(err)
			return
		}
		if err := j.modules.evaluate(rec); err != nil {
			j.ReportError(err)
		}
		return
	}
	code, err := j.fetchInsertedScript(u)
	if err != nil {
		j.ReportError(err)
		return
	}
	if _, err := j.RunCode(u.String(), code); err != nil {
		j.ReportError(err)
	}
}

// scriptTypeRuns mirrors the parser's script type filter for inserted nodes.
func scriptTypeRuns(typ string) bool {
	switch strings.ToLower(strings.TrimSpace(typ)) {
	case "", "text/javascript", "application/javascript", "text/ecmascript",
		"application/ecmascript", "module":
		return true
	}
	return false
}

// scriptConnected reports whether n is attached to this page's document.
func (j *jsRuntime) scriptConnected(n *Node) bool {
	root := j.page.Root
	for p := n; p != nil; p = p.Parent {
		if p == root {
			return true
		}
	}
	return false
}

func (j *jsRuntime) dynamicScriptURL(src string) (*url.URL, error) {
	base := j.page.Base
	if base == nil {
		base = j.page.URL
	}
	if base == nil {
		return nil, fmt.Errorf("script %q: no base URL", src)
	}
	u, err := base.Parse(src)
	if err != nil {
		return nil, fmt.Errorf("script %q: %w", src, err)
	}
	return u, nil
}

// fetchInsertedScript reads a classic script with the same request accounting,
// MIME rule and session cache as parser-time scripts. A cross-origin script is
// not CORS-gated, matching the parser path.
func (j *jsRuntime) fetchInsertedScript(u *url.URL) (string, error) {
	if j.host == nil {
		return "", fmt.Errorf("script %s: no host", u.Redacted())
	}
	ctx := j.host.RequestContext("js", j.page.URL, j.page.Local, u)
	j.ioActive.Store(true)
	data, ctype, _, status, err := j.host.FetchResource(ctx, u)
	j.ioActive.Store(false)
	if err != nil {
		return "", fmt.Errorf("script %s: %w", u.Redacted(), err)
	}
	if status < 200 || status >= 400 {
		return "", fmt.Errorf("script %s: HTTP %d", u.Redacted(), status)
	}
	if !j.host.IsJavaScriptMIME(ctype) {
		return "", fmt.Errorf("script %s is not JavaScript (%s)", u.Redacted(), j.host.MIMEEssence(ctype))
	}
	return j.host.DecodeBody(data, ctype), nil
}
