//go:build darwin

package enclave

import (
	"bytes"
	"crypto/sha256"
	"testing"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/security"
)

func TestSoftwareFallbackPath(t *testing.T) {
	s, err := loadSyms()
	if err != nil {
		t.Fatalf("loadSyms: %v", err)
	}
	priv, code, desc := createSoftwareKey(s, []byte("sw-fallback-test"))
	if priv == 0 {
		t.Fatalf("createSoftwareKey failed (OSStatus %d): %s", code, desc)
	}
	pub := security.SecKeyCopyPublicKey(priv)
	if pub == 0 {
		cfRelease(uintptr(priv))
		t.Fatalf("SecKeyCopyPublicKey failed")
	}
	var cfErr corefoundation.CFErrorRef
	pubData := security.SecKeyCopyExternalRepresentation(pub, &cfErr)
	if pubData == 0 {
		errCode, errDesc := cfErrorInfo(cfErr)
		cfRelease(uintptr(cfErr))
		cfRelease(uintptr(pub))
		cfRelease(uintptr(priv))
		t.Fatalf("SecKeyCopyExternalRepresentation (OSStatus %d): %s", errCode, errDesc)
	}
	pubBytes := cfDataToBytes(pubData)
	cfRelease(uintptr(pubData))

	key := &Key{
		priv:     priv,
		pub:      pub,
		pubBytes: pubBytes,
		hardware: false,
	}
	defer key.Close()

	if key.IsHardwareBacked() {
		t.Fatalf("expected IsHardwareBacked() == false for software key")
	}

	digest := sha256.Sum256([]byte("software-fallback-attestation"))
	sig, err := key.Sign(digest[:])
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := key.Verify(digest[:], sig); err != nil {
		t.Fatalf("Verify: %v", err)
	}

	aad := []byte("model=sw-test;tenant=local")
	plain := []byte("software-fallback-payload")
	sealed, err := SealPayload(key.PublicKeyBytes(), plain, aad)
	if err != nil {
		t.Fatalf("SealPayload: %v", err)
	}
	got, err := OpenPayload(key, sealed, aad)
	if err != nil {
		t.Fatalf("OpenPayload: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("OpenPayload mismatch: got %q, want %q", got, plain)
	}
}
