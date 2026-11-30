package profile

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"fmt"
	"time"
)

const (
	kdfPBKDF2SHA256 = 1
	saltLen         = 16
	nonceLen        = 12
	gcmTagLen       = 16

	minIterations    = 100_000
	maxIterations    = 2_000_000
	defaultKDFTarget = 250 * time.Millisecond
)

// kdfTarget is a package variable so tests can avoid a full calibration.
var kdfTarget = defaultKDFTarget

// KDFParams are stored in the protected header so a file can be opened after
// the defaults change.
type KDFParams struct {
	Iterations uint32
	Salt       [saltLen]byte
}

// NewKDFParams returns a fresh salt and an iteration count calibrated to
// target on this machine.
func NewKDFParams(target time.Duration) (KDFParams, error) {
	if target <= 0 {
		target = kdfTarget
	}
	var salt [saltLen]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return KDFParams{}, fmt.Errorf("profile: random salt: %w", err)
	}
	return KDFParams{
		Iterations: CalibrateIterations(target),
		Salt:       salt,
	}, nil
}

// CalibrateIterations picks a PBKDF2 iteration count close to target. The
// result is clamped; a zero target uses the 250 ms default.
func CalibrateIterations(target time.Duration) uint32 {
	if target <= 0 {
		target = defaultKDFTarget
	}
	var salt [saltLen]byte
	if _, err := rand.Read(salt[:]); err != nil {
		return minIterations
	}
	start := time.Now()
	_, _ = pbkdf2.Key(sha256.New, "mob3-calibration", salt[:], minIterations, keyLen)
	elapsed := time.Since(start)
	if elapsed <= 0 {
		return minIterations
	}
	scaled := float64(minIterations) * float64(target) / float64(elapsed)
	if scaled < minIterations {
		return minIterations
	}
	if scaled > maxIterations {
		return maxIterations
	}
	return uint32(scaled + 0.5)
}

// deriveKey turns a password into the AES key. The same password and salt
// always derive the same key.
func deriveKey(password, salt []byte, iterations uint32) ([]byte, error) {
	if iterations < minIterations || iterations > maxIterations {
		return nil, fmt.Errorf("%w: invalid KDF iterations", ErrCorrupt)
	}
	if len(salt) != saltLen {
		return nil, fmt.Errorf("%w: invalid salt", ErrCorrupt)
	}
	key, err := pbkdf2.Key(sha256.New, string(password), salt, int(iterations), keyLen)
	if err != nil {
		return nil, fmt.Errorf("profile: derive key: %w", err)
	}
	return key, nil
}

// sealPayload encrypts plain with AES-256-GCM and the supplied nonce.
func sealPayload(plain, key, nonce, aad []byte) ([]byte, error) {
	if len(nonce) != nonceLen {
		return nil, fmt.Errorf("%w: invalid nonce", ErrCorrupt)
	}
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	return gcm.Seal(nil, nonce, plain, aad), nil
}

// newNonce returns a fresh 96-bit GCM nonce.
func newNonce() ([]byte, error) {
	nonce := make([]byte, nonceLen)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("profile: random nonce: %w", err)
	}
	return nonce, nil
}

// openPayload decrypts ciphertext. Any authentication failure is reported as
// ErrWrongPassword: the format cannot distinguish a bad password from damage.
func openPayload(ciphertext, key, nonce, aad []byte) ([]byte, error) {
	if len(nonce) != nonceLen {
		return nil, fmt.Errorf("%w: invalid nonce", ErrCorrupt)
	}
	gcm, err := newGCM(key)
	if err != nil {
		return nil, err
	}
	plain, err := gcm.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, ErrWrongPassword
	}
	return plain, nil
}

func newGCM(key []byte) (cipher.AEAD, error) {
	if len(key) != keyLen {
		return nil, fmt.Errorf("%w: invalid key length", ErrCorrupt)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("profile: cipher: %w", err)
	}
	return cipher.NewGCM(block)
}

func keysEqual(a, b []byte) bool {
	return subtle.ConstantTimeCompare(a, b) == 1
}
