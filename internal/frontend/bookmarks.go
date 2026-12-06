package frontend

import (
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
)

const (
	// bookmarkLimit bounds the browser-wide bookmark list. A profile section
	// also has its own byte cap; this keeps the window and the saved list small.
	bookmarkLimit = 500
	// maxBookmarkTitle bounds one display title in runes.
	maxBookmarkTitle = 200
	// maxBookmarkURL matches the display URL cap used by history and tabs.
	maxBookmarkURL = maxDisplayURL
)

// Bookmark is one saved page. Title is display-only and always sanitized.
type Bookmark struct {
	URL   string `json:"url"`
	Title string `json:"title,omitempty"`
}

// bookmarkLog is the browser-wide bookmark list shared by every tab.
type bookmarkLog struct {
	entries []Bookmark
}

func newBookmarkLog() *bookmarkLog { return &bookmarkLog{} }

// ensureBookmarks returns the tab's shared bookmark list, creating a local one
// for direct callers and tests.
func (l *Tab) ensureBookmarks() *bookmarkLog {
	if l.bookmarks == nil {
		l.bookmarks = newBookmarkLog()
	}
	return l.bookmarks
}

// SeedBookmarks preloads the browser-wide list before the loop starts.
func (l *SessionLoop) SeedBookmarks(entries []Bookmark) {
	l.seedBookmarks = append([]Bookmark(nil), entries...)
}

func (l *SessionLoop) ensureBookmarks() *bookmarkLog {
	if l.bookmarks == nil {
		l.bookmarks = newBookmarkLog()
		if len(l.seedBookmarks) > 0 {
			l.bookmarks.Seed(l.seedBookmarks)
			l.seedBookmarks = nil
		}
	}
	return l.bookmarks
}

// Entries returns a copy in user order.
func (b *bookmarkLog) Entries() []Bookmark {
	if b == nil {
		return nil
	}
	return append([]Bookmark(nil), b.entries...)
}

// Seed loads saved bookmarks, dropping invalid and duplicate entries.
func (b *bookmarkLog) Seed(entries []Bookmark) {
	if b == nil {
		return
	}
	b.entries = b.entries[:0]
	for _, entry := range entries {
		entry, ok := cleanBookmark(entry)
		if !ok || b.IndexOf(entry.URL) >= 0 {
			continue
		}
		b.entries = append(b.entries, entry)
		if len(b.entries) >= bookmarkLimit {
			break
		}
	}
}

func cleanBookmark(entry Bookmark) (Bookmark, bool) {
	entry.URL = strings.TrimSpace(entry.URL)
	if len(entry.URL) > maxBookmarkURL || !validDisplayURL(entry.URL) {
		return Bookmark{}, false
	}
	entry.Title = protocol.StripControls(strings.TrimSpace(entry.Title))
	if r := []rune(entry.Title); len(r) > maxBookmarkTitle {
		entry.Title = string(r[:maxBookmarkTitle])
	}
	if entry.Title == "" {
		entry.Title = entry.URL
	}
	return entry, true
}

// IndexOf returns the entry with raw URL, or -1.
func (b *bookmarkLog) IndexOf(raw string) int {
	if b == nil {
		return -1
	}
	for i := range b.entries {
		if b.entries[i].URL == raw {
			return i
		}
	}
	return -1
}

// Add appends one bookmark or updates the title of an existing URL. added is
// false when the URL was already present.
func (b *bookmarkLog) Add(entry Bookmark) (index int, added bool) {
	if b == nil {
		return -1, false
	}
	entry, ok := cleanBookmark(entry)
	if !ok {
		return -1, false
	}
	if i := b.IndexOf(entry.URL); i >= 0 {
		b.entries[i].Title = entry.Title
		return i, false
	}
	if len(b.entries) >= bookmarkLimit {
		b.entries = append([]Bookmark(nil), b.entries[1:]...)
	}
	b.entries = append(b.entries, entry)
	return len(b.entries) - 1, true
}

// Update replaces one entry. It reports false for an invalid URL or when a
// different entry already uses the same URL.
func (b *bookmarkLog) Update(index int, entry Bookmark) bool {
	if b == nil || index < 0 || index >= len(b.entries) {
		return false
	}
	entry, ok := cleanBookmark(entry)
	if !ok {
		return false
	}
	if i := b.IndexOf(entry.URL); i >= 0 && i != index {
		return false
	}
	b.entries[index] = entry
	return true
}

// Delete removes one entry and returns the new selection index.
func (b *bookmarkLog) Delete(index int) (int, bool) {
	if b == nil || index < 0 || index >= len(b.entries) {
		return 0, false
	}
	b.entries = append(b.entries[:index], b.entries[index+1:]...)
	return clampBookmarkIndex(index, len(b.entries)), true
}

// Move swaps one entry with its neighbour and returns the new index.
func (b *bookmarkLog) Move(index, delta int) int {
	if b == nil || delta == 0 {
		return index
	}
	next := index + delta
	if index < 0 || index >= len(b.entries) || next < 0 || next >= len(b.entries) {
		return index
	}
	b.entries[index], b.entries[next] = b.entries[next], b.entries[index]
	return next
}

func clampBookmarkIndex(index, n int) int {
	if n <= 0 {
		return 0
	}
	if index < 0 {
		return 0
	}
	if index >= n {
		return n - 1
	}
	return index
}
