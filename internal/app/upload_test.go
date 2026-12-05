package app

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mob3net/mob3/v7/internal/fileaccess"
	"github.com/mob3net/mob3/v7/internal/host"
)

func TestUploadControlRegistersFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	u := newUploadControl(fileaccess.New(fileaccess.Config{Enabled: true}), host.NewSession(), "")
	got, err := u.Select(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Token == "" || got.Name != "notes.txt" || got.Size != 5 {
		t.Fatalf("upload = %+v", got)
	}
	if got.ContentType == "" {
		t.Fatal("content type is empty")
	}
	if u.Directory() != dir {
		t.Fatalf("directory = %q, want %q", u.Directory(), dir)
	}
	u.Release(got.Token)
}

func TestUploadControlDisabled(t *testing.T) {
	u := newUploadControl(fileaccess.New(fileaccess.Config{}), host.NewSession(), "")
	if u.Enabled() {
		t.Fatal("disabled upload control reports enabled")
	}
	if _, err := u.Select("/tmp/file"); err == nil {
		t.Fatal("disabled upload control opened a file")
	}
}
