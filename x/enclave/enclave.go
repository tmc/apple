//go:build darwin

package enclave

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/security"
)

const (
	// errSecMissingEntitlement is macOS Security.framework's OSStatus when a
	// binary lacks the keychain-access-groups / application-identifier
	// entitlement required for Secure Enclave and Data Protection Keychain keys.
	errSecMissingEntitlement = -34018

	// p256PublicKeySize is the length of an uncompressed ANSI X9.63 P-256
	// public key (0x04 || X || Y).
	p256PublicKeySize = 65
)

var (
	// ErrHardwareUnavailable is returned when Options.RequireHardware is true
	// and Secure Enclave key creation is not available in the current process.
	ErrHardwareUnavailable = errors.New("enclave: secure enclave unavailable")

	// ErrClosed is returned when operating on a Key that has been closed.
	ErrClosed = errors.New("enclave: key closed")

	// ErrInvalidDigest is returned when a digest passed to Sign or Verify is
	// not a 32-byte SHA-256 digest.
	ErrInvalidDigest = errors.New("enclave: digest must be 32 bytes (SHA-256)")

	// ErrInvalidPublicKey is returned when an X9.63 P-256 public key is
	// malformed or rejected by Security.framework.
	ErrInvalidPublicKey = errors.New("enclave: invalid P-256 public key")

	// ErrInvalidEnvelope is returned when a sealed payload has a malformed
	// header, unsupported version, or truncated body.
	ErrInvalidEnvelope = errors.New("enclave: invalid sealed envelope")

	// ErrAuthFailed is returned when signature verification, ECIES decryption,
	// or AES-GCM authentication fails.
	ErrAuthFailed = errors.New("enclave: authentication failed")
)

// ProbeResult describes Secure Enclave key availability in the current process.
type ProbeResult struct {
	// Available is true if the current process can create an ephemeral P-256
	// key in the Secure Enclave.
	Available bool

	// Reason explains why Secure Enclave key creation failed when Available is
	// false. Empty when Available is true.
	Reason string

	// OSStatus is the Security.framework error code returned during probing
	// when Available is false, or 0 when Available is true.
	OSStatus int
}

// Options configures [Generate].
type Options struct {
	// RequireHardware fails key generation with [ErrHardwareUnavailable]
	// instead of falling back to an ephemeral software P-256 SecKey when the
	// Secure Enclave is unavailable in the current process.
	RequireHardware bool

	// ApplicationTag optionally attaches a private application tag to the key.
	ApplicationTag []byte
}

// Key holds a macOS Security.framework P-256 key pair backed either by the
// Secure Enclave or by an ephemeral software SecKey.
//
// A Key must be released with [Key.Close] when no longer needed. All methods
// are safe for concurrent use.
type Key struct {
	mu       sync.RWMutex
	priv     security.SecKeyRef
	pub      security.SecKeyRef
	pubBytes []byte
	hardware bool
	closed   bool
}

// Probe tests whether the current process can create an ephemeral P-256 key in
// the Secure Enclave. If creation succeeds, the probe key is immediately
// released.
func Probe() ProbeResult {
	s, err := loadSyms()
	if err != nil {
		return ProbeResult{
			Available: false,
			Reason:    err.Error(),
		}
	}
	priv, code, desc := createHardwareKey(s, nil)
	if priv != 0 {
		cfRelease(uintptr(priv))
		return ProbeResult{Available: true}
	}
	return ProbeResult{
		Available: false,
		Reason:    formatHardwareReason(code, desc),
		OSStatus:  code,
	}
}

