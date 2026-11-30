package profile

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func testKey(t *testing.T) []byte {
	t.Helper()
	key := make([]byte, keyLen)
	for i := range key {
		key[i] = byte(i)
	}
	return key
}

func testNonce(t *testing.T) []byte {
	t.Helper()
	nonce, err := newNonce()
	if err != nil {
		t.Fatalf("nonce: %v", err)
	}
	return nonce
}

func TestDeriveKeyDeterministic(t *testing.T) {
	salt := []byte("0123456789abcdef")
	a, err := deriveKey([]byte("abcd"), salt, minIterations)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	b, err := deriveKey([]byte("abcd"), salt, minIterations)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if !bytes.Equal(a, b) {
		t.Fatal("same password and salt derived different keys")
	}
	c, err := deriveKey([]byte("abce"), salt, minIterations)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if bytes.Equal(a, c) {
		t.Fatal("different passwords derived the same key")
	}
	d, err := deriveKey([]byte("abcd"), []byte("fedcba9876543210"), minIterations)
	if err != nil {
		t.Fatalf("derive: %v", err)
	}
	if bytes.Equal(a, d) {
		t.Fatal("different salts derived the same key")
	}
}

func TestDeriveKeyRejectsBadParams(t *testing.T) {
	salt := []byte("0123456789abcdef")
	if _, err := deriveKey([]byte("abcd"), salt, minIterations-1); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("short iterations: %v", err)
	}
	if _, err := deriveKey([]byte("abcd"), salt[:8], minIterations); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("short salt: %v", err)
	}
}

func TestCalibrateIterations(t *testing.T) {
	for _, target := range []time.Duration{0, time.Millisecond, 50 * time.Millisecond} {
		got := CalibrateIterations(target)
		if got < minIterations || got > maxIterations {
			t.Fatalf("target %v: iterations %d out of range", target, got)
		}
	}
}

func TestSealOpenRoundTrip(t *testing.T) {
	key := testKey(t)
	plain := []byte(`{"hello":"world"}`)
	aad := []byte("header")
	nonce := testNonce(t)

	ciphertext, err := sealPayload(plain, key, nonce, aad)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}
	got, err := openPayload(ciphertext, key, nonce, aad)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("open = %q, want %q", got, plain)
	}
}

func TestOpenPayloadRejectsTampering(t *testing.T) {
	key := testKey(t)
	plain := []byte("payload")
	aad := []byte("header")
	nonce := testNonce(t)
	ciphertext, err := sealPayload(plain, key, nonce, aad)
	if err != nil {
		t.Fatalf("seal: %v", err)
	}

	tampered := append([]byte(nil), ciphertext...)
	tampered[0] ^= 0xff
	if _, err := openPayload(tampered, key, nonce, aad); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("tampered ciphertext: %v", err)
	}
	if _, err := openPayload(ciphertext, key, nonce, []byte("other")); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("tampered aad: %v", err)
	}
	wrong := append([]byte(nil), key...)
	wrong[0] ^= 0xff
	if _, err := openPayload(ciphertext, wrong, nonce, aad); !errors.Is(err, ErrWrongPassword) {
		t.Fatalf("wrong key: %v", err)
	}
	if _, err := openPayload(ciphertext, key, nonce[:8], aad); !errors.Is(err, ErrCorrupt) {
		t.Fatalf("bad nonce: %v", err)
	}
}
