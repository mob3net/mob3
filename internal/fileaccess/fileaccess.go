// Package fileaccess is the app-owned boundary for explicit local file reads
// and streaming downloads. It performs no directory enumeration, globbing or
// implicit path probing.
package fileaccess

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

// Errors returned by the file-access layer.
var (
	ErrDisabled   = errors.New("file access is disabled")
	ErrNotRegular = errors.New("not a regular file")
	ErrTooLarge   = errors.New("file exceeds the size limit")
	ErrOverwrite  = errors.New("destination already exists")
	ErrInvalid    = errors.New("invalid file path or name")
)

// Config controls one file-access boundary.
type Config struct {
	Enabled bool
}

// Access is one process-wide file-access policy. All local file operations
// must go through it.
type Access struct {
	enabled bool
}

// New creates a file-access boundary.
func New(cfg Config) *Access {
	return &Access{enabled: cfg.Enabled}
}

// Enabled reports whether local file operations are allowed.
func (a *Access) Enabled() bool {
	return a != nil && a.enabled
}

// SanitizeName turns a user-entered download name into one safe file name. It
// never returns an empty name or a path separator.
func SanitizeName(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Map(func(r rune) rune {
		switch {
		case r == '/' || r == '\\':
			return '_'
		case r < 32 || r == 127:
			return -1
		default:
			return r
		}
	}, name)
	name = strings.Trim(name, " .")
	if name == "" || name == "." || name == ".." {
		return "download"
	}
	if len(name) > 200 {
		name = strings.ToValidUTF8(name[:200], "…")
	}
	return name
}

// ListDirs returns the immediate subdirectories of one explicit directory,
// sorted by path. It never recurses and caps the result.
func (a *Access) ListDirs(path string) ([]string, error) {
	if !a.Enabled() {
		return nil, ErrDisabled
	}
	if strings.TrimSpace(path) == "" || strings.ContainsRune(path, 0) {
		return nil, ErrInvalid
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, ErrNotRegular
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		out = append(out, filepath.Join(path, entry.Name()))
		if len(out) >= 2000 {
			break
		}
	}
	sort.Strings(out)
	return out, nil
}

// Entry is one file or directory in an explicit directory listing.
type Entry struct {
	Name string
	Path string
	Dir  bool
	Size int64
}

// List returns the files and directories inside one explicit directory,
// directories first and then names in sorted order. It never recurses and caps
// the result. Special files are skipped.
func (a *Access) List(path string) ([]Entry, error) {
	if !a.Enabled() {
		return nil, ErrDisabled
	}
	if strings.TrimSpace(path) == "" || strings.ContainsRune(path, 0) {
		return nil, ErrInvalid
	}
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, ErrNotRegular
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			continue
		}
		out = append(out, Entry{
			Name: entry.Name(), Path: filepath.Join(path, entry.Name()),
			Dir: info.IsDir(), Size: info.Size(),
		})
		if len(out) >= 2000 {
			break
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return out[i].Name < out[j].Name
	})
	return out, nil
}

// Read opens one explicit regular-file path and returns at most max bytes.
// max must be positive. Directories, devices, FIFOs and other non-regular
// files are rejected after opening so the check matches the opened object.
func (a *Access) Read(path string, max int64) ([]byte, error) {
	if !a.Enabled() {
		return nil, ErrDisabled
	}
	if strings.TrimSpace(path) == "" || strings.ContainsRune(path, 0) {
		return nil, ErrInvalid
	}
	if max <= 0 {
		return nil, errors.New("read limit must be positive")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, ErrNotRegular
	}
	if info.Size() > max {
		return nil, ErrTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(f, max))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) == max {
		var extra [1]byte
		n, readErr := f.Read(extra[:])
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return nil, readErr
		}
		if n > 0 {
			return nil, ErrTooLarge
		}
	}
	return data, nil
}

// File is one explicitly opened regular file for streaming reads. The caller
// owns it and must Close it.
type File struct {
	file *os.File
	Name string
	Size int64
}

// Open opens one explicit regular-file path for streaming. Unlike Read it has
// no size cap; the caller decides how much to consume. Directories, devices,
// FIFOs and other non-regular files are rejected after opening so the check
// matches the opened object.
func (a *Access) Open(path string) (*File, error) {
	if !a.Enabled() {
		return nil, ErrDisabled
	}
	if strings.TrimSpace(path) == "" || strings.ContainsRune(path, 0) {
		return nil, ErrInvalid
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		f.Close()
		return nil, ErrNotRegular
	}
	return &File{file: f, Name: filepath.Base(path), Size: info.Size()}, nil
}

