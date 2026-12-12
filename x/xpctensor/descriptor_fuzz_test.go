//go:build darwin

package xpctensor

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzTensorDescRoundTrip(f *testing.F) {
	if err := initRaw(); err != nil {
		f.Fatal(err)
	}
	types := []struct {
		dtype DType
		size  int64
	}{
		{DTypeFloat16, 2},
		{DTypeBFloat16, 2},
		{DTypeFloat32, 4},
		{DTypeInt8, 1},
		{DTypeUInt8, 1},
		{DTypeInt32, 4},
		{DTypeInt64, 8},
	}
	for i := range types {
		f.Add("weights.qkv", []byte{0, 15, 63}, byte(i), byte(0))
	}
	f.Add("cache", []byte{}, byte(4), byte(32))
	f.Add("特徴", []byte{255, 255, 255, 255, 255}, byte(6), byte(1))

	f.Fuzz(func(t *testing.T, name string, dims []byte, kind, padding byte) {
		if name == "" || len(name) > 256 || !utf8.ValidString(name) || strings.ContainsRune(name, 0) {
			return
		}
		typ := types[int(kind)%len(types)]
		if got := typ.dtype.ElementSize(); int64(got) != typ.size {
			t.Fatalf("%s.ElementSize() = %d, want %d", typ.dtype, got, typ.size)
		}

		// Seven dimensions of at most 256 keep the byte length in int64.
		want := TensorDesc{Name: name, DType: typ.dtype, ByteLength: typ.size}
		for _, b := range dims[:min(len(dims), 7)] {
			dim := int64(b) + 1
			want.Shape = append(want.Shape, dim)
			want.ByteLength *= dim
		}
		want.ByteLength += int64(padding)
		if err := want.Validate(); err != nil {
			t.Fatal(err)
		}

		// Exercise the wire representation in a local dictionary without a peer.
		dict := fnXPCDictionaryCreateEmpty()
		if dict == 0 {
			t.Fatal("cannot create XPC dictionary")
		}
		defer fnXPCRelease(dict)
		dictEncodeDesc(dict, want)
		got := dictDecodeDesc(dict)
		if got.Name != want.Name || got.DType != want.DType || got.ByteLength != want.ByteLength || !slices.Equal(got.Shape, want.Shape) {
			t.Fatalf("round trip = %+v, want %+v", got, want)
		}
	})
}
