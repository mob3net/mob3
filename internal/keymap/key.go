package keymap

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// namedKeys are tokens the terminal reader emits without a modifier prefix.
var namedKeys = map[string]bool{
	"esc":            true,
	"enter":          true,
	"tab":            true,
	"backtab":        true,
	"backspace":      true,
	"insert":         true,
	"delete":         true,
	"home":           true,
	"end":            true,
	"pgup":           true,
	"pgdn":           true,
	"up":             true,
	"down":           true,
	"left":           true,
	"right":          true,
	"space":          true,
	"ctrl-space":     true,
	"ctrl-backspace": true,
	"alt-backspace":  true,
	"alt-enter":      true,
	"alt-tab":        true,
}

// navigationKeys accept the modifier prefixes that the terminal reader maps.
var navigationKeys = map[string]bool{
	"up": true, "down": true, "left": true, "right": true,
	"home": true, "end": true, "pgup": true, "pgdn": true,
	"insert": true, "delete": true,
}

// ValidKey reports whether key is a token the terminal reader can produce and a
// user keymap may store.
func ValidKey(key string) bool {
	if key == "" || len(key) > 64 || strings.HasPrefix(key, "paste:") {
		return false
	}
	if namedKeys[key] {
		return true
	}
	switch {
	case strings.HasPrefix(key, "ctrl-alt-shift-"):
		return navigationKeys[strings.TrimPrefix(key, "ctrl-alt-shift-")]
	case strings.HasPrefix(key, "ctrl-alt-"):
		return navigationKeys[strings.TrimPrefix(key, "ctrl-alt-")]
	case strings.HasPrefix(key, "ctrl-shift-"):
		return navigationKeys[strings.TrimPrefix(key, "ctrl-shift-")]
	case strings.HasPrefix(key, "alt-shift-"):
		return navigationKeys[strings.TrimPrefix(key, "alt-shift-")]
	case strings.HasPrefix(key, "ctrl-"):
		rest := strings.TrimPrefix(key, "ctrl-")
		return len(rest) == 1 && rest[0] >= 'a' && rest[0] <= 'z'
	case strings.HasPrefix(key, "alt-"):
		rest := strings.TrimPrefix(key, "alt-")
		return navigationKeys[rest] || singlePrintable(rest)
	case strings.HasPrefix(key, "shift-"):
		return navigationKeys[strings.TrimPrefix(key, "shift-")]
	}
	return singlePrintable(key)
}

func singlePrintable(s string) bool {
	if s == "" {
		return false
	}
	r, size := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError || size != len(s) {
		return false
	}
	return r >= 32 && r != 127 && !unicode.IsControl(r)
}

// reservedKey reports a key that a user keymap may not assign to an arbitrary
// action. Esc is the context escape hatch and Ctrl-C stays the abort/quit
// binding. An action that already owns the key by default may keep it.
func reservedKey(key string) bool {
	return key == "esc" || key == "ctrl-c"
}

func defaultUsesKey(action Action, key string) bool {
	for _, binding := range Defaults {
		if binding.Action != action {
			continue
		}
		for _, defaultKey := range binding.Keys {
			if defaultKey == key {
				return true
			}
		}
	}
	return false
}