// Generate creates a new ephemeral P-256 key pair.
//
// It first attempts to create a hardware-backed key in the Secure Enclave. If
// that fails and opts.RequireHardware is false, it falls back to an ephemeral
// software P-256 SecKey created via SecKeyCreateRandomKey. Call
// [Key.IsHardwareBacked] to check which backing was used.
func Generate(opts Options) (*Key, error) {
	s, err := loadSyms()
	if err != nil {
		return nil, err
	}

	priv, code, desc := createHardwareKey(s, opts.ApplicationTag)
	hardware := priv != 0
	if !hardware {
		if opts.RequireHardware {
			return nil, fmt.Errorf("%w: %s", ErrHardwareUnavailable, formatHardwareReason(code, desc))
		}
		priv, code, desc = createSoftwareKey(s, opts.ApplicationTag)
		if priv == 0 {
			return nil, fmt.Errorf("enclave: generate software P-256 key (OSStatus %d): %s", code, desc)
		}
	}

	pub := security.SecKeyCopyPublicKey(priv)
	if pub == 0 {
		cfRelease(uintptr(priv))
		return nil, fmt.Errorf("enclave: copy public key failed")
	}

	var cfErr corefoundation.CFErrorRef
	pubData := security.SecKeyCopyExternalRepresentation(pub, &cfErr)
	if pubData == 0 {
		errCode, errDesc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		cfRelease(uintptr(pub))
		cfRelease(uintptr(priv))
		return nil, fmt.Errorf("enclave: export public key (OSStatus %d): %s", errCode, errDesc)
	}
	pubBytes := cfDataToBytes(pubData)
	cfRelease(uintptr(pubData))

	if len(pubBytes) != p256PublicKeySize || pubBytes[0] != 0x04 {
		cfRelease(uintptr(pub))
		cfRelease(uintptr(priv))
		return nil, fmt.Errorf("enclave: unexpected public key representation (len=%d)", len(pubBytes))
	}

	return &Key{
		priv:     priv,
		pub:      pub,
		pubBytes: pubBytes,
		hardware: hardware,
	}, nil
}

// IsHardwareBacked reports whether k is backed by the Secure Enclave hardware
// token rather than an ephemeral software SecKey.
func (k *Key) IsHardwareBacked() bool {
	if k == nil {
		return false
	}
	return k.hardware
}

