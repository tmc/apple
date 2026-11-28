//go:build darwin && arm64

package cryptokit_test

import (
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
)

func TestSecureEnclaveDefaultInitializers(t *testing.T) {
	for _, test := range []struct {
		name string
		run  func(*testing.T)
	}{
		{"P256 signing", testSecureEnclaveDefault(cryptokit.NewSecureEnclaveP256SigningPrivateKey)},
		{"P256 agreement", testSecureEnclaveDefault(cryptokit.NewSecureEnclaveP256KeyAgreementPrivateKey)},
		{"MLDSA65", testSecureEnclaveDefault(cryptokit.NewSecureEnclaveMLDSA65PrivateKey)},
		{"MLDSA87", testSecureEnclaveDefault(cryptokit.NewSecureEnclaveMLDSA87PrivateKey)},
		{"MLKEM768", testSecureEnclaveDefault(cryptokit.NewSecureEnclaveMLKEM768PrivateKey)},
		{"MLKEM1024", testSecureEnclaveDefault(cryptokit.NewSecureEnclaveMLKEM1024PrivateKey)},
	} {
		t.Run(test.name, test.run)
	}
}

func testSecureEnclaveDefault[K interface{ Close() error }](newKey func() (K, error)) func(*testing.T) {
	return func(t *testing.T) {
		key, err := newKey()
		if err != nil {
			t.Fatal(err)
		}
		if err := key.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
