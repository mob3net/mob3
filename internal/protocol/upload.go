package protocol

import "context"

// UploadField is one text field in a multipart upload.
type UploadField struct {
	Name  string
	Value string
}

// UploadFile is one streamed file part. Token names a reader registered with
// the host by the app-owned file layer; the engine never sees a filesystem
// path and never carries the bytes.
type UploadFile struct {
	Field       string
	Name        string
	ContentType string
	Token       string
	Size        int64
}

// UploadRequest describes one multipart form submission. Text fields are
// bounded by the host; file parts stream from their registered readers.
type UploadRequest struct {
	URL    string
	Method string
	Fields []UploadField
	Files  []UploadFile
}

// UploadHost is the optional host port for streaming multipart uploads and
// reading selected file ranges. The engine type-asserts it so hosts without
// file transfer can omit uploads.
type UploadHost interface {
	Upload(ctx context.Context, req UploadRequest) (HostFetch, error)
	ReadUpload(token string, offset, length int64) ([]byte, error)
	ReleaseUpload(token string) error
}

var _ UploadHost = (*RemoteHost)(nil)
