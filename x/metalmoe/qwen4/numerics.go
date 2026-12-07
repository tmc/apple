package qwen4

import (
	"math"
)

// Numerics selects how Model.Step rounds intermediate values.
type Numerics int

const (
	// FP32 keeps every activation in float32.
	FP32 Numerics = iota
	// UzuLike rounds activations to BF16 where Uzu stores them, quantizes
	// trellis-linear inputs to per-token int8 after rotation, and quantizes
	// attention queries, keys, and values to int8 after a fixed rotation,
	// as Uzu's kernels do. It exists to tell numerical near-ties from
	// semantic bugs when comparing against Uzu.
	UzuLike
)

// roundBF16 rounds x to the nearest BF16 value, ties to even.
func roundBF16(x float32) float32 {
	b := math.Float32bits(x)
	if b&0x7F800000 == 0x7F800000 {
		return x
	}
	b += 0x7FFF + (b>>16)&1
	return math.Float32frombits(b &^ 0xFFFF)
}

// bf (in place) rounds v to BF16 under UzuLike numerics.
func (m *Model) bf(v []float32) []float32 {
	if m.Numerics == UzuLike {
		for i, x := range v {
			v[i] = roundBF16(x)
		}
	}
	return v
}

func (m *Model) bf1(x float32) float32 {
	if m.Numerics == UzuLike {
		return roundBF16(x)
	}
	return x
}

// mul computes dst = W x under the model's numerics.
func (m *Model) mul(w matrix, dst, x []float32) {
	if m.Numerics != UzuLike {
		w.MulVec(dst, x)
		return
	}
	switch w := w.(type) {
	case *stackMatrix:
		o := 0
		for _, p := range w.parts {
			m.mul(p, dst[o:o+p.Rows()], x)
			o += p.Rows()
		}
		return
	case *qtipMatrix:
		xr := rotate(x, w.signs, w.orth)
		for i, v := range xr {
			xr[i] = roundBF16(v)
		}
		quantizeInt8(xr)
		off := w.t.offset(xr)
		parallelRows(w.t.rows, func(lo, hi int) {
			for r := lo; r < hi; r++ {
				dst[r] = w.t.dotRow(r, xr, off)
			}
		})
	default:
		w.MulVec(dst, x)
	}
	m.bf(dst)
}

// quantizeInt8 replaces v with its per-vector symmetric int8 quantization
// (scale max|v|/127, round half away from zero), dequantized.
func quantizeInt8(v []float32) {
	var mx float32
	for _, x := range v {
		mx = max(mx, abs32(x))
	}
	scale := float32(1)
	if mx > 0 && !math.IsInf(float64(mx), 0) {
		scale = mx / 127
	}
	for i, x := range v {
		q := float32(math.Round(float64(x / scale)))
		v[i] = min(max(q, -127), 127) * scale
	}
}

var kvRotationSigns = [8]uint32{0x9e3779b9, 0x85ebca6b, 0xc2b2ae35, 0x27d4eb2f, 0x165667b1, 0xbf58476d, 0x94d049bb, 0xd6e8feb8}

func kvSign(ch int) float32 {
	if kvRotationSigns[ch/32%8]>>(ch%32)&1 != 0 {
		return -1
	}
	return 1
}

// quantizeKV rotates v (sign flips then Hadamard) and replaces it with its
// int8 quantization with a BF16 scale, round half to even, dequantized.
// The result stays in the rotated basis.
func quantizeKV(v []float32) {
	for i := range v {
		v[i] *= kvSign(i)
	}
	hadamard(v)
	var mx float32
	for _, x := range v {
		mx = max(mx, abs32(x))
	}
	scale := float32(1)
	if mx > 0 {
		scale = roundBF16(mx / 127)
	}
	for i, x := range v {
		q := float32(math.RoundToEven(float64(x / scale)))
		v[i] = min(max(q, -127), 127) * scale
	}
}

// unrotateKV inverts the rotation of quantizeKV.
func unrotateKV(v []float32) {
	hadamard(v)
	for i := range v {
		v[i] *= kvSign(i)
	}
}

func (m *Model) quantKV(v []float32) {
	if m.Numerics == UzuLike {
		quantizeKV(v)
	}
}
