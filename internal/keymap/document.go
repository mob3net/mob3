package keymap

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"unicode"
)

// MaxDocumentBytes is the user-keymap size cap, matching the theme editor.
const MaxDocumentBytes = 64 << 10

// MaxNameRunes bounds the optional document name.
const MaxNameRunes = 80

// Document is one parsed user keymap: partial overrides over Defaults.
type Document struct {
	Version  int
	Name     string
	Bindings map[Action][]string
	Unbind   []Action
}

// Parsed is a validated document and its effective lookup map.
type Parsed struct {
	Document Document
	Map      *Map
}

// Parse validates a user keymap document and merges it over the defaults.
// Unknown action IDs are ignored so newer documents remain loadable; an invalid
// known action or key rejects the whole document.
func Parse(data []byte) (Parsed, error) {
	if len(data) > MaxDocumentBytes {
		return Parsed{}, fmt.Errorf("keymap is larger than %d KiB", MaxDocumentBytes>>10)
	}
	var raw struct {
		Version  *int                       `json:"version"`
		Name     string                     `json:"name"`
		Bindings map[string]json.RawMessage `json:"bindings"`
		Unbind   []string                   `json:"unbind"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&raw); err != nil {
		return Parsed{}, fmt.Errorf("invalid keymap JSON: %v", err)
	}
	var extra any
	switch err := dec.Decode(&extra); err {
	case nil:
		return Parsed{}, fmt.Errorf("invalid keymap JSON: unexpected data after the document")
	case io.EOF:
	default:
		return Parsed{}, fmt.Errorf("invalid keymap JSON: %v", err)
	}

	version := 1
	if raw.Version != nil {
		version = *raw.Version
	}
	if version != 1 {
		return Parsed{}, fmt.Errorf("keymap version must be 1")
	}
	name := strings.TrimSpace(raw.Name)
	if len([]rune(name)) > MaxNameRunes {
		return Parsed{}, fmt.Errorf("keymap name is longer than %d runes", MaxNameRunes)
	}
	if strings.IndexFunc(name, unicode.IsControl) >= 0 {
		return Parsed{}, fmt.Errorf("keymap name contains control characters")
	}

	doc := Document{
		Version:  version,
		Name:     name,
		Bindings: make(map[Action][]string, len(raw.Bindings)),
	}
	ids := make([]string, 0, len(raw.Bindings))
	for id := range raw.Bindings {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		action := Action(id)
		if !IsAction(id) {
			continue
		}
		if Locked(action) {
			return Parsed{}, fmt.Errorf("%s is fixed and cannot be remapped", action)
		}
		keys, err := decodeKeys(action, raw.Bindings[id])
		if err != nil {
			return Parsed{}, err
		}
		doc.Bindings[action] = keys
	}

	unbound := make(map[Action]bool, len(raw.Unbind))
	for _, id := range raw.Unbind {
		action := Action(id)
		if !IsAction(id) {
			continue
		}
		if Locked(action) {
			return Parsed{}, fmt.Errorf("%s is fixed and cannot be unbound", action)
		}
		if _, ok := doc.Bindings[action]; ok {
			return Parsed{}, fmt.Errorf("%s is both bound and unbound", action)
		}
		unbound[action] = true
	}
	doc.Unbind = make([]Action, 0, len(unbound))
	for _, def := range Defaults {
		if unbound[def.Action] {
			doc.Unbind = append(doc.Unbind, def.Action)
		}
	}

	effective, err := merge(doc)
	if err != nil {
		return Parsed{}, err
	}
	if len(effective.Keys(ActionConfig)) == 0 {
		return Parsed{}, fmt.Errorf("the keymap must leave at least one key for %s", ActionConfig)
	}
	return Parsed{Document: doc, Map: effective}, nil
}

func decodeKeys(action Action, raw json.RawMessage) ([]string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return nil, fmt.Errorf("%s must be a string or an array of strings", action)
	}
	var one string
	if err := json.Unmarshal(trimmed, &one); err == nil {
		if err := validateKey(action, one); err != nil {
			return nil, err
		}
		return []string{one}, nil
	}
	var many []string
	if err := json.Unmarshal(trimmed, &many); err != nil {
		return nil, fmt.Errorf("%s must be a string or an array of strings", action)
	}
	seen := make(map[string]bool, len(many))
	for _, key := range many {
		if err := validateKey(action, key); err != nil {
			return nil, err
		}
		if seen[key] {
			return nil, fmt.Errorf("%s lists key %q twice", action, key)
		}
		seen[key] = true
	}
	return many, nil
}

func validateKey(action Action, key string) error {
	if reservedKey(key) && !defaultUsesKey(action, key) {
		return fmt.Errorf("%s is reserved and cannot be bound to %s", key, action)
	}
	if !ValidKey(key) {
		return fmt.Errorf("%s has an invalid key %q", action, key)
	}
	return nil
}

func merge(doc Document) (*Map, error) {
	unbound := make(map[Action]bool, len(doc.Unbind))
	for _, action := range doc.Unbind {
		unbound[action] = true
	}
	effective := make([]Binding, 0, len(Defaults))
	byContext := make(map[Context]map[string]Action)
	for _, def := range Defaults {
		keys := def.Keys
		if Locked(def.Action) {
			// A locked action never has an override; Parse rejects it.
		} else if custom, ok := doc.Bindings[def.Action]; ok {
			keys = custom
		} else if unbound[def.Action] {
			keys = nil
		}
		if byContext[def.Context] == nil {
			byContext[def.Context] = make(map[string]Action)
		}
		for _, key := range keys {
			if other, ok := byContext[def.Context][key]; ok {
				return nil, fmt.Errorf("key %q is bound to both %s and %s", key, other, def.Action)
			}
			byContext[def.Context][key] = def.Action
		}
		effective = append(effective, Binding{Context: def.Context, Action: def.Action, Keys: keys})
	}
	return New(effective), nil
}

// Marshal encodes a partial document with sorted action IDs, so copied or
// saved keymaps are stable.
func (d Document) Marshal() ([]byte, error) {
	type wire struct {
		Version  int                 `json:"version"`
		Name     string              `json:"name,omitempty"`
		Bindings map[string][]string `json:"bindings,omitempty"`
		Unbind   []string            `json:"unbind,omitempty"`
	}
	out := wire{Version: 1, Name: d.Name, Bindings: make(map[string][]string)}
	unbound := make(map[Action]bool, len(d.Unbind))
	for _, action := range d.Unbind {
		unbound[action] = true
	}
	for action, keys := range d.Bindings {
		if len(keys) == 0 {
			unbound[action] = true
			continue
		}
		out.Bindings[string(action)] = append([]string(nil), keys...)
	}
	for action := range unbound {
		out.Unbind = append(out.Unbind, string(action))
	}
	sort.Strings(out.Unbind)
	if len(out.Bindings) == 0 {
		out.Bindings = nil
	}
	return json.MarshalIndent(out, "", "  ")
}
