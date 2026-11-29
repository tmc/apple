//go:build darwin && arm64

package foundation_test

import (
	"fmt"

	"github.com/tmc/apple/swift/foundation"
)

func ExampleNewData() {
	data, err := foundation.NewData([]byte("hello"))
	if err != nil {
		panic(err)
	}
	defer data.Close()

	fmt.Println(string(data.Bytes()))
	// Output: hello
}
