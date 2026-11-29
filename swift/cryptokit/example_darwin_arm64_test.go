//go:build darwin && arm64

package cryptokit_test

import (
	"fmt"

	"github.com/tmc/apple/swift/cryptokit"
)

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
