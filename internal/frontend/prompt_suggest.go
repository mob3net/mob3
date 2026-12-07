package frontend

import (
	"sort"
	"strings"

	"github.com/mob3net/mob3/v7/internal/protocol"
	"github.com/mob3net/mob3/v7/internal/textwidth"
)

// maxPromptSuggestions bounds the dropdown so it stays a quick glance, not a
// list to browse. Combined with the 500-entry history cap the scan is cheap.
const maxPromptSuggestions = 8

// promptSuggestion is one URL offered under the address field. Bookmarks carry
// a title; history entries only have the URL.
type promptSuggestion struct {
	url      string
	title    string
	bookmark bool
	score    int
	order    int
}

// promptSuggestionView is the painter payload installed by the prompt.
type promptSuggestionView struct {
	entries  []promptSuggestion
	selected int
}

// promptSuggestionRows returns the first content row and the number of rows
// the dropdown may use. It never covers the footer.
func promptSuggestionRows(st protocol.State) (top, rows int) {
	if st.HeaderRows <= 0 || st.Height <= st.HeaderRows+1 {
		return 0, 0
	}
	rows = st.Height - st.HeaderRows - 1
	if rows > maxPromptSuggestions {
		rows = maxPromptSuggestions
	}
	return st.HeaderRows, rows
}

// promptSuggestionAt maps a zero-based cell to a dropdown row.
func promptSuggestionAt(st protocol.State, x, y, count int) (int, bool) {
	top, rows := promptSuggestionRows(st)
	if rows > count {
		rows = count
	}
	if rows <= 0 || y < top || y >= top+rows || x < 0 || x >= st.Width {
		return 0, false
	}
	return y - top, true
}

// DrawPromptSuggestions paints the URL dropdown over the top content rows.
func DrawPromptSuggestions(c *chromeCanvas, st protocol.State, v *promptSuggestionView) {
	if c == nil || v == nil || !st.PromptActive || len(v.entries) == 0 {
		return
	}
	top, rows := promptSuggestionRows(st)
	if rows > len(v.entries) {
		rows = len(v.entries)
	}
	pal := modalPaletteFor(st)
	for i := 0; i < rows; i++ {
		entry := v.entries[i]
		bg, fg := pal.bg, pal.fg
		var attrs uint8
		if i == v.selected {
			bg, fg = pal.activeBG, pal.activeFG
			attrs = protocol.AttrBold
		}
		c.fill(0, top+i, c.w, 1, bg)
		line := " " + entry.url + " "
		if entry.title != "" && entry.title != entry.url {
			line = " " + entry.title + "  " + entry.url + " "
		}
		c.text(0, top+i, textwidth.Fit(line, c.w), fg, attrs)
	}
}

// matchPromptSuggestions ranks bookmarks and history against the typed text.
// Matching is a case-insensitive fuzzy subsequence; bookmarks get a small
// priority and newer history gets a smaller recency bonus.
func matchPromptSuggestions(query string, history []historyEntry, bookmarks []Bookmark, limit int) []promptSuggestion {
	query = strings.TrimSpace(query)
	if query == "" || limit <= 0 {
		return nil
	}
	best := make(map[string]promptSuggestion, len(bookmarks)+len(history))
	add := func(entry promptSuggestion) {
		if prev, ok := best[entry.url]; ok && prev.score >= entry.score {
			return
		}
		best[entry.url] = entry
	}
	historyCount := len(history)
	for i := historyCount - 1; i >= 0; i-- {
		url := history[i].url
		score, ok := fuzzyScore(query, url)
		if !ok {
			continue
		}
		rank := historyCount - 1 - i
		score += 10 - (rank*10)/max(historyCount, 1)
		add(promptSuggestion{url: url, score: score, order: rank})
	}
	for i, b := range bookmarks {
		score, ok := fuzzyScore(query, b.URL)
		if titleScore, titleOK := fuzzyScore(query, b.Title); titleOK && (!ok || titleScore > score) {
			score, ok = titleScore, true
		}
		if !ok {
			continue
		}
		add(promptSuggestion{
			url: b.URL, title: b.Title, bookmark: true,
			score: score + 30, order: i,
		})
	}
	out := make([]promptSuggestion, 0, min(limit, len(best)))
	for _, entry := range best {
		out = append(out, entry)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].score != out[j].score {
			return out[i].score > out[j].score
		}
		if out[i].bookmark != out[j].bookmark {
			return out[i].bookmark
		}
		if len(out[i].url) != len(out[j].url) {
			return len(out[i].url) < len(out[j].url)
		}
		return out[i].url < out[j].url
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// fuzzyScore reports whether every query rune appears in candidate in order.
// Matches at the start and after URL separators earn more, as do consecutive
// runes, so a hostname prefix beats a scattered interior match. The best
// starting position is chosen instead of the leftmost one, so "serb" prefers
// the contiguous run in "…/serbia" over the stray letters in "https". A
// contiguous substring match earns an additional bonus.
func fuzzyScore(query, candidate string) (int, bool) {
	q := []rune(strings.ToLower(query))
	c := []rune(strings.ToLower(candidate))
	if len(q) == 0 || len(c) == 0 {
		return 0, false
	}
	best, found, tries := 0, false, 0
	for start := 0; start < len(c); start++ {
		if c[start] != q[0] {
			continue
		}
		if tries >= 32 {
			break
		}
		tries++
		if score, ok := subsequenceFrom(q, c, start); ok && (!found || score > best) {
			best, found = score, true
		}
	}
	if !found {
		return 0, false
	}
	score := best + 20
	if extra := len(c) - len(q); extra < 20 {
		score += 20 - extra
	}
	if at := indexRunes(c, q); at >= 0 {
		score += 40
		if at == 0 || isFuzzyBoundary(c[at-1]) {
			score += 20
		}
	}
	return score, true
}

// subsequenceFrom greedily matches q from candidate[start] and returns the
// alignment score.
func subsequenceFrom(q, c []rune, start int) (int, bool) {
	score, qi, last := 0, 0, -2
	for ci := start; ci < len(c) && qi < len(q); ci++ {
		if c[ci] != q[qi] {
			continue
		}
		bonus := 4
		switch {
		case ci == 0:
			bonus += 18
		case isFuzzyBoundary(c[ci-1]):
			bonus += 10
		}
		if ci == last+1 {
			bonus += 12
		}
		score += bonus
		last = ci
		qi++
	}
	if qi < len(q) {
		return 0, false
	}
	// Prefer an earlier alignment when the scores otherwise tie.
	score -= start / 4
	return score, true
}

// indexRunes returns the first contiguous occurrence of q in c.
func indexRunes(c, q []rune) int {
	if len(q) == 0 || len(q) > len(c) {
		return -1
	}
	for i := 0; i+len(q) <= len(c); i++ {
		match := true
		for j := range q {
			if c[i+j] != q[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

func isFuzzyBoundary(r rune) bool {
	switch r {
	case '/', '.', '-', '_', ':', '?', '&', '=', '#', '@', ' ',
		'+', ',', ';', '~', '%', '|', '[', ']', '(', ')':
		return true
	}
	return false
}
