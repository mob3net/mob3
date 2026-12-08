package engine

import "testing"

func TestViewportLengthVariants(t *testing.T) {
	for _, tc := range []struct {
		value string
		unit  Unit
	}{
		{"10vh", UnitVH}, {"10dvh", UnitVH}, {"10svh", UnitVH}, {"10lvh", UnitVH},
		{"10vw", UnitVW}, {"10dvw", UnitVW}, {"10svw", UnitVW}, {"10lvw", UnitVW},
	} {
		l := ParseLength(tc.value, 16)
		if !l.Set || l.U != tc.unit || l.V != 10 {
			t.Errorf("%s = %+v, want 10 in unit %v", tc.value, l, tc.unit)
		}
	}
}
