package profile

import (
	"encoding/binary"
	"fmt"
)

const (
	magicUnprotected = "MOB3U1"
	magicProtected   = "MOB3P1"
	formatVersion    = 1

	unprotectedHeaderLen = len(magicUnprotected) + 1 + 4
	protectedHeaderLen   = len(magicProtected) + 1 + 1 + 4 + saltLen + nonceLen + 4

	maxPayloadBytes = MaxFileBytes - protectedHeaderLen - gcmTagLen
)

// parsedFile is the outer file split into its header and body. The payload is
// still encoded; a protected file is decrypted by Profile.Unlock.
type parsedFile struct {
	kind   Kind
	plain  []byte
	cipher []byte
	nonce  []byte
	aad    []byte
	params KDFParams
}

// parseFile validates the outer format. It rejects unknown versions, bad
// lengths and impossible KDF parameters before any expensive work.
func parseFile(data []byte) (*parsedFile, error) {
	if len(data) < unprotectedHeaderLen {
		return nil, fmt.Errorf("%w: short file", ErrCorrupt)
	}
	magic := string(data[:6])
	if magic != magicUnprotected && magic != magicProtected {
		return nil, fmt.Errorf("%w: bad magic", ErrCorrupt)
	}
	version := data[6]
	if version == 0 {
		return nil, fmt.Errorf("%w: bad version", ErrCorrupt)
	}
	if version > formatVersion {
		return nil, ErrUnsupported
	}

	if magic == magicUnprotected {
		n := binary.BigEndian.Uint32(data[7:11])
		body := data[unprotectedHeaderLen:]
		if uint64(n) != uint64(len(body)) {
			return nil, fmt.Errorf("%w: bad payload length", ErrCorrupt)
		}
		if len(body) > maxPayloadBytes {
			return nil, ErrTooLarge
		}
		return &parsedFile{kind: KindUnprotected, plain: body}, nil
	}

	if len(data) < protectedHeaderLen {
		return nil, fmt.Errorf("%w: short protected header", ErrCorrupt)
	}
	if kdf := data[7]; kdf != kdfPBKDF2SHA256 {
		return nil, fmt.Errorf("%w: unknown KDF", ErrCorrupt)
	}
	iterations := binary.BigEndian.Uint32(data[8:12])
	if iterations < minIterations {
		return nil, fmt.Errorf("%w: bad KDF iterations", ErrCorrupt)
	}
	if iterations > maxIterations {
		return nil, ErrUnsupported
	}
	var params KDFParams
	params.Iterations = iterations
	copy(params.Salt[:], data[12:12+saltLen])
	nonce := data[12+saltLen : 12+saltLen+nonceLen]
	n := binary.BigEndian.Uint32(data[12+saltLen+nonceLen : protectedHeaderLen])
	body := data[protectedHeaderLen:]
	if uint64(n) != uint64(len(body)) {
		return nil, fmt.Errorf("%w: bad cipher length", ErrCorrupt)
	}
	if n < gcmTagLen || n > uint32(maxPayloadBytes+gcmTagLen) {
		return nil, fmt.Errorf("%w: impossible cipher length", ErrCorrupt)
	}
	return &parsedFile{
		kind:   KindProtected,
		cipher: body,
		nonce:  nonce,
		aad:    data[:protectedHeaderLen],
		params: params,
	}, nil
}

func encodeUnprotected(payload []byte) ([]byte, error) {
	if len(payload) > maxPayloadBytes {
		return nil, ErrTooLarge
	}
	out := make([]byte, unprotectedHeaderLen+len(payload))
	copy(out, magicUnprotected)
	out[6] = formatVersion
	binary.BigEndian.PutUint32(out[7:11], uint32(len(payload)))
	copy(out[unprotectedHeaderLen:], payload)
	return out, nil
}

func encodeProtected(payload, key []byte, params KDFParams) ([]byte, error) {
	if len(payload) > maxPayloadBytes {
		return nil, ErrTooLarge
	}
	nonce, err := newNonce()
	if err != nil {
		return nil, err
	}
	header := make([]byte, protectedHeaderLen)
	copy(header, magicProtected)
	header[6] = formatVersion
	header[7] = kdfPBKDF2SHA256
	binary.BigEndian.PutUint32(header[8:12], params.Iterations)
	copy(header[12:12+saltLen], params.Salt[:])
	copy(header[12+saltLen:12+saltLen+nonceLen], nonce)
	binary.BigEndian.PutUint32(header[12+saltLen+nonceLen:protectedHeaderLen], uint32(len(payload)+gcmTagLen))

	// The header is the AAD, so it must be complete before sealing.
	ciphertext, err := sealPayload(payload, key, nonce, header)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, len(header)+len(ciphertext))
	out = append(out, header...)
	out = append(out, ciphertext...)
	return out, nil
}
