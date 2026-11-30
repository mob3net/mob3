package profile

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLockDirExclusive(t *testing.T) {
	dir := t.TempDir()
	first, err := LockDir(dir)
	if err != nil {
		t.Fatalf("first lock: %v", err)
	}
	if _, err := LockDir(dir); !errors.Is(err, ErrLocked) {
		t.Fatalf("second lock: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	again, err := LockDir(dir)
	if err != nil {
		t.Fatalf("lock after close: %v", err)
	}
	if err := again.Close(); err != nil {
		t.Fatalf("close again: %v", err)
	}
	if err := first.Close(); err != nil {
		t.Fatalf("double close: %v", err)
	}
}

func TestLockFileMode(t *testing.T) {
	dir := t.TempDir()
	lock, err := LockDir(dir)
	if err != nil {
		t.Fatalf("lock: %v", err)
	}
	defer lock.Close()
	fi, err := os.Stat(filepath.Join(dir, "profile.lock"))
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := fi.Mode().Perm(); got != 0o600 {
		t.Fatalf("mode = %o, want 600", got)
	}
}
