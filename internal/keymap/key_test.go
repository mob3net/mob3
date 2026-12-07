package keymap

import "testing"

func TestValidKey(t *testing.T) {
	valid := []string{
		"a", "G", "?", "!", "[", " ", "1", "é",
		"esc", "enter", "tab", "backtab", "backspace", "insert", "delete",
		"home", "end", "pgup", "pgdn", "up", "down", "left", "right",
		"space", "ctrl-space", "ctrl-backspace", "alt-backspace",
		"alt-enter", "alt-tab",
		"ctrl-z", "ctrl-c", "ctrl-i", "ctrl-h",
		"alt-left", "alt-1", "alt-[", "alt-é",
		"shift-up", "alt-shift-right", "ctrl-shift-home",
		"ctrl-alt-pgdn", "ctrl-alt-shift-delete",
	}
	for _, key := range valid {
		if !ValidKey(key) {
			t.Errorf("ValidKey(%q) = false", key)
		}
	}
	invalid := []string{
		"", "ab", "pageup", "ctrl-", "ctrl-nope", "ctrl-ab", "alt-",
		"shift-a", "ctrl-alt-t", "paste:x", "\n", "\x7f",
		"ctrl-alt-shift-a", "alt-",
	}
	for _, key := range invalid {
		if ValidKey(key) {
			t.Errorf("ValidKey(%q) = true", key)
		}
	}
}
