package host

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestRequestURLEncodesQuerySpaces(t *testing.T) {
	u, err := url.Parse("https://example.com/page?scope=a https://b&state=a%20b")
	if err != nil {
		t.Fatal(err)
	}
	got := requestURL(u)
	if got == u {
		t.Fatal("URL with spaces was returned unmodified")
	}
	if want := "scope=a%20https://b&state=a%20b"; got.RawQuery != want {
		t.Fatalf("RawQuery = %q, want %q", got.RawQuery, want)
	}
	if want := "scope=a https://b&state=a%20b"; u.RawQuery != want {
		t.Fatalf("original RawQuery = %q, want it unchanged", u.RawQuery)
	}
}

func TestRequestURLLeavesCleanURLAlone(t *testing.T) {
	u, err := url.Parse("https://example.com/page?q=a%20b&r=1")
	if err != nil {
		t.Fatal(err)
	}
	if got := requestURL(u); got != u {
		t.Fatal("URL without raw spaces was copied")
	}
	if got := requestURL(nil); got != nil {
		t.Fatal("nil URL did not stay nil")
	}
}

// publicLocalContext marks the page as local so a test server on 127.0.0.1 is
// not blocked by the public-network guard.
func publicLocalContext(t *testing.T, kind string) context.Context {
	t.Helper()
	page, err := url.Parse("http://public.example/")
	if err != nil {
		t.Fatal(err)
	}
	return WithRequestPage(WithRequestMeta(context.Background(), 1, kind), page, true)
}

func TestFetchEncodesSpaceInQuery(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.URL.RawQuery
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()
	f := &Fetcher{
		Client: srv.Client(), Settings: NewSettings("ua", ""),
		Requests: NewRequestLog(), Cache: NewResourceCache(0),
	}
	u, err := url.Parse(srv.URL + "/page?scope=a https://b")
	if err != nil {
		t.Fatal(err)
	}
	data, _, _, status, err := f.FetchRequest(publicLocalContext(t, "doc"), http.MethodGet, u, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || string(data) != "ok" {
		t.Fatalf("status = %d body = %q", status, data)
	}
	if want := "scope=a%20https://b"; got != want {
		t.Fatalf("server saw query %q, want %q", got, want)
	}
}

func TestFetchEncodesSpaceInRedirectQuery(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/start" {
			w.Header().Set("Location", "/next?scope=a https://b")
			w.WriteHeader(http.StatusFound)
			return
		}
		got = r.URL.RawQuery
		_, _ = io.WriteString(w, "landed")
	}))
	defer srv.Close()
	f := &Fetcher{
		Client: srv.Client(), Settings: NewSettings("ua", ""),
		Requests: NewRequestLog(), Cache: NewResourceCache(0),
	}
	u, err := url.Parse(srv.URL + "/start")
	if err != nil {
		t.Fatal(err)
	}
	data, _, final, status, err := f.FetchRequest(publicLocalContext(t, "doc"), http.MethodGet, u, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK || string(data) != "landed" {
		t.Fatalf("status = %d body = %q", status, data)
	}
	if final == nil || final.Path != "/next" {
		t.Fatalf("final URL = %v", final)
	}
	if want := "scope=a%20https://b"; got != want {
		t.Fatalf("server saw query %q, want %q", got, want)
	}
}

func TestJSFetchEncodesSpaceInRedirectQuery(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/go" {
			w.Header().Set("Location", "/land?scope=a https://b")
			w.WriteHeader(http.StatusFound)
			return
		}
		got = r.URL.RawQuery
		_, _ = io.WriteString(w, "landed")
	}))
	defer srv.Close()
	f := testJSFetcher(t, nil)
	res, err := f.JSFetch(context.Background(), protocol.FetchRequest{
		URL: srv.URL + "/go", Method: "GET", Origin: srv.URL,
		Purpose: protocol.FetchFetch, Kind: "fetch", Credentials: true, PageLocal: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if res.Status != http.StatusOK || string(res.Body) != "landed" {
		t.Fatalf("status = %d body = %q", res.Status, res.Body)
	}
	if want := "scope=a%20https://b"; got != want {
		t.Fatalf("server saw query %q, want %q", got, want)
	}
}
