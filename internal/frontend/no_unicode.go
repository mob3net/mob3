package frontend

import "sync/atomic"

// noUnicode is the process-wide -no-unicode presentation setting. It covers
// front-end surfaces and the text/dump image marker.
var noUnicode atomic.Bool

// SetNoUnicode selects ASCII glyphs for front-end-owned surfaces.
func SetNoUnicode(v bool) { noUnicode.Store(v) }

func noUnicodeEnabled() bool { return noUnicode.Load() }
