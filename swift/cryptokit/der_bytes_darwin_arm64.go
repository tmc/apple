//go:build darwin && arm64

package cryptokit

import "github.com/tmc/apple/swift/foundation"

func parseDERBytes[T any](der []byte, parse func(*foundation.Data) (T, error)) (T, error) {
	data, err := foundation.NewData(der)
	if err != nil {
		var zero T
		return zero, err
	}
	defer data.Close()
	return parse(data)
}

// NewP256SigningPrivateKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP256SigningPrivateKeyDerRepresentationBytes(der []byte) (*P256SigningPrivateKey, error) {
	return parseDERBytes(der, NewP256SigningPrivateKeyDerRepresentation)
}

// NewP256SigningPublicKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP256SigningPublicKeyDerRepresentationBytes(der []byte) (*P256SigningPublicKey, error) {
	return parseDERBytes(der, NewP256SigningPublicKeyDerRepresentation)
}

// NewP256KeyAgreementPrivateKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP256KeyAgreementPrivateKeyDerRepresentationBytes(der []byte) (*P256KeyAgreementPrivateKey, error) {
	return parseDERBytes(der, NewP256KeyAgreementPrivateKeyDerRepresentation)
}

// NewP256KeyAgreementPublicKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP256KeyAgreementPublicKeyDerRepresentationBytes(der []byte) (*P256KeyAgreementPublicKey, error) {
	return parseDERBytes(der, NewP256KeyAgreementPublicKeyDerRepresentation)
}

// NewP384SigningPrivateKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP384SigningPrivateKeyDerRepresentationBytes(der []byte) (*P384SigningPrivateKey, error) {
	return parseDERBytes(der, NewP384SigningPrivateKeyDerRepresentation)
}

// NewP384SigningPublicKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP384SigningPublicKeyDerRepresentationBytes(der []byte) (*P384SigningPublicKey, error) {
	return parseDERBytes(der, NewP384SigningPublicKeyDerRepresentation)
}

// NewP384KeyAgreementPrivateKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP384KeyAgreementPrivateKeyDerRepresentationBytes(der []byte) (*P384KeyAgreementPrivateKey, error) {
	return parseDERBytes(der, NewP384KeyAgreementPrivateKeyDerRepresentation)
}

// NewP384KeyAgreementPublicKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP384KeyAgreementPublicKeyDerRepresentationBytes(der []byte) (*P384KeyAgreementPublicKey, error) {
	return parseDERBytes(der, NewP384KeyAgreementPublicKeyDerRepresentation)
}

// NewP521SigningPrivateKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP521SigningPrivateKeyDerRepresentationBytes(der []byte) (*P521SigningPrivateKey, error) {
	return parseDERBytes(der, NewP521SigningPrivateKeyDerRepresentation)
}

// NewP521SigningPublicKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP521SigningPublicKeyDerRepresentationBytes(der []byte) (*P521SigningPublicKey, error) {
	return parseDERBytes(der, NewP521SigningPublicKeyDerRepresentation)
}

// NewP521KeyAgreementPrivateKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP521KeyAgreementPrivateKeyDerRepresentationBytes(der []byte) (*P521KeyAgreementPrivateKey, error) {
	return parseDERBytes(der, NewP521KeyAgreementPrivateKeyDerRepresentation)
}

// NewP521KeyAgreementPublicKeyDerRepresentationBytes parses a DER-encoded key.
// Call Close on the returned key when done.
func NewP521KeyAgreementPublicKeyDerRepresentationBytes(der []byte) (*P521KeyAgreementPublicKey, error) {
	return parseDERBytes(der, NewP521KeyAgreementPublicKeyDerRepresentation)
}
