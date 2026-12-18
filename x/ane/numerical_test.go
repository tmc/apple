//go:build darwin

package ane

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
	"unsafe"

	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/x/ane/mil"
)

// refFP16ToFloat64 decodes an IEEE 754-2008 binary16 bit pattern using
// pure-Go float64 arithmetic (math.Ldexp), independent of the bit-twiddling
// fp16ToFloat32 implementation in surface.go.
func refFP16ToFloat64(h uint16) float64 {
	sign := (h >> 15) & 1
	exp := int((h >> 10) & 0x1F)
	frac := int(h & 0x3FF)

	var v float64
	switch {
	case exp == 0 && frac == 0:
		v = 0
	case exp == 0:
		// Subnormal: (-1)^sign * 2^-14 * (frac / 2^10) = frac * 2^-24.
		v = math.Ldexp(float64(frac), -24)
	case exp == 0x1F && frac == 0:
		v = math.Inf(1)
	case exp == 0x1F:
		return math.NaN()
	default:
		// Normal: (-1)^sign * 2^(exp-15) * (1 + frac / 2^10).
		v = math.Ldexp(float64(1024+frac), exp-25)
	}
	if sign == 1 {
		return math.Copysign(v, -1)
	}
	return v
}

// refFloat64ToFP16 encodes a float64 to IEEE 754-2008 binary16 with round to
// nearest, ties to even, using pure-Go math.Frexp/Ldexp arithmetic independent
// of float32ToFP16.
func refFloat64ToFP16(f float64) uint16 {
	var sign uint16
	if math.Signbit(f) {
		sign = 0x8000
	}
	if math.IsNaN(f) {
		return sign | 0x7E00
	}
	af := math.Abs(f)
	if math.IsInf(af, 1) || af >= 65520.0 {
		return sign | 0x7C00
	}
	if af == 0 {
		return sign
	}

	// Subnormal range: < 2^-14.
	minNormal := math.Ldexp(1, -14)
	if af < minNormal {
		scaled := math.Ldexp(af, 24) // units of 2^-24 (min subnormal)
		q := math.RoundToEven(scaled)
		if q >= 1024 {
			// Rounded up to smallest normal.
			return sign | 0x0400
		}
		return sign | uint16(q)
	}

	// Normal range: [2^-14, 65520).
	// Frexp returns frac in [0.5, 1.0) and exp such that af == frac * 2^exp.
	frac, exp := math.Frexp(af)
	// Exponent of leading 1 bit is e = exp - 1 in [-14, 15].
	e := exp - 1
	// Scale mantissa so 1.xxx... is in [1024, 2048).
	scaled := math.Ldexp(frac, 11)
	q := math.RoundToEven(scaled)
	if q >= 2048 {
		q = 1024
		e++
		if e > 15 {
			return sign | 0x7C00
		}
	}
	return sign | uint16((e+15)<<10) | uint16(int(q)-1024)
}

