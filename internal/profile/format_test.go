package profile

import (
	"bytes"
	"errors"
	"testing"
)

func samplePayload(t *testing.T) []byte {
	t.Helper()
	p := NewPayload()
	if err := p.Set("settings", 1, map[string]any{"dark": true, "zoom": 100}); err != nil {
		t.Fatalf("set settings: %v", err)
	}
	data, err := encodePayload(p, DefaultSections())
	if err != nil {
		t.Fatalf("encode payload: %v", err)
	}
	return data
}

func sampleParams() KDFParams {
	var salt [saltLen]byte
	for i := range salt {
		salt[i] = byte(i + 1)
	}
	return KDFParams{Iterations: minIterations, Salt: salt}
}

func sampleKey(t *testing.T, params KDFParams) []byte {
	t.Helper()
	key, err := deriveKey([]byte("abcd"), params.Salt[:], params.Iterations)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	return key
}

func FuzzParseFile(f *testing.F) {
	payload := []byte(`{"schema":1,"sections":{}}`)
	plain, err := encodeUnprotected(payload)
	if err != nil {
		f.Fatalf("encode unprotected seed: %v", err)
	}
	f.Add(plain)
	params := KDFParams{Iterations: minIterations}
	for i := range params.Salt {
		params.Salt[i] = byte(i + 1)
	}
	protected, err := encodeProtected(payload, make([]byte, keyLen), params)
	if err != nil {
		f.Fatalf("encode protected seed: %v", err)
	}
	f.Add(protected)
	f.Add([]byte{})
	f.Add([]byte("MOB3U1"))
	f.Add([]byte("MOB3P1"))

	f.Fuzz(func(t *testing.T, b []byte) {
		pf, err := parseFile(b)
		if err != nil {
			return
		}
		switch pf.kind {
		case KindUnprotected:
			if len(pf.plain) != len(b)-unprotectedHeaderLen {
				t.Fatalf("plain body = %d for input %d", len(pf.plain), len(b))
			}
		case KindProtected:
			if len(pf.cipher) < gcmTagLen {
				t.Fatalf("cipher = %d shorter than the GCM tag", len(pf.cipher))
			}
			if len(pf.aad) != protectedHeaderLen {
				t.Fatalf("AAD = %d, want %d", len(pf.aad), protectedHeaderLen)
			}
		default:
			t.Fatalf("parsed unknown kind %v", pf.kind)
		}
	})
}

func TestUnprotectedRoundTrip(t *testing.T) {
	payload := samplePayload(t)
	raw, err := encodeUnprotected(payload)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	pf, err := parseFile(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pf.kind != KindUnprotected {
		t.Fatalf("kind = %v", pf.kind)
	}
	if !bytes.Equal(pf.plain, payload) {
		t.Fatal("payload changed")
	}
}

func TestProtectedRoundTrip(t *testing.T) {
	payload := samplePayload(t)
	params := sampleParams()
	key := sampleKey(t, params)
	raw, err := encodeProtected(payload, key, params)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	pf, err := parseFile(raw)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if pf.kind != KindProtected {
		t.Fatalf("kind = %v", pf.kind)
	}
	if pf.params != params {
		t.Fatalf("params = %+v, want %+v", pf.params, params)
	}
	plain, err := openPayload(pf.cipher, key, pf.nonce, pf.aad)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if !bytes.Equal(plain, payload) {
		t.Fatal("payload changed")
	}
}

func TestProtectedNoncesDiffer(t *testing.T) {
	payload := samplePayload(t)
	params := sampleParams()
	key := sampleKey(t, params)
	a, err := encodeProtected(payload, key, params)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	b, err := encodeProtected(payload, key, params)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	start := 12 + saltLen
	nonceA := a[start : start+nonceLen]
	nonceB := b[start : start+nonceLen]
	if bytes.Equal(nonceA, nonceB) {
		t.Fatal("two writes reused a nonce")
	}
}

func TestParseFileRejectsBadInput(t *testing.T) {
	payload := samplePayload(t)
	unprotected, err := encodeUnprotected(payload)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	params := sampleParams()
	protected, err := encodeProtected(payload, sampleKey(t, params), params)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}

	mutate := func(src []byte, at int, value byte) []byte {
		out := append([]byte(nil), src...)
		out[at] = value
		return out
	}
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{"empty", nil, ErrCorrupt},
		{"short", unprotected[:10], ErrCorrupt},
		{"bad magic", mutate(unprotected, 0, 'X'), ErrCorrupt},
		{"version zero", mutate(unprotected, 6, 0), ErrCorrupt},
		{"future version", mutate(unprotected, 6, formatVersion+1), ErrUnsupported},
		{"bad payload length", mutate(unprotected, 10, unprotected[10]+1), ErrCorrupt},
		{"protected short", protected[:protectedHeaderLen-1], ErrCorrupt},
		{"bad kdf", mutate(protected, 7, 9), ErrCorrupt},
		{"low iterations", mutate(protected, 11, 0), ErrCorrupt},
		{"high iterations", mutate(protected, 8, 0xff), ErrUnsupported},
		{"bad cipher length", mutate(protected, protectedHeaderLen-1, protected[protectedHeaderLen-1]+1), ErrCorrupt},
		{"trailing byte", append(append([]byte(nil), unprotected...), 0), ErrCorrupt},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parseFile(tt.data)
			if !errors.Is(err, tt.want) {
				t.Fatalf("err = %v, want %v", err, tt.want)
			}
		})
	}
}

func TestEncodeUnprotectedTooLarge(t *testing.T) {
	if _, err := encodeUnprotected(make([]byte, maxPayloadBytes+1)); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("err = %v", err)
	}
}
