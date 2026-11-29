package jaccl

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"
)

func TestReduce(t *testing.T) {
	tests := []struct {
		name  string
		dtype DType
		op    ReduceOp
		dst   []byte
		src   []byte
		want  []byte
	}{
		{"uint8 sum", Uint8, Sum, []byte{1, 250}, []byte{2, 10}, []byte{3, 4}},
		{"uint8 min", Uint8, Min, []byte{1, 250}, []byte{2, 10}, []byte{1, 10}},
		{"uint8 max", Uint8, Max, []byte{1, 250}, []byte{2, 10}, []byte{2, 250}},
		{"int32 sum", Int32, Sum, int32Bytes(-2, 10), int32Bytes(5, -3), int32Bytes(3, 7)},
		{"int32 min", Int32, Min, int32Bytes(-2, 10), int32Bytes(5, -3), int32Bytes(-2, -3)},
		{"float32 max", Float32, Max, float32Bytes(1.5, -2), float32Bytes(1.25, 3), float32Bytes(1.5, 3)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := reduce(test.dst, test.src, test.dtype, test.op); err != nil {
				t.Fatal(err)
			}
			if string(test.dst) != string(test.want) {
				t.Fatalf("reduce = %x, want %x", test.dst, test.want)
			}
		})
	}
}

func TestReduceFloat32NaN(t *testing.T) {
	dst := float32Bytes(2)
	src := float32Bytes(float32(math.NaN()))
	if err := reduce(dst, src, Float32, Sum); err != nil {
		t.Fatal(err)
	}
	if !math.IsNaN(float64(math.Float32frombits(binary.LittleEndian.Uint32(dst)))) {
		t.Fatalf("sum = %x, want NaN", dst)
	}
}

