// Package profile stores MOB3's optional persistent state in a single file.
//
// The package is deliberately small and standard-library only. It provides an
// outer file format with an optional AES-256-GCM layer, a versioned JSON
// payload made of independent sections, atomic replacement, and an exclusive
// lock for a profile directory.
//
// It is used only by the parent process. The engine never imports this package
// and keeps no filesystem access.
package profile

import "errors"

// Kind identifies the outer file variant.
type Kind uint8

const (
	// KindUnprotected is plaintext JSON at file mode 0600.
	KindUnprotected Kind = iota + 1
	// KindProtected is AES-256-GCM over the JSON payload.
	KindProtected
)

// Limits shared by the file format, the payload and the caller.
const (
	// MinPasswordLen is the shortest accepted profile password. A numeric PIN
	// is allowed on purpose; the UI warns below 12 characters.
	MinPasswordLen = 4
	// MaxFileBytes caps the whole file, encrypted or not, before decryption
	// and parsing. The registry budgets stay below it.
	MaxFileBytes = 16 << 20
	// keyLen is the AES-256 key size derived from the password.
	keyLen = 32
)

// Sentinel errors. Callers should map these to user-facing text; wrapped
// errors keep the underlying detail for the console and logs.
var (
	ErrCorrupt         = errors.New("profile: corrupt or unsupported data")
	ErrTooLarge        = errors.New("profile: exceeds the size limit")
	ErrUnsupported     = errors.New("profile: written by a newer MOB3")
	ErrWrongPassword   = errors.New("profile: wrong password or damaged file")
	ErrExists          = errors.New("profile: already exists")
	ErrLocked          = errors.New("profile: in use by another process")
	ErrUnsafePath      = errors.New("profile: unsafe path")
	ErrWeakPassword    = errors.New("profile: password too short")
	ErrUnlockRequired  = errors.New("profile: password required")
	ErrLockUnsupported = errors.New("profile: locking is not supported on this platform")
)