func TestFP16EdgeCasesIndependentReference(t *testing.T) {
	// 1. Exhaustive decode check against pure-Go float64 IEEE-754 reference.
	for i := range 1 << 16 {
		h := uint16(i)
		got := fp16ToFloat32(h)
		want := refFP16ToFloat64(h)
		if math.IsNaN(want) {
			if !math.IsNaN(float64(got)) {
				t.Fatalf("fp16ToFloat32(0x%04x) = %v, want NaN", h, got)
			}
			continue
		}
		if math.Signbit(float64(got)) != math.Signbit(want) {
			t.Fatalf("fp16ToFloat32(0x%04x) sign mismatch: got=%v want=%v", h, got, want)
		}
		if float64(got) != want {
			t.Fatalf("fp16ToFloat32(0x%04x) = %g, want %g", h, got, want)
		}
	}

	// 2. Curated FP16 encoding edge cases: zeros, subnormals, rounding ties,
	//    overflow boundaries, infinities, and NaN payloads.
	edgeCases := []struct {
		name string
		in   float32
		want uint16
	}{
		{"pos_zero", 0.0, 0x0000},
		{"neg_zero", float32(math.Copysign(0, -1)), 0x8000},
		{"min_subnormal", float32(math.Ldexp(1, -24)), 0x0001},
		{"neg_min_subnormal", float32(-math.Ldexp(1, -24)), 0x8001},
		{"half_min_subnormal_tie_to_even_zero", float32(math.Ldexp(1, -25)), 0x0000},
		{"neg_half_min_subnormal_tie_to_even_neg_zero", float32(-math.Ldexp(1, -25)), 0x8000},
		{"above_half_min_subnormal", math.Nextafter32(float32(math.Ldexp(1, -25)), 1), 0x0001},
		{"1_5x_min_subnormal_tie_to_even_2", float32(math.Ldexp(3, -25)), 0x0002},
		{"max_subnormal", float32(math.Ldexp(1023, -24)), 0x03FF},
		{"subnormal_to_normal_carry", float32(math.Ldexp(1, -14) - math.Ldexp(1, -25)), 0x0400},
		{"min_normal", float32(math.Ldexp(1, -14)), 0x0400},
		{"neg_min_normal", float32(-math.Ldexp(1, -14)), 0x8400},
		{"one", 1.0, 0x3C00},
		{"neg_one", -1.0, 0xBC00},
		{"one_plus_half_ulp_tie_even", 1.0 + float32(math.Ldexp(1, -11)), 0x3C00},
		{"one_plus_1_5_ulp_tie_even", 1.0 + float32(math.Ldexp(3, -11)), 0x3C02},
		{"max_finite", 65504.0, 0x7BFF},
		{"neg_max_finite", -65504.0, 0xFBFF},
		{"just_below_overflow", math.Nextafter32(65520.0, 0), 0x7BFF},
		{"overflow_tie_to_inf", 65520.0, 0x7C00},
		{"neg_overflow_tie_to_inf", -65520.0, 0xFC00},
		{"pos_inf", float32(math.Inf(1)), 0x7C00},
		{"neg_inf", float32(math.Inf(-1)), 0xFC00},
	}

	for _, tc := range edgeCases {
		got := float32ToFP16(tc.in)
		ref := refFloat64ToFP16(float64(tc.in))
		if got != tc.want {
			t.Errorf("%s: float32ToFP16(%g) = 0x%04x, want 0x%04x (ref=0x%04x)", tc.name, tc.in, got, tc.want, ref)
		}
		if ref != tc.want {
			t.Errorf("%s: refFloat64ToFP16(%g) = 0x%04x, want 0x%04x", tc.name, tc.in, ref, tc.want)
		}
	}

	// 3. NaN payloads must stay NaN (exponent 0x1F, nonzero mantissa), never Inf.
	for _, bits := range []uint32{0x7FC00000, 0xFFC00000, 0x7F800001, 0x7FBFFFFF, 0x7FFFFFFF, 0xFF800001} {
		h := float32ToFP16(math.Float32frombits(bits))
		if (h&0x7C00) != 0x7C00 || (h&0x03FF) == 0 {
			t.Errorf("float32ToFP16(NaN 0x%08x) = 0x%04x, want NaN", bits, h)
		}
	}

	// 4. Normal tie-to-even boundaries across every fp16 normal exponent [-14, 15].
	for e := -14; e <= 15; e++ {
		for _, sign := range []uint32{0, 0x80000000} {
			base := sign | uint32((e+127)<<23) | 0x1000
			for _, delta := range []uint32{0, 0x2000, 0x0001, 0x0FFF, 0x2001} {
				f := math.Float32frombits(base | delta)
				got := float32ToFP16(f)
				want := refFloat64ToFP16(float64(f))
				if got != want {
					t.Fatalf("exp=%d bits=0x%08x: float32ToFP16=0x%04x, ref=0x%04x", e, base|delta, got, want)
				}
			}
		}
	}
}

