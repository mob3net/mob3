package host

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestUploadStreamsMultipart(t *testing.T) {
	var field, filename, fileBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse multipart: %v", err)
			return
		}
		field = r.FormValue("title")
		f, header, err := r.FormFile("file")
		if err != nil {
			t.Errorf("file part: %v", err)
			return
		}
		defer f.Close()
		filename = header.Filename
		data, _ := io.ReadAll(f)
		fileBody = string(data)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<html><body>uploaded</body></html>")
	}))
	defer srv.Close()

	s := NewSession()
	body := "streamed file body"
	if err := s.RegisterUpload("token-1", io.NopCloser(strings.NewReader(body)), int64(len(body))); err != nil {
		t.Fatal(err)
	}
	got, err := s.Upload(context.Background(), protocol.UploadRequest{
		URL: srv.URL, Method: http.MethodPost,
		Fields: []protocol.UploadField{{Name: "title", Value: "demo"}},
		Files: []protocol.UploadFile{{
			Field: "file", Name: "sample.bin", ContentType: "application/octet-stream",
			Token: "token-1", Size: int64(len(body)),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if field != "demo" || filename != "sample.bin" || fileBody != body {
		t.Fatalf("field=%q name=%q body=%q", field, filename, fileBody)
	}
	if got.Download || !strings.Contains(string(got.Data), "uploaded") {
		t.Fatalf("response = %+v", got)
	}
	if _, err := s.Upload(context.Background(), protocol.UploadRequest{
		URL: srv.URL, Method: http.MethodPost,
		Files: []protocol.UploadFile{{Field: "file", Token: "token-1"}},
	}); err == nil {
		t.Fatal("consumed upload token was reused")
	}
}

func TestReadUploadRange(t *testing.T) {
	dir := t.TempDir()
	path := dir + "/file"
	if err := os.WriteFile(path, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	s := NewSession()
	if err := s.RegisterUpload("token", f, 10); err != nil {
		t.Fatal(err)
	}
	got, err := s.ReadUpload("token", 2, 3)
	if err != nil || string(got) != "234" {
		t.Fatalf("range = %q %v", got, err)
	}
	again, err := s.ReadUpload("token", 7, 3)
	if err != nil || string(again) != "789" {
		t.Fatalf("second range = %q %v", again, err)
	}
	if _, err := s.ReadUpload("token", 9, 2); err == nil {
		t.Fatal("out-of-bounds range was accepted")
	}
}

func TestReleaseUploadClosesReader(t *testing.T) {
	closed := false
	s := NewSession()
	if err := s.RegisterUpload("token", closeFunc(func() error { closed = true; return nil }), 0); err != nil {
		t.Fatal(err)
	}
	if err := s.ReleaseUpload("token"); err != nil {
		t.Fatal(err)
	}
	if !closed {
		t.Fatal("reader was not closed")
	}
}

type closeFunc func() error

func (f closeFunc) Read([]byte) (int, error) { return 0, io.EOF }
func (f closeFunc) Close() error             { return f() }
