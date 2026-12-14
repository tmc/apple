//go:build darwin && arm64

package foundation_test

import (
	"errors"
	"fmt"

	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/swiftgo"
)

func Example() {
	data, err := foundation.NewData([]byte("hello"))
	if err != nil {
		panic(err)
	}
	defer data.Close()

	b, err := data.CopyBytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output: hello
}

func ExampleNewData() {
	input := []byte("hello")
	data, err := foundation.NewData(input)
	if err != nil {
		panic(err)
	}
	defer data.Close()
	clear(input) // NewData took a copy.
	b, err := data.CopyBytes()
	if err != nil {
		panic(err)
	}
	fmt.Println(string(b))
	// Output: hello
}

func ExampleData_CopyBytes() {
	data, err := foundation.NewData([]byte{1, 2, 3})
	if err != nil {
		panic(err)
	}
	b, err := data.CopyBytes()
	data.Close()
	if err != nil {
		panic(err)
	}
	fmt.Println(b) // The copy belongs to Go.
	// Output: [1 2 3]
}

func ExampleData_Close() {
	data, err := foundation.NewData(nil)
	if err != nil {
		panic(err)
	}
	data.Close()
	_, err = data.CopyBytes()
	fmt.Println(errors.Is(err, swiftgo.ErrClosed))
	// Output: true
}
