package app

import (
	"bytes"
	"encoding/json"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/host"
)

func TestMCPSetCookie(t *testing.T) {
	h := host.NewSession()
	expires := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
	args := json.RawMessage(`{"url":"https://example.com/app/page","name":"sid","value":"abc",` +
		`"path":"/","http_only":true,"secure":true,"same_site":"lax","expires":"` + expires + `"}`)
	got, err := setMCPCookie(h, args)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, `"sid"`) || !strings.Contains(got, "example.com") {
		t.Fatalf("result = %q", got)
	}
	u, _ := url.Parse("https://example.com/")
	views := h.CookieViews(u)
	if len(views) != 1 {
		t.Fatalf("views = %+v", views)
	}
	v := views[0]
	if v.Name != "sid" || v.Value != "abc" || !v.HttpOnly || !v.Secure || v.SameSite != "lax" || v.Path != "/" {
		t.Fatalf("cookie = %+v", v)
	}
	if v.Expires.IsZero() {
		t.Fatal("expiry was not stored")
	}
	if cookies := h.DocumentCookieValues(u); len(cookies) != 0 {
		t.Fatalf("HttpOnly cookie became script-visible: %+v", cookies)
	}
}

func TestMCPSetCookieDomain(t *testing.T) {
	h := host.NewSession()
	args := json.RawMessage(`{"url":"https://app.example.com/login","name":"sid","value":"abc",` +
		`"domain":".example.com","path":"/"}`)
	if _, err := setMCPCookie(h, args); err != nil {
		t.Fatal(err)
	}
	u, _ := url.Parse("https://www.example.com/")
	views := h.CookieViews(u)
	if len(views) != 1 || views[0].Domain != ".example.com" {
		t.Fatalf("views = %+v", views)
	}
}

func TestMCPSetCookieErrors(t *testing.T) {
	tests := []struct {
		name string
		args string
		want string
	}{
		{"missing url", `{"name":"a","value":"b"}`, "url is required"},
		{"bad scheme", `{"url":"ftp://example.com/","name":"a","value":"b"}`, "absolute http or https"},
		{"missing name", `{"url":"https://example.com/","value":"b"}`, "name is required"},
		{"bad same_site", `{"url":"https://example.com/","name":"a","value":"b","same_site":"weird"}`, "same_site"},
		{"none without secure", `{"url":"https://example.com/","name":"a","value":"b","same_site":"none"}`, "requires secure"},
		{"bad expires", `{"url":"https://example.com/","name":"a","value":"b","expires":"tomorrow"}`, "invalid expires"},
		{"foreign domain", `{"url":"https://example.com/","name":"a","value":"b","domain":"other.test"}`, "cookie rejected"},
		{"bad prefix", `{"url":"https://example.com/","name":"__Secure-a","value":"b","path":"/"}`, "cookie rejected"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := host.NewSession()
			_, err := setMCPCookie(h, json.RawMessage(tt.args))
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestMCPSetCookieTool(t *testing.T) {
	h := host.NewSession()
	a := &fakeAutomation{}
	runner := parentRunner{
		automationRunner: a,
		setCookie: func(args json.RawMessage) (string, error) {
			return setMCPCookie(h, args)
		},
	}
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"set_cookie","arguments":{"url":"https://example.com/","name":"sid","value":"abc","http_only":true}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
	}, "\n")
	var out, errOut bytes.Buffer
	if code := RunMCP(runner, strings.NewReader(input), &out, &errOut); code != 0 {
		t.Fatalf("RunMCP = %d: %s", code, errOut.String())
	}
	resps := mcpResponses(t, out.String())
	if got := mcpText(t, resps[1]); !strings.Contains(got, `"sid"`) {
		t.Fatalf("set_cookie = %q", got)
	}
	u, _ := url.Parse("https://example.com/")
	if views := h.CookieViews(u); len(views) != 1 || !views[0].HttpOnly {
		t.Fatalf("views = %+v", views)
	}
	list, _ := resps[2]["result"].(map[string]any)
	tools, _ := list["tools"].([]any)
	found := false
	for _, item := range tools {
		tool, _ := item.(map[string]any)
		if tool["name"] == "set_cookie" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("set_cookie missing from tools/list")
	}
}
