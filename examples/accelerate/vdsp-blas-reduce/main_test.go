//go:build darwin

package main

import (
	"math"
	"testing"
)

func TestFloat32Parity(t *testing.T) {
	red := NewReducer(DefaultFloat16TileElems)
	lengths := []int{0, 1, 2, 3, 7, 8, 15, 16, 17, 1024, 65537}
	for _, n := range lengths {
		src := make([]float32, n)
		base := make([]float32, n)
		for i := range n {
			base[i] = float32((i%97)-48) * 0.125
			src[i] = float32(((i*7)%89)-44) * 0.25
		}
		if n >= 6 {
			base[0], src[0] = 0, 0
			base[1], src[1] = math.MaxFloat32/2, math.MaxFloat32/2
			base[2], src[2] = -math.MaxFloat32/2, -math.MaxFloat32/2
			base[3], src[3] = math.SmallestNonzeroFloat32, math.SmallestNonzeroFloat32
			base[4], src[4] = float32(math.Inf(1)), 1.0
			base[5], src[5] = float32(math.Inf(-1)), -1.0
		}

		for _, op := range []Op{OpSum, OpMin, OpMax} {
			want := append([]float32(nil), base...)
			ScalarReduceFloat32(want, src, op)

			got := append([]float32(nil), base...)
			red.ReduceFloat32(got, src, op)

			for i := range n {
				if math.Float32bits(got[i]) != math.Float32bits(want[i]) {
					t.Fatalf("len=%d op=%s idx=%d: vDSP=%g (0x%08x), want=%g (0x%08x)",
						n, op, i, got[i], math.Float32bits(got[i]), want[i], math.Float32bits(want[i]))
				}
			}

			if op == OpSum {
				gotBLAS := append([]float32(nil), base...)
				BLASAddFloat32(gotBLAS, src)
				for i := range n {
					if math.Float32bits(gotBLAS[i]) != math.Float32bits(want[i]) {
						t.Fatalf("len=%d op=Sum(BLAS) idx=%d: blas=%g (0x%08x), want=%g (0x%08x)",
							n, i, gotBLAS[i], math.Float32bits(gotBLAS[i]), want[i], math.Float32bits(want[i]))
					}
				}
			}
		}
	}
}

func TestFloat16Parity(t *testing.T) {
	red := NewReducer(DefaultFloat16TileElems)
	lengths := []int{0, 1, 3, 7, 16, 1024, DefaultFloat16TileElems - 1, DefaultFloat16TileElems, DefaultFloat16TileElems + 1, 70000}

	for _, n := range lengths {
		src := make([]uint16, n)
		base := make([]uint16, n)
		for i := range n {
			base[i] = float32ToHalf(float32((i%97)-48) * 0.125)
			src[i] = float32ToHalf(float32(((i*7)%89)-44) * 0.25)
		}
		if n >= 5 {
			base[0], src[0] = 0x0000, 0x0000 // +0, +0
			base[1], src[1] = 0x7bff, 0x7bff // max half + max half -> +Inf
			base[2], src[2] = 0x0001, 0x0001 // smallest subnormal
			base[3], src[3] = 0x7c00, 0x3c00 // +Inf, 1.0
			base[4], src[4] = 0xfc00, 0xbc00 // -Inf, -1.0
		}

		for _, op := range []Op{OpSum, OpMin, OpMax} {
			want := append([]uint16(nil), base...)
			ScalarReduceFloat16(want, src, op)

			got := append([]uint16(nil), base...)
			red.ReduceFloat16(got, src, op)

			for i := range n {
				if got[i] != want[i] {
					t.Fatalf("len=%d op=%s idx=%d: vImage+vDSP=0x%04x (%g), want=0x%04x (%g)",
						n, op, i, got[i], halfToFloat32(got[i]), want[i], halfToFloat32(want[i]))
				}
			}
		}
	}
}

