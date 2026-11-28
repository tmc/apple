//go:build darwin

package compression_test

import (
	"bytes"
	"fmt"
	"io"

	"github.com/tmc/apple/x/compression"
)

func Example() {
	src := bytes.Repeat([]byte("apple-libcompression-"), 64)
	encoded, err := compression.Encode(compression.LZFSE, src)
	if err != nil {
		panic(err)
	}
	decoded, err := compression.Decode(compression.LZFSE, encoded)
	if err != nil {
		panic(err)
	}
	fmt.Printf("equal=%v compressed=%v\n", bytes.Equal(src, decoded), len(encoded) < len(src))
	// Output:
	// equal=true compressed=true
}

func ExampleNewWriter() {
	var buf bytes.Buffer
	w, err := compression.NewWriter(&buf, compression.LZ4)
	if err != nil {
		panic(err)
	}
	if _, err := io.WriteString(w, "streaming lz4 payload"); err != nil {
		panic(err)
	}
	if err := w.Close(); err != nil {
		panic(err)
	}

	r, err := compression.NewReader(&buf, compression.LZ4)
	if err != nil {
		panic(err)
	}
	defer r.Close()

	out, err := io.ReadAll(r)
	if err != nil {
		panic(err)
	}
	fmt.Println(string(out))
	// Output:
	// streaming lz4 payload
}
