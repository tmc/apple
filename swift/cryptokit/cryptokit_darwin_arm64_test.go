//go:build darwin && arm64

package cryptokit_test

import (
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
)

func TestCryptoKitDigestSizes(t *testing.T) {
	if got := cryptokit.SHA256ByteCount(); got != 32 {
		t.Errorf("SHA256ByteCount() = %d, want 32", got)
	}
	if got := cryptokit.SHA384ByteCount(); got != 48 {
		t.Errorf("SHA384ByteCount() = %d, want 48", got)
	}
	if got := cryptokit.SHA512ByteCount(); got != 64 {
		t.Errorf("SHA512ByteCount() = %d, want 64", got)
	}
	if got := cryptokit.SHA256BlockByteCount(); got != 64 {
		t.Errorf("SHA256BlockByteCount() = %d, want 64", got)
	}
}

func TestCurve25519KeyGenerationLive(t *testing.T) {
	priv := cryptokit.NewCurve25519SigningPrivateKey()
	if priv == nil {
		t.Fatal("NewCurve25519SigningPrivateKey returned nil")
	}
	defer func() {
		if err := priv.Close(); err != nil {
			t.Errorf("priv.Close: %v", err)
		}
	}()

	pub := priv.PublicKey()
	if pub == nil {
		t.Fatal("PublicKey returned nil")
	}
	defer func() {
		if err := pub.Close(); err != nil {
			t.Errorf("pub.Close: %v", err)
		}
	}()

	raw := priv.RawRepresentation()
	if raw == nil {
		t.Fatal("RawRepresentation returned nil")
	}
	defer func() {
		if err := raw.Close(); err != nil {
			t.Errorf("raw.Close: %v", err)
		}
	}()
}

func TestSymmetricKeyLive(t *testing.T) {
	size := cryptokit.SymmetricKeySizeBits256()
	if size == nil {
		t.Fatal("SymmetricKeySizeBits256 returned nil")
	}
	defer size.Close()

	k1 := cryptokit.NewSymmetricKeySize(size)
	if k1 == nil {
		t.Fatal("NewSymmetricKeySize returned nil")
	}
	defer k1.Close()

	if got := k1.BitCount(); got != 256 {
		t.Errorf("BitCount() = %d, want 256", got)
	}

	k2 := cryptokit.NewSymmetricKeySize(size)
	if k2 == nil {
		t.Fatal("second NewSymmetricKeySize returned nil")
	}
	defer k2.Close()

	same, err := cryptokit.SymmetricKeyEqual(k1, k1)
	if err != nil {
		t.Fatalf("SymmetricKeyEqual(k1, k1): %v", err)
	}
	if !same {
		t.Error("SymmetricKeyEqual(k1, k1) = false, want true")
	}

	diff, err := cryptokit.SymmetricKeyEqual(k1, k2)
	if err != nil {
		t.Fatalf("SymmetricKeyEqual(k1, k2): %v", err)
	}
	if diff {
		t.Error("two random 256-bit symmetric keys unexpectedly compared equal")
	}
}
