package app

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"mime"
	"os"
	"path/filepath"
	"strings"

	"github.com/mob3net/mob3/v7/internal/fileaccess"
	"github.com/mob3net/mob3/v7/internal/frontend"
	"github.com/mob3net/mob3/v7/internal/host"
)

// uploadControl is the app-owned local-file selector for one interactive run.
// It opens a file through fileaccess and registers the reader with the host
// under an opaque token; only that token reaches the engine.
type uploadControl struct {
	access *fileaccess.Access
	host   *host.Session
	home   string
	dir    string
}

func newUploadControl(access *fileaccess.Access, hostSession *host.Session, initialDir string) *uploadControl {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}
	dir := filepath.Clean(initialDir)
	if initialDir == "" || !isDirectory(dir) {
		dir = home
	}
	return &uploadControl{access: access, host: hostSession, home: home, dir: dir}
}

func (u *uploadControl) Enabled() bool {
	return u != nil && u.access != nil && u.access.Enabled() && u.host != nil
}

func (u *uploadControl) HomeDir() string {
	if u == nil {
		return ""
	}
	return u.home
}

func (u *uploadControl) Directory() string {
	if u == nil {
		return ""
	}
	return u.dir
}

func (u *uploadControl) List(path string) ([]frontend.UploadEntry, error) {
	if !u.Enabled() {
		return nil, fileaccess.ErrDisabled
	}
	entries, err := u.access.List(path)
	if err != nil {
		return nil, err
	}
	out := make([]frontend.UploadEntry, len(entries))
	for i, entry := range entries {
		out[i] = frontend.UploadEntry{
			Name: entry.Name, Path: entry.Path, Dir: entry.Dir, Size: entry.Size,
		}
	}
	return out, nil
}

func (u *uploadControl) Select(path string) (frontend.UploadFile, error) {
	if !u.Enabled() {
		return frontend.UploadFile{}, fileaccess.ErrDisabled
	}
	f, err := u.access.Open(path)
	if err != nil {
		return frontend.UploadFile{}, err
	}
	token, err := uploadToken()
	if err != nil {
		_ = f.Close()
		return frontend.UploadFile{}, err
	}
	if err := u.host.RegisterUpload(token, f, f.Size); err != nil {
		_ = f.Close()
		return frontend.UploadFile{}, err
	}
	u.dir = filepath.Dir(path)
	contentType := mime.TypeByExtension(filepath.Ext(f.Name))
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	return frontend.UploadFile{
		Token: token, Name: f.Name, ContentType: contentType, Size: f.Size,
	}, nil
}

func (u *uploadControl) Release(token string) {
	if u == nil || u.host == nil || token == "" {
		return
	}
	_ = u.host.ReleaseUpload(token)
}

func uploadToken() (string, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	if len(raw) == 0 {
		return "", errors.New("empty upload token")
	}
	return hex.EncodeToString(raw[:]), nil
}

var _ frontend.UploadControl = (*uploadControl)(nil)