func TestReduceFloatMinMaxUsesRightOperandOnUnorderedComparison(t *testing.T) {
	tests := []struct {
		name string
		op   ReduceOp
		dst  float32
		src  float32
		want uint32
	}{
		{"max nan", Max, 1, float32(math.NaN()), math.Float32bits(float32(math.NaN()))},
		{"min nan", Min, 1, float32(math.NaN()), math.Float32bits(float32(math.NaN()))},
		{"max signed zero", Max, math.Float32frombits(0x80000000), 0, 0},
		{"min signed zero", Min, math.Float32frombits(0x80000000), 0, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dst := float32Bytes(test.dst)
			if err := reduce(dst, float32Bytes(test.src), Float32, test.op); err != nil {
				t.Fatal(err)
			}
			if got := binary.LittleEndian.Uint32(dst); got != test.want {
				t.Fatalf("bits = %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestReduceFloatSumNaNBits(t *testing.T) {
	tests := []struct {
		name  string
		dtype DType
		dst   []byte
		src   []byte
		want  []byte
	}{
		{"float32 positive then negative", Float32, uint32Bytes(0x7fc00000), uint32Bytes(0xffc00000), uint32Bytes(0x7fc00000)},
		{"float32 negative then positive", Float32, uint32Bytes(0xffc00000), uint32Bytes(0x7fc00000), uint32Bytes(0xffc00000)},
		{"float64 positive then negative", Float64, uint64Bytes(0x7ff8000000000000), uint64Bytes(0xfff8000000000000), uint64Bytes(0x7ff8000000000000)},
		{"float64 negative then positive", Float64, uint64Bytes(0xfff8000000000000), uint64Bytes(0x7ff8000000000000), uint64Bytes(0xfff8000000000000)},
		{"float32 signaling left", Float32, uint32Bytes(0x7f800001), uint32Bytes(0x3f800000), uint32Bytes(0x7fc00001)},
		{"float32 signaling right wins", Float32, uint32Bytes(0x7fc00000), uint32Bytes(0x7f800001), uint32Bytes(0x7fc00001)},
		{"float64 signaling left", Float64, uint64Bytes(0x7ff0000000000001), uint64Bytes(0x3ff0000000000000), uint64Bytes(0x7ff8000000000001)},
		{"float64 signaling right wins", Float64, uint64Bytes(0x7ff8000000000000), uint64Bytes(0x7ff0000000000001), uint64Bytes(0x7ff8000000000001)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := reduce(test.dst, test.src, test.dtype, Sum); err != nil {
				t.Fatal(err)
			}
			if string(test.dst) != string(test.want) {
				t.Fatalf("sum = %x, want %x", test.dst, test.want)
			}
		})
	}
}

func TestReduceComplexSumNaNBits(t *testing.T) {
	tests := []struct {
		name string
		dst  []byte
		src  []byte
		want []byte
	}{
		{"quiet", complex64BitBytes(0x7fc00000, 0xffc00000), complex64BitBytes(0xffc00000, 0x7fc00000), complex64BitBytes(0x7fc00000, 0xffc00000)},
		{"signaling", complex64BitBytes(0x7f800001, 0xffc00000), complex64BitBytes(0x7fc00000, 0xff800001), complex64BitBytes(0x7fc00001, 0xffc00001)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := reduce(test.dst, test.src, Complex64, Sum); err != nil {
				t.Fatal(err)
			}
			if string(test.dst) != string(test.want) {
				t.Fatalf("sum = %x, want %x", test.dst, test.want)
			}
		})
	}
}

func TestReduceAllJACCLDTypes(t *testing.T) {
	tests := []struct {
		name  string
		dtype DType
		dst   []byte
		src   []byte
		want  []byte
	}{
		{"bool", Bool, []byte{0}, []byte{1}, []byte{1}},
		{"int8", Int8, []byte{0xfe}, []byte{5}, []byte{3}},
		{"int16", Int16, int16Bytes(-2), int16Bytes(5), int16Bytes(3)},
		{"int32", Int32, int32Bytes(-2), int32Bytes(5), int32Bytes(3)},
		{"int64", Int64, int64Bytes(-2), int64Bytes(5), int64Bytes(3)},
		{"uint8", UInt8, []byte{250}, []byte{10}, []byte{4}},
		{"uint16", UInt16, uint16Bytes(65530), uint16Bytes(10), uint16Bytes(4)},
		{"uint32", UInt32, uint32Bytes(0xfffffff0), uint32Bytes(0x20), uint32Bytes(0x10)},
		{"uint64", UInt64, uint64Bytes(^uint64(0) - 1), uint64Bytes(3), uint64Bytes(1)},
		{"float16", Float16, uint16Bytes(float32ToHalf(1.5)), uint16Bytes(float32ToHalf(2.25)), uint16Bytes(float32ToHalf(3.75))},
		{"bfloat16", BFloat16, uint16Bytes(float32ToBFloat16(1.5)), uint16Bytes(float32ToBFloat16(2.25)), uint16Bytes(float32ToBFloat16(3.75))},
		{"float32", Float32, float32Bytes(1.5), float32Bytes(2.25), float32Bytes(3.75)},
		{"float64", Float64, float64Bytes(1.5), float64Bytes(2.25), float64Bytes(3.75)},
		{"complex64", Complex64, complex64Bytes(complex(1, 2)), complex64Bytes(complex(3, 4)), complex64Bytes(complex(4, 6))},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := reduce(test.dst, test.src, test.dtype, Sum); err != nil {
				t.Fatal(err)
			}
			if string(test.dst) != string(test.want) {
				t.Fatalf("reduce = %x, want %x", test.dst, test.want)
			}
		})
	}
}

func TestFloat16Conversions(t *testing.T) {
	tests := []struct {
		bits uint16
		want float32
	}{
		{0x0000, 0},
		{0x0001, math.Float32frombits(0x33800000)},
		{0x3c00, 1},
		{0xc000, -2},
	}
	for _, test := range tests {
		if got := halfToFloat32(test.bits); got != test.want {
			t.Fatalf("halfToFloat32(%#x) = %g, want %g", test.bits, got, test.want)
		}
		if got := float32ToHalf(test.want); got != test.bits {
			t.Fatalf("float32ToHalf(%g) = %#x, want %#x", test.want, got, test.bits)
		}
	}
}

