package engine

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

type fileRequestSink struct {
	request *protocol.FileRequest
}

func (s *fileRequestSink) Send(ev protocol.Event) error {
	if v, ok := ev.Body.(protocol.FileRequest); ok {
		s.request = &v
	}
	return nil
}

func TestFileRequestAndSelection(t *testing.T) {
	doc := ParseHTML(`<form action="/upload" method="post"><input name="text"><input type="file" name="file" accept=".txt"><button>Send</button></form>`)
	u := mustParse(t, "https://example.com/page")
	b := newTestSession(80, 24)
	b.Page = &Page{URL: u, Base: u, Root: doc}
	b.URL = u
	b.Layout = BuildLayout(doc, nil, 80)
	sink := &fileRequestSink{}
	b.sessionOut = sink
	input := doc.FindAll(func(n *Node) bool { return IsFileInput(n) })[0]
	b.Forms.InputFocus = doc.FindFirst("input")
	b.Forms.ControlFocus = input
	b.requestFile(input)
	if b.Forms.InputFocus != nil || b.Forms.ControlFocus != nil {
		t.Fatal("file picker kept page focus")
	}
	if sink.request == nil || sink.request.ID != 1 || sink.request.Accept != ".txt" {
		t.Fatalf("file request = %+v", sink.request)
	}
	b.applyFileSelection(protocol.FileSelection{
		ID: sink.request.ID, Token: "token", Name: "notes.txt",
		ContentType: "text/plain", Size: 12,
	})
	if input.FileName != "notes.txt" || input.FileToken != "token" || input.FileSize != 12 {
		t.Fatalf("file input = %+v", input)
	}
	if got := FormLabel(input); got != "[ notes.txt ]" {
		t.Fatalf("label = %q", got)
	}
	if _, ok := b.uploadTokens["token"]; !ok {
		t.Fatal("upload token was not tracked")
	}
	b.releaseUploads()
	if input.FileToken != "token" {
		t.Fatal("release should not clear the node selection")
	}
}

func TestFormUploadRequest(t *testing.T) {
	doc := ParseHTML(`<form action="/upload" method="post">
		<input name="title" value="demo">
		<input type="file" name="file">
	</form>`)
	u := mustParse(t, "https://example.com/page")
	file := doc.FindAll(func(n *Node) bool { return IsFileInput(n) })[0]
	file.FileName = "sample.bin"
	file.FileType = "application/octet-stream"
	file.FileToken = "token"
	file.FileSize = 42
	form := doc.FindFirst("form")
	upload, ok := formUploadRequest(form, u, nil)
	if !ok || upload == nil {
		t.Fatal("multipart upload was not built")
	}
	if upload.URL != "https://example.com/upload" || upload.Method != protocol.MethodPost {
		t.Fatalf("request = %s %s", upload.Method, upload.URL)
	}
	var field, filePart bool
	for _, f := range upload.Fields {
		if f.Name == "title" && f.Value == "demo" {
			field = true
		}
	}
	for _, f := range upload.Files {
		if f.Field == "file" && f.Name == "sample.bin" && f.Token == "token" && f.Size == 42 {
			filePart = true
		}
	}
	if !field || !filePart {
		t.Fatalf("upload = %+v", upload)
	}
}
