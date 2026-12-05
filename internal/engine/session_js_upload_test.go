package engine

import (
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestFileInputFilesAndChangeEvent(t *testing.T) {
	page := newJSPage(`<html><body><input id="pick" type="file"></body></html>`, `
		const input = document.getElementById("pick");
		input.addEventListener("change", () => { window.__changed = input.files.length; });
		const files = input.files;
		window.__len = files.length;
		const file = files[0];
		window.__name = file.name;
		window.__size = file.size;
		window.__type = file.type;
		const slice = file.slice(2, 5);
		window.__slice = slice.size;
		window.__spread = [...files].length;
	`)
	input := page.Root.FindFirst("input")
	input.FileName = "sample.bin"
	input.FileType = "application/octet-stream"
	input.FileSize = 10
	input.FileToken = "token"
	b := newTestSession(40, 10)
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	defer b.stopJS()
	vm := b.JS.VM()
	if got := vm.Get("__len").ToInteger(); got != 1 {
		t.Fatalf("file list length = %d", got)
	}
	if got := vm.Get("__name").String(); got != "sample.bin" {
		t.Fatalf("file name = %q", got)
	}
	if got := vm.Get("__size").ToInteger(); got != 10 {
		t.Fatalf("file size = %d", got)
	}
	if got := vm.Get("__type").String(); got != "application/octet-stream" {
		t.Fatalf("file type = %q", got)
	}
	if got := vm.Get("__slice").ToInteger(); got != 3 {
		t.Fatalf("slice size = %d", got)
	}
	if got := vm.Get("__spread").ToInteger(); got != 1 {
		t.Fatalf("spread count = %d", got)
	}

	// A completed picker clears the old file and fires change with the new one.
	b.pendingFileID = 2
	b.pendingFile = input
	b.applyFileSelection(protocol.FileSelection{
		ID: 2, Token: "token2", Name: "next.txt", ContentType: "text/plain", Size: 4,
	})
	if got := vm.Get("__changed").ToInteger(); got != 1 {
		t.Fatalf("change event length = %d", got)
	}
}

func TestFileInputValueClearsSelection(t *testing.T) {
	page := newJSPage(`<html><body><input id="pick" type="file"></body></html>`, `
		const input = document.getElementById("pick");
		window.__before = input.files.length;
		input.value = "";
		window.__after = input.files.length;
	`)
	input := page.Root.FindFirst("input")
	input.FileName = "sample.bin"
	input.FileToken = "token"
	input.FileSize = 10
	b := newTestSession(40, 10)
	b.Page = page
	b.URL = page.URL
	b.startJS(page)
	defer b.stopJS()
	if got := b.JS.VM().Get("__before").ToInteger(); got != 1 {
		t.Fatalf("before = %d", got)
	}
	if got := b.JS.VM().Get("__after").ToInteger(); got != 0 {
		t.Fatalf("after = %d", got)
	}
}