func TestFloat16JACCLBoundaryEncodings(t *testing.T) {
	tests := []struct {
		name  string
		value float32
		want  uint16
	}{
		{"largest finite", 65504, 0x7bff},
		{"round overflow", 65520, 0x7c00},
		{"positive infinity", float32(math.Inf(1)), 0x7c00},
		{"negative infinity", float32(math.Inf(-1)), 0xfc00},
		{"positive nan", math.Float32frombits(0x7fc12345), 0x7e00},
		{"negative nan", math.Float32frombits(0xffc12345), 0xfe00},
	}
	for _, test := range tests {
		if got := float32ToHalf(test.value); got != test.want {
			t.Fatalf("%s: float32ToHalf(%#x) = %#x, want %#x", test.name, math.Float32bits(test.value), got, test.want)
		}
	}
	if got := float32ToBFloat16(math.Float32frombits(0xffc12345)); got != 0x7fc0 {
		t.Fatalf("bfloat16 NaN = %#x, want 0x7fc0", got)
	}
}

func TestReduceFloat16NaNUsesJACCLCanonicalPayload(t *testing.T) {
	tests := []struct {
		name string
		dst  uint16
		src  uint16
		want uint16
	}{
		{"finite then nan", 0x3c00, 0x7e00, 0x7e00},
		{"positive then negative nan", 0x7e00, 0xfe00, 0x7e00},
		{"negative then positive nan", 0xfe00, 0x7e00, 0xfe00},
		{"signaling nan quieted", 0x7d00, 0x3c00, 0x7f00},
		{"signaling right wins", 0x7e00, 0x7d00, 0x7f00},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dst := uint16Bytes(test.dst)
			if err := reduce(dst, uint16Bytes(test.src), Float16, Sum); err != nil {
				t.Fatal(err)
			}
			if got := binary.LittleEndian.Uint16(dst); got != test.want {
				t.Fatalf("float16 NaN sum = %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestReduceBFloat16NaNUsesJACCLPayload(t *testing.T) {
	tests := []struct {
		name string
		dst  uint16
		src  uint16
		want uint16
	}{
		{"signaling nan quieted", 0x7f81, 0x3f80, 0x7fc1},
		{"signaling right wins", 0x7fc0, 0x7f81, 0x7fc1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dst := uint16Bytes(test.dst)
			if err := reduce(dst, uint16Bytes(test.src), BFloat16, Sum); err != nil {
				t.Fatal(err)
			}
			if got := binary.LittleEndian.Uint16(dst); got != test.want {
				t.Fatalf("bfloat16 NaN sum = %#x, want %#x", got, test.want)
			}
		})
	}
}

func TestReduceRankMajorUsesUpstreamOrder(t *testing.T) {
	gathered := float32Bytes(1e20, -1e20, 1)
	dst := make([]byte, 4)
	if err := reduceRankMajor(dst, gathered, 3, 4, Float32, Sum); err != nil {
		t.Fatal(err)
	}
	if got := math.Float32frombits(binary.LittleEndian.Uint32(dst)); got != 1 {
		t.Fatalf("rank-major sum = %g, want 1", got)
	}

	localFirst := float32Bytes(1)
	if err := reduce(localFirst, float32Bytes(1e20), Float32, Sum); err != nil {
		t.Fatal(err)
	}
	if err := reduce(localFirst, float32Bytes(-1e20), Float32, Sum); err != nil {
		t.Fatal(err)
	}
	if got := math.Float32frombits(binary.LittleEndian.Uint32(localFirst)); got != 0 {
		t.Fatalf("local-first control = %g, want 0", got)
	}
}

func int32Bytes(values ...int32) []byte {
	data := make([]byte, 4*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[4*i:], uint32(value))
	}
	return data
}

func int16Bytes(values ...int16) []byte {
	data := make([]byte, 2*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint16(data[2*i:], uint16(value))
	}
	return data
}

func uint16Bytes(values ...uint16) []byte {
	data := make([]byte, 2*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint16(data[2*i:], value)
	}
	return data
}

func int64Bytes(values ...int64) []byte {
	data := make([]byte, 8*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint64(data[8*i:], uint64(value))
	}
	return data
}

func uint32Bytes(values ...uint32) []byte {
	data := make([]byte, 4*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[4*i:], value)
	}
	return data
}

func uint64Bytes(values ...uint64) []byte {
	data := make([]byte, 8*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint64(data[8*i:], value)
	}
	return data
}

func float32Bytes(values ...float32) []byte {
	data := make([]byte, 4*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[4*i:], math.Float32bits(value))
	}
	return data
}

