//go:build darwin && arm64

package cryptokit_test

import (
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/tmc/apple/swift/cryptokit"
	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/swiftgo"
)

func Example() {
	var raw [32]byte
	rand.Read(raw[:])
	key, err := cryptokit.NewSymmetricKeyBytes(raw[:])
	if err != nil {
		panic(err)
	}
	defer key.Close()

	// Let CryptoKit generate a fresh nonce.
	box, err := cryptokit.AESGCMSealBytes([]byte("hello"), key, nil)
	if err != nil {
		panic(err)
	}
	defer box.Close()
	opened, err := cryptokit.AESGCMOpenUsing(box, key)
	if err != nil {
		panic(err)
	}
	defer opened.Close()
	b, err := opened.CopyBytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output: hello
}

func ExampleNewSymmetricKeyBytes() {
	// Use a fixed key only for this example.
	key, err := cryptokit.NewSymmetricKeyBytes(make([]byte, 32))
	if err != nil {
		panic(err)
	}
	defer key.Close()

	fmt.Println(key.BitCount())
	// Output: 256
}

func ExampleNewAESGCMNonceChecked() {
	nonce, err := cryptokit.NewAESGCMNonceChecked()
	if err != nil {
		panic(err)
	}
	defer nonce.Close()
	fmt.Println(nonce != nil)
	// Output: true
}

func ExampleNewAESGCMNonce() {
	// The generated constructor reports failure with nil.
	nonce := cryptokit.NewAESGCMNonce()
	if nonce == nil {
		return
	}
	defer nonce.Close()
	fmt.Println("created")
	// Output: created
}

func ExampleAESGCMSealBytes() {
	var raw [32]byte
	rand.Read(raw[:])
	key, err := cryptokit.NewSymmetricKeyBytes(raw[:])
	if err != nil {
		panic(err)
	}
	defer key.Close()
	nonce, err := cryptokit.NewAESGCMNonceChecked()
	if err != nil {
		panic(err)
	}
	defer nonce.Close()
	box, err := cryptokit.AESGCMSealBytes([]byte("hello"), key, nonce)
	if err != nil {
		panic(err)
	}
	defer box.Close()
	fmt.Println(box != nil)
	// Output: true
}

func ExampleAESGCMSealedBox_CombinedChecked() {
	var raw [32]byte
	rand.Read(raw[:])
	key, err := cryptokit.NewSymmetricKeyBytes(raw[:])
	if err != nil {
		panic(err)
	}
	defer key.Close()
	box, err := cryptokit.AESGCMSealBytes([]byte("hello"), key, nil)
	if err != nil {
		panic(err)
	}
	defer box.Close()
	data, err := box.CombinedChecked()
	if err != nil {
		panic(err)
	}
	defer data.Close()
	wire, err := data.CopyBytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(len(wire)) // 12-byte nonce, 5-byte ciphertext, 16-byte tag.
	// Output: 33
}

func ExampleNewAESGCMSealedBoxCombined() {
	data, err := foundation.NewData([]byte("truncated"))
	if err != nil {
		panic(err)
	}
	defer data.Close()
	box, err := cryptokit.NewAESGCMSealedBoxCombined(data)
	if err == nil {
		box.Close()
	}
	fmt.Println(err != nil)
	// Output: true
}

func ExampleAESGCMOpenUsing() {
	// A well-formed box can still fail authentication.
	data, err := foundation.NewData(make([]byte, 28))
	if err != nil {
		panic(err)
	}
	defer data.Close()
	box, err := cryptokit.NewAESGCMSealedBoxCombined(data)
	if err != nil {
		panic(err)
	}
	defer box.Close()
	key, err := cryptokit.NewSymmetricKeyBytes(make([]byte, 32))
	if err != nil {
		panic(err)
	}
	defer key.Close()
	opened, err := cryptokit.AESGCMOpenUsing(box, key)
	if err == nil {
		opened.Close()
	}
	fmt.Println(opened == nil, err != nil)
	// Output: true true
}

func ExampleAESGCMSealedBox_Close() {
	var box cryptokit.AESGCMSealedBox
	box.Close()
	_, err := box.CombinedChecked()
	fmt.Println(errors.Is(err, swiftgo.ErrClosed))
	// Output: true
}

func ExampleAESGCMNonce_Close() {
	nonce, err := cryptokit.NewAESGCMNonceChecked()
	if err != nil {
		panic(err)
	}
	nonce.Close()
	fmt.Println(nonce.Close()) // Safe to call again.
	// Output: <nil>
}

func ExampleSymmetricKey_Close() {
	key, err := cryptokit.NewSymmetricKeyBytes(make([]byte, 32))
	if err != nil {
		panic(err)
	}
	key.Close()
	_, err = cryptokit.AESGCMSealBytes(nil, key, nil)
	fmt.Println(errors.Is(err, swiftgo.ErrClosed))
	// Output: true
}
