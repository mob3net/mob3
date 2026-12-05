package frontend

// UploadFile is one app-registered local file. The token is opaque to the
// front end and engine; the app keeps the actual reader in the host.
type UploadFile struct {
	Token       string
	Name        string
	ContentType string
	Size        int64
}

// UploadControl is the app-owned file-selection boundary. The front end
// collects the exact path; the app opens and registers it.
type UploadControl interface {
	Enabled() bool
	Select(path string) (UploadFile, error)
	Release(token string)
}
