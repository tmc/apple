//go:build darwin

package ane

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
	"unsafe"
)

func FuzzSurfaceCodec(f *testing.F) {
	f.Add(uint8(16), uint8(2), uint8(1), uint32(0x3f801000))
	f.Add(uint8(32), uint8(1), uint8(2), uint32(0x33800000))
	f.Fuzz(func(t *testing.T, a, b, c uint8, bits uint32) {
		width, height, channels := int(a%65)+1, int(b%5)+1, int(c%4)+1
		n := width * height * channels
		data := make([]float32, n)
		for i := range data {
			data[i] = math.Float32frombits(bits + uint32(i)*0x12345)
		}
		for _, size := range []int{2, 4} {
			row := RowStrideFor(width, size)
			layout := TensorLayout{
				Channels: channels, Height: height, Width: width,
				ElemSize: size, RowStride: row, PlaneStride: height * row,
			}
			buf := bytes.Repeat([]byte{0xa5}, layout.AllocSize())
			got := make([]float32, n)
			if size == 2 {
				writeStridedFP16Bytes(buf, data, layout)
				readStridedFP16Bytes(got, buf, layout)
			} else {
				writeStridedF32Bytes(buf, data, layout)
				readStridedF32Bytes(got, buf, layout)
			}
			for i, v := range data {
				off := i/width*row + i%width*size
				want := math.Float32bits(v)
				if size == 2 {
					h := float32ToFP16(v)
					if binary.LittleEndian.Uint16(buf[off:]) != h {
						t.Fatalf("fp16 encoding of %#x disagrees with scalar conversion", want)
					}
					want = math.Float32bits(fp16ToFloat32(h))
				} else if binary.LittleEndian.Uint32(buf[off:]) != want {
					t.Fatalf("fp32 offset %d", off)
				}
				if math.Float32bits(got[i]) != want {
					t.Fatalf("element %d: got %#x, want %#x", i, math.Float32bits(got[i]), want)
				}
			}
			for i := range height * channels {
				for _, v := range buf[i*row+width*size : (i+1)*row] {
					if v != 0xa5 {
						t.Fatalf("row %d padding changed", i)
					}
				}
			}
		}
	})
}

func FuzzTensorView(f *testing.F) {
	f.Add(uint8(4), uint8(7), uint8(2), uint8(1))
	f.Fuzz(func(t *testing.T, a, b, c, pad uint8) {
		h, w, n := int(a%8)+2, int(b%32)+1, int(c%4)+1
		row := w + int(pad%8)
		data := make([]float32, n*h*row)
		v := TensorView{
			Ptr:     unsafe.Pointer(&data[0]),
			Shape:   []int{n, h, w},
			Strides: []int{h * row, row, 1},
			Dtype:   DtypeFloat32,
			ByteLen: len(data) * 4,
		}
		if v.NumElements() != n*h*w || v.IsContiguous() != (row == w) {
			t.Fatalf("shape %v strides %v", v.Shape, v.Strides)
		}
		if row == w {
			view := v.Float32Slice()
			if len(view) != len(data) || &view[0] != &data[0] {
				t.Fatal("contiguous view must alias the full tensor")
			}
		}
	})
}
