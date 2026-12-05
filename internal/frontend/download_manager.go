package frontend

// DownloadRequest is one user-approved download. Destination is the explicit
// full path chosen in the prompt; the app owns all file I/O and network work.
type DownloadRequest struct {
	URL     string
	Name    string
	Command string
}

// DownloadStatus is one row shown by the download manager. State is active,
// done, failed or cancelled. Total is negative when the server gave no length.
type DownloadStatus struct {
	ID          uint64
	Name        string
	URL         string
	Destination string
	State       string
	Received    int64
	Total       int64
	Error       string
}

// DownloadControl is the app-owned download surface. The front end never
// fetches, writes or prompts for a path itself beyond collecting the text.
type DownloadControl interface {
	Enabled() bool
	Directory() string
	HomeDir() string
	SetDirectory(string) error
	ListDirs(string) ([]string, error)
	Start(DownloadRequest) (uint64, error)
	Cancel(uint64)
	Snapshot() []DownloadStatus
	Updates() <-chan struct{}
}