func TestStridedSurfaceRandomizedShapes(t *testing.T) {
	rng := rand.New(rand.NewPCG(0x5EED_A11E_0005, 0xCAFE_BABE_1234))

	// Deliberately cover prime/odd dimensions, partial NEON 8-lane tails,
	// and non-multiples of 16/32/64 bytes.
	channels := []int{1, 2, 3, 5, 7, 13, 17}
	heights := []int{1, 2, 3, 5}
	widths := []int{1, 2, 3, 5, 7, 8, 9, 15, 16, 17, 31, 32, 33, 47, 63, 64, 65, 97}

	numTrials := 20
	if testing.Short() {
		numTrials = 10
	}

	edgePool := []float32{
		0.0,
		float32(math.Copysign(0, -1)),
		float32(math.Ldexp(1, -24)),
		float32(-math.Ldexp(1, -24)),
		float32(math.Ldexp(1023, -24)),
		float32(math.Ldexp(1, -14)),
		1.0, -1.0, 0.375, -12.75, 65504.0, -65504.0,
	}

	for trial := range numTrials {
		c := channels[rng.IntN(len(channels))]
		h := heights[rng.IntN(len(heights))]
		w := widths[rng.IntN(len(widths))]
		elemSize := 2
		if trial%2 == 1 {
			elemSize = 4
		}
		// Add occasional extra 64-byte row/plane padding beyond minimum.
		rowStride := RowStrideFor(w, elemSize) + 64*(trial%2)
		planeStride := h*rowStride + 64*((trial/2)%2)

		layout := TensorLayout{
			Channels:    c,
			Height:      h,
			Width:       w,
			ElemSize:    elemSize,
			RowStride:   rowStride,
			PlaneStride: planeStride,
		}

		t.Run(fmt.Sprintf("trial%d_C%d_H%d_W%d_E%d", trial, c, h, w, elemSize), func(t *testing.T) {
			surf, err := createSurfaceForLayout(layout)
			if err != nil {
				t.Fatalf("createSurfaceForLayout(%+v): %v", layout, err)
			}
			defer cfRelease(uintptr(surf))

			// Pre-fill entire surface with sentinel 0xA5 to verify padding bytes
			// between rows and planes are never overwritten.
			poison := make([]byte, layout.AllocSize())
			for i := range poison {
				poison[i] = 0xA5
			}
			if err := writeSurface(surf, poison); err != nil {
				t.Fatalf("writeSurface poison: %v", err)
			}

			n := layout.LogicalElements()
			in := make([]float32, n)
			for i := range in {
				if i < len(edgePool) {
					in[i] = edgePool[i]
				} else {
					in[i] = float32((rng.Float64()*2 - 1) * 128)
				}
			}

			if elemSize == 2 {
				if err := writeStridedFP16WithLayout(surf, in, layout); err != nil {
					t.Fatalf("writeStridedFP16WithLayout: %v", err)
				}
			} else {
				if err := writeStridedF32WithLayout(surf, in, layout); err != nil {
					t.Fatalf("writeStridedF32WithLayout: %v", err)
				}
			}

			raw := make([]byte, layout.AllocSize())
			if err := readSurface(surf, raw); err != nil {
				t.Fatalf("readSurface: %v", err)
			}

			// Verify padding bytes are completely intact.
			for ci := range c {
				for hi := range h {
					rowStart := ci*planeStride + hi*rowStride
					for bi := rowStart + w*elemSize; bi < rowStart+rowStride; bi++ {
						if raw[bi] != 0xA5 {
							t.Fatalf("row padding corrupted at c=%d h=%d byte=%d: got 0x%02x want 0xA5", ci, hi, bi-rowStart, raw[bi])
						}
					}
				}
				planeDataEnd := ci*planeStride + h*rowStride
				for bi := planeDataEnd; bi < (ci+1)*planeStride; bi++ {
					if raw[bi] != 0xA5 {
						t.Fatalf("plane padding corrupted at c=%d byte=%d: got 0x%02x want 0xA5", ci, bi-planeDataEnd, raw[bi])
					}
				}
			}

			// Verify readback matches independent reference bit-for-bit.
			got := make([]float32, n)
			if elemSize == 2 {
				if err := readStridedFP16WithLayout(surf, got, layout); err != nil {
					t.Fatalf("readStridedFP16WithLayout: %v", err)
				}
				for i, v := range in {
					wantBits := refFloat64ToFP16(float64(v))
					want := float32(refFP16ToFloat64(wantBits))
					if math.Float32bits(got[i]) != math.Float32bits(want) {
						t.Fatalf("fp16 round-trip[%d]: got=%g (0x%08x), want=%g (0x%08x)",
							i, got[i], math.Float32bits(got[i]), want, math.Float32bits(want))
					}
				}

				// Also exercise partial channel-range write/read when C >= 3.
				if c >= 3 {
					chOff := 1
					chCount := c - 2
					subIn := make([]float32, chCount*h*w)
					for i := range subIn {
						subIn[i] = float32((rng.Float64()*2 - 1) * 16)
					}
					if err := writeStridedFP16ChannelsWithLayout(surf, subIn, layout, chOff); err != nil {
						t.Fatalf("writeStridedFP16ChannelsWithLayout: %v", err)
					}
					subGot := make([]float32, len(subIn))
					if err := readStridedFP16ChannelsWithLayout(surf, subGot, layout, chOff); err != nil {
						t.Fatalf("readStridedFP16ChannelsWithLayout: %v", err)
					}
					for i, v := range subIn {
						want := float32(refFP16ToFloat64(refFloat64ToFP16(float64(v))))
						if math.Float32bits(subGot[i]) != math.Float32bits(want) {
							t.Fatalf("fp16 channel round-trip[%d]: got=%g want=%g", i, subGot[i], want)
						}
					}
					// Channel 0 must be untouched by the channel-slice write.
					ch0Got := make([]float32, h*w)
					if err := readStridedFP16ChannelsWithLayout(surf, ch0Got, layout, 0); err != nil {
						t.Fatalf("readStridedFP16ChannelsWithLayout(ch0): %v", err)
					}
					for i := range ch0Got {
						want := float32(refFP16ToFloat64(refFloat64ToFP16(float64(in[i]))))
						if math.Float32bits(ch0Got[i]) != math.Float32bits(want) {
							t.Fatalf("channel 0 clobbered at %d: got=%g want=%g", i, ch0Got[i], want)
						}
					}
				}
			} else {
				if err := readStridedF32WithLayout(surf, got, layout); err != nil {
					t.Fatalf("readStridedF32WithLayout: %v", err)
				}
				for i, v := range in {
					if math.Float32bits(got[i]) != math.Float32bits(v) {
						t.Fatalf("f32 round-trip[%d]: got=%g (0x%08x), want=%g (0x%08x)",
							i, got[i], math.Float32bits(got[i]), v, math.Float32bits(v))
					}
				}
			}
		})
	}
}

