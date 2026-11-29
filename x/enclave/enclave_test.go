//go:build darwin

package enclave_test

import (
	"bytes"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"math/big"
	"testing"

	"github.com/tmc/apple/x/enclave"
)

func TestProbe(t *testing.T) {
	res := enclave.Probe()
	t.Logf("Probe: available=%t osstatus=%d reason=%q", res.Available, res.OSStatus, res.Reason)
	if res.Available {
		if res.Reason != "" || res.OSStatus != 0 {
			t.Fatalf("available probe should have empty reason and 0 osstatus, got %+v", res)
		}
	} else {
		if res.Reason == "" {
			t.Fatalf("unavailable probe must report a non-empty Reason")
		}
	}
}

func TestGenerateAndRequireHardware(t *testing.T) {
	probe := enclave.Probe()

	key, err := enclave.Generate(enclave.Options{ApplicationTag: []byte("enclave-test-key")})
	if err != nil {
		t.Fatalf("Generate(default): %v", err)
	}
	defer key.Close()

	if key.IsHardwareBacked() != probe.Available {
		t.Errorf("IsHardwareBacked() = %t, want %t (matches Probe)", key.IsHardwareBacked(), probe.Available)
	}

	pub := key.PublicKeyBytes()
	if len(pub) != 65 || pub[0] != 0x04 {
		t.Fatalf("PublicKeyBytes() len=%d prefix=0x%02x, want 65 bytes with 0x04 prefix", len(pub), pub[0])
	}
	if _, err := ecdh.P256().NewPublicKey(pub); err != nil {
		t.Fatalf("PublicKeyBytes() is not a valid P-256 point: %v", err)
	}

	// Mutating returned slice must not mutate the key's cached public key.
	pub[1] ^= 0xff
	if bytes.Equal(pub, key.PublicKeyBytes()) {
		t.Fatalf("PublicKeyBytes() returned aliased slice")
	}

	if !probe.Available {
		hwKey, err := enclave.Generate(enclave.Options{RequireHardware: true})
		if err == nil {
			hwKey.Close()
			t.Fatalf("Generate(RequireHardware: true) succeeded despite Probe().Available == false")
		}
		if !errors.Is(err, enclave.ErrHardwareUnavailable) {
			t.Fatalf("Generate(RequireHardware: true) err = %v, want ErrHardwareUnavailable", err)
		}
	}
}

func TestSignAndVerify(t *testing.T) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	defer key.Close()

	digest := sha256.Sum256([]byte("node-identity-attestation"))
	sig, err := key.Sign(digest[:])
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := key.Verify(digest[:], sig); err != nil {
		t.Fatalf("Verify: %v", err)
	}

	// Cross-verify with Go stdlib crypto/ecdsa.
	pubBytes := key.PublicKeyBytes()
	ecPub := &ecdsa.PublicKey{
		Curve: elliptic.P256(),
		X:     new(big.Int).SetBytes(pubBytes[1:33]),
		Y:     new(big.Int).SetBytes(pubBytes[33:65]),
	}
	if !ecdsa.VerifyASN1(ecPub, digest[:], sig) {
		t.Fatalf("stdlib ecdsa.VerifyASN1 rejected Security.framework signature")
	}

	// Tampered digest fails verification.
	badDigest := digest
	badDigest[0] ^= 0x01
	if err := key.Verify(badDigest[:], sig); !errors.Is(err, enclave.ErrAuthFailed) {
		t.Fatalf("Verify(tampered digest) err = %v, want ErrAuthFailed", err)
	}

	// Tampered signature fails verification.
	badSig := append([]byte(nil), sig...)
	badSig[len(badSig)-1] ^= 0x01
	if err := key.Verify(digest[:], badSig); !errors.Is(err, enclave.ErrAuthFailed) {
		t.Fatalf("Verify(tampered sig) err = %v, want ErrAuthFailed", err)
	}

	// Wrong digest length rejected.
	if _, err := key.Sign([]byte("short")); !errors.Is(err, enclave.ErrInvalidDigest) {
		t.Fatalf("Sign(short) err = %v, want ErrInvalidDigest", err)
	}
	if err := key.Verify([]byte("short"), sig); !errors.Is(err, enclave.ErrInvalidDigest) {
		t.Fatalf("Verify(short) err = %v, want ErrInvalidDigest", err)
	}
}

func TestSealUnsealDEK(t *testing.T) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	defer key.Close()

	other, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("Generate(other): %v", err)
	}
	defer other.Close()

	dek := make([]byte, 32)
	if _, err := rand.Read(dek); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}

	wrapped, err := key.SealDEK(dek)
	if err != nil {
		t.Fatalf("SealDEK: %v", err)
	}

	got, err := key.UnsealDEK(wrapped)
	if err != nil {
		t.Fatalf("UnsealDEK: %v", err)
	}
	if !bytes.Equal(got, dek) {
		t.Fatalf("UnsealDEK mismatch")
	}

	// Wrong key must fail closed.
	if _, err := other.UnsealDEK(wrapped); !errors.Is(err, enclave.ErrAuthFailed) {
		t.Fatalf("UnsealDEK(wrong key) err = %v, want ErrAuthFailed", err)
	}

	// Tampered wrapped DEK must fail closed.
	tampered := append([]byte(nil), wrapped...)
	tampered[len(tampered)-1] ^= 0xff
	if _, err := key.UnsealDEK(tampered); !errors.Is(err, enclave.ErrAuthFailed) {
		t.Fatalf("UnsealDEK(tampered) err = %v, want ErrAuthFailed", err)
	}
}

