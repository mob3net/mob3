package frontend

import "strings"

// historyLogLimit bounds the shared visited-page list. Per-tab back/forward
// stacks keep their own entries; this list is for the history overlay and the
// rendered about:history page.
const historyLogLimit = 500

// isAboutURL reports whether raw names a built-in page. Built-in pages are not
// browsing history.
func isAboutURL(raw string) bool {
	return strings.HasPrefix(strings.ToLower(raw), "about:")
}

// historyLog is the browser-wide visited-page list. Entries are appended in
// visit order and displayed newest first by the history overlay.
type historyLog struct {
	entries []historyEntry
}

func newHistoryLog() *historyLog { return &historyLog{} }

// Clear drops every visited entry.
func (h *historyLog) Clear() {
	if h == nil {
		return
	}
	h.entries = nil
}

// clearHistory drops the browser-wide visited list that the history overlay
// and the saved profile use.
func (l *Tab) clearHistory() {
	if l.historyLog != nil {
		l.historyLog.Clear()
	}
}

// Seed prepends saved visits. Seed entries use IDs far above the engine's
// process-wide sequence so a real visit can never overwrite one by accident.
func (h *historyLog) Seed(urls []string) {
	if h == nil || len(urls) == 0 {
		return
	}
	start := 0
	if len(urls) > historyLogLimit {
		start = len(urls) - historyLogLimit
	}
	for i, u := range urls[start:] {
		if !validDisplayURL(u) || isAboutURL(u) {
			continue
		}
		if n := len(h.entries); n > 0 && h.entries[n-1].url == u {
			continue
		}
		h.entries = append(h.entries, historyEntry{id: ^uint64(0) - uint64(i), url: u})
	}
	if len(h.entries) > historyLogLimit {
		h.entries = append([]historyEntry(nil), h.entries[len(h.entries)-historyLogLimit:]...)
	}
}

// Upsert replaces an entry with the same ID or appends a new visit. Built-in
// about: pages and a visit to the URL already at the tail are skipped, so a
// reload or a returned commit does not add a duplicate entry.
func (h *historyLog) Upsert(entry historyEntry) {
	if h == nil || entry.url == "" || isAboutURL(entry.url) {
		return
	}
	for i := range h.entries {
		if h.entries[i].id == entry.id {
			h.entries[i] = entry
			return
		}
	}
	if n := len(h.entries); n > 0 && h.entries[n-1].url == entry.url {
		return
	}
	h.entries = append(h.entries, entry)
	if len(h.entries) > historyLogLimit {
		h.entries = append([]historyEntry(nil), h.entries[len(h.entries)-historyLogLimit:]...)
	}
}

// Delete removes one visited entry by its opaque ID. The per-tab back/forward
// stack is untouched; this only shortens the browser-wide history list.
func (h *historyLog) Delete(id uint64) bool {
	if h == nil {
		return false
	}
	for i := range h.entries {
		if h.entries[i].id == id {
			h.entries = append(h.entries[:i], h.entries[i+1:]...)
			return true
		}
	}
	return false
}

// Entries returns a copy in visit order.
func (h *historyLog) Entries() []historyEntry {
	if h == nil {
		return nil
	}
	return append([]historyEntry(nil), h.entries...)
}
