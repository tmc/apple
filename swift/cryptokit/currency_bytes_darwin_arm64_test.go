//go:build darwin && arm64

package cryptokit_test

import (
	"bytes"
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
)

func TestAESGCMSealBytes(t *testing.T) {
	key, err := cryptokit.NewSymmetricKeyBytes(bytes.Repeat([]byte{0x51}, 32))
	if err != nil {
		t.Fatal(err)
	}
	defer key.Close()
	if got := key.BitCount(); got != 256 {
		t.Fatalf("key.BitCount() = %d, want 256", got)
	}

	for _, tt := range []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"message", []byte{0x03, 0x00, 0xff, 0x4a}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			nonce := cryptokit.NewAESGCMNonce()
			if nonce == nil {
				t.Fatal("NewAESGCMNonce returned nil")
			}
			defer nonce.Close()

			box, err := cryptokit.AESGCMSealBytes(tt.data, key, nonce)
			if err != nil {
				t.Fatal(err)
			}
			defer box.Close()
			opened, err := cryptokit.AESGCMOpenUsing(box, key)
			if err != nil {
				t.Fatal(err)
			}
			defer opened.Close()

			got, err := opened.CopyBytes()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tt.data) {
				t.Fatalf("opened bytes = %x, want %x", got, tt.data)
			}
		})
	}
}