func TestNaNAndUnorderedSemantics(t *testing.T) {
	red := NewReducer(64)
	qNaN1 := math.Float32frombits(0x7fc00001)
	qNaN2 := math.Float32frombits(0x7fc00002)
	sNaN := math.Float32frombits(0x7f800001)
	posInf := float32(math.Inf(1))
	negInf := float32(math.Inf(-1))
	one := float32(1.0)

	// 1. Sum must always propagate NaN for vDSP_vadd, cblas_saxpy, and scalar.
	sumCases := []struct {
		name string
		a, b float32
	}{
		{"qNaN+1", qNaN1, one},
		{"1+qNaN", one, qNaN1},
		{"sNaN+1", sNaN, one},
		{"1+sNaN", one, sNaN},
		{"qNaN+qNaN", qNaN1, qNaN2},
		{"+Inf+-Inf", posInf, negInf},
	}
	for _, tc := range sumCases {
		dScalar := []float32{tc.a}
		ScalarReduceFloat32(dScalar, []float32{tc.b}, OpSum)
		if !math.IsNaN(float64(dScalar[0])) {
			t.Fatalf("%s: scalar Sum = %v, want NaN", tc.name, dScalar[0])
		}

		dVDSP := []float32{tc.a}
		red.ReduceFloat32(dVDSP, []float32{tc.b}, OpSum)
		if !math.IsNaN(float64(dVDSP[0])) {
			t.Fatalf("%s: vDSP_vadd = %v, want NaN", tc.name, dVDSP[0])
		}

		dBLAS := []float32{tc.a}
		BLASAddFloat32(dBLAS, []float32{tc.b})
		if !math.IsNaN(float64(dBLAS[0])) {
			t.Fatalf("%s: cblas_saxpy = %v, want NaN", tc.name, dBLAS[0])
		}
	}

	// 2. Min/Max unordered float semantics:
	// x/jaccl/reduce.go uses `if a < b { return a } return b`, which returns b
	// whenever either operand is NaN:
	//   Min(NaN, 1.0) == 1.0,  Min(1.0, NaN) == NaN
	//   Max(NaN, 1.0) == 1.0,  Max(1.0, NaN) == NaN
	// Apple Silicon vDSP_vmin/vDSP_vmax propagate NaN symmetrically.
	for _, op := range []Op{OpMin, OpMax} {
		d1 := []float32{qNaN1}
		ScalarReduceFloat32(d1, []float32{one}, op)
		if d1[0] != one {
			t.Fatalf("scalar %s(qNaN, 1.0) = %v, want 1.0", op, d1[0])
		}

		d2 := []float32{one}
		ScalarReduceFloat32(d2, []float32{qNaN1}, op)
		if !math.IsNaN(float64(d2[0])) {
			t.Fatalf("scalar %s(1.0, qNaN) = %v, want NaN", op, d2[0])
		}

		v1 := []float32{qNaN1}
		red.ReduceFloat32(v1, []float32{one}, op)
		v2 := []float32{one}
		red.ReduceFloat32(v2, []float32{qNaN1}, op)
		if !math.IsNaN(float64(v1[0])) || !math.IsNaN(float64(v2[0])) {
			t.Fatalf("vDSP %s expected symmetric NaN propagation, got (%s, %s)", op, fmtF32(v1[0]), fmtF32(v2[0]))
		}
		t.Logf("vDSP %s(qNaN, 1.0)=%s, vDSP %s(1.0, qNaN)=%s (jaccl scalar: 1.0, NaN)",
			op, fmtF32(v1[0]), op, fmtF32(v2[0]))
	}

	// 3. Float16 NaN propagation for Sum.
	const hQNaN uint16 = 0x7e01
	const hOne uint16 = 0x3c00
	for _, pair := range [][2]uint16{{hQNaN, hOne}, {hOne, hQNaN}} {
		ds := []uint16{pair[0]}
		ScalarReduceFloat16(ds, []uint16{pair[1]}, OpSum)
		dv := []uint16{pair[0]}
		red.ReduceFloat16(dv, []uint16{pair[1]}, OpSum)
		if !math.IsNaN(float64(halfToFloat32(ds[0]))) || !math.IsNaN(float64(halfToFloat32(dv[0]))) {
			t.Fatalf("fp16 Sum(0x%04x, 0x%04x): scalar=0x%04x vImage+vDSP=0x%04x, want NaN",
				pair[0], pair[1], ds[0], dv[0])
		}
	}
}

