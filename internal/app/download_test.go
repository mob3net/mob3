package app

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
	id, err := m.Start(frontend.DownloadRequest{URL: srv.URL + "/file", Name: "saved.bin", Initiator: srv.URL + "/page", PageLocal: true})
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

func TestDownloadManagerBlocksLocalFromPublicPage(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("blocked download reached the server")
	}))
	defer srv.Close()
	dir := t.TempDir()
	m := newDownloadManager(host.NewSession(), fileaccess.New(fileaccess.Config{Enabled: true}), dir)
	defer m.Close()
	for _, tc := range []struct {
		name, initiator string
	}{
		{name: "public", initiator: "https://public.example/page"},
		{name: "missing"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id, err := m.Start(frontend.DownloadRequest{
				URL: srv.URL + "/file", Name: tc.name + ".bin",
				Initiator: tc.initiator,
			})
			if err != nil {
				t.Fatal(err)
			}
			status := waitDownload(t, m, id)
			if status.State != "failed" || !strings.Contains(status.Error, "local-network") {
				t.Fatalf("status = %+v, want blocked local network", status)
			}
			if _, err := os.Stat(filepath.Join(dir, tc.name+".bin")); !os.IsNotExist(err) {
				t.Fatalf("blocked download wrote a file: %v", err)
			}
		})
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
	id, err := m.Start(frontend.DownloadRequest{URL: "https://example.com/saved.bin", Name: "saved.bin", Initiator: "https://example.com/page"})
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
	id, err := m.Start(frontend.DownloadRequest{URL: srv.URL + "/file", Name: "cancelled.bin", Initiator: srv.URL + "/page", PageLocal: true})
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

func TestDownloadManagerReportsTotalBeforeFinish(t *testing.T) {
	const total = 1024
	started := make(chan struct{})
	release := make(chan struct{}, 1)
	defer func() {
		select {
		case release <- struct{}{}:
		default:
		}
	}()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", "1024")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(bytes.Repeat([]byte("x"), 128))
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		close(started)
		<-release
		_, _ = w.Write(bytes.Repeat([]byte("x"), total-128))
	}))
	defer srv.Close()
	dir := t.TempDir()
	m := newDownloadManager(host.NewSession(), fileaccess.New(fileaccess.Config{Enabled: true}), dir)
	defer m.Close()
	id, err := m.Start(frontend.DownloadRequest{URL: srv.URL + "/file", Name: "progress.bin", Initiator: srv.URL + "/page", PageLocal: true})
	if err != nil {
		t.Fatal(err)
	}
	<-started
	deadline := time.After(2 * time.Second)
	for {
		for _, status := range m.Snapshot() {
			if status.ID == id && status.Total == total {
				release <- struct{}{}
				if got := waitDownload(t, m, id); got.State != "done" {
					t.Fatalf("status = %+v", got)
				}
				return
			}
		}
		select {
		case <-deadline:
			t.Fatal("download total was not reported before completion")
		case <-m.Updates():
		}
	}
}

func TestDownloadSnapshotNewestFirst(t *testing.T) {
	m := &downloadManager{}
	for i := 1; i <= 25; i++ {
		m.jobs = append(m.jobs, &downloadJob{status: frontend.DownloadStatus{ID: uint64(i), State: "done"}})
	}
	m.jobs = append(m.jobs,
		&downloadJob{status: frontend.DownloadStatus{ID: 26, State: "active"}},
		&downloadJob{status: frontend.DownloadStatus{ID: 27, State: "active"}},
	)
	got := m.Snapshot()
	if len(got) != downloadHistoryCount+2 {
		t.Fatalf("snapshot length = %d, want %d", len(got), downloadHistoryCount+2)
	}
	if got[0].ID != 27 || got[1].ID != 26 {
		t.Fatalf("active order = %d, %d; want 27, 26", got[0].ID, got[1].ID)
	}
	if got[2].ID != 25 {
		t.Fatalf("newest terminal = %d, want 25", got[2].ID)
	}
	if last := got[len(got)-1].ID; last != 6 {
		t.Fatalf("oldest kept terminal = %d, want 6", last)
	}
}
