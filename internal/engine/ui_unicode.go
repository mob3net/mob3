package engine

import "sync/atomic"

// noUnicode switches MOB3-owned form glyphs to ASCII. It is set once from the
// -no-unicode flag before sessions are created.
var noUnicode atomic.Bool

// SetNoUnicode selects ASCII chrome and form widgets for this process.
func SetNoUnicode(v bool) { noUnicode.Store(v) }

// NoUnicode reports whether MOB3-owned chrome and form widgets use ASCII.
func NoUnicode() bool { return noUnicode.Load() }

func uiGlyph(unicode, ascii string) string {
	if NoUnicode() {
		return ascii
	}
	return unicode
}

func checkboxMark(on bool) string {
	if on {
		return uiGlyph("☑", "[x]")
	}
	return uiGlyph("☐", "[ ]")
}

func radioMark(on bool) string {
	if on {
		return uiGlyph("◉", "(*)")
	}
	return uiGlyph("○", "( )")
}
