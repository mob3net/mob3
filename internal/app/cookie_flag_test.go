package app

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/host"
)

func mustURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

func TestCLICookieTargetRequiresURL(t *testing.T) {
	if _, err := cliCookieTarget("https://example.com/", false); err == nil {
		t.Fatal("cookie target without a URL argument was accepted")
	}
	u, err := cliCookieTarget("example.com/x", true)
	if err != nil {
		t.Fatalf("bare host: %v", err)
	}
	if u.Scheme != "https" || u.Host != "example.com" {
		t.Fatalf("resolved %q", u)
	}
}

func TestCLICookieTargetRejectsNonHTTP(t *testing.T) {
	for _, target := range []string{"about:help", "data:text/html,x", "file:///x"} {
		if _, err := cliCookieTarget(target, true); err == nil {
			t.Errorf("%q was accepted as a cookie target", target)
		}
	}
}

func TestParseCLICookies(t *testing.T) {
	u := mustURL(t, "https://example.com/path")
	got, err := parseCLICookies([]string{"a=1", "b=2; c=3;", "d="}, u)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	want := []struct{ name, value string }{{"a", "1"}, {"b", "2"}, {"c", "3"}, {"d", ""}}
	if len(got) != len(want) {
		t.Fatalf("parsed %d cookies, want %d", len(got), len(want))
	}
	for i, w := range want {
		c := got[i]
		if c.Name != w.name || c.Value != w.value {
			t.Errorf("cookie %d = %q=%q, want %q=%q", i, c.Name, c.Value, w.name, w.value)
		}
		if c.Path != "/" || !c.Secure || c.Domain != "" || !c.Expires.IsZero() {
			t.Errorf("cookie %d scope = path %q secure %v domain %q expires %v", i, c.Path, c.Secure, c.Domain, c.Expires)
		}
	}
}

func TestParseCLICookiesPlainHTTP(t *testing.T) {
	u := mustURL(t, "http://example.com/")
	got, err := parseCLICookies([]string{"a=1"}, u)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if len(got) != 1 || got[0].Secure {
		t.Fatalf("http cookie = %+v", got)
	}
}

func TestParseCLICookiesErrors(t *testing.T) {
	u := mustURL(t, "https://example.com/")
	cases := []struct{ value, want string }{
		{"", "empty"},
		{"a", "no '='"},
		{"=x", "empty name"},
		{"a=sec\x01ret", "invalid"},
	}
	for _, tc := range cases {
		_, err := parseCLICookies([]string{tc.value}, u)
		if err == nil {
			t.Errorf("%q was accepted", tc.value)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q error = %q, want %q", tc.value, err, tc.want)
		}
		if strings.Contains(err.Error(), "sec") {
			t.Errorf("%q error repeats the cookie value: %q", tc.value, err)
		}
	}
}

func TestSeedCLICookies(t *testing.T) {
	u := mustURL(t, "https://example.com/path")
	h := host.NewSession()
	cookies, err := parseCLICookies([]string{"a=1; b=2"}, u)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := seedCLICookies(h, u, cookies); err != nil {
		t.Fatalf("seed: %v", err)
	}
	views := h.CookieViews(u)
	if len(views) != 2 {
		t.Fatalf("stored %d cookies, want 2: %+v", len(views), views)
	}
	seen := map[string]string{}
	for _, v := range views {
		seen[v.Name] = v.Value
	}
	if seen["a"] != "1" || seen["b"] != "2" {
		t.Fatalf("stored cookies = %+v", seen)
	}
}

func TestRunDumpSendsCLICookies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = fmt.Fprintf(w, "<html><body><p>cookie %s</p></body></html>", r.Header.Get("Cookie"))
	}))
	defer srv.Close()

	code, out := runCaptured(t, []string{"-dump", "-no-color", "-width", "80", "-cookie", "sid=abc; theme=dark", srv.URL})
	if code != 0 {
		t.Fatalf("exit code = %d", code)
	}
	text := string(out)
	if !strings.Contains(text, "sid=abc") || !strings.Contains(text, "theme=dark") {
		t.Fatalf("dump output = %q", text)
	}
}

func TestRunCLICookieRequiresURL(t *testing.T) {
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	code := Run([]string{"-cookie", "a=1"})
	w.Close()
	os.Stderr = old
	msg, _ := io.ReadAll(r)
	r.Close()
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(string(msg), "requires a URL") {
		t.Fatalf("stderr = %q", msg)
	}
}

func TestRunCLICookieErrorRedactsValue(t *testing.T) {
	old := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stderr = w
	code := Run([]string{"-cookie", "a=sec\x01ret", "https://example.com/"})
	w.Close()
	os.Stderr = old
	msg, _ := io.ReadAll(r)
	r.Close()
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if strings.Contains(string(msg), "sec") {
		t.Fatalf("stderr repeats the cookie value: %q", msg)
	}
}

func TestSeedCLICookiesRejectsSecureOnHTTP(t *testing.T) {
	u := mustURL(t, "http://example.com/")
	h := host.NewSession()
	cookies, err := parseCLICookies([]string{"__Host-token=1"}, u)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if err := seedCLICookies(h, u, cookies); err == nil {
		t.Fatal("__Host- cookie over http was accepted")
	}
}
