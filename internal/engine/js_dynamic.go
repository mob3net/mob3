package engine

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/grafana/sobek"
)

// insertedScriptResult reports what happened to an inserted script so its
// element can fire the matching load or error event.
type insertedScriptResult uint8

const (
	insertedScriptSkipped insertedScriptResult = iota
	insertedScriptRan
	insertedScriptFailed
)

// handleInsertedScript runs a <script> element inserted through a DOM method.
// Inline scripts run at insertion, as browsers do; external scripts join a FIFO
// queue and run one per engine turn, as browsers load them asynchronously.
func (j *jsRuntime) handleInsertedScript(n *Node) {
	if j == nil || n == nil || n.Tag != "script" {
		return
	}
	if strings.TrimSpace(n.Attr("src")) == "" {
		j.finishInsertedScript(n, j.runInsertedScript(n))
		return
	}
	if j.dynScripts+len(j.dynScriptQueue) >= jsMaxScripts {
		j.setScriptReadyState(n, "loaded")
		j.fireElementEvent(n, "error")
		return
	}
	j.setScriptReadyState(n, "loading")
	j.dynScriptQueue = append(j.dynScriptQueue, n)
}

// runQueuedInsertedScript runs the oldest queued external script. One script
// per engine turn keeps a page that inserts many of them responsive.
func (j *jsRuntime) runQueuedInsertedScript() bool {
	if j == nil || len(j.dynScriptQueue) == 0 {
		return false
	}
	n := j.dynScriptQueue[0]
	j.dynScriptQueue = j.dynScriptQueue[1:]
	j.finishInsertedScript(n, j.runInsertedScript(n))
	return true
}

// finishInsertedScript publishes the element state and fires the task event.
func (j *jsRuntime) finishInsertedScript(n *Node, result insertedScriptResult) {
	switch result {
	case insertedScriptRan:
		j.setScriptReadyState(n, "loaded")
		j.fireElementEvent(n, "load")
	case insertedScriptFailed:
		j.setScriptReadyState(n, "loaded")
		j.fireElementEvent(n, "error")
	}
}

// finishWrittenScript publishes the element state and fires the task event for
// a script inserted by document.write.
func (j *jsRuntime) finishWrittenScript(n *Node, ok bool) {
	if n == nil {
		return
	}
	j.setScriptReadyState(n, "loaded")
	if ok {
		j.fireElementEvent(n, "load")
	} else {
		j.fireElementEvent(n, "error")
	}
}

// setScriptReadyState exposes the legacy script readyState value.
func (j *jsRuntime) setScriptReadyState(n *Node, state string) {
	if o, ok := j.wrap(n).(*sobek.Object); ok {
		_ = o.Set("readyState", state)
	}
}

// runInsertedScript executes one script element and reports whether it ran,
// failed, or was skipped by the type, connection, nomodule or script cap rules.
func (j *jsRuntime) runInsertedScript(n *Node) insertedScriptResult {
	if j == nil || j.page == nil || n == nil || n.Tag != "script" {
		return insertedScriptSkipped
	}
	if j.stopped || j.stopScripts.Load() || n.HasAttr("nomodule") {
		return insertedScriptSkipped
	}
	if j.dynScripts >= jsMaxScripts {
		return insertedScriptSkipped
	}
	if !scriptTypeRuns(n.Attr("type")) || !j.scriptConnected(n) {
		return insertedScriptSkipped
	}
	j.setScriptReadyState(n, "loading")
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
			return insertedScriptSkipped
		}
		if module {
			if err := j.runModule(Script{Code: code, Module: true}); err != nil {
				j.ReportError(err)
				j.moduleErr = true
				return insertedScriptFailed
			}
			return insertedScriptRan
		}
		if _, err := j.RunCode("inline script", code); err != nil {
			j.ReportError(err)
			return insertedScriptFailed
		}
		return insertedScriptRan
	}
	u, err := j.dynamicScriptURL(src)
	if err != nil {
		j.ReportError(err)
		return insertedScriptFailed
	}
	if module {
		if j.modules == nil {
			j.modules = newJSModuleLoader(j)
		}
		rec, err := j.modules.loadURL(u, u.String(), 0)
		if err != nil {
			j.ReportError(err)
			return insertedScriptFailed
		}
		if err := j.modules.evaluate(rec); err != nil {
			j.ReportError(err)
			return insertedScriptFailed
		}
		return insertedScriptRan
	}
	code, err := j.fetchInsertedScript(u)
	if err != nil {
		j.ReportError(err)
		return insertedScriptFailed
	}
	if _, err := j.RunCode(u.String(), code); err != nil {
		j.ReportError(err)
		return insertedScriptFailed
	}
	return insertedScriptRan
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

// blobURLBytes resolves a blob: URL registered by URL.createObjectURL. It
// returns false for other schemes or an unknown or revoked URL.
func (j *jsRuntime) blobURLBytes(u *url.URL) ([]byte, string, bool) {
	if j == nil || u == nil || u.Scheme != "blob" {
		return nil, "", false
	}
	o := j.blobURLs[u.String()]
	if o == nil {
		return nil, "", false
	}
	return j.blobBytes(o)
}

// fetchInsertedScript reads a classic script with the same request accounting,
// MIME rule and session cache as parser-time scripts. A cross-origin script is
// not CORS-gated, matching the parser path. A blob: URL is read from the
// runtime's own object URL table instead of the network.
func (j *jsRuntime) fetchInsertedScript(u *url.URL) (string, error) {
	if u != nil && u.Scheme == "blob" {
		data, typ, ok := j.blobURLBytes(u)
		if !ok {
			return "", fmt.Errorf("script %s: blob URL not found", u.Redacted())
		}
		if typ != "" && j.host != nil && !j.host.IsJavaScriptMIME(typ) {
			return "", fmt.Errorf("script %s is not JavaScript (%s)", u.Redacted(), typ)
		}
		if j.host != nil {
			return j.host.DecodeBody(data, typ), nil
		}
		return string(data), nil
	}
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
