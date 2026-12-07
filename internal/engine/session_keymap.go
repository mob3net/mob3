package engine

import (
	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

// applyKeymap replaces the engine's page-action bindings with the front end's
// effective map. Unknown or non-page actions are ignored.
func (b *Session) applyKeymap(v protocol.Keymap) {
	keys := make(map[string]keymap.Action, len(v.Bindings)*2)
	for _, binding := range v.Bindings {
		action := keymap.Action(binding.Action)
		if !keymap.IsPageAction(action) {
			continue
		}
		for _, key := range binding.Keys {
			if keymap.ValidKey(key) {
				keys[key] = action
			}
		}
	}
	b.pageKeys = keys
}

// pageAction returns the effective action bound to a page key.
func (b *Session) pageAction(key string) (keymap.Action, bool) {
	if b.pageKeys == nil {
		return keymap.Default().LookupIn(keymap.ContextPage, key)
	}
	action, ok := b.pageKeys[key]
	return action, ok
}