// PublicKeyBytes returns a copy of the 65-byte uncompressed ANSI X9.63 P-256
// public key (0x04 || X || Y). Returns nil if k is nil or closed.
func (k *Key) PublicKeyBytes() []byte {
	if k == nil {
		return nil
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.closed {
		return nil
	}
	out := make([]byte, len(k.pubBytes))
	copy(out, k.pubBytes)
	return out
}

// Sign signs a 32-byte SHA-256 digest using ECDSA-SHA256 (X9.62 DER-encoded
// signature).
func (k *Key) Sign(digest []byte) ([]byte, error) {
	if len(digest) != sha256.Size {
		return nil, ErrInvalidDigest
	}
	if k == nil {
		return nil, ErrClosed
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.closed {
		return nil, ErrClosed
	}

	inData := cfDataFromBytes(digest)
	if inData == 0 {
		return nil, fmt.Errorf("enclave: allocate CFData for digest")
	}
	defer cfRelease(uintptr(inData))

	var cfErr corefoundation.CFErrorRef
	sigData := security.SecKeyCreateSignature(k.priv, security.KSecKeyAlgorithmECDSASignatureDigestX962SHA256, inData, &cfErr)
	if sigData == 0 {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return nil, fmt.Errorf("enclave: sign digest (OSStatus %d): %s", code, desc)
	}
	defer cfRelease(uintptr(sigData))

	return cfDataToBytes(sigData), nil
}

// Verify checks an X9.62 DER-encoded ECDSA signature over a 32-byte SHA-256
// digest using k's public key. It returns nil if valid or an error wrapping
// [ErrAuthFailed] if verification fails.
func (k *Key) Verify(digest, sig []byte) error {
	if len(digest) != sha256.Size {
		return ErrInvalidDigest
	}
	if len(sig) == 0 {
		return fmt.Errorf("%w: empty signature", ErrAuthFailed)
	}
	if k == nil {
		return ErrClosed
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.closed {
		return ErrClosed
	}

	digestData := cfDataFromBytes(digest)
	if digestData == 0 {
		return fmt.Errorf("enclave: allocate CFData for digest")
	}
	defer cfRelease(uintptr(digestData))

	sigData := cfDataFromBytes(sig)
	if sigData == 0 {
		return fmt.Errorf("enclave: allocate CFData for signature")
	}
	defer cfRelease(uintptr(sigData))

	var cfErr corefoundation.CFErrorRef
	ok := security.SecKeyVerifySignature(k.pub, security.KSecKeyAlgorithmECDSASignatureDigestX962SHA256, digestData, sigData, &cfErr)
	if !ok {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return fmt.Errorf("%w: verify signature (OSStatus %d): %s", ErrAuthFailed, code, desc)
	}
	if cfErr != 0 {
		cfRelease(uintptr(cfErr))
	}
	return nil
}

// SealDEK wraps a data-encryption key (typically 32 bytes for AES-256) using
// P-256 ECIES (X9.63 SHA-256 + AES-GCM with variable IV) under k's public key.
func (k *Key) SealDEK(dek []byte) ([]byte, error) {
	if len(dek) == 0 {
		return nil, fmt.Errorf("enclave: dek is empty")
	}
	if k == nil {
		return nil, ErrClosed
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.closed {
		return nil, ErrClosed
	}

	return encryptECIES(k.pub, dek)
}

// UnsealDEK unwraps an ECIES-encrypted data-encryption key using k's private
// key. It returns an error wrapping [ErrAuthFailed] if decryption or
// authentication fails.
func (k *Key) UnsealDEK(wrapped []byte) ([]byte, error) {
	if len(wrapped) == 0 {
		return nil, fmt.Errorf("%w: empty wrapped DEK", ErrAuthFailed)
	}
	if k == nil {
		return nil, ErrClosed
	}
	k.mu.RLock()
	defer k.mu.RUnlock()
	if k.closed {
		return nil, ErrClosed
	}

	inData := cfDataFromBytes(wrapped)
	if inData == 0 {
		return nil, fmt.Errorf("enclave: allocate CFData for wrapped DEK")
	}
	defer cfRelease(uintptr(inData))

	var cfErr corefoundation.CFErrorRef
	plainData := security.SecKeyCreateDecryptedData(k.priv, security.KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM, inData, &cfErr)
	if plainData == 0 {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return nil, fmt.Errorf("%w: unseal DEK (OSStatus %d): %s", ErrAuthFailed, code, desc)
	}
	defer cfRelease(uintptr(plainData))

	return cfDataToBytes(plainData), nil
}

// Close releases the underlying Security.framework key references.
// Calling Close more than once is a no-op.
func (k *Key) Close() error {
	if k == nil {
		return nil
	}
	k.mu.Lock()
	defer k.mu.Unlock()
	if k.closed {
		return nil
	}
	k.closed = true
	cfRelease(uintptr(k.pub))
	cfRelease(uintptr(k.priv))
	k.pub = 0
	k.priv = 0
	clear(k.pubBytes)
	k.pubBytes = nil
	return nil
}

func encryptECIES(pub security.SecKeyRef, plaintext []byte) ([]byte, error) {
	inData := cfDataFromBytes(plaintext)
	if inData == 0 {
		return nil, fmt.Errorf("enclave: allocate CFData for ECIES plaintext")
	}
	defer cfRelease(uintptr(inData))

	var cfErr corefoundation.CFErrorRef
	ctData := security.SecKeyCreateEncryptedData(pub, security.KSecKeyAlgorithmECIESEncryptionCofactorVariableIVX963SHA256AESGCM, inData, &cfErr)
	if ctData == 0 {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return nil, fmt.Errorf("enclave: ECIES encrypt (OSStatus %d): %s", code, desc)
	}
	defer cfRelease(uintptr(ctData))

	return cfDataToBytes(ctData), nil
}

func importPublicKey(s *cfSyms, pubBytes []byte) (security.SecKeyRef, error) {
	if len(pubBytes) != p256PublicKeySize || pubBytes[0] != 0x04 {
		return 0, fmt.Errorf("%w: expected 65-byte uncompressed X9.63 key, got %d bytes", ErrInvalidPublicKey, len(pubBytes))
	}

	keyData := cfDataFromBytes(pubBytes)
	if keyData == 0 {
		return 0, fmt.Errorf("enclave: allocate CFData for public key")
	}
	defer cfRelease(uintptr(keyData))

	keySize := cfNumberInt32(256)
	defer cfRelease(uintptr(keySize))

	attrs := cfDict(
		s.kSecAttrKeyType, s.kSecAttrKeyTypeECSECPrimeRandom,
		s.kSecAttrKeyClass, s.kSecAttrKeyClassPublic,
		s.kSecAttrKeySizeInBits, uintptr(keySize),
	)
	defer cfRelease(uintptr(attrs))

	var cfErr corefoundation.CFErrorRef
	pub := security.SecKeyCreateWithData(keyData, attrs, &cfErr)
	if pub == 0 {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return 0, fmt.Errorf("%w: SecKeyCreateWithData (OSStatus %d): %s", ErrInvalidPublicKey, code, desc)
	}
	return pub, nil
}

func createHardwareKey(s *cfSyms, tag []byte) (security.SecKeyRef, int, string) {
	var acErr corefoundation.CFErrorRef
	ac := security.SecAccessControlCreateWithFlags(
		0,
		cfPtr(s.kSecAttrAccessibleWhenUnlockedThisDeviceOnly),
		uint64(security.KSecAccessControlPrivateKeyUsage),
		&acErr,
	)
	if ac == 0 {
		code, desc := cfErrorInfo(acErr)
		cfRelease(uintptr(acErr))
		return 0, code, desc
	}
	defer cfRelease(uintptr(ac))

	privPairs := []uintptr{
		s.kSecAttrIsPermanent, uintptr(corefoundation.KCFBooleanFalse),
		s.kSecAttrAccessControl, uintptr(ac),
	}
	var tagData corefoundation.CFDataRef
	if len(tag) > 0 {
		tagData = cfDataFromBytes(tag)
		defer cfRelease(uintptr(tagData))
		privPairs = append(privPairs, s.kSecAttrApplicationTag, uintptr(tagData))
	}
	privAttrs := cfDict(privPairs...)
	defer cfRelease(uintptr(privAttrs))

	keySize := cfNumberInt32(256)
	defer cfRelease(uintptr(keySize))

	params := cfDict(
		s.kSecAttrKeyType, s.kSecAttrKeyTypeECSECPrimeRandom,
		s.kSecAttrKeySizeInBits, uintptr(keySize),
		s.kSecAttrTokenID, s.kSecAttrTokenIDSecureEnclave,
		s.kSecPrivateKeyAttrs, uintptr(privAttrs),
	)
	defer cfRelease(uintptr(params))

	var cfErr corefoundation.CFErrorRef
	priv := security.SecKeyCreateRandomKey(params, &cfErr)
	if priv == 0 {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return 0, code, desc
	}
	return priv, 0, ""
}

func createSoftwareKey(s *cfSyms, tag []byte) (security.SecKeyRef, int, string) {
	privPairs := []uintptr{
		s.kSecAttrIsPermanent, uintptr(corefoundation.KCFBooleanFalse),
	}
	var tagData corefoundation.CFDataRef
	if len(tag) > 0 {
		tagData = cfDataFromBytes(tag)
		defer cfRelease(uintptr(tagData))
		privPairs = append(privPairs, s.kSecAttrApplicationTag, uintptr(tagData))
	}
	privAttrs := cfDict(privPairs...)
	defer cfRelease(uintptr(privAttrs))

	keySize := cfNumberInt32(256)
	defer cfRelease(uintptr(keySize))

	params := cfDict(
		s.kSecAttrKeyType, s.kSecAttrKeyTypeECSECPrimeRandom,
		s.kSecAttrKeySizeInBits, uintptr(keySize),
		s.kSecPrivateKeyAttrs, uintptr(privAttrs),
	)
	defer cfRelease(uintptr(params))

	var cfErr corefoundation.CFErrorRef
	priv := security.SecKeyCreateRandomKey(params, &cfErr)
	if priv == 0 {
		code, desc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		return 0, code, desc
	}
	return priv, 0, ""
}

func formatHardwareReason(code int, desc string) string {
	switch code {
	case errSecMissingEntitlement:
		return fmt.Sprintf("missing keychain-access-groups / application-identifier entitlement (OSStatus %d: unsigned or ad-hoc binary cannot access Secure Enclave)", code)
	default:
		if desc != "" {
			return fmt.Sprintf("OSStatus %d: %s", code, desc)
		}
		return fmt.Sprintf("OSStatus %d", code)
	}
}
