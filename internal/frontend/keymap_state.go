package frontend

import (
	"sync/atomic"

	"github.com/mob3net/mob3/v7/internal/keymap"
)

// keymapState is the browser-wide effective binding map and its document name.
type keymapState struct {
	m    *keymap.Map
	name string
}

var activeKeymap atomic.Pointer[keymapState]

// SetKeymap installs the effective browser bindings. A nil map uses the
// built-in defaults.
func SetKeymap(m *keymap.Map, name string) {
	if m == nil {
		m = keymap.Default()
	}
	activeKeymap.Store(&keymapState{m: m, name: name})
}

// currentKeymap returns the effective browser bindings.
func currentKeymap() *keymap.Map {
	if state := activeKeymap.Load(); state != nil && state.m != nil {
		return state.m
	}
	return keymap.Default()
}

// currentKeymapName returns the active document name shown in the Config row.
func currentKeymapName() string {
	if state := activeKeymap.Load(); state != nil {
		return state.name
	}
	return ""
}
