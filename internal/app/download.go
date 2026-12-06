package app

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/mob3net/mob3/v7/internal/fileaccess"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

const (
	downloadHistoryCount = 20
	progressInterval     = 100 * time.Millisecond
	progressBytes        = 64 << 10
)

type downloadJob struct {
	status    frontend.DownloadStatus
	cancel    context.CancelFunc
	tf        *fileaccess.TempFile
	lastBytes int64
	lastAt    time.Time
}

// downloadManager owns the process-wide download jobs. It streams through the
// host session and writes through the app-owned file boundary.
type downloadManager struct {
	mu      sync.Mutex
	host    *host.Session
	access  *fileaccess.Access
	home    string
	dir     string
	nextID  uint64
	jobs    []*downloadJob
	updates chan struct{}
	wg      sync.WaitGroup
}

func newDownloadManager(h *host.Session, access *fileaccess.Access, initialDir string) *downloadManager {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	dir := filepath.Clean(initialDir)
	if initialDir == "" || !isDirectory(dir) {
		dir = home
	}
	return &downloadManager{
		host: h, access: access, home: home, dir: dir,
		updates: make(chan struct{}, 1),
	}
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// Enabled reports whether local download writes are available.
func (m *downloadManager) Enabled() bool {
	return m != nil && m.access != nil && m.access.Enabled()
}

// Directory returns the current download directory.
func (m *downloadManager) Directory() string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dir
}

// HomeDir returns the directory the selector starts from.
func (m *downloadManager) HomeDir() string {
	if m == nil {
		return ""
	}
	return m.home
}

// SetDirectory validates and stores the download directory. It is saved with
// the profile on exit when one is active.
func (m *downloadManager) SetDirectory(path string) error {
	if m == nil || m.access == nil || !m.access.Enabled() {
		return fileaccess.ErrDisabled
	}
	path = filepath.Clean(path)
	if !isDirectory(path) {
		return errors.New("not a directory: " + path)
	}
	m.mu.Lock()
	m.dir = path
	m.mu.Unlock()
	return nil
}

// ListDirs lists immediate subdirectories for the directory selector.
func (m *downloadManager) ListDirs(path string) ([]string, error) {
	if m == nil || m.access == nil {
		return nil, fileaccess.ErrDisabled
	}
	return m.access.ListDirs(path)
}

// Updates reports a change in the active set or a bounded progress sample.
func (m *downloadManager) Updates() <-chan struct{} {
	if m == nil {
		return nil
	}
	return m.updates
}

// requestContext applies the initiating page's network policy to one download.
// An unknown initiator fails closed so a missing or malformed source cannot
// turn a public-page download into an unguarded local request.
func requestContext(req frontend.DownloadRequest) context.Context {
	ctx := context.Background()
	initiator, err := url.Parse(req.Initiator)
	if err != nil || initiator.Scheme == "" {
		initiator = &url.URL{Scheme: "https", Host: "invalid"}
		req.PageLocal = false
	}
	return protocol.WithRequestPage(ctx, initiator, req.PageLocal)
}

// Start validates the destination, creates its temporary file, and begins the
// stream. The returned ID identifies the job in Snapshot and Cancel.
func (m *downloadManager) Start(req frontend.DownloadRequest) (uint64, error) {
	if m == nil || m.access == nil || !m.access.Enabled() {
		return 0, fileaccess.ErrDisabled
	}
	if m.host == nil {
		return 0, errors.New("downloads are unavailable")
	}
	u, err := url.Parse(req.URL)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return 0, errors.New("download URL must be http or https")
	}
	name := fileaccess.SanitizeName(req.Name)
	m.mu.Lock()
	dir := m.dir
	m.mu.Unlock()
	if dir == "" {
		return 0, errors.New("download directory is unavailable")
	}
	destination := filepath.Join(dir, name)
	if _, err := os.Lstat(destination); err == nil {
		return 0, fileaccess.ErrOverwrite
	} else if !errors.Is(err, os.ErrNotExist) {
		return 0, err
	}
	tf, err := m.access.CreateTemp(dir, name)
	if err != nil {
		return 0, err
	}
	ctx, cancel := context.WithCancel(requestContext(req))
	m.mu.Lock()
	m.nextID++
	job := &downloadJob{
		status: frontend.DownloadStatus{
			ID: m.nextID, Name: name, URL: req.URL, Source: req.Initiator,
			Destination: destination, State: "active", Total: -1,
		},
		cancel: cancel, tf: tf,
	}
	m.jobs = append(m.jobs, job)
	id := job.status.ID
	m.mu.Unlock()
	m.signal()
	m.wg.Add(1)
	go m.run(ctx, job, u)
	return id, nil
}

