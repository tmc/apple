//go:build darwin && arm64

package cryptokit_test

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"strings"
	"testing"

	"github.com/tmc/apple/swift/cryptokit"
	"github.com/tmc/apple/swift/foundation"
)

func TestSealedBoxCombinedLive(t *testing.T) {
	key := make([]byte, 16)
	nonce := []byte("swiftgen GCM")
	plaintext := []byte("Swift Foundation Data crosses a library boundary")
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		t.Fatal(err)
	}
	want := gcm.Seal(bytes.Clone(nonce), nonce, plaintext, nil)

	input, err := foundation.NewData(want)
	if err != nil {
		t.Fatal(err)
	}
	defer input.Close()
	box, err := cryptokit.NewAESGCMSealedBoxCombined(input)
	if err != nil {
		t.Fatalf("NewAESGCMSealedBoxCombined: %v", err)
	}
	defer box.Close()

	// The initializer copies/retains the Swift value before the call returns.
	if err := input.Close(); err != nil {
		t.Fatal(err)
	}
	var got *foundation.Data = box.Combined()
	if got == nil {
		t.Fatal("Combined returned nil")
	}
	defer got.Close()
	if data := got.Bytes(); !bytes.Equal(data, want) {
		t.Fatalf("Combined bytes = %x, want %x", data, want)
	}

	keyData, err := foundation.NewData(key)
	if err != nil {
		t.Fatal(err)
	}
	defer keyData.Close()
	swiftKey, err := cryptokit.NewSymmetricKeyData(keyData)
	if err != nil {
		t.Fatalf("NewSymmetricKeyData: %v", err)
	}
	defer swiftKey.Close()
	var decrypted *foundation.Data
	decrypted, err = cryptokit.AESGCMOpenUsing(box, swiftKey)
	if err != nil {
		t.Fatalf("AESGCMOpenUsing: %v", err)
	}
	defer decrypted.Close()
	if data := decrypted.Bytes(); !bytes.Equal(data, plaintext) {
		t.Fatalf("AESGCMOpenUsing bytes = %q, want %q", data, plaintext)
	}
}

func TestCryptoKitErrorLive(t *testing.T) {
	lib, err := cryptokit.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer lib.Close()
	v, err := lib.NewCryptoKitErrorAuthenticationFailure()
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()

	var got error = v
	if msg := got.Error(); !strings.Contains(msg, "authenticationFailure") {
		t.Fatalf("CryptoKitError.Error() = %q, want authenticationFailure", msg)
	}
	isAuthenticationFailure, err := v.IsAuthenticationFailure()
	if err != nil || !isAuthenticationFailure {
		t.Fatalf("IsAuthenticationFailure() = (%v, %v), want (true, nil)", isAuthenticationFailure, err)
	}
	isIncorrectKeySize, err := v.IsIncorrectKeySize()
	if err != nil || isIncorrectKeySize {
		t.Fatalf("IsIncorrectKeySize() = (%v, %v), want (false, nil)", isIncorrectKeySize, err)
	}
}
