package profile

import (
	"encoding/json"
	"fmt"
	"sort"
)

const (
	payloadSchema   = 1
	maxSectionBytes = 4 << 20
	maxSections     = 64
)

// Section is one independently versioned part of the payload. Data is kept as
// raw JSON so sections the current build does not know survive a save.
type Section struct {
	Version int             `json:"v"`
	Data    json.RawMessage `json:"data"`
}

// Payload is the decoded profile body.
//
// Ignored lists sections written by a newer build that this build does not
// understand. They are kept in Sections and written back unchanged.
type Payload struct {
	Schema   int                `json:"schema"`
	Sections map[string]Section `json:"sections"`
	Ignored  []string           `json:"-"`
}

// SectionDef describes one known section. Version is the current schema
// version; Migrate maps an old version to a function that returns the next
// version. Add a section by adding a definition here and wiring its capture
// and restore hooks.
type SectionDef struct {
	ID        string
	Version   int
	DefaultOn bool
	MaxBytes  int
	Migrate   map[int]func(json.RawMessage) (json.RawMessage, error)
}

// DefaultSections is the registry for this build. IDs are stable and must not
// be renamed; a rename is a new ID plus a migration.
func DefaultSections() []SectionDef {
	return []SectionDef{
		{ID: "settings", Version: 1, DefaultOn: true, MaxBytes: 64 << 10},
		{ID: "history", Version: 1, DefaultOn: true, MaxBytes: 2 << 20},
		{ID: "tabs", Version: 1, DefaultOn: true, MaxBytes: 256 << 10},
		{ID: "cookies", Version: 1, DefaultOn: true, MaxBytes: 4 << 20},
		{ID: "storage", Version: 1, DefaultOn: true, MaxBytes: 4 << 20},
		// Reserved for the bookmarks UI; no section is written until then.
		{ID: "bookmarks", Version: 1, DefaultOn: true, MaxBytes: 1 << 20},
	}
}

// NewPayload returns an empty payload at the current schema version.
func NewPayload() *Payload {
	return &Payload{Schema: payloadSchema, Sections: make(map[string]Section)}
}

// Set stores value in a section at the given version.
func (p *Payload) Set(id string, version int, value any) error {
	if p.Sections == nil {
		p.Sections = make(map[string]Section)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("profile: encode section %q: %w", id, err)
	}
	p.Sections[id] = Section{Version: version, Data: data}
	return nil
}

// Raw returns a section's raw data.
func (p *Payload) Raw(id string) (json.RawMessage, bool) {
	sec, ok := p.Sections[id]
	return sec.Data, ok
}

// Decode unmarshals a section into dst. It reports false when the section is
// absent.
func (p *Payload) Decode(id string, dst any) (bool, error) {
	sec, ok := p.Sections[id]
	if !ok {
		return false, nil
	}
	if err := json.Unmarshal(sec.Data, dst); err != nil {
		return true, fmt.Errorf("profile: decode section %q: %w", id, err)
	}
	return true, nil
}

// Has reports whether a section is present.
func (p *Payload) Has(id string) bool {
	_, ok := p.Sections[id]
	return ok
}

// Remove drops a section from this payload. The file keeps it until the next
// save.
func (p *Payload) Remove(id string) {
	delete(p.Sections, id)
}

// decodePayload parses and validates the envelope, applies section migrations
// in memory, and records sections that are newer than this build.
func decodePayload(data []byte, defs []SectionDef) (*Payload, error) {
	if len(data) > maxPayloadBytes {
		return nil, ErrTooLarge
	}
	var p Payload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrCorrupt, err)
	}
	if p.Schema <= 0 {
		return nil, fmt.Errorf("%w: bad payload schema", ErrCorrupt)
	}
	if p.Schema > payloadSchema {
		return nil, ErrUnsupported
	}
	if p.Sections == nil {
		p.Sections = make(map[string]Section)
	}
	if len(p.Sections) > maxSections {
		return nil, ErrTooLarge
	}
	index := make(map[string]SectionDef, len(defs))
	for _, def := range defs {
		index[def.ID] = def
	}

	for id, sec := range p.Sections {
		if id == "" {
			return nil, fmt.Errorf("%w: empty section id", ErrCorrupt)
		}
		if sec.Version <= 0 {
			return nil, fmt.Errorf("%w: section %q has no version", ErrCorrupt, id)
		}
		if len(sec.Data) == 0 {
			return nil, fmt.Errorf("%w: section %q has no data", ErrCorrupt, id)
		}
		def, known := index[id]
		limit := maxSectionBytes
		if known && def.MaxBytes > 0 {
			limit = def.MaxBytes
		}
		if len(sec.Data) > limit {
			return nil, fmt.Errorf("%w: section %q", ErrTooLarge, id)
		}
		if !known {
			continue // preserved, never interpreted
		}
		if sec.Version > def.Version {
			p.Ignored = append(p.Ignored, id)
			continue // preserved at its newer version
		}
		for v := sec.Version; v < def.Version; v++ {
			step, ok := def.Migrate[v]
			if !ok {
				return nil, fmt.Errorf("%w: no migration for section %q v%d", ErrUnsupported, id, v)
			}
			next, err := step(sec.Data)
			if err != nil {
				return nil, fmt.Errorf("%w: migrate section %q: %v", ErrCorrupt, id, err)
			}
			if len(next) == 0 {
				return nil, fmt.Errorf("%w: migration emptied section %q", ErrCorrupt, id)
			}
			if !json.Valid(next) {
				return nil, fmt.Errorf("%w: migration corrupted section %q", ErrCorrupt, id)
			}
			if len(next) > limit {
				return nil, fmt.Errorf("%w: section %q after migration", ErrTooLarge, id)
			}
			sec.Data = next
			sec.Version = v + 1
		}
		p.Sections[id] = sec
	}
	sort.Strings(p.Ignored)
	return &p, nil
}

// encodePayload validates and serializes the envelope. Unknown and ignored
// sections are written back exactly as they were decoded, apart from JSON
// whitespace normalization.
func encodePayload(p *Payload, defs []SectionDef) ([]byte, error) {
	if p == nil {
		return nil, fmt.Errorf("%w: nil payload", ErrCorrupt)
	}
	if p.Schema != payloadSchema {
		return nil, fmt.Errorf("%w: schema %d", ErrUnsupported, p.Schema)
	}
	if len(p.Sections) > maxSections {
		return nil, ErrTooLarge
	}
	index := make(map[string]SectionDef, len(defs))
	for _, def := range defs {
		index[def.ID] = def
	}
	for id, sec := range p.Sections {
		if id == "" {
			return nil, fmt.Errorf("%w: empty section id", ErrCorrupt)
		}
		if sec.Version <= 0 {
			return nil, fmt.Errorf("%w: section %q has no version", ErrCorrupt, id)
		}
		if len(sec.Data) == 0 || !json.Valid(sec.Data) {
			return nil, fmt.Errorf("%w: section %q is not valid JSON", ErrCorrupt, id)
		}
		limit := maxSectionBytes
		if def, ok := index[id]; ok && def.MaxBytes > 0 {
			limit = def.MaxBytes
		}
		if len(sec.Data) > limit {
			return nil, fmt.Errorf("%w: section %q", ErrTooLarge, id)
		}
	}
	data, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("profile: encode payload: %w", err)
	}
	if len(data) > maxPayloadBytes {
		return nil, ErrTooLarge
	}
	return data, nil
}
