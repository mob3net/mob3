package host

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func TestStreamResponseReportsTotalBeforeCopy(t *testing.T) {
	body := "hello"
	f := &Fetcher{
		Client: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode:    http.StatusOK,
				Header:        http.Header{"Content-Type": {"application/octet-stream"}},
				Body:          io.NopCloser(strings.NewReader(body)),
				ContentLength: int64(len(body)),
				Request:       r,
			}, nil
		})},
		Settings: NewSettings("ua", ""),
	}
	u, _ := url.Parse("https://public.example/file")
	var out bytes.Buffer
	reported := int64(-2)
	status, _, _, total, err := f.StreamResponse(context.Background(), http.MethodGet, u, &out, func(total int64) {
		reported = total
	})
	if err != nil || status != http.StatusOK {
		t.Fatalf("StreamResponse = %d %v", status, err)
	}
	if reported != int64(len(body)) || total != int64(len(body)) {
		t.Fatalf("reported total = %d/%d, want %d", reported, total, len(body))
	}
	if out.String() != body {
		t.Fatalf("body = %q, want %q", out.String(), body)
	}
}
