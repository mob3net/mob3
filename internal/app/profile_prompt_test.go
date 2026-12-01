package app

import "testing"

func TestContinueLockedKey(t *testing.T) {
	cases := []struct {
		key  byte
		cont bool
		ok   bool
	}{
		{'\r', true, true},
		{'\n', true, true},
		{'y', true, true},
		{'Y', true, true},
		{0x1b, false, true}, // Esc
		{0x03, false, true}, // Ctrl-C
		{'n', false, true},
		{'N', false, true},
		{'x', false, false},
		{' ', false, false},
	}
	for _, c := range cases {
		cont, ok := continueLockedKey(c.key)
		if cont != c.cont || ok != c.ok {
			t.Fatalf("continueLockedKey(%q) = (%v, %v), want (%v, %v)", c.key, cont, ok, c.cont, c.ok)
		}
	}
}
