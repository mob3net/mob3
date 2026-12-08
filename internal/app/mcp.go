package app

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"
)

// MCP is the Model Context Protocol: newline-delimited JSON-RPC 2.0 over
// stdio. Stdout carries protocol messages only; diagnostics go to stderr.
const (
	mcpProtocolVersion = "2025-06-18"
	mcpToolTimeout     = 90 * time.Second
	mcpTextLimit       = 20000
	mcpListTextLimit   = 50000
)

var mcpVersions = map[string]bool{
	"2024-11-05": true,
	"2025-03-26": true,
	"2025-06-18": true,
	"2025-11-25": true,
}

type mcpRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type mcpError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type mcpResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Result  any             `json:"result,omitempty"`
	Error   *mcpError       `json:"error,omitempty"`
}

type mcpContent struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	Data     string `json:"data,omitempty"`
	MimeType string `json:"mimeType,omitempty"`
}

type mcpToolResult struct {
	Content []mcpContent `json:"content"`
	IsError bool         `json:"isError,omitempty"`
}

type mcpServer struct {
	a automationRunner
}

// RunMCP serves MCP requests from in and writes responses to out.
func RunMCP(a automationRunner, in io.Reader, out, errOut io.Writer) int {
	s := &mcpServer{a: a}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64*1024), 8<<20)
	enc := json.NewEncoder(out)
	enc.SetEscapeHTML(false)

	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var req mcpRequest
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(errorResponse(nil, -32700, "parse error: "+err.Error()))
			continue
		}
		if len(req.ID) == 0 || string(req.ID) == "null" {
			// Notifications (initialized, cancelled, …) need no response.
			continue
		}
		if resp := s.handle(req); resp != nil {
			if err := enc.Encode(resp); err != nil {
				fmt.Fprintf(errOut, "mob3 mcp: write: %v\n", err)
				return 1
			}
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintf(errOut, "mob3 mcp: read: %v\n", err)
		return 1
	}
	return 0
}

func (s *mcpServer) handle(req mcpRequest) *mcpResponse {
	switch req.Method {
	case "initialize":
		return s.initialize(req)
	case "ping":
		return successResponse(req.ID, map[string]any{})
	case "tools/list":
		return successResponse(req.ID, map[string]any{"tools": mcpToolDefinitions()})
	case "tools/call":
		return s.callTool(req)
	case "notifications/initialized", "notifications/cancelled", "logging/setLevel":
		return successResponse(req.ID, map[string]any{})
	default:
		return errorResponse(req.ID, -32601, "method not found: "+req.Method)
	}
}

func (s *mcpServer) initialize(req mcpRequest) *mcpResponse {
	var p struct {
		ProtocolVersion string `json:"protocolVersion"`
	}
	_ = json.Unmarshal(req.Params, &p)
	version := p.ProtocolVersion
	if !mcpVersions[version] {
		version = mcpProtocolVersion
	}
	return successResponse(req.ID, map[string]any{
		"protocolVersion": version,
		"capabilities": map[string]any{
			"tools": map[string]any{},
		},
		"serverInfo": map[string]any{
			"name":    "mob3",
			"version": Version,
		},
		"instructions": "MOB3 is a terminal browser. Use snapshot for readable page text, " +
			"links as [n], and form-control positions; click accepts link, text, selector, x/y. " +
			"Use links for every off-screen link and form for every control's selector and value, fill/select/toggle to set them, " +
			"and submit to send a form. Use evaluate for DOM queries, and requests/logs/source " +
			"to diagnose loading, script and markup problems. Use restart after an engine crash. " +
			"Sessions are memory-only unless an explicit -profile is configured.",
	})
}

func (s *mcpServer) callTool(req mcpRequest) *mcpResponse {
	var p struct {
		Name      string          `json:"name"`
		Arguments json.RawMessage `json:"arguments"`
	}
	if err := json.Unmarshal(req.Params, &p); err != nil {
		return errorResponse(req.ID, -32602, "invalid params: "+err.Error())
	}
	ctx, cancel := context.WithTimeout(context.Background(), mcpToolTimeout)
	defer cancel()
	if p.Name == "screenshot" {
		var shot struct {
			Scale int `json:"scale"`
		}
		if err := decodeMCPArgs(p.Arguments, &shot); err != nil {
			return toolError(req.ID, err)
		}
		if shot.Scale < 1 {
			shot.Scale = 1
		}
		data, err := s.a.Screenshot(shot.Scale)
		if err != nil {
			return toolError(req.ID, err)
		}
		s := s.a.Snapshot()
		meta := s
		if i := strings.IndexByte(meta, '\n'); i >= 0 {
			meta = meta[:i]
		}
		return successResponse(req.ID, mcpToolResult{
			Content: []mcpContent{
				{Type: "image", Data: base64.StdEncoding.EncodeToString(data), MimeType: "image/png"},
				{Type: "text", Text: clipMCPText(meta, 20000)},
			},
		})
	}
	text, err := s.a.RunCommand(ctx, p.Name, p.Arguments)
	if err != nil {
		return toolError(req.ID, err)
	}
	limit := mcpTextLimit
	switch p.Name {
	case "links", "form":
		limit = mcpListTextLimit
	}
	return successResponse(req.ID, mcpToolResult{
		Content: []mcpContent{{Type: "text", Text: clipMCPText(text, limit)}},
	})
}

