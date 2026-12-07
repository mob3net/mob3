package frontend

import "sync/atomic"

// minimalToolbar hides the navigation, help/config/profile, zoom and download
// controls, leaving the tab strip and URL row. It is browser-wide, like the
// theme and no-Unicode switch, and is remembered by the profile.
var minimalToolbar atomic.Bool

// SetMinimalToolbar selects the minimal toolbar layout.
func SetMinimalToolbar(v bool) { minimalToolbar.Store(v) }

func minimalToolbarEnabled() bool { return minimalToolbar.Load() }
