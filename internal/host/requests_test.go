package host

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestRequestLogLifecycleAndGenerations(t *testing.T) {
	l := NewRequestLog()
	gen := l.BeginPage()
	if gen != 1 || l.CurrentPageGeneration() != 1 {
		t.Fatalf("generation = %d current=%d", gen, l.CurrentPageGeneration())
	}
	id, ok := l.Start(gen, "GET", "https://example.test/a", "doc")
	if !ok || id != 1 {
		t.Fatalf("start = %d %v", id, ok)
	}
	l.Finish(id, gen, 200, 42, 5*time.Millisecond, nil)
	recs := l.Snapshot()
	if len(recs) != 1 || !recs[0].Done || recs[0].Status != 200 || recs[0].Size != 42 {
		t.Fatalf("records = %+v", recs)
	}

	if _, ok := l.Start(gen+1, "GET", "https://example.test/old", "css"); ok {
		t.Fatal("stale generation was accepted")
	}
	l.RecordCacheHit(gen, "GET", "https://example.test/c.css", "css", 10)
	if l.Count() != 2 {
		t.Fatalf("count = %d", l.Count())
	}
	recs = l.Snapshot()
	if !recs[1].Cached || recs[1].Status != 200 || recs[1].Size != 10 {
		t.Fatalf("cache-hit record = %+v", recs[1])
	}

	id, _ = l.Start(gen, "GET", "https://example.test/b", "img")
	l.Finish(id, gen, 500, 0, time.Second, errors.New("boom"))
	recs = l.Snapshot()
	if recs[2].Err != "boom" || !recs[2].Done {
		t.Fatalf("failed record = %+v", recs[2])
	}
	l.Finish(id, gen+1, 200, 99, 0, nil)
	if l.Snapshot()[2].Status != 500 {
		t.Fatal("stale finish changed the record")
	}

	next := l.BeginPage()
	if next != 2 || l.Count() != 0 {
		t.Fatalf("new page gen=%d count=%d", next, l.Count())
	}
}

func TestRequestLogFinishResult(t *testing.T) {
	l := NewRequestLog()
	gen := l.BeginPage()
	id, _ := l.Start(gen, "GET", "https://example.test/a", "doc")
	l.FinishResult(id, gen, RequestResult{
		Status: 200, Size: 12, Elapsed: 3 * time.Millisecond,
		FinalURL: "https://example.test/b", ContentType: "text/html",
		Headers: []protocol.Header{{Name: "X-Test", Value: "1"}},
	})
	recs := l.Snapshot()
	if len(recs) != 1 {
		t.Fatalf("records = %+v", recs)
	}
	r := recs[0]
	if r.FinalURL != "https://example.test/b" || r.ContentType != "text/html" || r.Elapsed != 3*time.Millisecond {
		t.Fatalf("record = %+v", r)
	}
	if len(r.Headers) != 1 || r.Headers[0].Name != "X-Test" {
		t.Fatalf("headers = %+v", r.Headers)
	}
	r.Headers[0].Value = "mutated"
	if got := l.Snapshot()[0].Headers[0].Value; got != "1" {
		t.Fatalf("snapshot shared headers: %q", got)
	}
}

func TestLogResponseHeadersIncludesCookiesAndBounds(t *testing.T) {
	h := http.Header{
		"Content-Type": {"text/html; charset=utf-8"},
		"Set-Cookie":   {"sid=secret"},
		"X-Large":      {strings.Repeat("a", maxRequestLogHeaderValue+50)},
	}
	got := logResponseHeaders(h)
	var cookie, large bool
	for _, header := range got {
		switch header.Name {
		case "Set-Cookie":
			cookie = header.Value == "sid=secret"
		case "X-Large":
			large = true
			if len(header.Value) > maxRequestLogHeaderValue {
				t.Fatalf("header value = %d bytes", len(header.Value))
			}
		}
	}
	if !cookie {
		t.Fatalf("Set-Cookie missing from details: %+v", got)
	}
	if !large {
		t.Fatalf("headers = %+v", got)
	}
}

func TestRequestLogTruncatesLongURLs(t *testing.T) {
	l := NewRequestLog()
	gen := l.BeginPage()
	long := "https://example.test/" + strings.Repeat("a", maxRequestLogURL+100)
	id, _ := l.Start(gen, "GET", long, "img")
	l.Finish(id, gen, 200, 1, 0, nil)
	got := l.Snapshot()[0].URL
	if len(got) > maxRequestLogURL || !strings.HasSuffix(got, "…") {
		t.Fatalf("logged URL = %d bytes, want at most %d with a marker", len(got), maxRequestLogURL)
	}
	l.RecordCacheHit(gen, "GET", long, "css", 1)
	got = l.Snapshot()[1].URL
	if len(got) > maxRequestLogURL {
		t.Fatalf("cache-hit URL = %d bytes", len(got))
	}
}

func TestRequestLogCapsAndCopies(t *testing.T) {
	l := NewRequestLog()
	gen := l.BeginPage()
	for i := 0; i < 515; i++ {
		if _, ok := l.Start(gen, "GET", "https://example.test/x", "img"); !ok {
			t.Fatal("start rejected")
		}
	}
	recs := l.Snapshot()
	if len(recs) != 512 || recs[0].ID != 4 {
		t.Fatalf("capped log = %d records, first ID %d", len(recs), recs[0].ID)
	}
	recs[0].URL = "mutated"
	if l.Snapshot()[0].URL == "mutated" {
		t.Fatal("Snapshot shared its slice with the log")
	}

	l.SetRecords([]Record{{ID: 9, URL: "x"}})
	if got := l.Snapshot(); len(got) != 1 || got[0].ID != 9 {
		t.Fatalf("SetRecords = %+v", got)
	}
}
