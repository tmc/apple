//go:build darwin && arm64

package jaccl

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"testing"
)

func TestBFloat16SumBFCVTNMatchesSoftwareAndNaNPayloads(t *testing.T) {
	if !hasARM64BF16 {
		t.Skip("CPU lacks FEAT_BF16")
	}
	// Edge cases: ties-to-even, subnormals, +-0, +-Inf, and distinct NaN payloads.
	edgeA := []uint16{
		0x0000, 0x8000, 0x3f80, 0xbf80, 0x7f80, 0xff80,
		0x7fc1, 0x7fe5, 0xffc3, 0x7f81, // qNaN and sNaN payloads
		0x3f81, 0x3f80, 0x0001, 0x007f, 0x7f7f, 0x3e20,
	}
	edgeB := []uint16{
		0x0000, 0x0000, 0x3f80, 0x3f80, 0x3f80, 0x7f80,
		0x3f80, 0x7fc2, 0x3f80, 0x3f80,
		0x3b80, 0x3b80, 0x0001, 0x0001, 0x7f7f, 0x3c10,
	}
	// Test lengths covering loop64, loop32, and tail16 (16, 32, 48, 64, 80, 112 bytes).
	for _, nBytes := range []int{16, 32, 48, 64, 80, 112, 1024} {
		a := make([]byte, nBytes)
		b := make([]byte, nBytes)
		for i := 0; i < nBytes/2; i++ {
			var va, vb uint16
			if i < len(edgeA) {
				va, vb = edgeA[i], edgeB[i]
			} else {
				va = uint16((i*257 + 0x3c00) & 0x7f7f)
				vb = uint16((i*131 + 0x3d00) & 0x7f7f)
			}
			binary.LittleEndian.PutUint16(a[2*i:], va)
			binary.LittleEndian.PutUint16(b[2*i:], vb)
		}
		dstSW := make([]byte, nBytes)
		dstHW := make([]byte, nBytes)
		fuseBFloat16SumNEON(dstSW, a, b)
		fuseBFloat16SumBF16(dstHW, a, b)
		if !bytes.Equal(dstSW, dstHW) {
			for i := 0; i < nBytes/2; i++ {
				sw := binary.LittleEndian.Uint16(dstSW[2*i:])
				hw := binary.LittleEndian.Uint16(dstHW[2*i:])
				if sw != hw {
					t.Fatalf("fuse n=%d elem=%d: a=%#04x b=%#04x sw=%#04x hw=%#04x",
						nBytes, i, binary.LittleEndian.Uint16(a[2*i:]), binary.LittleEndian.Uint16(b[2*i:]), sw, hw)
				}
			}
		}

		inSW := append([]byte(nil), a...)
		inHW := append([]byte(nil), a...)
		reduceBFloat16SumNEON(inSW, b)
		reduceBFloat16SumBF16(inHW, b)
		if !bytes.Equal(inSW, inHW) {
			t.Fatalf("reduce in-place n=%d mismatch between SW and BFCVTN", nBytes)
		}
	}
}

func BenchmarkFuseBFloat16SumSWvsBFCVTN(b *testing.B) {
	if !hasARM64BF16 {
		b.Skip("CPU lacks FEAT_BF16")
	}
	for _, sz := range []int{16 << 10, 64 << 10, 256 << 10, 1 << 20} {
		a := make([]byte, sz)
		c := make([]byte, sz)
		dst := make([]byte, sz)
		for i := 0; i < sz; i += 2 {
			binary.LittleEndian.PutUint16(a[i:], 0x3f80)
			binary.LittleEndian.PutUint16(c[i:], 0x3f00)
		}
		b.Run(fmt.Sprintf("SW/%dKiB", sz>>10), func(b *testing.B) {
			b.SetBytes(int64(sz))
			for i := 0; i < b.N; i++ {
				fuseBFloat16SumNEON(dst, a, c)
			}
		})
		b.Run(fmt.Sprintf("BFCVTN/%dKiB", sz>>10), func(b *testing.B) {
			b.SetBytes(int64(sz))
			for i := 0; i < b.N; i++ {
				fuseBFloat16SumBF16(dst, a, c)
			}
		})
	}
}

func BenchmarkReduceSmallDecode(b *testing.B) {
	sizes := []int{4 << 10, 8 << 10, 16 << 10, 32 << 10, 64 << 10}
	dtypes := []struct {
		name  string
		dtype DType
		fill  func(a, c []byte)
	}{
		{
			name:  "BFloat16Sum",
			dtype: BFloat16,
			fill: func(a, c []byte) {
				for i := 0; i < len(a); i += 2 {
					binary.LittleEndian.PutUint16(a[i:], 0x3f80)
					binary.LittleEndian.PutUint16(c[i:], 0x3f00)
				}
			},
		},
		{
			name:  "Float16Sum",
			dtype: Float16,
			fill: func(a, c []byte) {
				for i := 0; i < len(a); i += 2 {
					binary.LittleEndian.PutUint16(a[i:], 0x3c00)
					binary.LittleEndian.PutUint16(c[i:], 0x3800)
				}
			},
		},
		{
			name:  "Float32Sum",
			dtype: Float32,
			fill: func(a, c []byte) {
				for i := 0; i < len(a); i += 4 {
					binary.LittleEndian.PutUint32(a[i:], 0x3fa00000)
					binary.LittleEndian.PutUint32(c[i:], 0x3f000000)
				}
			},
		},
	}
	for _, dt := range dtypes {
		for _, sz := range sizes {
			a := make([]byte, sz)
			c := make([]byte, sz)
			dst := make([]byte, sz)
			dt.fill(a, c)
			b.Run(fmt.Sprintf("%s/Fuse/%dKiB", dt.name, sz>>10), func(b *testing.B) {
				b.SetBytes(int64(sz))
				b.ReportAllocs()
				for range b.N {
					if _, err := fuseReduce(dst, a, c, dt.dtype, Sum); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run(fmt.Sprintf("%s/InPlace/%dKiB", dt.name, sz>>10), func(b *testing.B) {
				b.SetBytes(int64(sz))
				b.ReportAllocs()
				for range b.N {
					if err := reduce(dst, c, dt.dtype, Sum); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