func TestVDSPHorizontalSum(t *testing.T) {
	red := NewReducer(64)
	xs := []float32{1.5, -2.0, 3.25, 4.25}
	got := red.HorizontalSumFloat32(xs)
	const want float32 = 7.0
	if got != want {
		t.Fatalf("HorizontalSumFloat32 = %v, want %v", got, want)
	}

	withNaN := []float32{1.0, float32(math.NaN()), 2.0}
	if !math.IsNaN(float64(red.HorizontalSumFloat32(withNaN))) {
		t.Fatalf("HorizontalSumFloat32 with NaN did not return NaN")
	}
}

func TestZeroAllocs(t *testing.T) {
	red := NewReducer(DefaultFloat16TileElems)
	dstF32 := make([]float32, 4096)
	srcF32 := make([]float32, 4096)
	dstF16 := make([]uint16, 4096)
	srcF16 := make([]uint16, 4096)

	cases := []struct {
		name string
		fn   func()
	}{
		{"Reducer.ReduceFloat32/Sum", func() { red.ReduceFloat32(dstF32, srcF32, OpSum) }},
		{"Reducer.ReduceFloat32/Min", func() { red.ReduceFloat32(dstF32, srcF32, OpMin) }},
		{"Reducer.ReduceFloat32/Max", func() { red.ReduceFloat32(dstF32, srcF32, OpMax) }},
		{"Reducer.HorizontalSumFloat32", func() { _ = red.HorizontalSumFloat32(srcF32) }},
		{"Reducer.ReduceFloat16/Sum", func() { red.ReduceFloat16(dstF16, srcF16, OpSum) }},
		{"Reducer.ReduceFloat16/Min", func() { red.ReduceFloat16(dstF16, srcF16, OpMin) }},
		{"Reducer.ReduceFloat16/Max", func() { red.ReduceFloat16(dstF16, srcF16, OpMax) }},
	}

	for _, tc := range cases {
		allocs := testing.AllocsPerRun(50, tc.fn)
		if allocs != 0 {
			t.Errorf("%s: got %.2f allocs/op, want 0", tc.name, allocs)
		}
	}

	blasAllocs := testing.AllocsPerRun(50, func() { BLASAddFloat32(dstF32, srcF32) })
	t.Logf("accelerate.Cblas_saxpy (purego.RegisterFunc): %.0f allocs/op", blasAllocs)
}

func BenchmarkSmokeReduce1MiB(b *testing.B) {
	const payloadBytes = 1 << 20
	red := NewReducer(DefaultFloat16TileElems)
	srcF32 := makeFloat32Data(payloadBytes / 4)
	dstF32 := make([]float32, payloadBytes/4)
	srcF16 := makeFloat16Data(payloadBytes / 2)
	dstF16 := make([]uint16, payloadBytes/2)

	b.Run("float32/Sum/Scalar", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(3 * payloadBytes)
		for b.Loop() {
			ScalarReduceFloat32(dstF32, srcF32, OpSum)
		}
	})
	b.Run("float32/Sum/vDSP", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(3 * payloadBytes)
		for b.Loop() {
			red.ReduceFloat32(dstF32, srcF32, OpSum)
		}
	})
	b.Run("float32/Sum/BLAS", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(3 * payloadBytes)
		for b.Loop() {
			BLASAddFloat32(dstF32, srcF32)
		}
	})
	b.Run("float16/Sum/Scalar", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(3 * payloadBytes)
		for b.Loop() {
			ScalarReduceFloat16(dstF16, srcF16, OpSum)
		}
	})
	b.Run("float16/Sum/vImage+vDSP", func(b *testing.B) {
		b.ReportAllocs()
		b.SetBytes(3 * payloadBytes)
		for b.Loop() {
			red.ReduceFloat16(dstF16, srcF16, OpSum)
		}
	})
}
