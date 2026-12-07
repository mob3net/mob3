package frontend

import (
	"io"
	"testing"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

func TestBookmarkLogEditsAndOrders(t *testing.T) {
	log := newBookmarkLog()
	if index, added := log.Add(Bookmark{URL: "https://example.test/a", Title: "A"}); index != 0 || !added {
		t.Fatalf("add A = %d/%v", index, added)
	}
	if index, added := log.Add(Bookmark{URL: "https://example.test/a", Title: "A2"}); index != 0 || added {
		t.Fatalf("duplicate add = %d/%v", index, added)
	}
	if got := log.Entries()[0].Title; got != "A2" {
		t.Fatalf("duplicate title = %q", got)
	}
	if index, added := log.Add(Bookmark{URL: "https://example.test/b", Title: "B"}); index != 1 || !added {
		t.Fatalf("add B = %d/%v", index, added)
	}
	if got := log.Move(0, 1); got != 1 {
		t.Fatalf("move index = %d", got)
	}
	entries := log.Entries()
	if entries[0].URL != "https://example.test/b" || entries[1].URL != "https://example.test/a" {
		t.Fatalf("order after move = %+v", entries)
	}
	if log.Update(1, Bookmark{URL: "https://example.test/b", Title: "dup"}) {
		t.Fatal("duplicate URL update was accepted")
	}
	if !log.Update(1, Bookmark{URL: "https://example.test/c", Title: "C"}) {
		t.Fatal("valid update was rejected")
	}
	if next, ok := log.Delete(0); !ok || next != 0 || len(log.Entries()) != 1 {
		t.Fatalf("delete = %d/%v entries=%+v", next, ok, log.Entries())
	}
}

func TestBookmarkLogSeedDropsInvalidAndDuplicates(t *testing.T) {
	log := newBookmarkLog()
	log.Seed([]Bookmark{
		{URL: "https://example.test/a", Title: "A"},
		{URL: "https://example.test/a", Title: "A2"},
		{URL: "file:///etc/passwd", Title: "bad"},
		{URL: "about:help", Title: "Help"},
	})
	entries := log.Entries()
	if len(entries) != 2 || entries[0].Title != "A" || entries[1].URL != "about:help" {
		t.Fatalf("seeded entries = %+v", entries)
	}
}

func TestBookmarkOverlayAddsEditsReordersAndOpens(t *testing.T) {
	s := &recordSession{}
	tab := &Tab{Session: s, Presenter: NewPresenter(io.Discard, true)}
	tab.State.Page = protocol.State{
		Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true,
		URL: "https://example.test/start", Title: "Start",
	}
	if handled, _ := tab.handleShellKey("B"); !handled {
		t.Fatal("B did not open bookmarks")
	}
	if !tab.bookmarkActive || tab.bookmarkView.Mode != bookmarkList {
		t.Fatal("bookmark manager did not open in list mode")
	}
	if handled, _ := tab.handleShellKey("a"); !handled || tab.bookmarkView.Mode != bookmarkEdit {
		t.Fatal("a did not open the add form")
	}
	if handled, _ := tab.handleShellKey("enter"); !handled || tab.bookmarkView.Mode != bookmarkList {
		t.Fatal("enter did not save the bookmark")
	}
	if got := tab.bookmarks.Entries(); len(got) != 1 || got[0].URL != "https://example.test/start" {
		t.Fatalf("added entries = %+v", got)
	}

	tab.bookmarks.Add(Bookmark{URL: "https://example.test/second", Title: "Second"})
	tab.bookmarkOverlay.refresh(tab)
	if tab.bookmarkView.Index != 0 {
		t.Fatalf("index after external add = %d", tab.bookmarkView.Index)
	}
	if handled, _ := tab.handleShellKey("J"); !handled || tab.bookmarkView.Index != 1 {
		t.Fatalf("J did not move the selected row: index=%d", tab.bookmarkView.Index)
	}
	if got := tab.bookmarks.Entries(); got[0].URL != "https://example.test/second" {
		t.Fatalf("order after J = %+v", got)
	}

	if handled, _ := tab.handleShellKey("e"); !handled || tab.bookmarkView.Mode != bookmarkEdit {
		t.Fatal("e did not open the edit form")
	}
	if handled, _ := tab.handleShellKey("tab"); !handled || tab.bookmarkView.Field != 1 {
		t.Fatal("Tab did not switch to the title field")
	}
	if handled, _ := tab.handleShellKey("X"); !handled || tab.bookmarkView.Title != "X" {
		t.Fatalf("title edit = %q", tab.bookmarkView.Title)
	}
	if handled, _ := tab.handleShellKey("enter"); !handled || tab.bookmarkView.Mode != bookmarkList {
		t.Fatal("edit was not saved")
	}
	if got := tab.bookmarks.Entries()[1].Title; got != "X" {
		t.Fatalf("edited title = %q", got)
	}

	if handled, _ := tab.handleShellKey("x"); !handled || len(tab.bookmarks.Entries()) != 1 {
		t.Fatalf("delete left %d entries", len(tab.bookmarks.Entries()))
	}
	if handled, _ := tab.handleShellKey("enter"); !handled || tab.bookmarkActive {
		t.Fatal("Enter did not close and open the bookmark")
	}
	found := false
	for _, cmd := range s.cmds {
		if cmd.Body == (protocol.Navigate{URL: "https://example.test/second", Push: true}) {
			found = true
		}
	}
	if !found {
		t.Fatalf("bookmark navigation missing: %#v", s.cmds)
	}
}

func TestBookmarkOverlayPastesIntoEditField(t *testing.T) {
	tab := &Tab{Session: &recordSession{}, Presenter: NewPresenter(io.Discard, true)}
	tab.State.Page = protocol.State{
		Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true,
		URL: "https://example.test/start", Title: "Start",
	}
	tab.bookmarkOverlay.start(tab)
	tab.handleShellKey("a")
	if _, err := tab.handleInput("paste:https://example.test/pasted\nnext"); err != nil {
		t.Fatal(err)
	}
	if got := tab.bookmarkView.URL; got != "https://example.test/pasted next" {
		t.Fatalf("pasted URL = %q", got)
	}
}

func TestBookmarkOverlayDowngradesScaledText(t *testing.T) {
	s := &recordSession{}
	tab := &Tab{Session: s, Presenter: NewPresenter(io.Discard, true)}
	tab.State.Page = protocol.State{Width: 80, Height: 24, HeaderRows: 2, FrontendChrome: true}
	tab.bookmarkOverlay.start(tab)
	if !hasFrontendOverlayCommand(s, true) {
		t.Fatal("opening bookmarks did not tell the engine to downgrade scaled text")
	}
	s.cmds = nil
	tab.bookmarkOverlay.close(tab)
	if !hasFrontendOverlayCommand(s, false) {
		t.Fatal("closing bookmarks did not restore scaled text")
	}
}