func TestIOSurfaceTensorStridedOddShapes(t *testing.T) {
	shapes := [][]int{
		{1, 13},
		{3, 5},
		{2, 3, 7},
		{5, 17},
		{3, 33},
	}

	rng := rand.New(rand.NewPCG(0x1050_FACE, 0x2026_1217))
	for _, shape := range shapes {
		t.Run(fmt.Sprintf("shape_%v", shape), func(t *testing.T) {
			tensor, err := NewIOSurfaceTensor(shape)
			if err != nil {
				t.Fatalf("NewIOSurfaceTensor(%v): %v", shape, err)
			}
			defer tensor.Close()

			n := tensor.NumElements()
			in := make([]float32, n)
			for i := range in {
				in[i] = float32(rng.IntN(201)-100) * 0.25
			}
			if n >= 4 {
				in[0] = 0
				in[1] = float32(math.Copysign(0, -1))
				in[2] = float32(math.Ldexp(1, -24))
				in[3] = 65504.0
			}

			if err := tensor.WriteFloat32(in); err != nil {
				t.Fatalf("WriteFloat32: %v", err)
			}

			// Verify raw CVPixelBuffer layout respects BytesPerRow stride.
			pb := tensor.PixelBuffer()
			if status := corevideo.CVPixelBufferLockBaseAddress(pb, corevideo.KCVPixelBufferLock_ReadOnly); status != 0 {
				t.Fatalf("CVPixelBufferLockBaseAddress: status %d", status)
			}
			base := corevideo.CVPixelBufferGetBaseAddress(pb)
			bpr := int(corevideo.CVPixelBufferGetBytesPerRow(pb))
			width := shape[len(shape)-1]
			height := n / width
			for h := range height {
				row := unsafe.Slice((*uint16)(unsafe.Add(base, h*bpr)), width)
				for w := range width {
					wantBits := refFloat64ToFP16(float64(in[h*width+w]))
					if row[w] != wantBits {
						corevideo.CVPixelBufferUnlockBaseAddress(pb, corevideo.KCVPixelBufferLock_ReadOnly)
						t.Fatalf("pixel buffer (bpr=%d) at h=%d w=%d = 0x%04x, want 0x%04x", bpr, h, w, row[w], wantBits)
					}
				}
			}
			corevideo.CVPixelBufferUnlockBaseAddress(pb, corevideo.KCVPixelBufferLock_ReadOnly)

			// Verify ReadFloat32 round-trips bit-exact against FP16 reference.
			got := make([]float32, n)
			if err := tensor.ReadFloat32(got); err != nil {
				t.Fatalf("ReadFloat32: %v", err)
			}
			for i, v := range in {
				want := float32(refFP16ToFloat64(refFloat64ToFP16(float64(v))))
				if math.Float32bits(got[i]) != math.Float32bits(want) {
					t.Fatalf("ReadFloat32[%d] = %g (0x%08x), want %g (0x%08x)",
						i, got[i], math.Float32bits(got[i]), want, math.Float32bits(want))
				}
			}
		})
	}
}

