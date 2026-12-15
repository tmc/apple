//go:build darwin && arm64

package foundation_test

import (
	"bytes"
	"errors"
	"fmt"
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

func TestDataClosed(t *testing.T) {
	for _, v := range []*foundation.Data{nil, {}} {
		if err := v.Close(); err != nil {
			t.Fatal(err)
		}
		if got, err := v.CopyBytes(); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Errorf("CopyBytes = (%x, %v), want nil and ErrClosed", got, err)
		}
	}
}

func FuzzDataCopyBytes(f *testing.F) {
	for _, n := range []int{0, 1, 13, 14, 15, 16, 17, 31, 32, 257} {
		f.Add(bytes.Repeat([]byte{0xa5}, n))
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 1024 {
			t.Skip()
		}
		src := bytes.Clone(input)
		v, err := foundation.NewData(src)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Close()
		clear(src)
		first, err := v.CopyBytes()
		if err != nil || !bytes.Equal(first, input) {
			t.Fatalf("first copy = %x, %v, want %x", first, err, input)
		}
		clear(first)
		second, err := v.CopyBytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := v.Close(); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(second, input) {
			t.Fatalf("second copy after close = %x, want %x", second, input)
		}
		if got, err := v.CopyBytes(); got != nil || !errors.Is(err, swiftgo.ErrClosed) {
			t.Fatalf("CopyBytes after Close = (%x, %v), want nil and ErrClosed", got, err)
		}
	})
}

func BenchmarkDataCopyBytes(b *testing.B) {
	for _, size := range []int{16, 1024, 4096} {
		b.Run(fmt.Sprintf("%dB", size), func(b *testing.B) {
			src := make([]byte, size)
			for i := range src {
				src[i] = byte(i)
			}
			d, err := foundation.NewData(src)
			if err != nil {
				b.Fatal(err)
			}
			defer d.Close()

			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				got, err := d.CopyBytes()
				if err != nil {
					b.Fatal(err)
				}
				if len(got) != size {
					b.Fatalf("len = %d, want %d", len(got), size)
				}
			}
		})
	}
}
