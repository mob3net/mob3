package engine

import (
	"math"

	"github.com/grafana/sobek"
)

// Native helpers copy or iterate values from page script. These caps keep a
// forged `.length` from reaching a huge Go allocation or an uninterruptible
// loop before the VM watchdog can run.
const (
	maxJSBufferBytes       = 64 << 20
	maxJSBlobBytes         = 64 << 20
	maxJSCryptoBytes       = 65536
	maxJSHeaderEntries     = 1 << 16
	maxJSCollectionEntries = 1 << 16
	maxJSCloneDepth        = 32
	maxJSCloneItems        = 1 << 16
	maxJSCloneBytes        = 64 << 20
	maxImageDataPixels     = 1 << 24
)

// jsSafeLength reads an array-like length. It accepts a missing value as zero
// and rejects negative, non-finite or oversized values.
func jsSafeLength(v sobek.Value, max int) (int, bool) {
	if v == nil || sobek.IsUndefined(v) || sobek.IsNull(v) {
		return 0, true
	}
	f := v.ToFloat()
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > float64(max) {
		return 0, false
	}
	return int(f), true
}

func jsSafeObjectLength(o *sobek.Object, max int) (int, bool) {
	if o == nil {
		return 0, true
	}
	return jsSafeLength(o.Get("length"), max)
}

// jsSafeDimension reads one non-negative canvas dimension. It rejects the
// non-finite and oversized values that would overflow width*height*4.
func jsSafeDimension(v sobek.Value, max int) (int, bool) {
	if v == nil || sobek.IsUndefined(v) || sobek.IsNull(v) {
		return 0, true
	}
	f := v.ToFloat()
	if math.IsNaN(f) || math.IsInf(f, 0) || f < 0 || f > float64(max) {
		return 0, false
	}
	return int(f), true
}

// nativeAborted reports an out-of-band stop while native code is running. The
// sobek interrupt only lands between bytecode instructions, so long Go loops
// must poll this themselves.
func (j *jsRuntime) nativeAborted() bool {
	if j == nil {
		return true
	}
	if j.stopScripts.Load() || j.deadlineExpired() {
		return true
	}
	return j.host != nil && j.host.AbortGen() != j.callAbortGen.Load()
}
