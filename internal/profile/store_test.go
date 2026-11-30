package profile

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fastKDF(t *testing.T) {
	t.Helper()
	old := kdfTarget
	kdfTarget = time.Millisecond
	t.Cleanup(func() { kdfTarget = old })
}

func testPayload(t *testing.T) *Payload {
	t.Helper()
	p := NewPayload()
	if err := p.Set("settings", 1, map[string]any{"dark": true}); err != nil {
		t.Fatalf("set: %v", err)
	}
	return p
}

func TestCreateLoadUnprotected(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	created, err := Create(path, testPayload(t), nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.Kind() != KindUnprotected {
		t.Fatalf("kind = %v", created.Kind())
	}
	assertMode(t, path, 0o600)

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Kind() != KindUnprotected || loaded.Payload() == nil {
		t.Fatal("expected an unprotected, unlocked profile")
	}
	if !loaded.Payload().Has("settings") {
		t.Fatal("settings section missing")
	}

	if err := loaded.Payload().Set("history", 1, []string{"https://example.com/a"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := loaded.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if !again.Payload().Has("history") {
		t.Fatal("saved section missing after reload")
	}
}

func TestCreateLoadProtected(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	if _, err := Create(path, testPayload(t), []byte("abcd")); err != nil {
		t.Fatalf("create: %v", err)
	}
	assertMode(t, path, 0o600)

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if loaded.Kind() != KindProtected {
		t.Fatalf("kind = %v", loaded.Kind())
	}
	if loaded.Payload() != nil {
		t.Fatal("protected profile should start locked")
	}
	if err := loaded.Save(); !errors.Is(err, ErrUnlockRequired) {
		t.Fatalf("save while locked: %v", err)
	}
	if err := loaded.Unlock([]byte("wrong")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong password: %v", err)
	}
	if err := loaded.Unlock([]byte("abcd")); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if !loaded.Payload().Has("settings") {
		t.Fatal("settings section missing")
	}

	if err := loaded.Payload().Set("history", 1, []string{"https://example.com/b"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := loaded.Save(); err != nil {
		t.Fatalf("save: %v", err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if err := again.Unlock([]byte("abcd")); err != nil {
		t.Fatalf("unlock reload: %v", err)
	}
	if !again.Payload().Has("history") {
		t.Fatal("saved section missing after reload")
	}
}

func TestCreateRefusesExisting(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	if _, err := Create(path, testPayload(t), nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := Create(path, testPayload(t), nil); !errors.Is(err, ErrExists) {
		t.Fatalf("second create: %v", err)
	}
}

func TestCreateRejectsWeakPassword(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	if _, err := Create(path, testPayload(t), []byte("abc")); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("create: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("weak-password create left a file")
	}
}

func TestSetAndRemovePassword(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	p, err := Create(path, testPayload(t), nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if err := p.SetPassword(nil, []byte("abc")); !errors.Is(err, ErrWeakPassword) {
		t.Fatalf("weak set: %v", err)
	}
	if err := p.SetPassword(nil, []byte("abcd")); err != nil {
		t.Fatalf("set password: %v", err)
	}
	if p.Kind() != KindProtected {
		t.Fatal("kind did not change")
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if err := loaded.Unlock([]byte("abcd")); err != nil {
		t.Fatalf("unlock: %v", err)
	}
	if err := loaded.SetPassword([]byte("nope"), []byte("efgh")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong current: %v", err)
	}
	if err := loaded.SetPassword([]byte("abcd"), []byte("efgh")); err != nil {
		t.Fatalf("change password: %v", err)
	}

	changed, err := Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	if err := changed.Unlock([]byte("abcd")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("old password still works: %v", err)
	}
	if err := changed.Unlock([]byte("efgh")); err != nil {
		t.Fatalf("new password: %v", err)
	}
	if err := changed.RemovePassword([]byte("nope")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong current on remove: %v", err)
	}
	if err := changed.RemovePassword([]byte("efgh")); err != nil {
		t.Fatalf("remove password: %v", err)
	}
	if changed.Kind() != KindUnprotected {
		t.Fatal("kind did not change back")
	}

	plain, err := Load(path)
	if err != nil {
		t.Fatalf("reload plain: %v", err)
	}
	if plain.Kind() != KindUnprotected || plain.Payload() == nil {
		t.Fatal("profile is not unprotected after removal")
	}
}

func TestLoadRefusesSymlink(t *testing.T) {
	fastKDF(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "profile.bin")
	if _, err := Create(path, testPayload(t), nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	link := filepath.Join(dir, "link.bin")
	if err := os.Symlink(path, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}
	if _, err := Load(link); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("load: %v", err)
	}
}

func TestCreateRefusesWorldWritableDir(t *testing.T) {
	fastKDF(t)
	dir := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	if _, err := Create(filepath.Join(dir, "profile.bin"), testPayload(t), nil); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("create: %v", err)
	}
}

func TestLoadRefusesWorldWritableDir(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	if _, err := Create(path, testPayload(t), nil); err != nil {
		t.Fatalf("create: %v", err)
	}
	dir := filepath.Join(t.TempDir(), "open")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.Chmod(dir, 0o777); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	moved := filepath.Join(dir, "profile.bin")
	if err := os.Rename(path, moved); err != nil {
		t.Fatalf("rename: %v", err)
	}
	if _, err := Load(moved); !errors.Is(err, ErrUnsafePath) {
		t.Fatalf("load: %v", err)
	}
}

func TestFailedSaveLeavesOriginal(t *testing.T) {
	fastKDF(t)
	path := filepath.Join(t.TempDir(), "profile.bin")
	p, err := Create(path, testPayload(t), nil)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	p.Payload().Sections["settings"] = Section{Version: 1, Data: json.RawMessage("{")}
	if err := p.Save(); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("save: %v", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("failed save changed the file")
	}
	// The original is still loadable.
	if _, err := Load(path); err != nil {
		t.Fatalf("reload: %v", err)
	}
}

func assertMode(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if got := fi.Mode().Perm(); got != want {
		t.Fatalf("mode = %o, want %o", got, want)
	}
}