// Read streams from the opened file.
func (f *File) Read(p []byte) (int, error) {
	if f == nil || f.file == nil {
		return 0, errors.New("file is closed")
	}
	return f.file.Read(p)
}

// Seek changes the read position for range reads.
func (f *File) Seek(offset int64, whence int) (int64, error) {
	if f == nil || f.file == nil {
		return 0, errors.New("file is closed")
	}
	return f.file.Seek(offset, whence)
}

// Close releases the opened file.
func (f *File) Close() error {
	if f == nil || f.file == nil {
		return nil
	}
	err := f.file.Close()
	f.file = nil
	return err
}

// CreateTemp creates a temporary file in dir for a download that will be
// committed as name. The temporary file is created with 0666 before umask, so
// the final file keeps normal user/umask permissions.
func (a *Access) CreateTemp(dir, name string) (*TempFile, error) {
	if !a.Enabled() {
		return nil, ErrDisabled
	}
	if strings.TrimSpace(dir) == "" || strings.ContainsRune(dir, 0) {
		return nil, ErrInvalid
	}
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name ||
		strings.ContainsRune(name, 0) {
		return nil, ErrInvalid
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, ErrNotRegular
	}
	for attempts := 0; attempts < 10; attempts++ {
		var raw [8]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return nil, err
		}
		tempPath := filepath.Join(dir, ".mob3-part-"+hex.EncodeToString(raw[:]))
		f, err := os.OpenFile(tempPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return &TempFile{
			access:    a,
			file:      f,
			tempPath:  tempPath,
			finalPath: filepath.Join(dir, name),
		}, nil
	}
	return nil, errors.New("could not create a temporary file")
}

// TempFile is one streaming download destination. It writes to a temporary
// file in the same directory and renames it into place only on Commit.
type TempFile struct {
	mu        sync.Mutex
	access    *Access
	file      *os.File
	tempPath  string
	finalPath string
	done      bool
}

// FinalPath returns the destination path selected when the temporary file was
// created.
func (t *TempFile) FinalPath() string {
	if t == nil {
		return ""
	}
	return t.finalPath
}

// Write streams data to the temporary file. Downloads have no size cap; disk
// errors and cancellation are the stopping conditions.
func (t *TempFile) Write(p []byte) (int, error) {
	if t == nil {
		return 0, errors.New("temporary file is closed")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done || t.file == nil {
		return 0, errors.New("temporary file is closed")
	}
	return t.file.Write(p)
}

// Commit flushes and closes the temporary file and moves it to its final path.
// Commit(false) refuses to replace an existing destination. A failed commit
// always removes the temporary file.
func (t *TempFile) Commit(overwrite bool) error {
	if t == nil {
		return errors.New("temporary file is closed")
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done || t.file == nil {
		return errors.New("temporary file is closed")
	}
	if t.access != nil && !t.access.Enabled() {
		t.cleanupLocked()
		t.done = true
		return ErrDisabled
	}
	if err := t.file.Sync(); err != nil {
		t.cleanupLocked()
		t.done = true
		return err
	}
	if err := t.file.Close(); err != nil {
		t.file = nil
		t.cleanupLocked()
		t.done = true
		return err
	}
	t.file = nil
	if !overwrite {
		if _, err := os.Lstat(t.finalPath); err == nil {
			t.cleanupLocked()
			t.done = true
			return ErrOverwrite
		} else if !errors.Is(err, fs.ErrNotExist) {
			t.cleanupLocked()
			t.done = true
			return err
		}
	}
	if err := os.Rename(t.tempPath, t.finalPath); err != nil {
		t.cleanupLocked()
		t.done = true
		return err
	}
	t.tempPath = ""
	t.done = true
	return nil
}

// Abort closes the temporary file and removes it. It is safe to call more than
// once and after Commit.
func (t *TempFile) Abort() {
	if t == nil {
		return
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.done {
		return
	}
	t.cleanupLocked()
	t.done = true
}

func (t *TempFile) cleanupLocked() {
	if t.file != nil {
		_ = t.file.Close()
		t.file = nil
	}
	if t.tempPath != "" {
		_ = os.Remove(t.tempPath)
		t.tempPath = ""
	}
}