func TestANEFP16IdentityEdgeCases(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	shapes := []struct {
		ch, spatial int
	}{
		{3, 17},
		{7, 33},
	}

	edgeVals := []float32{
		0.0,
		float32(math.Copysign(0, -1)),
		float32(math.Ldexp(1, -14)),  // min normal
		float32(-math.Ldexp(1, -14)), // neg min normal
		0.5, -0.5, 1.0, -1.0, 3.5, -17.25,
		1024.0, -1024.0, 16384.0, -16384.0,
		32752.0, -32752.0,
	}

	for _, sh := range shapes {
		t.Run(fmt.Sprintf("C%d_W%d", sh.ch, sh.spatial), func(t *testing.T) {
			blob, err := mil.BuildIdentityWeightBlob(sh.ch)
			if err != nil {
				t.Fatal(err)
			}
			m, err := c.Compile(CompileOptions{
				ModelType:  ModelTypeMIL,
				MILText:    []byte(mil.GenIdentityFP16IO(sh.ch, sh.spatial)),
				WeightBlob: blob,
			})
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			defer m.Close()

			n := sh.ch * sh.spatial
			in := make([]float32, n)
			for i := range in {
				in[i] = edgeVals[i%len(edgeVals)]
			}
			if err := m.WriteInputFP16(0, in); err != nil {
				t.Fatalf("WriteInputFP16: %v", err)
			}
			if err := m.Eval(); err != nil {
				t.Fatalf("Eval: %v", err)
			}
			got := make([]float32, n)
			if err := m.ReadOutputFP16(0, got); err != nil {
				t.Fatalf("ReadOutputFP16: %v", err)
			}

			for i, v := range in {
				want := float32(refFP16ToFloat64(refFloat64ToFP16(float64(v))))
				if math.IsNaN(float64(got[i])) || math.IsInf(float64(got[i]), 0) {
					t.Fatalf("idx %d (in=%g): got non-finite %v", i, v, got[i])
				}
				// Exact dyadic FP16 normals through 1x1 identity conv must match
				// within 1 FP16 ULP (0 ULP in practice; allow 1e-4 relative for
				// hardware MAC rounding on large magnitudes).
				diff := math.Abs(float64(got[i]) - float64(want))
				tol := 1e-4*math.Abs(float64(want)) + 1e-5
				if diff > tol {
					t.Fatalf("idx %d (in=%g): got=%g want=%g diff=%g > tol=%g", i, v, got[i], want, diff, tol)
				}
			}
		})
	}
}

