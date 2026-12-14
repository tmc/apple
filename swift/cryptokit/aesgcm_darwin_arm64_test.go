//go:build darwin && arm64

package cryptokit_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
	"io"
	"runtime"
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/swiftgo"
	"github.com/tmc/swiftgo/swiftruntime"
)

func closeValue(t *testing.T, v io.Closer) {
	t.Helper()
	if err := v.Close(); err != nil {
		t.Errorf("close %T: %v", v, err)
	}
}

func testKey(t *testing.T, raw []byte) *cryptokit.SymmetricKey {
	t.Helper()
	key, err := cryptokit.NewSymmetricKeyBytes(raw)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeValue(t, key) })
	return key
}

func testNonce(t *testing.T) *cryptokit.AESGCMNonce {
	t.Helper()
	nonce, err := cryptokit.NewAESGCMNonceChecked()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeValue(t, nonce) })
	return nonce
}

func testData(t *testing.T, raw []byte) *foundation.Data {
	t.Helper()
	data, err := foundation.NewData(raw)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { closeValue(t, data) })
	return data
}

func goGCM(t testing.TB, raw []byte) cipher.AEAD {
	t.Helper()
	block, err := aes.NewCipher(raw)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	return gcm
}

func TestAESGCMCombined(t *testing.T) {
	for _, size := range []int{16, 24, 32} {
		for _, n := range []int{0, 1, 14, 15, 16, 17, 257} {
			t.Run(fmt.Sprintf("key%d/bytes%d", size, n), func(t *testing.T) {
				raw := bytes.Repeat([]byte{0x51}, size)
				gcm := goGCM(t, raw)
				key := testKey(t, raw)
				clear(raw)
				nonce := testNonce(t)
				plain := bytes.Repeat([]byte{0xf1}, n)
				box, err := cryptokit.AESGCMSealBytes(plain, key, nonce)
				if err != nil {
					t.Fatal(err)
				}
				defer closeValue(t, box)
				closeValue(t, nonce)
				combined, err := box.CombinedChecked()
				if err != nil {
					t.Fatal(err)
				}
				defer closeValue(t, combined)
				closeValue(t, box)

				got, err := combined.CopyBytes()
				if err != nil {
					t.Fatal(err)
				}
				if want := gcm.NonceSize() + n + gcm.Overhead(); len(got) != want {
					t.Fatalf("combined length = %d, want %d", len(got), want)
				}
				iv := got[:gcm.NonceSize()]
				if !bytes.Equal(got[gcm.NonceSize():], gcm.Seal(nil, iv, plain, nil)) {
					t.Fatal("CryptoKit ciphertext or tag differs from Go AES-GCM")
				}

				parsed, err := cryptokit.NewAESGCMSealedBoxCombined(combined)
				if err != nil {
					t.Fatal(err)
				}
				defer closeValue(t, parsed)
				closeValue(t, combined)
				if n == 257 {
					runtime.GC()
				}
				opened, err := cryptokit.AESGCMOpenUsing(parsed, key)
				if err != nil {
					t.Fatal(err)
				}
				defer closeValue(t, opened)
				closeValue(t, parsed)
				closeValue(t, key)
				out, err := opened.CopyBytes()
				if err != nil || !bytes.Equal(out, plain) {
					t.Fatalf("opened = %x, %v, want %x", out, err, plain)
				}
			})
		}
	}
}

func TestAESGCMNoCombined(t *testing.T) {
	// An otherwise valid box with a longer nonce has no combined form.
	data := testData(t, make([]byte, 16))
	nonce, err := cryptokit.NewAESGCMNonceData(data)
	if err != nil {
		t.Fatal(err)
	}
	defer closeValue(t, nonce)
	key := testKey(t, make([]byte, 32))
	box, err := cryptokit.AESGCMSealBytes(nil, key, nonce)
	if err != nil {
		t.Fatal(err)
	}
	defer closeValue(t, box)
	if got, err := box.CombinedChecked(); got != nil || !errors.Is(err, cryptokit.ErrNoCombined) {
		t.Fatalf("combined = (%v, %v), want ErrNoCombined", got, err)
	}
}

func TestAESGCMAuthentication(t *testing.T) {
	raw := bytes.Repeat([]byte{0x42}, 32)
	key := testKey(t, raw)
	other := testKey(t, make([]byte, 32))
	gcm := goGCM(t, raw)
	iv := []byte("swiftgo test")
	wire := gcm.Seal(bytes.Clone(iv), iv, []byte("authenticated"), nil)
	for _, tc := range []struct {
		name string
		flip int
		key  *cryptokit.SymmetricKey
	}{
		{"nonce", 0, key},
		{"ciphertext", len(iv), key},
		{"tag", len(wire) - 1, key},
		{"wrong key", -1, other},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := bytes.Clone(wire)
			if tc.flip >= 0 {
				b[tc.flip] ^= 1
			}
			box, err := cryptokit.NewAESGCMSealedBoxCombined(testData(t, b))
			if err != nil {
				t.Fatal(err)
			}
			defer closeValue(t, box)
			opened, err := cryptokit.AESGCMOpenUsing(box, tc.key)
			if _, ok := errors.AsType[*swiftruntime.SwiftError](err); !ok || opened != nil {
				t.Fatalf("open = (%v, %v), want nil and a Swift error", opened, err)
			}
		})
	}
}

func TestAESGCMInvalidKeySize(t *testing.T) {
	// SymmetricKey also represents keys for algorithms other than AES.
	// CryptoKit checks the key size at the point of use.
	key := testKey(t, make([]byte, 15))
	box, err := cryptokit.AESGCMSealBytes([]byte("hello"), key, testNonce(t))
	if _, ok := errors.AsType[*swiftruntime.SwiftError](err); !ok || box != nil {
		t.Fatalf("seal with 15-byte key = (%v, %v), want nil and a Swift error", box, err)
	}
}

func TestAESGCMClosed(t *testing.T) {
	key := testKey(t, make([]byte, 16))
	nonce := testNonce(t)
	box, err := cryptokit.AESGCMSealBytes(nil, key, nonce)
	if err != nil {
		t.Fatal(err)
	}
	defer closeValue(t, box)
	combined, err := box.CombinedChecked()
	if err != nil {
		t.Fatal(err)
	}
	closeValue(t, combined)
	if got, err := cryptokit.NewAESGCMSealedBoxCombined(combined); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
		t.Errorf("parse closed data = (%v, %v), want ErrClosed", got, err)
	}

	closeValue(t, nonce)
	for _, n := range []*cryptokit.AESGCMNonce{nonce, {}} {
		if got, err := cryptokit.AESGCMSealBytes(nil, key, n); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("seal with closed nonce = (%v, %v), want ErrClosed", got, err)
		}
	}
	closeValue(t, key)
	for _, k := range []*cryptokit.SymmetricKey{key, nil, {}} {
		if got, err := cryptokit.AESGCMSealBytes(nil, k, nil); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("seal with closed key = (%v, %v), want ErrClosed", got, err)
		}
		if got, err := cryptokit.AESGCMOpenUsing(box, k); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("open with closed key = (%v, %v), want ErrClosed", got, err)
		}
	}

	key = testKey(t, make([]byte, 16))
	closeValue(t, box)
	for _, b := range []*cryptokit.AESGCMSealedBox{box, nil, {}} {
		if got, err := b.CombinedChecked(); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("combined on closed box = (%v, %v), want ErrClosed", got, err)
		}
		if got, err := cryptokit.AESGCMOpenUsing(b, key); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("open closed box = (%v, %v), want ErrClosed", got, err)
		}
	}
}