func (m *downloadManager) run(ctx context.Context, job *downloadJob, u *url.URL) {
	defer m.wg.Done()
	status, _, _, total, err := m.host.StreamDownload(ctx, u, downloadWriter{m: m, job: job}, func(total int64) {
		if total < 0 {
			return
		}
		m.mu.Lock()
		job.status.Total = total
		m.mu.Unlock()
		m.signal()
	})
	m.mu.Lock()
	if total >= 0 {
		job.status.Total = total
	}
	m.mu.Unlock()
	if err != nil {
		job.tf.Abort()
	} else if status < 200 || status >= 400 {
		job.tf.Abort()
		err = fmt.Errorf("HTTP %d", status)
	} else {
		err = job.tf.Commit(false)
	}
	m.mu.Lock()
	job.cancel = nil
	switch {
	case err == nil:
		job.status.State = "done"
	case errors.Is(err, context.Canceled):
		job.status.State = "cancelled"
	default:
		job.status.State = "failed"
		job.status.Error = err.Error()
	}
	m.trimHistoryLocked()
	m.mu.Unlock()
	m.signal()
}

type downloadWriter struct {
	m   *downloadManager
	job *downloadJob
}

func (w downloadWriter) Write(p []byte) (int, error) {
	n, err := w.job.tf.Write(p)
	if n > 0 {
		w.m.progress(w.job, int64(n))
	}
	return n, err
}

func (m *downloadManager) progress(job *downloadJob, n int64) {
	m.mu.Lock()
	if job.status.State != "active" {
		m.mu.Unlock()
		return
	}
	job.status.Received += n
	now := time.Now()
	if job.status.Received-job.lastBytes >= progressBytes || now.Sub(job.lastAt) >= progressInterval {
		job.lastBytes = job.status.Received
		job.lastAt = now
		m.mu.Unlock()
		m.signal()
		return
	}
	m.mu.Unlock()
}

// Cancel stops one active download. The streaming goroutine removes its
// temporary file and records the cancelled state.
func (m *downloadManager) Cancel(id uint64) {
	if m == nil {
		return
	}
	m.mu.Lock()
	for _, job := range m.jobs {
		if job.status.ID == id && job.cancel != nil {
			job.cancel()
			break
		}
	}
	m.mu.Unlock()
}

// Snapshot returns active downloads first, newest first, then the newest 20
// finished jobs in reverse order.
func (m *downloadManager) Snapshot() []frontend.DownloadStatus {
	if m == nil {
		return nil
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]frontend.DownloadStatus, 0, len(m.jobs))
	for i := len(m.jobs) - 1; i >= 0; i-- {
		if m.jobs[i].status.State == "active" {
			out = append(out, m.jobs[i].status)
		}
	}
	terminal := 0
	for i := len(m.jobs) - 1; i >= 0 && terminal < downloadHistoryCount; i-- {
		if m.jobs[i].status.State == "active" {
			continue
		}
		out = append(out, m.jobs[i].status)
		terminal++
	}
	return out
}

func (m *downloadManager) trimHistoryLocked() {
	terminal := 0
	for _, job := range m.jobs {
		if job.status.State != "active" {
			terminal++
		}
	}
	excess := terminal - downloadHistoryCount
	if excess <= 0 {
		return
	}
	kept := m.jobs[:0]
	for _, job := range m.jobs {
		if job.status.State != "active" && excess > 0 {
			excess--
			continue
		}
		kept = append(kept, job)
	}
	m.jobs = kept
}

// Close cancels active downloads and waits for their temporary files to be
// removed. It is called once when the interactive session ends.
func (m *downloadManager) Close() {
	if m == nil {
		return
	}
	m.mu.Lock()
	for _, job := range m.jobs {
		if job.cancel != nil {
			job.cancel()
		}
	}
	m.mu.Unlock()
	m.wg.Wait()
}

func (m *downloadManager) signal() {
	select {
	case m.updates <- struct{}{}:
	default:
	}
}

// Ensure the manager satisfies the front-end contract.
var _ frontend.DownloadControl = (*downloadManager)(nil)