func TestANEConvRandomizedShapesCPUReference(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	type shapeCase struct {
		inCh, outCh, spatial int
		fp16IO               bool
	}
	cases := []shapeCase{
		{3, 5, 7, false},
		{7, 11, 13, true},
		{17, 19, 33, false},
	}
	if !testing.Short() {
		cases = append(cases,
			shapeCase{13, 17, 65, true},
			shapeCase{31, 13, 47, false},
			shapeCase{19, 37, 15, true},
		)
	}

	rng := rand.New(rand.NewPCG(0xC047_5EED, 0x0005_FACE))
	for _, tc := range cases {
		name := fmt.Sprintf("in%d_out%d_sp%d_fp16io=%v", tc.inCh, tc.outCh, tc.spatial, tc.fp16IO)
		t.Run(name, func(t *testing.T) {
			// Weight shape is [outCh, inCh] in row-major order.
			w := make([]float32, tc.outCh*tc.inCh)
			for i := range w {
				w[i] = float32((rng.Float64()*2 - 1) * 0.5)
			}
			// Input shape is channel-first [inCh, spatial].
			x := make([]float32, tc.inCh*tc.spatial)
			for i := range x {
				x[i] = float32((rng.Float64()*2 - 1) * 0.5)
			}

			blob, err := mil.BuildWeightBlob(w, tc.outCh, tc.inCh)
			if err != nil {
				t.Fatalf("BuildWeightBlob: %v", err)
			}
			milText := mil.GenConv(tc.inCh, tc.outCh, tc.spatial)
			if tc.fp16IO {
				milText = mil.GenConvFP16IO(tc.inCh, tc.outCh, tc.spatial)
			}

			m, err := c.Compile(CompileOptions{
				ModelType:  ModelTypeMIL,
				MILText:    []byte(milText),
				WeightBlob: blob,
			})
			if err != nil {
				t.Fatalf("Compile: %v", err)
			}
			defer m.Close()

			if tc.fp16IO {
				if err := m.WriteInputFP16(0, x); err != nil {
					t.Fatalf("WriteInputFP16: %v", err)
				}
			} else {
				if err := m.WriteInputF32(0, x); err != nil {
					t.Fatalf("WriteInputF32: %v", err)
				}
			}
			if err := m.Eval(); err != nil {
				t.Fatalf("Eval: %v", err)
			}

			got := make([]float32, tc.outCh*tc.spatial)
			if tc.fp16IO {
				if err := m.ReadOutputFP16(0, got); err != nil {
					t.Fatalf("ReadOutputFP16: %v", err)
				}
			} else {
				if err := m.ReadOutputF32(0, got); err != nil {
					t.Fatalf("ReadOutputF32: %v", err)
				}
			}

			// Independent pure-Go float64 CPU reference:
			// y[o, s] = sum_{i=0}^{inCh-1} w[o, i] * x[i, s].
			// Tolerance justification: FP16 inputs/weights have machine epsilon
			// eps_16 = 2^-10 (~9.77e-4); inner product of length inCh accumulates
			// O(sqrt(inCh) * eps_16) quantization error.
			absTol := 2e-3 + 1e-3*math.Sqrt(float64(tc.inCh))
			const relTol = 5e-3
			var maxAbsErr float64
			for o := range tc.outCh {
				for s := range tc.spatial {
					var sum float64
					for i := range tc.inCh {
						sum += float64(w[o*tc.inCh+i]) * float64(x[i*tc.spatial+s])
					}
					g := float64(got[o*tc.spatial+s])
					if math.IsNaN(g) || math.IsInf(g, 0) {
						t.Fatalf("non-finite output at o=%d s=%d: %v", o, s, g)
					}
					errAbs := math.Abs(g - sum)
					if errAbs > maxAbsErr {
						maxAbsErr = errAbs
					}
					limit := absTol + relTol*math.Abs(sum)
					if errAbs > limit {
						t.Fatalf("o=%d s=%d: got=%g want=%g absErr=%g > limit=%g", o, s, g, sum, errAbs, limit)
					}
				}
			}
			t.Logf("maxAbsErr=%.6g (absTol=%.6g)", maxAbsErr, absTol)
		})
	}
}