func toolError(id json.RawMessage, err error) *mcpResponse {
	return successResponse(id, mcpToolResult{
		Content: []mcpContent{{Type: "text", Text: err.Error()}},
		IsError: true,
	})
}

func successResponse(id json.RawMessage, result any) *mcpResponse {
	if id == nil {
		id = json.RawMessage("null")
	}
	return &mcpResponse{JSONRPC: "2.0", ID: id, Result: result}
}

func errorResponse(id json.RawMessage, code int, message string) *mcpResponse {
	if id == nil {
		id = json.RawMessage("null")
	}
	return &mcpResponse{JSONRPC: "2.0", ID: id, Error: &mcpError{Code: code, Message: message}}
}

func mcpToolDefinitions() []map[string]any {
	object := func(props map[string]any, required ...string) map[string]any {
		m := map[string]any{"type": "object", "properties": props}
		if len(required) > 0 {
			m["required"] = required
		}
		return m
	}
	str := func(desc string) map[string]any {
		return map[string]any{"type": "string", "description": desc}
	}
	integer := func(desc string) map[string]any {
		return map[string]any{"type": "integer", "description": desc}
	}
	boolean := func(desc string) map[string]any {
		return map[string]any{"type": "boolean", "description": desc}
	}
	return []map[string]any{
		{
			"name":        "navigate",
			"description": "Open a URL, wait for it to load, and return a snapshot of the page.",
			"inputSchema": object(map[string]any{"url": str("URL or search query")}, "url"),
		},
		{
			"name": "snapshot",
			"description": "Return the page text, or one window of it with offset/rows. The header reports the page height, " +
				"the returned layout-row range and the next offset. Text only: no colors, ANSI escapes or image pixels; " +
				"images appear as block glyphs or alt labels. Use screenshot for visual inspection. Use links and form " +
				"for link and control lists.",
			"inputSchema": object(map[string]any{
				"offset": integer("zero-based layout row to start from (default 0)"),
				"rows":   integer("maximum layout rows to return (default fits one response)"),
			}),
		},
		{
			"name": "status",
			"description": "Return the current page state as one JSON object: loaded, url, title, http_status, the " +
				"browser status text, blocked, block_reason and ignore_blocks. Use it to tell a challenge or " +
				"firewall block, and which one, from an ordinary error before retrying or changing settings.",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name": "form",
			"description": "List every form and form control, including off-screen ones, with a stable CSS selector, " +
				"current value or state, and flags (required, disabled, readonly). Use offset/limit and follow Next " +
				"for large forms, and the selectors with fill, select, toggle and submit.",
			"inputSchema": object(map[string]any{
				"selector": str("optional form or control selector to scope the listing"),
				"offset":   integer("zero-based control index (default 0)"),
				"limit":    integer("maximum controls to return (default fits one response)"),
			}),
		},
		{
			"name": "requests",
			"description": "List the current page's in-memory request log (page, CSS, scripts, images, fetch/XHR) " +
				"with id, status, method, size, kind and URL, plus cache usage. Newest entries last. " +
				"Use request with an id for headers and full details.",
			"inputSchema": object(map[string]any{
				"limit": integer("maximum entries, newest kept (default 100, 0 for all)"),
			}),
		},
		{
			"name": "request",
			"description": "Return one request as JSON, including status, size, elapsed time, final URL, content type " +
				"and response headers, including Set-Cookie. Treat details as capable of containing credentials. " +
				"Omit id for the newest request; ids come from the requests list.",
			"inputSchema": object(map[string]any{
				"id": integer("request id from requests; omit or pass 0 for the newest"),
			}),
		},
		{
			"name": "logs",
			"description": "Return the current page's JavaScript console messages and uncaught errors. " +
				"Logs reset when a new page loads. Newest entries last.",
			"inputSchema": object(map[string]any{
				"limit": integer("maximum entries, newest kept (default 200, 0 for all)"),
			}),
		},
		{
			"name": "source",
			"description": "Return the raw decoded HTML source of the page before scripting, or the serialized " +
				"HTML of one element when a selector is given. Output may be clipped by the transport.",
			"inputSchema": object(map[string]any{
				"selector": str("optional CSS selector to serialize one element"),
			}),
		},
		{
			"name": "links",
			"description": "List every link in the document, including off-screen ones, with its [n] index for click, " +
				"text, resolved href and CSS selector. Use offset/limit and follow Next when a page has many links.",
			"inputSchema": object(map[string]any{
				"selector": str("optional CSS selector filtering which anchors are listed"),
				"offset":   integer("zero-based index among matching links (default 0)"),
				"limit":    integer("maximum links to return (default fits one response)"),
			}),
		},
		{
			"name":        "screenshot",
			"description": "Render the current page viewport as a PNG image. Images load only after settings graphics blocks; scale 1 uses 8x16 pixel cells and scale 2 doubles the image. Requires a client that renders MCP image content; text-only clients cannot use it.",
			"inputSchema": object(map[string]any{
				"scale": integer("image scale, 1-4 (default 1)"),
			}),
		},
		{
			"name": "click",
			"description": "Click a numbered link, an element by visible text, a CSS selector, or a zero-based viewport cell. " +
				"Text matching is case-insensitive and prefers exact matches on links and buttons. " +
				"Returns a fresh snapshot after any navigation. A link that opens a new tab is not followed; " +
				"the snapshot Status line reports it, so use links with navigate to reach that destination.",
			"inputSchema": object(map[string]any{
				"link":     integer("1-based link number from snapshot or links"),
				"text":     str("visible text of the element to click"),
				"selector": str("CSS selector"),
				"x":        integer("zero-based page column"),
				"y":        integer("zero-based page row"),
			}),
		},
		{
			"name": "fill",
			"description": "Set text-like fields by CSS selector, replacing their current values. " +
				"Pass one selector/value pair, or a fields map of selector to value to set several at once. Does not submit.",
			"inputSchema": object(map[string]any{
				"selector": str("CSS selector of one input or textarea"),
				"value":    str("replacement value; may be empty to clear the field"),
				"fields": map[string]any{
					"type":                 "object",
					"description":          "map of CSS selector to replacement value",
					"additionalProperties": map[string]any{"type": "string"},
				},
			}),
		},
		{
			"name": "select",
			"description": "Choose options in a <select> by value, visible label, or zero-based option index. " +
				"For a multiple select, pass values to replace the selected set.",
			"inputSchema": object(map[string]any{
				"selector": str("CSS selector of the select element"),
				"value":    str("option value (single select)"),
				"values": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "option values to select (multiple select)",
				},
				"text":  str("visible option label"),
				"index": integer("zero-based option index"),
			}, "selector"),
		},
		{
			"name": "toggle",
			"description": "Check or uncheck a checkbox, radio, or multi-select option by CSS selector. " +
				"Omit checked to flip the current state.",
			"inputSchema": object(map[string]any{
				"selector": str("CSS selector"),
				"checked":  boolean("desired state"),
			}, "selector"),
		},
		{
			"name": "submit",
			"description": "Submit a form, running constraint validation and submit handlers, then wait for navigation. " +
				"Without a selector, submits the focused control's form or the page's only form. Returns a snapshot; " +
				"validation failures are reported as tool errors.",
			"inputSchema": object(map[string]any{
				"selector": str("CSS selector of a form or a control inside it"),
			}),
		},
		{
			"name": "wait",
			"description": "Wait for a number of milliseconds, running due JavaScript timers, applying DOM rebuilds " +
				"and waiting for navigations they start. Defaults to 100ms; capped at 10000ms.",
			"inputSchema": object(map[string]any{
				"ms": integer("milliseconds to wait (0-10000, default 100)"),
			}),
		},
		{
			"name": "wait_for",
			"description": "Wait until a CSS selector matches an element and/or text appears in the rendered page, " +
				"pumping JavaScript timers. Returns when found; fails as a tool error after the timeout. " +
				"Call snapshot afterwards to read the result.",
			"inputSchema": object(map[string]any{
				"selector":   str("CSS selector that must match"),
				"text":       str("case-insensitive text that must appear in the rendered page"),
				"timeout_ms": integer("timeout in milliseconds (default 5000, max 30000)"),
			}),
		},
		{
			"name":        "type",
			"description": "Type text into the focused input, textarea or URL prompt.",
			"inputSchema": object(map[string]any{"text": str("text to type")}, "text"),
		},
		{
			"name":        "press",
			"description": "Press one key: Enter, Tab, Escape, Backspace, Delete, arrows, Home, End, PageUp, PageDown, Space.",
			"inputSchema": object(map[string]any{"key": str("key name")}, "key"),
		},
		{
			"name":        "scroll",
			"description": "Move the interaction viewport for screenshots and coordinate clicks, or jump to top/bottom. Snapshot text is independent of scroll.",
			"inputSchema": object(map[string]any{
				"lines":  integer("line delta"),
				"pages":  integer("page delta"),
				"top":    boolean("jump to top"),
				"bottom": boolean("jump to bottom"),
			}),
		},
		{
			"name":        "resize",
			"description": "Resize the headless viewport, reflow the current page and return a snapshot. Width is in columns and height in terminal rows.",
			"inputSchema": object(map[string]any{
				"width":  integer("layout width in columns (minimum 20)"),
				"height": integer("terminal height in rows (minimum 5)"),
			}, "width", "height"),
		},
		{
			"name":        "back",
			"description": "Go back in session history and return a snapshot.",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "forward",
			"description": "Go forward in session history and return a snapshot.",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name":        "reload",
			"description": "Reload the current page and return a snapshot.",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name": "restart",
			"description": "Restart the automation engine after a crash and reopen the last page, or a given URL. " +
				"Cookies, localStorage and the explicit profile survive; page and JavaScript state do not.",
			"inputSchema": object(map[string]any{
				"url": str("optional URL to open after the restart (default: last page)"),
			}),
		},
		{
			"name":        "evaluate",
			"description": "Evaluate JavaScript in the page and return the result as text. Use JSON.stringify for objects.",
			"inputSchema": object(map[string]any{"expression": str("JavaScript expression")}, "expression"),
		},
		{
			"name":        "history",
			"description": "List session history, most recent first; * marks the current entry.",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name": "clear_site_data",
			"description": "Clear the current site's cookies, localStorage, sessionStorage and in-memory resource " +
				"cache. Other origins and sites are untouched. The loaded page stays; call reload to fetch again " +
				"without cached resources. Call save_profile to persist the cleared cookies and storage.",
			"inputSchema": object(map[string]any{}),
		},
		{
			"name": "set_cookie",
			"description": "Set one host-side cookie for a URL, including HttpOnly cookies that page scripts cannot write. " +
				"Supports Domain, Path, Secure, SameSite, Expires and Max-Age. Use it to seed cookies before navigating. " +
				"It does not save the profile; call save_profile to persist cookies and localStorage.",
			"inputSchema": object(map[string]any{
				"url":       str("absolute http or https URL that scopes the cookie"),
				"name":      str("cookie name"),
				"value":     str("cookie value; may be empty"),
				"domain":    str("optional Domain attribute; omit for a host-only cookie"),
				"path":      str("optional Path attribute; defaults to the cookie path for url"),
				"secure":    boolean("mark the cookie Secure"),
				"http_only": boolean("mark the cookie HttpOnly"),
				"same_site": str("optional SameSite value: lax, strict or none"),
				"expires":   str("optional RFC 3339 expiry; omit for a session cookie"),
				"max_age":   integer("optional lifetime in seconds; negative deletes the cookie"),
			}, "url", "name", "value"),
		},
		{
			"name": "cookies",
			"description": "List the cookies that apply to an absolute http or https URL, including HttpOnly cookies, " +
				"as a JSON array with name, value, domain, path, secure, http_only, same_site and expires. " +
				"Use name to filter. Cookie values can be session credentials, so connect only trusted MCP clients.",
			"inputSchema": object(map[string]any{
				"url":  str("absolute http or https URL to read cookies for"),
				"name": str("optional exact cookie name"),
			}, "url"),
		},
		{
			"name": "settings",
			"description": "Read or change runtime settings. graphics is none or blocks; blocks loads images and shows " +
				"half-block art in screenshots but does not change snapshot text. user_agent and ignore_blocks affect later requests, so call reload " +
				"to refetch. layout_budget is low, standard, high or none and rebuilds the current page, which can " +
				"recover a page truncated by the layout limit. Omit fields to leave them unchanged; an empty object " +
				"returns the current values.",
			"inputSchema": object(map[string]any{
				"graphics":      str("image mode: none or blocks"),
				"user_agent":    str("User-Agent for later requests; empty restores the default"),
				"ignore_blocks": boolean("load anti-bot/CAPTCHA pages instead of the blocked page"),
				"layout_budget": str("layout limits: low, standard, high or none"),
			}),
		},
		{
			"name": "save_profile",
			"description": "Save cookies and localStorage to the explicit -profile file. Requires -mcp -profile PATH; " +
				"never uses the default profile and never saves history, tabs or settings.",
			"inputSchema": object(map[string]any{}),
		},
	}
}

func decodeMCPArgs(raw json.RawMessage, dst any) error {
	if len(raw) == 0 || string(raw) == "null" {
		return nil
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return fmt.Errorf("invalid arguments: %w", err)
	}
	return nil
}

func clipMCPText(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}
