package profile

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// Profile is one opened profile file. A protected profile starts locked: the
// payload is available only after Unlock. An unprotected profile is ready
// immediately.
type Profile struct {
	path    string
	kind    Kind
	payload *Payload
	key     []byte
	params  KDFParams

	// Set only while a protected profile is locked.
	cipher []byte
	nonce  []byte
	aad    []byte
}

// Load opens a profile without unlocking it. Protected files return a locked
// Profile; call Unlock before Payload or Save.
func Load(path string) (*Profile, error) {
	if err := checkExistingDir(filepath.Dir(path)); err != nil {
		return nil, err
	}
	if err := checkRegularFile(path); err != nil {
		return nil, err
	}
	data, err := readLimited(path)
	if err != nil {
		return nil, err
	}
	pf, err := parseFile(data)
	if err != nil {
		return nil, err
	}
	p := &Profile{path: path, kind: pf.kind, params: pf.params}
	if pf.kind == KindProtected {
		p.cipher, p.nonce, p.aad = pf.cipher, pf.nonce, pf.aad
		return p, nil
	}
	payload, err := decodePayload(pf.plain, DefaultSections())
	if err != nil {
		return nil, err
	}
	p.payload = payload
	return p, nil
}

// Create writes a new profile and returns it unlocked. A nil or empty password
// creates the unprotected variant.
func Create(path string, payload *Payload, password []byte) (*Profile, error) {
	if payload == nil {
		return nil, fmt.Errorf("%w: nil payload", ErrCorrupt)
	}
	p := &Profile{path: path, kind: KindUnprotected, payload: payload}
	if len(password) > 0 {
		if len(password) < MinPasswordLen {
			return nil, ErrWeakPassword
		}
		params, err := NewKDFParams(0)
		if err != nil {
			return nil, err
		}
		key, err := deriveKey(password, params.Salt[:], params.Iterations)
		if err != nil {
			return nil, err
		}
		p.kind = KindProtected
		p.key = key
		p.params = params
	}
	encoded, err := p.encode()
	if err != nil {
		return nil, err
	}
	if err := writeNew(path, encoded); err != nil {
		return nil, err
	}
	return p, nil
}

// Unlock decrypts a protected profile. It is a no-op for an unlocked or
// unprotected profile.
func (p *Profile) Unlock(password []byte) error {
	if p.payload != nil {
		return nil
	}
	if p.kind != KindProtected {
		return nil
	}
	key, err := deriveKey(password, p.params.Salt[:], p.params.Iterations)
	if err != nil {
		return err
	}
	plain, err := openPayload(p.cipher, key, p.nonce, p.aad)
	if err != nil {
		return err
	}
	payload, err := decodePayload(plain, DefaultSections())
	if err != nil {
		return err
	}
	p.key = key
	p.payload = payload
	p.cipher, p.nonce, p.aad = nil, nil, nil
	return nil
}

// Save rewrites the file atomically with the current payload.
func (p *Profile) Save() error {
	if p.payload == nil {
		return ErrUnlockRequired
	}
	encoded, err := p.encode()
	if err != nil {
		return err
	}
	return writeAtomic(p.path, encoded)
}

// SetPassword protects an unprotected profile or replaces the password of an
// unlocked protected one. current is required when a password is already set.
func (p *Profile) SetPassword(current, next []byte) error {
	if p.payload == nil {
		return ErrUnlockRequired
	}
	if len(next) < MinPasswordLen {
		return ErrWeakPassword
	}
	if p.kind == KindProtected {
		if err := p.checkPassword(current); err != nil {
			return err
		}
	}
	params, err := NewKDFParams(0)
	if err != nil {
		return err
	}
	key, err := deriveKey(next, params.Salt[:], params.Iterations)
	if err != nil {
		return err
	}
	plain, err := encodePayload(p.payload, DefaultSections())
	if err != nil {
		return err
	}
	encoded, err := encodeProtected(plain, key, params)
	if err != nil {
		return err
	}
	if err := writeAtomic(p.path, encoded); err != nil {
		return err
	}
	p.kind = KindProtected
	p.key = key
	p.params = params
	p.cipher, p.nonce, p.aad = nil, nil, nil
	return nil
}

