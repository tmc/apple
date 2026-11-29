//go:build darwin

package enclave

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"math"
)

const (
	envelopeVersion    = 1
	envelopeFixedBytes = 4 + 1 + 2 + 1 // magic + version + wrappedDEKLen + nonceLen
	dekSize            = 32            // AES-256
	gcmNonceSize       = 12
)

var envelopeMagic = [4]byte{'E', 'N', 'C', 'L'}

// SealPayload encrypts plaintext of arbitrary size using a hybrid envelope:
// an ephemeral random 32-byte AES-256 data-encryption key (DEK) is wrapped
// under pub using P-256 ECIES (X9.63 SHA-256 + AES-GCM with variable IV), and
// plaintext is encrypted with AES-256-GCM bound to both the envelope header
// and aad.
//
// pub must be a 65-byte uncompressed ANSI X9.63 P-256 public key as returned
// by [Key.PublicKeyBytes].
func SealPayload(pub, plaintext, aad []byte) ([]byte, error) {
	s, err := loadSyms()
	if err != nil {
		return nil, err
	}
	pubKey, err := importPublicKey(s, pub)
	if err != nil {
		return nil, err
	}
	defer cfRelease(uintptr(pubKey))

	dek := make([]byte, dekSize)
	defer clear(dek)
	if _, err := rand.Read(dek); err != nil {
		return nil, fmt.Errorf("enclave: generate DEK: %w", err)
	}

	wrappedDEK, err := encryptECIES(pubKey, dek)
	if err != nil {
		return nil, err
	}
	if len(wrappedDEK) > math.MaxUint16 {
		return nil, fmt.Errorf("enclave: wrapped DEK exceeds maximum length (%d)", len(wrappedDEK))
	}

	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, fmt.Errorf("enclave: init AES-256: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("enclave: init AES-GCM: %w", err)
	}

	headerLen := envelopeFixedBytes + len(wrappedDEK) + gcmNonceSize
	out := make([]byte, headerLen, headerLen+len(plaintext)+gcm.Overhead())
	copy(out[0:4], envelopeMagic[:])
	out[4] = envelopeVersion
	binary.BigEndian.PutUint16(out[5:7], uint16(len(wrappedDEK)))
	out[7] = gcmNonceSize
	copy(out[8:8+len(wrappedDEK)], wrappedDEK)
	nonce := out[8+len(wrappedDEK) : headerLen]
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("enclave: generate GCM nonce: %w", err)
	}

	header := out[:headerLen]
	fullAAD := buildEnvelopeAAD(header, aad)
	out = gcm.Seal(out, nonce, plaintext, fullAAD)
	return out, nil
}

// OpenPayload unwraps and decrypts a hybrid envelope produced by [SealPayload]
// using key. Both the envelope header and aad are authenticated; any tampering
// with the header, wrapped DEK, ciphertext, or aad fails closed with an error
// wrapping [ErrAuthFailed] (or [ErrInvalidEnvelope] if structurally malformed).
func OpenPayload(key *Key, sealed, aad []byte) ([]byte, error) {
	if key == nil {
		return nil, ErrClosed
	}
	if len(sealed) < envelopeFixedBytes {
		return nil, fmt.Errorf("%w: envelope too short (%d bytes)", ErrInvalidEnvelope, len(sealed))
	}
	if !bytes.Equal(sealed[0:4], envelopeMagic[:]) {
		return nil, fmt.Errorf("%w: bad magic", ErrInvalidEnvelope)
	}
	if sealed[4] != envelopeVersion {
		return nil, fmt.Errorf("%w: unsupported version %d", ErrInvalidEnvelope, sealed[4])
	}

	wrappedLen := int(binary.BigEndian.Uint16(sealed[5:7]))
	nonceLen := int(sealed[7])
	if wrappedLen == 0 || nonceLen != gcmNonceSize {
		return nil, fmt.Errorf("%w: invalid header lengths (wrapped=%d, nonce=%d)", ErrInvalidEnvelope, wrappedLen, nonceLen)
	}

	headerLen := envelopeFixedBytes + wrappedLen + nonceLen
	if len(sealed) < headerLen+16 {
		return nil, fmt.Errorf("%w: truncated ciphertext", ErrInvalidEnvelope)
	}

	wrappedDEK := sealed[envelopeFixedBytes : envelopeFixedBytes+wrappedLen]
	nonce := sealed[envelopeFixedBytes+wrappedLen : headerLen]
	ciphertext := sealed[headerLen:]
	header := sealed[:headerLen]

	dek, err := key.UnsealDEK(wrappedDEK)
	if err != nil {
		return nil, err
	}
	defer clear(dek)

	if len(dek) != dekSize {
		return nil, fmt.Errorf("%w: unexpected DEK size %d", ErrAuthFailed, len(dek))
	}

	block, err := aes.NewCipher(dek)
	if err != nil {
		return nil, fmt.Errorf("enclave: init AES-256: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("enclave: init AES-GCM: %w", err)
	}

	fullAAD := buildEnvelopeAAD(header, aad)
	plaintext, err := gcm.Open(nil, nonce, ciphertext, fullAAD)
	if err != nil {
		return nil, fmt.Errorf("%w: AES-GCM open: %v", ErrAuthFailed, err)
	}
	return plaintext, nil
}

// buildEnvelopeAAD binds the full envelope header and caller-supplied AAD so
// that any modification to the header, wrapped DEK, nonce, or AAD fails GCM
// authentication.
func buildEnvelopeAAD(header, aad []byte) []byte {
	buf := make([]byte, len(header)+8+len(aad))
	copy(buf, header)
	binary.BigEndian.PutUint64(buf[len(header):len(header)+8], uint64(len(aad)))
	copy(buf[len(header)+8:], aad)
	return buf
}
