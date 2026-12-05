package app

import (
	"bytes"
	"encoding/json"
	"net/http"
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

func TestMCPCookies(t *testing.T) {
	h := host.NewSession()
	u, _ := url.Parse("https://example.com/app/page")
	expires := time.Now().Add(time.Hour).UTC().Truncate(time.Second)
	if !h.SetCookie(u, &http.Cookie{Name: "sid", Value: "secret", Path: "/", HttpOnly: true, Secure: true, Expires: expires}) {
		t.Fatal("set sid")
	}
	if !h.SetCookie(u, &http.Cookie{Name: "theme", Value: "dark", Path: "/", SameSite: http.SameSiteStrictMode}) {
		t.Fatal("set theme")
	}
	other, _ := url.Parse("https://other.test/")
	if !h.SetCookie(other, &http.Cookie{Name: "other", Value: "1", Path: "/"}) {
		t.Fatal("set other")
	}

	got, err := listMCPCookies(h, json.RawMessage(`{"url":"https://example.com/"}`))
	if err != nil {
		t.Fatal(err)
	}
	var list []mcpCookie
	if err := json.Unmarshal([]byte(got), &list); err != nil {
		t.Fatalf("output is not JSON: %v: %s", err, got)
	}
	if len(list) != 2 {
		t.Fatalf("cookies = %+v", list)
	}
	if list[0].Name != "sid" || list[1].Name != "theme" {
		t.Fatalf("order = %+v", list)
	}
	if !list[0].HttpOnly || !list[0].Secure || list[0].Value != "secret" || list[0].Expires == "" {
		t.Fatalf("sid = %+v", list[0])
	}
	if list[1].SameSite != "strict" || list[1].HttpOnly {
		t.Fatalf("theme = %+v", list[1])
	}

	got, err = listMCPCookies(h, json.RawMessage(`{"url":"https://example.com/","name":"sid"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(got), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Name != "sid" {
		t.Fatalf("filtered = %+v", list)
	}

	got, err = listMCPCookies(h, json.RawMessage(`{"url":"https://example.com/","name":"missing"}`))
	if err != nil || got != "[]" {
		t.Fatalf("missing = %q, %v", got, err)
	}

	if _, err := listMCPCookies(h, json.RawMessage(`{"url":"ftp://example.com/"}`)); err == nil {
		t.Fatal("ftp URL was accepted")
	}
}

func TestMCPCookiesTool(t *testing.T) {
	h := host.NewSession()
	u, _ := url.Parse("https://example.com/")
	if !h.SetCookie(u, &http.Cookie{Name: "sid", Value: "secret", Path: "/", HttpOnly: true}) {
		t.Fatal("set sid")
	}
	a := &fakeAutomation{}
	runner := parentRunner{
		automationRunner: a,
		listCookies: func(args json.RawMessage) (string, error) {
			return listMCPCookies(h, args)
		},
	}
	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"cookies","arguments":{"url":"https://example.com/","name":"sid"}}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
	}, "\n")
	var out, errOut bytes.Buffer
	if code := RunMCP(runner, strings.NewReader(input), &out, &errOut); code != 0 {
		t.Fatalf("RunMCP = %d: %s", code, errOut.String())
	}
	resps := mcpResponses(t, out.String())
	got := mcpText(t, resps[1])
	if !strings.Contains(got, `"name":"sid"`) || !strings.Contains(got, `"http_only":true`) {
		t.Fatalf("cookies = %q", got)
	}
	list, _ := resps[2]["result"].(map[string]any)
	tools, _ := list["tools"].([]any)
	found := false
	for _, item := range tools {
		tool, _ := item.(map[string]any)
		if tool["name"] == "cookies" {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("cookies missing from tools/list")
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
