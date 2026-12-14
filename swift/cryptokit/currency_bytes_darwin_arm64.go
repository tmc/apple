//go:build darwin && arm64

package cryptokit

import "github.com/tmc/apple/swift/foundation"

// NewSymmetricKeyBytes copies raw bytes into a key. For AES-GCM use 16,
// 24 or 32 bytes. Call Close on the key when done.
func NewSymmetricKeyBytes(key []byte) (*SymmetricKey, error) {
	data, err := foundation.NewData(key)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	return NewSymmetricKeyData(data)
}

// AESGCMSealBytes seals plaintext using key and nonce. If nonce is nil,
// CryptoKit generates a fresh nonce. Never reuse a nonce with the same key.
// Call Close on the returned sealed box when done.
func AESGCMSealBytes(plaintext []byte, key *SymmetricKey, nonce *AESGCMNonce) (*AESGCMSealedBox, error) {
	data, err := foundation.NewData(plaintext)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	return AESGCMSealUsingNonce(data, key, nonce)
}
