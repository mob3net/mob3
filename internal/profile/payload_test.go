package profile

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
)

func decodeAny(t *testing.T, raw json.RawMessage) any {
	t.Helper()
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return v
}

func TestPayloadRoundTrip(t *testing.T) {
	p := NewPayload()
	if err := p.Set("settings", 1, map[string]any{"dark": true}); err != nil {
		t.Fatalf("set: %v", err)
	}
	if err := p.Set("history", 1, []map[string]any{{"url": "https://example.com/a", "title": "A"}}); err != nil {
		t.Fatalf("set: %v", err)
	}
	data, err := encodePayload(p, DefaultSections())
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	got, err := decodePayload(data, DefaultSections())
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if got.Schema != payloadSchema {
		t.Fatalf("schema = %d", got.Schema)
	}
	if len(got.Sections) != 2 {
		t.Fatalf("sections = %d", len(got.Sections))
	}
	want := decodeAny(t, p.Sections["settings"].Data)
	if have := decodeAny(t, got.Sections["settings"].Data); !reflect.DeepEqual(have, want) {
		t.Fatalf("settings = %v, want %v", have, want)
	}
}

func TestUnknownSectionPreserved(t *testing.T) {
	raw := []byte(`{"schema":1,"sections":{` +
		`"settings":{"v":1,"data":{"dark":true}},` +
		`"future":{"v":7,"data":{"keep":true}}}}`)
	p, err := decodePayload(raw, DefaultSections())
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !p.Has("future") {
		t.Fatal("unknown section was dropped on decode")
	}
	out, err := encodePayload(p, DefaultSections())
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	q, err := decodePayload(out, DefaultSections())
	if err != nil {
		t.Fatalf("re-decode: %v", err)
	}
	sec, ok := q.Sections["future"]
	if !ok {
		t.Fatal("unknown section was dropped on encode")
	}
	if sec.Version != 7 {
		t.Fatalf("version = %d", sec.Version)
	}
	if got := decodeAny(t, sec.Data); !reflect.DeepEqual(got, map[string]any{"keep": true}) {
		t.Fatalf("data = %v", got)
	}
}

func TestNewerSectionIgnored(t *testing.T) {
	defs := []SectionDef{{ID: "settings", Version: 1, MaxBytes: 1024}}
	raw := []byte(`{"schema":1,"sections":{"settings":{"v":2,"data":{"dark":true}}}}`)
	p, err := decodePayload(raw, defs)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(p.Ignored) != 1 || p.Ignored[0] != "settings" {
		t.Fatalf("ignored = %v", p.Ignored)
	}
	out, err := encodePayload(p, defs)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	var envelope struct {
		Sections map[string]Section `json:"sections"`
	}
	if err := json.Unmarshal(out, &envelope); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if envelope.Sections["settings"].Version != 2 {
		t.Fatal("newer section version was rewritten")
	}
}

func TestSectionMigration(t *testing.T) {
	defs := []SectionDef{{
		ID: "settings", Version: 2, MaxBytes: 1024,
		Migrate: map[int]func(json.RawMessage) (json.RawMessage, error){
			1: func(raw json.RawMessage) (json.RawMessage, error) {
				var old struct {
					Old int `json:"old"`
				}
				if err := json.Unmarshal(raw, &old); err != nil {
					return nil, err
				}
				return json.Marshal(map[string]int{"new": old.Old})
			},
		},
	}}
	raw := []byte(`{"schema":1,"sections":{"settings":{"v":1,"data":{"old":3}}}}`)
	p, err := decodePayload(raw, defs)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	sec := p.Sections["settings"]
	if sec.Version != 2 {
		t.Fatalf("version = %d", sec.Version)
	}
	if got := decodeAny(t, sec.Data); !reflect.DeepEqual(got, map[string]any{"new": float64(3)}) {
		t.Fatalf("data = %v", got)
	}
}

func TestSectionMigrationMissing(t *testing.T) {
	defs := []SectionDef{{
		ID: "settings", Version: 3, MaxBytes: 1024,
		Migrate: map[int]func(json.RawMessage) (json.RawMessage, error){
			1: func(raw json.RawMessage) (json.RawMessage, error) { return raw, nil },
		},
	}}
	raw := []byte(`{"schema":1,"sections":{"settings":{"v":1,"data":{"x":1}}}}`)
	if _, err := decodePayload(raw, defs); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("err = %v", err)
	}
}

