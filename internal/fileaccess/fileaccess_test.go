package fileaccess

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, dir, name, data string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte(data), 0o666); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestOpenStreamsRegularFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "upload.bin")
	payload := bytes.Repeat([]byte("upload"), 4096)
	if err := os.WriteFile(path, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	a := New(Config{Enabled: true})
	f, err := a.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if f.Name != "upload.bin" || f.Size != int64(len(payload)) {
		t.Fatalf("file metadata = %q %d", f.Name, f.Size)
	}
	got, err := io.ReadAll(f)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("streamed %d bytes, want %d", len(got), len(payload))
	}
	if _, err := a.Open(dir); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("directory error = %v", err)
	}
	if _, err := New(Config{}).Open(path); !errors.Is(err, ErrDisabled) {
		t.Fatalf("disabled error = %v", err)
	}
}

func TestListReturnsDirsThenFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := New(Config{Enabled: true}).List(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 3 || !entries[0].Dir || entries[0].Name != "sub" {
		t.Fatalf("entries = %+v", entries)
	}
	if entries[1].Name != "a.txt" || entries[2].Name != "b.txt" {
		t.Fatalf("file order = %+v", entries)
	}
}

func TestReadRegularFileAndLimit(t *testing.T) {
	dir := t.TempDir()
	path := writeTestFile(t, dir, "input.txt", "hello")
	a := New(Config{Enabled: true})

	got, err := a.Read(path, 5)
	if err != nil || string(got) != "hello" {
		t.Fatalf("read = %q, %v", got, err)
	}
	if _, err := a.Read(path, 4); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("short limit error = %v", err)
	}
	if _, err := a.Read(path, 0); err == nil {
		t.Fatal("zero limit was accepted")
	}
	if _, err := a.Read("", 10); !errors.Is(err, ErrInvalid) {
		t.Fatalf("empty path error = %v", err)
	}
	if _, err := a.Read(filepath.Join(dir, "missing"), 10); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing error = %v", err)
	}
}

