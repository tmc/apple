//go:build darwin && arm64

package cryptokit

import "github.com/tmc/apple/swift/foundation"

// NewSymmetricKeyBytes creates a key from its raw bytes. Call Close when done.
func NewSymmetricKeyBytes(key []byte) (*SymmetricKey, error) {
	data, err := foundation.NewData(key)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	return NewSymmetricKeyData(data)
}

// AESGCMSealBytes seals plaintext using key and nonce. Never reuse a nonce
// with the same key. Call Close on the returned sealed box when done.
func AESGCMSealBytes(plaintext []byte, key *SymmetricKey, nonce *AESGCMNonce) (*AESGCMSealedBox, error) {
	data, err := foundation.NewData(plaintext)
	if err != nil {
		return nil, err
	}
	defer data.Close()
	return AESGCMSealUsingNonce(data, key, nonce)
}
