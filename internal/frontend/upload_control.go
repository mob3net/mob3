package frontend

// UploadFile is one app-registered local file. The token is opaque to the
// front end and engine; the app keeps the actual reader in the host.
type UploadFile struct {
	Token       string
	Name        string
	ContentType string
	Size        int64
}

// UploadEntry is one row in the upload file selector.
type UploadEntry struct {
	Name string
	Path string
	Dir  bool
	Size int64
}

// UploadControl is the app-owned file-selection boundary. The front end
// chooses a directory or file; the app opens and registers it.
type UploadControl interface {
	Enabled() bool
	HomeDir() string
	Directory() string
	List(path string) ([]UploadEntry, error)
	Select(path string) (UploadFile, error)
	Release(token string)
}