func TestReadRejectsDirectoriesAndSymlinkedDirectories(t *testing.T) {
	dir := t.TempDir()
	a := New(Config{Enabled: true})
	if _, err := a.Read(dir, 1024); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("directory error = %v", err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(dir, link); err == nil {
		if _, err := a.Read(link, 1024); !errors.Is(err, ErrNotRegular) {
			t.Fatalf("symlinked directory error = %v", err)
		}
	}
}

func TestSanitizeNameAndListDirs(t *testing.T) {
	cases := map[string]string{
		"":             "download",
		"..":           "download",
		"a/b":          "a_b",
		"a\\b":         "a_b",
		"  report.pdf": "report.pdf",
		"name\x00":     "name",
	}
	for in, want := range cases {
		if got := SanitizeName(in); got != want {
			t.Errorf("SanitizeName(%q) = %q, want %q", in, got, want)
		}
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeTestFile(t, dir, "file.txt", "x")
	a := New(Config{Enabled: true})
	dirs, err := a.ListDirs(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(dirs) != 2 || filepath.Base(dirs[0]) != "alpha" || filepath.Base(dirs[1]) != "beta" {
		t.Fatalf("dirs = %+v", dirs)
	}
	if _, err := a.ListDirs(filepath.Join(dir, "file.txt")); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("file as dir error = %v", err)
	}
}

func TestDisabledAccessDoesNotTouchFilesystem(t *testing.T) {
	a := New(Config{})
	if _, err := a.Read("definitely-missing", 10); !errors.Is(err, ErrDisabled) {
		t.Fatalf("read error = %v", err)
	}
	if _, err := a.CreateTemp("definitely-missing", "file"); !errors.Is(err, ErrDisabled) {
		t.Fatalf("create error = %v", err)
	}
}

func TestTempFileCommitAndPermissions(t *testing.T) {
	dir := t.TempDir()
	a := New(Config{Enabled: true})
	tf, err := a.CreateTemp(dir, "download.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tf.Write([]byte("payload")); err != nil {
		t.Fatal(err)
	}
	if got := tf.FinalPath(); got != filepath.Join(dir, "download.bin") {
		t.Fatalf("final path = %q", got)
	}
	if err := tf.Commit(false); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "download.bin"))
	if err != nil || string(got) != "payload" {
		t.Fatalf("committed file = %q, %v", got, err)
	}
	info, err := os.Stat(filepath.Join(dir, "download.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o600 != 0o600 {
		t.Fatalf("permissions = %v", info.Mode().Perm())
	}
	if _, err := tf.Write([]byte("late")); err == nil {
		t.Fatal("write after commit was accepted")
	}
	assertNoTempFiles(t, dir)
}

func TestTempFileCommitRefusesOverwrite(t *testing.T) {
	dir := t.TempDir()
	final := writeTestFile(t, dir, "download.bin", "old")
	a := New(Config{Enabled: true})
	tf, err := a.CreateTemp(dir, "download.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tf.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := tf.Commit(false); !errors.Is(err, ErrOverwrite) {
		t.Fatalf("commit error = %v", err)
	}
	got, _ := os.ReadFile(final)
	if string(got) != "old" {
		t.Fatalf("destination changed: %q", got)
	}
	assertNoTempFiles(t, dir)
}

func TestTempFileCommitOverwrite(t *testing.T) {
	dir := t.TempDir()
	final := writeTestFile(t, dir, "download.bin", "old")
	a := New(Config{Enabled: true})
	tf, err := a.CreateTemp(dir, "download.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tf.Write([]byte("new")); err != nil {
		t.Fatal(err)
	}
	if err := tf.Commit(true); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(final)
	if string(got) != "new" {
		t.Fatalf("destination = %q", got)
	}
	assertNoTempFiles(t, dir)
}

func TestTempFileAbort(t *testing.T) {
	dir := t.TempDir()
	a := New(Config{Enabled: true})
	tf, err := a.CreateTemp(dir, "download.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tf.Write([]byte("partial")); err != nil {
		t.Fatal(err)
	}
	tf.Abort()
	tf.Abort()
	if _, err := os.Stat(filepath.Join(dir, "download.bin")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("final file exists: %v", err)
	}
	if _, err := tf.Write([]byte("late")); err == nil {
		t.Fatal("write after abort was accepted")
	}
	assertNoTempFiles(t, dir)
}

func TestCreateTempValidation(t *testing.T) {
	dir := t.TempDir()
	a := New(Config{Enabled: true})
	for _, name := range []string{"", ".", "..", "a/b"} {
		if _, err := a.CreateTemp(dir, name); !errors.Is(err, ErrInvalid) {
			t.Fatalf("name %q error = %v", name, err)
		}
	}
	if _, err := a.CreateTemp(filepath.Join(dir, "missing"), "file"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing dir error = %v", err)
	}
	file := writeTestFile(t, dir, "plain", "x")
	if _, err := a.CreateTemp(file, "file"); !errors.Is(err, ErrNotRegular) {
		t.Fatalf("file as dir error = %v", err)
	}
}

func TestTempFileCommitFailureCleansUp(t *testing.T) {
	dir := t.TempDir()
	a := New(Config{Enabled: true})
	tf, err := a.CreateTemp(dir, "download.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tf.Write([]byte("payload")); err != nil {
		t.Fatal(err)
	}
	// Point the destination at a path whose parent is a file so the rename
	// fails and cleanup must remove the temporary file.
	blocked := writeTestFile(t, dir, "blocked", "x")
	tf.finalPath = filepath.Join(blocked, "download.bin")
	if err := tf.Commit(false); err == nil {
		t.Fatal("commit unexpectedly succeeded")
	}
	assertNoTempFiles(t, dir)
}

func assertNoTempFiles(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".mob3-part-") {
			t.Fatalf("temporary file remains: %s", entry.Name())
		}
	}
}
