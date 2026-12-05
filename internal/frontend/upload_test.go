package frontend

import (
	"errors"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

type fakeUploadControl struct {
	entries  []UploadEntry
	file     UploadFile
	err      error
	released string
	dir      string
}

func (f *fakeUploadControl) Enabled() bool     { return true }
func (f *fakeUploadControl) HomeDir() string   { return "/home/user" }
func (f *fakeUploadControl) Directory() string { return f.dir }
func (f *fakeUploadControl) List(string) ([]UploadEntry, error) {
	return f.entries, nil
}
func (f *fakeUploadControl) Select(string) (UploadFile, error) {
	return f.file, f.err
}
func (f *fakeUploadControl) Release(token string) { f.released = token }

func TestFileRequestOpensPickerAndSendsSelection(t *testing.T) {
	rec := &recordSession{}
	uploads := &fakeUploadControl{
		entries: []UploadEntry{{Name: "notes.txt", Path: "/home/user/notes.txt", Size: 12}},
		file: UploadFile{
			Token: "token", Name: "notes.txt", ContentType: "text/plain", Size: 12,
		},
	}
	tab := &Tab{Session: rec, Actions: TabActions{Uploads: uploads}}
	tab.State.Page = protocol.State{FrontendChrome: true, Width: 80, Height: 24, HeaderRows: 2}
	if _, err := tab.applyEvent(protocol.Event{Body: protocol.FileRequest{ID: 4, Accept: ".txt"}}); err != nil {
		t.Fatal(err)
	}
	if !tab.uploadOverlay.isOpen() || tab.uploadOverlay.path != "/home/user" {
		t.Fatal("file picker did not start at home")
	}
	var opened, closed bool
	for _, cmd := range rec.cmds {
		if a, ok := cmd.Body.(protocol.App); ok && a.Action == protocol.AppFrontendOverlay {
			if a.Arg == 1 {
				opened = true
			}
			if a.Arg == 0 {
				closed = true
			}
		}
	}
	if !opened {
		t.Fatal("file picker did not tell the engine it covers the page")
	}
	tab.handleShellKey("enter")
	closed = false
	for _, cmd := range rec.cmds {
		if a, ok := cmd.Body.(protocol.App); ok && a.Action == protocol.AppFrontendOverlay && a.Arg == 0 {
			closed = true
		}
	}
	if !closed {
		t.Fatal("file picker did not clear the frontend overlay")
	}
	var got *protocol.FileSelection
	for _, cmd := range rec.cmds {
		if v, ok := cmd.Body.(protocol.FileSelection); ok {
			got = &v
		}
	}
	if got == nil || got.ID != 4 || got.Token != "token" || got.Name != "notes.txt" || got.Size != 12 {
		t.Fatalf("file selection = %+v", got)
	}
}

func TestFilePickerKeepsSelectionError(t *testing.T) {
	rec := &recordSession{}
	uploads := &fakeUploadControl{
		entries: []UploadEntry{{Name: "missing.txt", Path: "/home/user/missing.txt"}},
		err:     errors.New("missing"),
	}
	tab := &Tab{Session: rec, Actions: TabActions{Uploads: uploads}}
	tab.State.Page = protocol.State{FrontendChrome: true, Width: 80, Height: 24, HeaderRows: 2}
	tab.applyEvent(protocol.Event{Body: protocol.FileRequest{ID: 5}})
	tab.handleShellKey("enter")
	if !tab.uploadOverlay.isOpen() {
		t.Fatal("picker closed on a read error")
	}
	if tab.uploadOverlay.status != "missing" {
		t.Fatalf("picker status = %q", tab.uploadOverlay.status)
	}
}

func TestFileRequestDisabledSendsError(t *testing.T) {
	rec := &recordSession{}
	tab := &Tab{Session: rec}
	tab.State.Page = protocol.State{FrontendChrome: true, Width: 80, Height: 24, HeaderRows: 2}
	tab.applyEvent(protocol.Event{Body: protocol.FileRequest{ID: 6}})
	if tab.uploadOverlay.isOpen() {
		t.Fatal("picker opened without an upload control")
	}
	var got *protocol.FileSelection
	for _, cmd := range rec.cmds {
		if v, ok := cmd.Body.(protocol.FileSelection); ok {
			got = &v
		}
	}
	if got == nil || got.ID != 6 || got.Err == "" {
		t.Fatalf("disabled selection = %+v", got)
	}
}
