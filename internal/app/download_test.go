package app

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/mob3net/mob3/v7/internal/fileaccess"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
)

func waitDownload(t *testing.T, m *downloadManager, id uint64) frontend.DownloadStatus {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case <-deadline:
			t.Fatal("download did not finish")
		case <-m.Updates():
			for _, s := range m.Snapshot() {
				if s.ID == id && s.State != "active" {
					return s
				}
			}
		}
	}
}

func TestDownloadManagerSavesFile(t *testing.T) {
	payload := bytes.Repeat([]byte("download-data"), 1024)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		_, _ = w.Write(payload)
	}))
	defer srv.Close()
	dir := t.TempDir()
	m := newDownloadManager(host.NewSession(), fileaccess.New(fileaccess.Config{Enabled: true}), dir)
	defer m.Close()
	dest := filepath.Join(dir, "saved.bin")
	id, err := m.Start(frontend.DownloadRequest{URL: srv.URL + "/file", Name: "saved.bin"})
	if err != nil {
		t.Fatal(err)
	}
	status := waitDownload(t, m, id)
	if status.State != "done" || status.Error != "" {
		t.Fatalf("status = %+v", status)
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("saved %d bytes, want %d", len(got), len(payload))
	}
}

func TestDownloadManagerRejectsExistingFile(t *testing.T) {
	dir := t.TempDir()
	dest := filepath.Join(dir, "saved.bin")
	if err := os.WriteFile(dest, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := newDownloadManager(host.NewSession(), fileaccess.New(fileaccess.Config{Enabled: true}), dir)
	defer m.Close()
	id, err := m.Start(frontend.DownloadRequest{URL: "https://example.com/saved.bin", Name: "saved.bin"})
	if !errors.Is(err, fileaccess.ErrOverwrite) {
		t.Fatalf("Start error = %v, want overwrite refusal", err)
	}
	if id != 0 || len(m.Snapshot()) != 0 {
		t.Fatalf("download started despite existing file: id=%d items=%+v", id, m.Snapshot())
	}
	got, err := os.ReadFile(dest)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Fatalf("existing file changed to %q", got)
	}
}

func TestDownloadManagerDirectory(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "Downloads")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatal(err)
	}
	m := newDownloadManager(host.NewSession(), fileaccess.New(fileaccess.Config{Enabled: true}), root)
	if got := m.Directory(); got != root {
		t.Fatalf("directory = %q", got)
	}
	dirs, err := m.ListDirs(root)
	if err != nil || len(dirs) != 1 || dirs[0] != child {
		t.Fatalf("dirs = %+v, %v", dirs, err)
	}
	if err := m.SetDirectory(child); err != nil {
		t.Fatal(err)
	}
	if got := m.Directory(); got != child {
		t.Fatalf("changed directory = %q", got)
	}
	if err := m.SetDirectory(filepath.Join(root, "missing")); err == nil {
		t.Fatal("missing directory was accepted")
	}
}

func TestDownloadManagerCancel(t *testing.T) {
	started := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.WriteHeader(http.StatusOK)
		close(started)
		_, _ = io.CopyN(w, neverEnding{}, 1<<20)
	}))
	defer srv.Close()
	dir := t.TempDir()
	m := newDownloadManager(host.NewSession(), fileaccess.New(fileaccess.Config{Enabled: true}), dir)
	defer m.Close()
	dest := filepath.Join(dir, "cancelled.bin")
	id, err := m.Start(frontend.DownloadRequest{URL: srv.URL + "/file", Name: "cancelled.bin"})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	m.Cancel(id)
	status := waitDownload(t, m, id)
	if status.State != "cancelled" {
		t.Fatalf("status = %+v", status)
	}
	if _, err := os.Stat(dest); !os.IsNotExist(err) {
		t.Fatalf("destination exists after cancel: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if entry.Name() != "" && entry.Name()[0] == '.' {
			t.Fatalf("temporary file remains: %s", entry.Name())
		}
	}
}

type neverEnding struct{}

func (neverEnding) Read(p []byte) (int, error) {
	for i := range p {
		p[i] = 'x'
	}
	return len(p), nil
}
