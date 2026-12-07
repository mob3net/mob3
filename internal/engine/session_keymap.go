package engine

import (
	"github.com/mob3net/mob3/v7/internal/keymap"
	"github.com/mob3net/mob3/v7/internal/protocol"
)

// applyKeymap replaces the engine's context bindings with the front end's
// effective map. Unknown and non-engine actions are ignored.
func (b *Session) applyKeymap(v protocol.Keymap) {
	contexts := make(map[keymap.Context]map[string]keymap.Action)
	for _, binding := range v.Bindings {
		action := keymap.Action(binding.Action)
		ctx := keymap.ContextOf(action)
		if !keymap.IsEngineContext(ctx) {
			continue
		}
		if contexts[ctx] == nil {
			contexts[ctx] = make(map[string]keymap.Action)
		}
		for _, key := range binding.Keys {
			if keymap.ValidKey(key) {
				contexts[ctx][key] = action
			}
		}
	}
	b.engineKeys = contexts
}

// engineAction returns the effective action bound to a key in one context.
func (b *Session) engineAction(ctx keymap.Context, key string) (keymap.Action, bool) {
	if b.engineKeys == nil {
		return keymap.Default().LookupIn(ctx, key)
	}
	actions := b.engineKeys[ctx]
	action, ok := actions[key]
	return action, ok
}

func (b *Session) pageAction(key string) (keymap.Action, bool) {
	return b.engineAction(keymap.ContextPage, key)
}

func (b *Session) selectionAction(key string) (keymap.Action, bool) {
	return b.engineAction(keymap.ContextSelection, key)
}

func (b *Session) hintConfirmAction(key string) (keymap.Action, bool) {
	return b.engineAction(keymap.ContextHintConfirm, key)
}
