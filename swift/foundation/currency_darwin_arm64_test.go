//go:build darwin && arm64

package foundation_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/tmc/apple/swift/foundation"
	"github.com/tmc/swiftgo"
)

func TestDataCurrency(t *testing.T) {
	for _, tt := range []struct {
		name string
		data []byte
	}{
		{"nil", nil},
		{"empty", []byte{}},
		{"inline", []byte{0, 7, 255, 21}},
		{"heap", bytes.Repeat([]byte{0, 231, 79, 255}, 257)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			input := bytes.Clone(tt.data)
			data, err := foundation.NewData(input)
			if err != nil {
				t.Fatal(err)
			}
			defer data.Close()

			clear(input)
			got, err := data.CopyBytes()
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, tt.data) {
				t.Fatal("CopyBytes returned different bytes after changing the input")
			}
			clear(got)
			if got := data.Bytes(); !bytes.Equal(got, tt.data) {
				t.Fatal("Bytes returned different bytes after changing a copy")
			}
			if err := data.Close(); err != nil {
				t.Fatal(err)
			}
			if _, err := data.CopyBytes(); !errors.Is(err, swiftgo.ErrClosed) {
				t.Fatalf("CopyBytes after Close = %v, want %v", err, swiftgo.ErrClosed)
			}
		})
	}
}