func TestSectionCap(t *testing.T) {
	defs := []SectionDef{{ID: "settings", Version: 1, MaxBytes: 8}}
	raw := []byte(`{"schema":1,"sections":{"settings":{"v":1,"data":{"long":"value"}}}}`)
	if _, err := decodePayload(raw, defs); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestDecodePayloadRejectsBadEnvelope(t *testing.T) {
	tests := []struct {
		name string
		data string
		want error
	}{
		{"invalid json", `{`, ErrCorrupt},
		{"schema zero", `{"schema":0,"sections":{}}`, ErrCorrupt},
		{"schema future", `{"schema":2,"sections":{}}`, ErrUnsupported},
		{"empty id", `{"schema":1,"sections":{"":{"v":1,"data":{}}}}`, ErrCorrupt},
		{"no version", `{"schema":1,"sections":{"settings":{"data":{}}}}`, ErrCorrupt},
		{"no data", `{"schema":1,"sections":{"settings":{"v":1}}}`, ErrCorrupt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := decodePayload([]byte(tt.data), DefaultSections()); !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestEncodePayloadRejectsInvalidSection(t *testing.T) {
	p := NewPayload()
	p.Sections["settings"] = Section{Version: 1, Data: json.RawMessage("{")}
	if _, err := encodePayload(p, DefaultSections()); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("err = %v", err)
	}
}

func TestPayloadRemove(t *testing.T) {
	p := NewPayload()
	if err := p.Set("settings", 1, map[string]any{"dark": true}); err != nil {
		t.Fatalf("set: %v", err)
	}
	p.Remove("settings")
	if p.Has("settings") {
		t.Fatal("section was not removed")
	}
}

func FuzzDecodePayload(f *testing.F) {
	for _, name := range []string{"payload_v1.json", "payload_unknown.json", "payload_newer.json"} {
		raw, err := os.ReadFile(filepath.Join("testdata", name))
		if err != nil {
			f.Fatalf("read fixture %s: %v", name, err)
		}
		f.Add(raw)
	}
	f.Add([]byte(`{"schema":1,"sections":{}}`))
	f.Add([]byte(`{}`))
	f.Add([]byte{})

	f.Fuzz(func(t *testing.T, b []byte) {
		p, err := decodePayload(b, DefaultSections())
		if err != nil {
			return
		}
		out, err := encodePayload(p, DefaultSections())
		if err != nil {
			t.Fatalf("re-encode: %v", err)
		}
		q, err := decodePayload(out, DefaultSections())
		if err != nil {
			t.Fatalf("re-decode: %v", err)
		}
		if q.Schema != p.Schema {
			t.Fatalf("schema = %d after re-decode, want %d", q.Schema, p.Schema)
		}
		for id, sec := range p.Sections {
			got, ok := q.Sections[id]
			if !ok {
				t.Fatalf("section %q dropped", id)
			}
			if got.Version != sec.Version {
				t.Fatalf("section %q version = %d, want %d", id, got.Version, sec.Version)
			}
		}
	})
}

func TestFixtures(t *testing.T) {
	tests := []struct {
		name        string
		wantIgnored bool
	}{
		{"payload_v1.json", false},
		{"payload_unknown.json", false},
		{"payload_newer.json", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			raw, err := os.ReadFile(filepath.Join("testdata", tt.name))
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			p, err := decodePayload(raw, DefaultSections())
			if err != nil {
				t.Fatalf("decode: %v", err)
			}
			if got := slices.Contains(p.Ignored, "settings"); got != tt.wantIgnored {
				t.Fatalf("settings ignored = %v, want %v", got, tt.wantIgnored)
			}
			out, err := encodePayload(p, DefaultSections())
			if err != nil {
				t.Fatalf("encode: %v", err)
			}
			q, err := decodePayload(out, DefaultSections())
			if err != nil {
				t.Fatalf("re-decode: %v", err)
			}
			if _, ok := q.Sections["settings"]; !ok {
				t.Fatal("settings section lost")
			}
			if tt.name == "payload_unknown.json" {
				if sec := q.Sections["future"]; sec.Version != 7 {
					t.Fatalf("unknown section version = %d", sec.Version)
				}
			}
		})
	}
}

func TestTooManySections(t *testing.T) {
	var b strings.Builder
	b.WriteString(`{"schema":1,"sections":{`)
	for i := 0; i <= maxSections; i++ {
		if i > 0 {
			b.WriteByte(',')
		}
		fmt.Fprintf(&b, `"s%d":{"v":1,"data":{}}`, i)
	}
	b.WriteString("}}")
	if _, err := decodePayload([]byte(b.String()), nil); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}

func TestDefaultSectionBudgetsFit(t *testing.T) {
	total := 0
	seen := make(map[string]bool)
	for _, def := range DefaultSections() {
		if def.ID == "" {
			t.Fatal("empty section id")
		}
		if seen[def.ID] {
			t.Fatalf("duplicate section id %q", def.ID)
		}
		seen[def.ID] = true
		if def.Version <= 0 {
			t.Fatalf("section %q has no version", def.ID)
		}
		if def.MaxBytes <= 0 || def.MaxBytes > maxSectionBytes {
			t.Fatalf("section %q budget %d out of range", def.ID, def.MaxBytes)
		}
		total += def.MaxBytes
	}
	if total > maxPayloadBytes {
		t.Fatalf("section budgets total %d, over the %d payload cap", total, maxPayloadBytes)
	}
}