func float64Bytes(values ...float64) []byte {
	data := make([]byte, 8*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint64(data[8*i:], math.Float64bits(value))
	}
	return data
}

func complex64Bytes(values ...complex64) []byte {
	data := make([]byte, 8*len(values))
	for i, value := range values {
		binary.LittleEndian.PutUint32(data[8*i:], math.Float32bits(real(value)))
		binary.LittleEndian.PutUint32(data[8*i+4:], math.Float32bits(imag(value)))
	}
	return data
}

func complex64BitBytes(realBits, imagBits uint32) []byte {
	data := make([]byte, 8)
	binary.LittleEndian.PutUint32(data, realBits)
	binary.LittleEndian.PutUint32(data[4:], imagBits)
	return data
}

func TestReduceNEONMatchesScalar(t *testing.T) {
	t.Run("uint8", func(t *testing.T) {
		const n = 4099
		a, b := make([]byte, n), make([]byte, n)
		state := uint32(1)
		for i := range n {
			state = state*1664525 + 1013904223
			a[i] = byte(state >> 24)
			state = state*1664525 + 1013904223
			b[i] = byte(state >> 24)
		}
		verifyReduceOpParity(t, UInt8, Sum, a, b, reduceUint8SumScalar)
		verifyReduceOpParity(t, Int8, Sum, a, b, reduceUint8SumScalar)
		verifyFuseOpParity(t, a, b, fuseUint8Sum, fuseUint8SumScalar)
	})

	t.Run("float16_edges", func(t *testing.T) {
		edges := []uint16{
			0x0000, 0x8000, 0x0001, 0x03ff, 0x0400, 0x3555,
			0x3c00, 0x3c01, 0xbc00, 0x7bff, 0xfbff, 0x7c00,
			0xfc00, 0x7d00, 0x7d01, 0x7e00, 0x7e01, 0xfe00, 0xfe01,
		}
		var aWords, bWords []uint16
		for _, av := range edges {
			for _, bv := range edges {
				aWords = append(aWords, av)
				bWords = append(bWords, bv)
			}
		}
		// Add an extra element so the length is not a multiple of 16.
		aWords = append(aWords, 0x3c01)
		bWords = append(bWords, 0x3555)
		a, b := uint16Bytes(aWords...), uint16Bytes(bWords...)
		verifyReduceOpParity(t, Float16, Sum, a, b, reduceFloat16SumScalar)
		verifyFuseOpParity(t, a, b, fuseFloat16Sum, fuseFloat16SumScalar)
		verifyReduceOpParity(t, Float16, Max, a, b, reduceFloat16MaxScalar)
		verifyFuseOpParity(t, a, b, fuseFloat16Max, fuseFloat16MaxScalar)
		verifyReduceOpParity(t, Float16, Min, a, b, reduceFloat16MinScalar)
		verifyFuseOpParity(t, a, b, fuseFloat16Min, fuseFloat16MinScalar)
	})

	t.Run("float16_random", func(t *testing.T) {
		const n = 4099
		a, b := make([]byte, 2*n), make([]byte, 2*n)
		state := uint32(3)
		next := func() uint16 {
			state = state*1664525 + 1013904223
			return uint16(state >> 16)
		}
		for i := range n {
			binary.LittleEndian.PutUint16(a[2*i:], next())
			binary.LittleEndian.PutUint16(b[2*i:], next())
		}
		verifyReduceOpParity(t, Float16, Sum, a, b, reduceFloat16SumScalar)
		verifyFuseOpParity(t, a, b, fuseFloat16Sum, fuseFloat16SumScalar)
		verifyReduceOpParity(t, Float16, Max, a, b, reduceFloat16MaxScalar)
		verifyFuseOpParity(t, a, b, fuseFloat16Max, fuseFloat16MaxScalar)
		verifyReduceOpParity(t, Float16, Min, a, b, reduceFloat16MinScalar)
		verifyFuseOpParity(t, a, b, fuseFloat16Min, fuseFloat16MinScalar)
	})

	t.Run("bfloat16_edges", func(t *testing.T) {
		edges := []uint16{
			0x0000, 0x8000, 0x0001, 0x007f, 0x0080, 0x3b80,
			0x3f80, 0x3f81, 0x4000, 0x7f7f, 0x7f80, 0xff80,
			0x7f81, 0x7f82, 0x7fc0, 0x7fc1, 0xffc0, 0xffc1,
		}
		var aWords, bWords []uint16
		for _, av := range edges {
			for _, bv := range edges {
				aWords = append(aWords, av)
				bWords = append(bWords, bv)
			}
		}
		// Add an extra element so the length is not a multiple of 8.
		aWords = append(aWords, 0x3f81)
		bWords = append(bWords, 0x3b80)
		a, b := uint16Bytes(aWords...), uint16Bytes(bWords...)
		verifyReduceOpParity(t, BFloat16, Sum, a, b, reduceBFloat16SumScalar)
		verifyFuseOpParity(t, a, b, fuseBFloat16Sum, fuseBFloat16SumScalar)
		verifyReduceOpParity(t, BFloat16, Max, a, b, reduceBFloat16MaxScalar)
		verifyFuseOpParity(t, a, b, fuseBFloat16Max, fuseBFloat16MaxScalar)
		verifyReduceOpParity(t, BFloat16, Min, a, b, reduceBFloat16MinScalar)
		verifyFuseOpParity(t, a, b, fuseBFloat16Min, fuseBFloat16MinScalar)
	})

	t.Run("bfloat16_random", func(t *testing.T) {
		const n = 4099
		a, b := make([]byte, 2*n), make([]byte, 2*n)
		state := uint32(1)
		next := func() uint16 {
			state = state*1664525 + 1013904223
			return uint16(state >> 16)
		}
		for i := range n {
			binary.LittleEndian.PutUint16(a[2*i:], next())
			binary.LittleEndian.PutUint16(b[2*i:], next())
		}
		verifyReduceOpParity(t, BFloat16, Sum, a, b, reduceBFloat16SumScalar)
		verifyFuseOpParity(t, a, b, fuseBFloat16Sum, fuseBFloat16SumScalar)
		verifyReduceOpParity(t, BFloat16, Max, a, b, reduceBFloat16MaxScalar)
		verifyFuseOpParity(t, a, b, fuseBFloat16Max, fuseBFloat16MaxScalar)
		verifyReduceOpParity(t, BFloat16, Min, a, b, reduceBFloat16MinScalar)
		verifyFuseOpParity(t, a, b, fuseBFloat16Min, fuseBFloat16MinScalar)
	})

	t.Run("float32_edges", func(t *testing.T) {
		edges := []uint32{
			0x00000000, 0x80000000, 0x00000001, 0x007fffff,
			0x00800000, 0x3f800000, 0xbf800000, 0x7f7fffff,
			0x7f800000, 0xff800000, 0x7f800001, 0x7f800002,
			0x7fc00000, 0x7fc00001, 0xffc00000, 0xffc00001,
		}
		var aWords, bWords []uint32
		for _, av := range edges {
			for _, bv := range edges {
				aWords = append(aWords, av)
				bWords = append(bWords, bv)
			}
		}
		// Add an extra element so the length is not a multiple of 8.
		aWords = append(aWords, 0x3f800000)
		bWords = append(bWords, 0xbf800000)
		a, b := uint32Bytes(aWords...), uint32Bytes(bWords...)
		verifyReduceOpParity(t, Float32, Sum, a, b, reduceFloat32SumScalar)
		verifyFuseOpParity(t, a, b, fuseFloat32Sum, fuseFloat32SumScalar)
		verifyReduceOpParity(t, Float32, Max, a, b, reduceFloat32MaxScalar)
		verifyFuseOpParity(t, a, b, fuseFloat32Max, fuseFloat32MaxScalar)
		verifyReduceOpParity(t, Float32, Min, a, b, reduceFloat32MinScalar)
		verifyFuseOpParity(t, a, b, fuseFloat32Min, fuseFloat32MinScalar)
	})

	t.Run("float32_random_and_complex64", func(t *testing.T) {
		const n = 4098 // even count for complex64, non-multiple of 8 for float32
		a, b := make([]byte, 4*n), make([]byte, 4*n)
		state := uint32(7)
		next := func() uint32 {
			state = state*1664525 + 1013904223
			return state
		}
		for i := range n {
			binary.LittleEndian.PutUint32(a[4*i:], next())
			binary.LittleEndian.PutUint32(b[4*i:], next())
		}
		verifyReduceOpParity(t, Float32, Sum, a, b, reduceFloat32SumScalar)
		verifyReduceOpParity(t, Complex64, Sum, a, b, reduceFloat32SumScalar)
		verifyFuseOpParity(t, a, b, fuseFloat32Sum, fuseFloat32SumScalar)
		verifyReduceOpParity(t, Float32, Max, a, b, reduceFloat32MaxScalar)
		verifyFuseOpParity(t, a, b, fuseFloat32Max, fuseFloat32MaxScalar)
		verifyReduceOpParity(t, Float32, Min, a, b, reduceFloat32MinScalar)
		verifyFuseOpParity(t, a, b, fuseFloat32Min, fuseFloat32MinScalar)
	})

	t.Run("int32_uint32", func(t *testing.T) {
		edges := []uint32{
			0, 1, 2, 0x7ffffffe, 0x7fffffff, 0x80000000, 0x80000001, 0xfffffffe, 0xffffffff,
		}
		var aWords, bWords []uint32
		for _, av := range edges {
			for _, bv := range edges {
				aWords = append(aWords, av)
				bWords = append(bWords, bv)
			}
		}
		state := uint32(11)
		for range 1000 {
			state = state*1664525 + 1013904223
			aWords = append(aWords, state)
			state = state*1664525 + 1013904223
			bWords = append(bWords, state)
		}
		a, b := uint32Bytes(aWords...), uint32Bytes(bWords...)
		verifyReduceOpParity(t, Int32, Sum, a, b, reduceUint32SumScalar)
		verifyReduceOpParity(t, UInt32, Sum, a, b, reduceUint32SumScalar)
		verifyFuseOpParity(t, a, b, fuseUint32Sum, fuseUint32SumScalar)
		verifyReduceOpParity(t, Int32, Max, a, b, reduceInt32MaxScalar)
		verifyFuseOpParity(t, a, b, fuseInt32Max, fuseInt32MaxScalar)
		verifyReduceOpParity(t, Int32, Min, a, b, reduceInt32MinScalar)
		verifyFuseOpParity(t, a, b, fuseInt32Min, fuseInt32MinScalar)
		verifyReduceOpParity(t, UInt32, Max, a, b, reduceUint32MaxScalar)
		verifyFuseOpParity(t, a, b, fuseUint32Max, fuseUint32MaxScalar)
		verifyReduceOpParity(t, UInt32, Min, a, b, reduceUint32MinScalar)
		verifyFuseOpParity(t, a, b, fuseUint32Min, fuseUint32MinScalar)
	})

	t.Run("int64_uint64", func(t *testing.T) {
		edges := []uint64{
			0, 1, 2,
			0x7ffffffffffffffe, 0x7fffffffffffffff,
			0x8000000000000000, 0x8000000000000001,
			0xfffffffffffffffe, 0xffffffffffffffff,
		}
		var aWords, bWords []uint64
		for _, av := range edges {
			for _, bv := range edges {
				aWords = append(aWords, av)
				bWords = append(bWords, bv)
			}
		}
		state := uint64(13)
		for range 515 {
			state = state*6364136223846793005 + 1442695040888963407
			aWords = append(aWords, state)
			state = state*6364136223846793005 + 1442695040888963407
			bWords = append(bWords, state)
		}
		a, b := uint64Bytes(aWords...), uint64Bytes(bWords...)
		verifyReduceOpParity(t, Int64, Sum, a, b, reduceUint64SumScalar)
		verifyReduceOpParity(t, UInt64, Sum, a, b, reduceUint64SumScalar)
		verifyFuseOpParity(t, a, b, fuseUint64Sum, fuseUint64SumScalar)
		verifyReduceOpParity(t, Int64, Max, a, b, reduceInt64MaxScalar)
		verifyFuseOpParity(t, a, b, fuseInt64Max, fuseInt64MaxScalar)
		verifyReduceOpParity(t, Int64, Min, a, b, reduceInt64MinScalar)
		verifyFuseOpParity(t, a, b, fuseInt64Min, fuseInt64MinScalar)
		verifyReduceOpParity(t, UInt64, Max, a, b, reduceUint64MaxScalar)
		verifyFuseOpParity(t, a, b, fuseUint64Max, fuseUint64MaxScalar)
		verifyReduceOpParity(t, UInt64, Min, a, b, reduceUint64MinScalar)
		verifyFuseOpParity(t, a, b, fuseUint64Min, fuseUint64MinScalar)
	})
}

