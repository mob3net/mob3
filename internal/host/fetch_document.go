package host

import (
	"bytes"
	"mime"
	"net/url"
	"strings"
	"unicode/utf8"
)

// documentSniffBytes is the prefix read when a response type cannot decide
// whether the body is a document. It is deliberately small: enough for a PDF
// header or an HTML doctype, not a body buffer.
const documentSniffBytes = 1024

// fetchInfo carries the document classification out of the fetch path.
type fetchInfo struct {
	download     bool
	downloadName string
}

// classifyDocumentHeaders maps the response headers to a body decision. sniff
// reports that the type is ambiguous and the caller must read a small prefix
// before deciding.
func classifyDocumentHeaders(contentType, disposition string) (download bool, name string, sniff bool) {
	attachment, name := dispositionName(disposition)
	if attachment {
		return true, name, false
	}
	mediaType := documentMediaType(contentType)
	switch mediaType {
	case "", "application/octet-stream", "binary/octet-stream":
		return false, name, true
	case "text/html", "application/xhtml+xml", "text/plain", "application/pdf":
		return false, name, false
	default:
		if strings.HasSuffix(mediaType, "+html") {
			return false, name, false
		}
		return true, name, false
	}
}

// documentMediaType is the lowercased type/subtype of a Content-Type header.
// An unparsable header is ambiguous, so the caller sniffs a prefix.
func documentMediaType(contentType string) string {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil {
		return ""
	}
	return strings.ToLower(mediaType)
}

// dispositionName reports the Content-Disposition filename for both inline and
// attachment responses. The name is useful either way: an inline PDF served
// from a fixed endpoint still carries its real file name. A malformed
// attachment header still counts as a download, without a name.
func dispositionName(header string) (attachment bool, name string) {
	header = strings.TrimSpace(header)
	if header == "" {
		return false, ""
	}
	kind, params, err := mime.ParseMediaType(header)
	if err != nil {
		return strings.HasPrefix(strings.ToLower(header), "attachment"), ""
	}
	return strings.EqualFold(kind, "attachment"), params["filename"]
}

// documentPrefix reports whether an ambiguous response body starts like a
// document. An empty content type additionally accepts text-like bytes so a
// server that omits the header keeps rendering as before.
func documentPrefix(prefix []byte, emptyType bool) bool {
	trimmed := bytes.TrimSpace(bytes.TrimPrefix(prefix, []byte{0xef, 0xbb, 0xbf}))
	if bytes.HasPrefix(trimmed, []byte("%PDF-")) {
		return true
	}
	lower := bytes.ToLower(trimmed)
	for _, start := range [][]byte{
		[]byte("<!doctype html"), []byte("<html"), []byte("<head"),
		[]byte("<body"), []byte("<!--"), []byte("<?xml"),
	} {
		if bytes.HasPrefix(lower, start) {
			return true
		}
	}
	if !emptyType {
		return false
	}
	return len(prefix) > 0 && bytes.IndexByte(prefix, 0) < 0 && utf8.Valid(prefix)
}

// downloadNameFromURL derives the fallback file name for a response the host
// classified as a download without a Content-Disposition filename.
func downloadNameFromURL(u *url.URL) string {
	if u == nil {
		return ""
	}
	name := u.Path
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	if unescaped, err := url.PathUnescape(name); err == nil {
		name = unescaped
	}
	return name
}
