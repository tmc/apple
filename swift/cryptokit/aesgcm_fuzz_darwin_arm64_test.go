//go:build darwin && arm64

package cryptokit_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
	"github.com/tmc/swiftgo/swiftruntime"
)

func FuzzAESGCMCombined(f *testing.F) {
	raw := bytes.Repeat([]byte{0xa5}, 32)
	gcm := goGCM(f, raw)
	minimum := gcm.NonceSize() + gcm.Overhead()
	for _, n := range []int{0, 1, 12, minimum - 1, minimum, minimum + 1} {
		f.Add(make([]byte, n))
	}
	for i, plain := range [][]byte{nil, []byte("hello"), bytes.Repeat([]byte{0xff}, 32)} {
		nonce := bytes.Repeat([]byte{byte(i)}, gcm.NonceSize())
		f.Add(gcm.Seal(bytes.Clone(nonce), nonce, plain, nil))
	}

	f.Fuzz(func(t *testing.T, wire []byte) {
		if len(wire) > 1024 {
			t.Skip()
		}
		data := testData(t, wire)
		box, err := cryptokit.NewAESGCMSealedBoxCombined(data)
		if len(wire) < minimum {
			if _, ok := errors.AsType[*swiftruntime.SwiftError](err); !ok || box != nil {
				t.Fatalf("parse %d bytes = (%v, %v), want nil and a Swift error", len(wire), box, err)
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		defer closeValue(t, box)
		closeValue(t, data)

		iv, ciphertext := wire[:gcm.NonceSize()], wire[gcm.NonceSize():]
		want, goErr := gcm.Open(nil, iv, ciphertext, nil)
		got, err := cryptokit.AESGCMOpenUsing(box, testKey(t, raw))
		if goErr != nil {
			if _, ok := errors.AsType[*swiftruntime.SwiftError](err); !ok || got != nil {
				t.Fatalf("Go rejected box, CryptoKit returned (%v, %v)", got, err)
			}
			return
		}
		if err != nil {
			t.Fatalf("Go opened box, CryptoKit returned %v", err)
		}
		defer closeValue(t, got)
		out, err := got.CopyBytes()
		if err != nil || !bytes.Equal(out, want) {
			t.Fatalf("opened = %x, %v, want %x", out, err, want)
		}
	})
}
