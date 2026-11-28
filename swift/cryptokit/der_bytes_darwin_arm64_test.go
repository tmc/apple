//go:build darwin && arm64

package cryptokit_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/x509"
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
)

type derKeyParser struct {
	name   string
	parse  func([]byte) (func() error, error)
	public bool
}

func derParser[T any, K interface {
	*T
	Close() error
}](name string, public bool, parse func([]byte) (K, error)) derKeyParser {
	return derKeyParser{name, func(der []byte) (func() error, error) {
		key, err := parse(der)
		if key == nil {
			return nil, err
		}
		return key.Close, err
	}, public}
}

func TestDERKeyBytes(t *testing.T) {
	for _, curve := range []struct {
		name    string
		curve   elliptic.Curve
		parsers []derKeyParser
	}{
		{"P256", elliptic.P256(), []derKeyParser{
			derParser("SigningPrivateKey", false, cryptokit.NewP256SigningPrivateKeyDerRepresentationBytes),
			derParser("SigningPublicKey", true, cryptokit.NewP256SigningPublicKeyDerRepresentationBytes),
			derParser("KeyAgreementPrivateKey", false, cryptokit.NewP256KeyAgreementPrivateKeyDerRepresentationBytes),
			derParser("KeyAgreementPublicKey", true, cryptokit.NewP256KeyAgreementPublicKeyDerRepresentationBytes),
		}},
		{"P384", elliptic.P384(), []derKeyParser{
			derParser("SigningPrivateKey", false, cryptokit.NewP384SigningPrivateKeyDerRepresentationBytes),
			derParser("SigningPublicKey", true, cryptokit.NewP384SigningPublicKeyDerRepresentationBytes),
			derParser("KeyAgreementPrivateKey", false, cryptokit.NewP384KeyAgreementPrivateKeyDerRepresentationBytes),
			derParser("KeyAgreementPublicKey", true, cryptokit.NewP384KeyAgreementPublicKeyDerRepresentationBytes),
		}},
		{"P521", elliptic.P521(), []derKeyParser{
			derParser("SigningPrivateKey", false, cryptokit.NewP521SigningPrivateKeyDerRepresentationBytes),
			derParser("SigningPublicKey", true, cryptokit.NewP521SigningPublicKeyDerRepresentationBytes),
			derParser("KeyAgreementPrivateKey", false, cryptokit.NewP521KeyAgreementPrivateKeyDerRepresentationBytes),
			derParser("KeyAgreementPublicKey", true, cryptokit.NewP521KeyAgreementPublicKeyDerRepresentationBytes),
		}},
	} {
		t.Run(curve.name, func(t *testing.T) {
			// Use a fixed scalar only to construct a deterministic fixture.
			raw := make([]byte, (curve.curve.Params().BitSize+7)/8)
			raw[len(raw)-1] = 1
			key, err := ecdsa.ParseRawPrivateKey(curve.curve, raw)
			if err != nil {
				t.Fatal(err)
			}
			private, err := x509.MarshalECPrivateKey(key)
			if err != nil {
				t.Fatal(err)
			}
			public, err := x509.MarshalPKIXPublicKey(key.Public())
			if err != nil {
				t.Fatal(err)
			}

			for _, parser := range curve.parsers {
				t.Run(parser.name, func(t *testing.T) {
					der := private
					if parser.public {
						der = public
					}
					closeKey, err := parser.parse(der)
					if closeKey != nil {
						defer func() {
							if err := closeKey(); err != nil {
								t.Errorf("close key: %v", err)
							}
						}()
					}
					if err != nil || closeKey == nil {
						t.Fatalf("valid DER: key present = %t, error = %v", closeKey != nil, err)
					}
					closeBadKey, err := parser.parse(der[:3])
					if closeBadKey != nil {
						_ = closeBadKey()
					}
					if err == nil || closeBadKey != nil {
						t.Fatalf("truncated DER: key present = %t, error = %v", closeBadKey != nil, err)
					}
				})
			}
		})
	}
}