func verifyReduceOpParity(t *testing.T, dtype DType, op ReduceOp, a, b []byte, scalar func(dst, src []byte)) {
	t.Helper()
	want := append([]byte(nil), a...)
	scalar(want, b)

	// Aligned in-place reduce.
	got := append([]byte(nil), a...)
	if err := reduce(got, b, dtype, op); err != nil {
		t.Fatalf("reduce(%v, %v): %v", dtype, op, err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("reduce(%v, %v) mismatch vs scalar", dtype, op)
	}

	// Unaligned (+1 byte offset) in-place reduce.
	uDstBuf := make([]byte, len(a)+1)
	uSrcBuf := make([]byte, len(b)+1)
	copy(uDstBuf[1:], a)
	copy(uSrcBuf[1:], b)
	if err := reduce(uDstBuf[1:], uSrcBuf[1:], dtype, op); err != nil {
		t.Fatalf("unaligned reduce(%v, %v): %v", dtype, op, err)
	}
	if !bytes.Equal(uDstBuf[1:], want) {
		t.Fatalf("unaligned reduce(%v, %v) mismatch vs scalar", dtype, op)
	}

	// Rank-major 2-rank (fused path) and 3-rank (fused + in-place).
	gathered2 := make([]byte, 2*len(a))
	copy(gathered2[:len(a)], a)
	copy(gathered2[len(a):], b)
	rm2 := make([]byte, len(a))
	if err := reduceRankMajor(rm2, gathered2, 2, len(a), dtype, op); err != nil {
		t.Fatalf("reduceRankMajor 2-rank(%v, %v): %v", dtype, op, err)
	}
	if !bytes.Equal(rm2, want) {
		t.Fatalf("reduceRankMajor 2-rank(%v, %v) mismatch vs scalar", dtype, op)
	}

	want3 := append([]byte(nil), want...)
	scalar(want3, a)
	gathered3 := make([]byte, 3*len(a))
	copy(gathered3[:len(a)], a)
	copy(gathered3[len(a):2*len(a)], b)
	copy(gathered3[2*len(a):], a)
	rm3 := make([]byte, len(a))
	if err := reduceRankMajor(rm3, gathered3, 3, len(a), dtype, op); err != nil {
		t.Fatalf("reduceRankMajor 3-rank(%v, %v): %v", dtype, op, err)
	}
	if !bytes.Equal(rm3, want3) {
		t.Fatalf("reduceRankMajor 3-rank(%v, %v) mismatch vs scalar", dtype, op)
	}
}

func verifyFuseOpParity(t *testing.T, a, b []byte, fused, scalar func(dst, a, b []byte)) {
	t.Helper()
	want := make([]byte, len(a))
	scalar(want, a, b)

	// Disjoint dst.
	got := make([]byte, len(a))
	fused(got, a, b)
	if !bytes.Equal(got, want) {
		t.Fatalf("fused disjoint mismatch vs scalar")
	}

	// dst aliases a.
	aliasA := append([]byte(nil), a...)
	fused(aliasA, aliasA, b)
	if !bytes.Equal(aliasA, want) {
		t.Fatalf("fused dst==a mismatch vs scalar")
	}

	// dst aliases b.
	aliasB := append([]byte(nil), b...)
	fused(aliasB, a, aliasB)
	if !bytes.Equal(aliasB, want) {
		t.Fatalf("fused dst==b mismatch vs scalar")
	}
}

func BenchmarkReduce(b *testing.B) {
	sizes := []struct {
		name  string
		bytes int
	}{
		{"64KiB", 64 << 10},
		{"1MiB", 1 << 20},
		{"4MiB", 4 << 20},
	}
	initF32 := func(dst, src []byte) {
		for i := 0; i < len(src); i += 4 {
			binary.LittleEndian.PutUint32(dst[i:], math.Float32bits(1.25))
			binary.LittleEndian.PutUint32(src[i:], math.Float32bits(0.5))
		}
	}
	initF16 := func(dst, src []byte) {
		for i := 0; i < len(src); i += 2 {
			binary.LittleEndian.PutUint16(dst[i:], 0x3c00)
			binary.LittleEndian.PutUint16(src[i:], 0x3800)
		}
	}
	initBF16 := func(dst, src []byte) {
		for i := 0; i < len(src); i += 2 {
			binary.LittleEndian.PutUint16(dst[i:], 0x3f80)
			binary.LittleEndian.PutUint16(src[i:], 0x3f00)
		}
	}
	initI32 := func(dst, src []byte) {
		for i := 0; i < len(src); i += 4 {
			binary.LittleEndian.PutUint32(dst[i:], uint32(i))
			binary.LittleEndian.PutUint32(src[i:], uint32(i^0x55555555))
		}
	}
	initI64 := func(dst, src []byte) {
		for i := 0; i < len(src); i += 8 {
			binary.LittleEndian.PutUint64(dst[i:], uint64(i))
			binary.LittleEndian.PutUint64(src[i:], uint64(i^0x5555555555555555))
		}
	}
	cases := []struct {
		name   string
		dtype  DType
		op     ReduceOp
		scalar func(dst, src []byte)
		init   func(dst, src []byte)
	}{
		{"Float16Sum", Float16, Sum, reduceFloat16SumScalar, initF16},
		{"Float16Max", Float16, Max, reduceFloat16MaxScalar, initF16},
		{"BFloat16Sum", BFloat16, Sum, reduceBFloat16SumScalar, initBF16},
		{"BFloat16Max", BFloat16, Max, reduceBFloat16MaxScalar, initBF16},
		{"Float32Sum", Float32, Sum, reduceFloat32SumScalar, initF32},
		{"Float32Max", Float32, Max, reduceFloat32MaxScalar, initF32},
		{"Int32Sum", Int32, Sum, reduceUint32SumScalar, initI32},
		{"Int32Max", Int32, Max, reduceInt32MaxScalar, initI32},
		{"UInt32Min", UInt32, Min, reduceUint32MinScalar, initI32},
		{"Int64Sum", Int64, Sum, reduceUint64SumScalar, initI64},
		{"Int64Max", Int64, Max, reduceInt64MaxScalar, initI64},
		{"UInt64Min", UInt64, Min, reduceUint64MinScalar, initI64},
		{
			name:   "UInt8Sum",
			dtype:  UInt8,
			op:     Sum,
			scalar: reduceUint8SumScalar,
			init: func(dst, src []byte) {
				for i := range src {
					dst[i] = byte(i)
					src[i] = byte(i + 1)
				}
			},
		},
	}

	for _, tc := range cases {
		for _, sz := range sizes {
			b.Run(fmt.Sprintf("%s/%s/NEON", tc.name, sz.name), func(b *testing.B) {
				dst := make([]byte, sz.bytes)
				src := make([]byte, sz.bytes)
				tc.init(dst, src)
				b.SetBytes(int64(sz.bytes))
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if err := reduce(dst, src, tc.dtype, tc.op); err != nil {
						b.Fatal(err)
					}
				}
			})
			b.Run(fmt.Sprintf("%s/%s/Scalar", tc.name, sz.name), func(b *testing.B) {
				dst := make([]byte, sz.bytes)
				src := make([]byte, sz.bytes)
				tc.init(dst, src)
				b.SetBytes(int64(sz.bytes))
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					tc.scalar(dst, src)
				}
			})
			b.Run(fmt.Sprintf("%s/%s/RankMajor2", tc.name, sz.name), func(b *testing.B) {
				dst := make([]byte, sz.bytes)
				gathered := make([]byte, 2*sz.bytes)
				tc.init(gathered[:sz.bytes], gathered[sz.bytes:])
				b.SetBytes(int64(sz.bytes))
				b.ReportAllocs()
				b.ResetTimer()
				for range b.N {
					if err := reduceRankMajor(dst, gathered, 2, sz.bytes, tc.dtype, tc.op); err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}