// RemovePassword makes a protected profile unprotected. current must match.
// It is a no-op when no password is set.
func (p *Profile) RemovePassword(current []byte) error {
	if p.payload == nil {
		return ErrUnlockRequired
	}
	if p.kind != KindProtected {
		return nil
	}
	if err := p.checkPassword(current); err != nil {
		return err
	}
	plain, err := encodePayload(p.payload, DefaultSections())
	if err != nil {
		return err
	}
	encoded, err := encodeUnprotected(plain)
	if err != nil {
		return err
	}
	if err := writeAtomic(p.path, encoded); err != nil {
		return err
	}
	p.kind = KindUnprotected
	p.key = nil
	p.params = KDFParams{}
	return nil
}

// Kind reports the outer variant.
func (p *Profile) Kind() Kind { return p.kind }

// Path is the file this profile was loaded from or created at.
func (p *Profile) Path() string { return p.path }

// Payload returns the decoded sections, or nil while a protected profile is
// locked.
func (p *Profile) Payload() *Payload { return p.payload }

// Ignored lists sections written by a newer build and preserved verbatim.
func (p *Profile) Ignored() []string {
	if p.payload == nil || len(p.payload.Ignored) == 0 {
		return nil
	}
	return append([]string(nil), p.payload.Ignored...)
}

func (p *Profile) checkPassword(password []byte) error {
	if p.key == nil {
		return ErrUnlockRequired
	}
	key, err := deriveKey(password, p.params.Salt[:], p.params.Iterations)
	if err != nil {
		return err
	}
	if !keysEqual(key, p.key) {
		return ErrWrongPassword
	}
	return nil
}

func (p *Profile) encode() ([]byte, error) {
	plain, err := encodePayload(p.payload, DefaultSections())
	if err != nil {
		return nil, err
	}
	if p.kind == KindProtected {
		if p.key == nil {
			return nil, ErrUnlockRequired
		}
		return encodeProtected(plain, p.key, p.params)
	}
	return encodeUnprotected(plain)
}

func checkExistingDir(dir string) error {
	fi, err := os.Lstat(dir)
	if err != nil {
		return fmt.Errorf("profile: directory: %w", err)
	}
	return checkDir(dir, fi)
}

func checkRegularFile(path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return fmt.Errorf("profile: %w", err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("%w: %s is a symbolic link", ErrUnsafePath, path)
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("%w: %s is not a regular file", ErrUnsafePath, path)
	}
	return nil
}

func readLimited(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("profile: open: %w", err)
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("profile: stat: %w", err)
	}
	if fi.Size() > MaxFileBytes {
		return nil, ErrTooLarge
	}
	data, err := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
	if err != nil {
		return nil, fmt.Errorf("profile: read: %w", err)
	}
	if len(data) > MaxFileBytes {
		return nil, ErrTooLarge
	}
	return data, nil
}

// ensureDir creates the profile directory with 0700 when absent and refuses an
// unsafe existing one.
func ensureDir(dir string) error {
	fi, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return fmt.Errorf("profile: create directory: %w", err)
		}
		fi, err = os.Lstat(dir)
	}
	if err != nil {
		return fmt.Errorf("profile: directory: %w", err)
	}
	return checkDir(dir, fi)
}

// writeNew creates the file without replacing an existing one.
func writeNew(path string, data []byte) error {
	if err := ensureDir(filepath.Dir(path)); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return ErrExists
	}
	if err != nil {
		return fmt.Errorf("profile: create: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(path)
		return fmt.Errorf("profile: write: %w", err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		os.Remove(path)
		return fmt.Errorf("profile: sync: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(path)
		return fmt.Errorf("profile: close: %w", err)
	}
	return nil
}

// writeAtomic replaces path through a temporary file in the same directory.
func writeAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := ensureDir(dir); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".profile-*.tmp")
	if err != nil {
		return fmt.Errorf("profile: temporary file: %w", err)
	}
	name := tmp.Name()
	failed := true
	defer func() {
		if failed {
			tmp.Close()
			os.Remove(name)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return fmt.Errorf("profile: write: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		return fmt.Errorf("profile: sync: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("profile: close: %w", err)
	}
	if err := os.Rename(name, path); err != nil {
		return fmt.Errorf("profile: replace: %w", err)
	}
	failed = false
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		d.Close()
	}
	return nil
}