func TestSealOpenPayload(t *testing.T) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	defer key.Close()

	other, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("Generate(other): %v", err)
	}
	defer other.Close()

	cases := []struct {
		name string
		size int
		aad  []byte
	}{
		{"empty", 0, nil},
		{"small", 128, []byte("model=tiny;tenant=dev")},
		{"1MiB", 1 << 20, []byte("model=llama-70b-q4;tenant=acme-prod;chunk=0")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plain := make([]byte, tc.size)
			if tc.size > 0 {
				if _, err := rand.Read(plain); err != nil {
					t.Fatalf("rand.Read: %v", err)
				}
			}

			sealed, err := enclave.SealPayload(key.PublicKeyBytes(), plain, tc.aad)
			if err != nil {
				t.Fatalf("SealPayload: %v", err)
			}

			got, err := enclave.OpenPayload(key, sealed, tc.aad)
			if err != nil {
				t.Fatalf("OpenPayload: %v", err)
			}
			if !bytes.Equal(got, plain) {
				t.Fatalf("OpenPayload round-trip mismatch")
			}

			// Tampered AAD must fail closed.
			badAAD := append(append([]byte(nil), tc.aad...), 'X')
			if _, err := enclave.OpenPayload(key, sealed, badAAD); !errors.Is(err, enclave.ErrAuthFailed) {
				t.Fatalf("OpenPayload(bad AAD) err = %v, want ErrAuthFailed", err)
			}

			// Tampered ciphertext must fail closed.
			badCT := append([]byte(nil), sealed...)
			badCT[len(badCT)-1] ^= 0x01
			if _, err := enclave.OpenPayload(key, badCT, tc.aad); !errors.Is(err, enclave.ErrAuthFailed) {
				t.Fatalf("OpenPayload(bad ciphertext) err = %v, want ErrAuthFailed", err)
			}

			// Wrong key must fail closed.
			if _, err := enclave.OpenPayload(other, sealed, tc.aad); !errors.Is(err, enclave.ErrAuthFailed) {
				t.Fatalf("OpenPayload(wrong key) err = %v, want ErrAuthFailed", err)
			}
		})
	}

	// Invalid public key and malformed envelopes.
	if _, err := enclave.SealPayload([]byte("not-a-key"), []byte("hi"), nil); !errors.Is(err, enclave.ErrInvalidPublicKey) {
		t.Fatalf("SealPayload(bad pub) err = %v, want ErrInvalidPublicKey", err)
	}
	if _, err := enclave.OpenPayload(key, []byte("short"), nil); !errors.Is(err, enclave.ErrInvalidEnvelope) {
		t.Fatalf("OpenPayload(short) err = %v, want ErrInvalidEnvelope", err)
	}
	if _, err := enclave.OpenPayload(key, []byte("BAD!00000000000000000000"), nil); !errors.Is(err, enclave.ErrInvalidEnvelope) {
		t.Fatalf("OpenPayload(bad magic) err = %v, want ErrInvalidEnvelope", err)
	}
}

func TestClose(t *testing.T) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		t.Fatalf("Generate: %v", err)
	}
	if err := key.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := key.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}

	digest := sha256.Sum256([]byte("closed"))
	if _, err := key.Sign(digest[:]); !errors.Is(err, enclave.ErrClosed) {
		t.Fatalf("Sign after Close err = %v, want ErrClosed", err)
	}
	if err := key.Verify(digest[:], []byte{1}); !errors.Is(err, enclave.ErrClosed) {
		t.Fatalf("Verify after Close err = %v, want ErrClosed", err)
	}
	if _, err := key.SealDEK(make([]byte, 32)); !errors.Is(err, enclave.ErrClosed) {
		t.Fatalf("SealDEK after Close err = %v, want ErrClosed", err)
	}
	if _, err := key.UnsealDEK([]byte{1}); !errors.Is(err, enclave.ErrClosed) {
		t.Fatalf("UnsealDEK after Close err = %v, want ErrClosed", err)
	}
	if pub := key.PublicKeyBytes(); pub != nil {
		t.Fatalf("PublicKeyBytes after Close = %x, want nil", pub)
	}
}

func BenchmarkSign(b *testing.B) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		b.Fatalf("Generate: %v", err)
	}
	defer key.Close()
	digest := sha256.Sum256([]byte("bench-sign"))
	b.ResetTimer()
	for range b.N {
		if _, err := key.Sign(digest[:]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkVerify(b *testing.B) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		b.Fatalf("Generate: %v", err)
	}
	defer key.Close()
	digest := sha256.Sum256([]byte("bench-verify"))
	sig, err := key.Sign(digest[:])
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for range b.N {
		if err := key.Verify(digest[:], sig); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSealPayload16MiB(b *testing.B) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		b.Fatalf("Generate: %v", err)
	}
	defer key.Close()
	pub := key.PublicKeyBytes()
	plain := make([]byte, 16<<20)
	aad := []byte("model=bench;tenant=acme")
	b.SetBytes(int64(len(plain)))
	b.ResetTimer()
	for range b.N {
		if _, err := enclave.SealPayload(pub, plain, aad); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkOpenPayload16MiB(b *testing.B) {
	key, err := enclave.Generate(enclave.Options{})
	if err != nil {
		b.Fatalf("Generate: %v", err)
	}
	defer key.Close()
	plain := make([]byte, 16<<20)
	aad := []byte("model=bench;tenant=acme")
	sealed, err := enclave.SealPayload(key.PublicKeyBytes(), plain, aad)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(plain)))
	b.ResetTimer()
	for range b.N {
		if _, err := enclave.OpenPayload(key, sealed, aad); err != nil {
			b.Fatal(err)
		}
	}
}
