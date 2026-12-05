package engine

import (
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

// requestFile starts one front-end file selection for a file input. The engine
// sends only an opaque request ID and the accept hint; the front end collects
// the path and the app registers a reader with the host.
func (b *Session) requestFile(n *Node) {
	if n == nil {
		return
	}
	if b.sessionOut == nil || b.loader == nil || b.loader.Host == nil {
		b.showUploadNotice()
		return
	}
	if _, ok := b.loader.Host.(protocol.UploadHost); !ok {
		b.showUploadNotice()
		return
	}
	// The picker is a front-end window: release page focus so the engine does
	// not keep KeysEngine set and make the picker close on the next state
	// update.
	b.clearInputFocus()
	b.clearControlFocus()
	b.fileSeq++
	b.pendingFileID = b.fileSeq
	b.pendingFile = n
	b.status = "Choose a file"
	if err := b.sessionOut.Send(protocol.Event{Body: protocol.FileRequest{
		ID: b.pendingFileID, Accept: n.Attr("accept"),
	}}); err != nil {
		b.pendingFileID = 0
		b.pendingFile = nil
		b.showUploadNotice()
	}
}

// applyFileSelection completes the pending picker. A zero token with no error
// means the user cancelled.
func (b *Session) applyFileSelection(v protocol.FileSelection) {
	if v.ID == 0 || v.ID != b.pendingFileID || b.pendingFile == nil {
		return
	}
	n := b.pendingFile
	b.pendingFileID = 0
	b.pendingFile = nil
	if v.Err != "" {
		b.showNotice("Upload", v.Err)
		b.status = "Upload: " + v.Err
		return
	}
	if strings.TrimSpace(v.Token) == "" {
		b.status = "File selection cancelled"
		return
	}
	b.releaseUploadToken(n.FileToken)
	n.FileName = v.Name
	n.FileType = v.ContentType
	n.FileToken = v.Token
	n.FileSize = v.Size
	if b.uploadTokens == nil {
		b.uploadTokens = make(map[string]struct{})
	}
	b.uploadTokens[v.Token] = struct{}{}
	b.status = "Selected " + v.Name
	if b.JS != nil {
		b.JS.FireNodeEvent(n, "input")
		b.JS.FireNodeEvent(n, "change")
	}
	b.rebuild()
}

// releaseUploadToken drops one app-registered reader. It is safe for tokens the
// host has already consumed.
func (b *Session) releaseUploadToken(token string) {
	if token == "" {
		return
	}
	if b.uploadTokens != nil {
		delete(b.uploadTokens, token)
	}
	if b.loader != nil && b.loader.Host != nil {
		if uh, ok := b.loader.Host.(protocol.UploadHost); ok {
			_ = uh.ReleaseUpload(token)
		}
	}
}

// releaseUploads drops every selected upload token, for a page change or form
// reset.
func (b *Session) releaseUploads() {
	for token := range b.uploadTokens {
		b.releaseUploadToken(token)
	}
	b.uploadTokens = nil
}

// releasePageUploads clears file selections on the outgoing page before
// releasing their readers, so a restored back/forward page cannot submit a
// consumed token.
func (b *Session) releasePageUploads() {
	if b.Page != nil && b.Page.Root != nil {
		b.Page.Root.FindAll(func(n *Node) bool {
			if IsFileInput(n) {
				b.clearFileInput(n)
			}
			return false
		})
	}
	b.pendingFileID = 0
	b.pendingFile = nil
	b.releaseUploads()
}

// clearFileInput removes one selected file and releases its reader.
func (b *Session) clearFileInput(n *Node) {
	if n == nil || n.FileToken == "" {
		return
	}
	b.releaseUploadToken(n.FileToken)
	n.FileName = ""
	n.FileType = ""
	n.FileToken = ""
	n.FileSize = 0
}
