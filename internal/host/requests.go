package host

import (
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// maxRequestLogURL bounds the URL stored for one request record. The request
// list is a display aid, so a page cannot retain unbounded URL strings.
const maxRequestLogURL = 2 << 10

// Response headers are detail data, not a browsing input. Keep one record from
// retaining an unbounded header set or multi-megabyte values.
const (
	maxRequestLogHeaders     = 32
	maxRequestLogHeaderValue = 2 << 10
	maxRequestLogHeaderBytes = 8 << 10
)

// RequestResult is the completion data recorded for one request.
type RequestResult struct {
	Status      int
	Size        int
	Elapsed     time.Duration
	Err         error
	FinalURL    string
	ContentType string
	Headers     []protocol.Header
}

// logURL returns a bounded, rune-safe form of a request URL.
func logURL(raw string) string {
	if len(raw) <= maxRequestLogURL {
		return raw
	}
	cut := maxRequestLogURL - len("…")
	for cut > 0 && !utf8.RuneStart(raw[cut]) {
		cut--
	}
	return raw[:cut] + "…"
}

// Record is one network request shown in the console request pane.
type Record = protocol.RequestRecord

// RequestLog is the in-memory request list for one page generation.
type RequestLog struct {
	mu      sync.Mutex
	gen     int
	next    int
	records []Record
}

// SetRecords replaces the log, for tests and debug views.
func (l *RequestLog) SetRecords(r []Record) {
	l.mu.Lock()
	l.records = r
	l.mu.Unlock()
}

// beginPage clears the request list and starts a new page generation.
func (l *RequestLog) BeginPage() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.gen++
	l.records = nil
	return l.gen
}

func (l *RequestLog) CurrentPageGeneration() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.gen
}

func (l *RequestLog) Start(gen int, method, rawURL, kind string) (int, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if gen != l.gen {
		return 0, false
	}
	l.next++
	id := l.next
	l.records = append(l.records, Record{
		ID: id, Gen: gen, Method: method, URL: logURL(rawURL), Kind: kind,
	})
	if len(l.records) > 512 {
		l.records = append([]Record(nil), l.records[len(l.records)-512:]...)
	}
	return id, true
}

func (l *RequestLog) RecordCacheHit(gen int, method, rawURL, kind string, size int) {
	l.RecordCacheHitResult(gen, method, rawURL, kind, size, "", "")
}

func (l *RequestLog) RecordCacheHitResult(gen int, method, rawURL, kind string, size int, finalURL, contentType string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if gen != l.gen {
		return
	}
	l.next++
	l.records = append(l.records, Record{
		ID: l.next, Gen: gen, Method: method, URL: logURL(rawURL), Kind: kind,
		Status: 200, Size: size, Done: true, Cached: true,
		FinalURL: finalURL, ContentType: contentType,
	})
	if len(l.records) > 512 {
		l.records = append([]Record(nil), l.records[len(l.records)-512:]...)
	}
}

func (l *RequestLog) Finish(id, gen int, status, size int, elapsed time.Duration, err error) {
	l.FinishResult(id, gen, RequestResult{
		Status: status, Size: size, Elapsed: elapsed, Err: err,
	})
}

func (l *RequestLog) FinishResult(id, gen int, r RequestResult) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if gen != l.gen {
		return
	}
	for i := range l.records {
		if l.records[i].ID == id {
			l.records[i].Status = r.Status
			l.records[i].Size = r.Size
			l.records[i].Elapsed = r.Elapsed
			l.records[i].FinalURL = r.FinalURL
			l.records[i].ContentType = r.ContentType
			l.records[i].Headers = append([]protocol.Header(nil), r.Headers...)
			l.records[i].Done = true
			if r.Err != nil {
				l.records[i].Err = r.Err.Error()
			}
			return
		}
	}
}

func (l *RequestLog) Snapshot() []Record {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]Record, len(l.records))
	copy(out, l.records)
	for i := range out {
		out[i].Headers = append([]protocol.Header(nil), out[i].Headers...)
	}
	return out
}

// logResponseHeaders copies the response headers kept for request details,
// including Set-Cookie. The request log is a privileged diagnostic surface, not
// page script; protocol.FetchResponse filtering still keeps these headers away
// from fetch/XHR. Treat detail output as capable of containing credentials.
func logResponseHeaders(h http.Header) []protocol.Header {
	out := make([]protocol.Header, 0, len(h))
	total := 0
	for name, values := range h {
		for _, value := range values {
			if len(out) >= maxRequestLogHeaders {
				return out
			}
			if len(value) > maxRequestLogHeaderValue {
				value = strings.ToValidUTF8(value[:maxRequestLogHeaderValue], "…")
			}
			size := len(name) + len(value)
			if total+size > maxRequestLogHeaderBytes {
				return out
			}
			out = append(out, protocol.Header{Name: name, Value: value})
			total += size
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Value < out[j].Value
	})
	return out
}

func (l *RequestLog) Count() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.records)
}

// NewRequestLog creates an empty request log.
func NewRequestLog() *RequestLog { return &RequestLog{} }
