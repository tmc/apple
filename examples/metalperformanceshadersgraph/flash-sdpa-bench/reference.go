//go:build darwin

package main

import (
	"math"
)

// errorStats summarizes elementwise numerical error between GPU and CPU results.
type errorStats struct {
	maxAbs  float64
	meanAbs float64
	rmse    float64
	maxIdx  int
}

func compareSlices(got, want []float64) errorStats {
	var st errorStats
	if len(got) == 0 {
		return st
	}
	var sumAbs, sumSq float64
	for i := range got {
		d := math.Abs(got[i] - want[i])
		if d > st.maxAbs || math.IsNaN(d) {
			st.maxAbs = d
			st.maxIdx = i
		}
		sumAbs += d
		sumSq += d * d
	}
	n := float64(len(got))
	st.meanAbs = sumAbs / n
	st.rmse = math.Sqrt(sumSq / n)
	return st
}

// sdpaReference computes scaled dot-product attention in float64 on CPU.
//
// Tensor layout is [batch, heads, seqLen, headDim] in row-major order.
// When causal is true, query position i attends only to key positions j <= i.
// When sinks is non-nil (length == heads), sinks[h] seeds the softmax
// denominator with a virtual token logit whose value vector is zero.
func sdpaReference(q, k, v, sinks []float64, batch, heads, seqLen, headDim int, scale float64, causal bool) []float64 {
	out := make([]float64, batch*heads*seqLen*headDim)
	scores := make([]float64, seqLen)

	headStride := seqLen * headDim
	batchStride := heads * headStride

	for b := range batch {
		for h := range heads {
			base := b*batchStride + h*headStride
			for i := range seqLen {
				qOff := base + i*headDim
				maxKey := seqLen
				if causal {
					maxKey = i + 1
				}

				maxScore := math.Inf(-1)
				for j := range maxKey {
					kOff := base + j*headDim
					var dot float64
					for d := range headDim {
						dot += q[qOff+d] * k[kOff+d]
					}
					s := dot * scale
					scores[j] = s
					if s > maxScore {
						maxScore = s
					}
				}
				if len(sinks) > 0 && sinks[h] > maxScore {
					maxScore = sinks[h]
				}

				var sumExp float64
				for j := range maxKey {
					e := math.Exp(scores[j] - maxScore)
					scores[j] = e
					sumExp += e
				}
				if len(sinks) > 0 {
					sumExp += math.Exp(sinks[h] - maxScore)
				}
				invSum := 1.0 / sumExp

				oOff := base + i*headDim
				for d := range headDim {
					var acc float64
					for j := range maxKey {
						acc += (scores[j] * invSum) * v[base+j*headDim+d]
					}
					out[oOff+d] = acc
				}
			}
		}
	}
	return out
}

// dequantMatmulReference computes A * dequant(W) in float64 on CPU.
//
// A has shape [m, k], W has shape [k, n].
// Per-axis dequantization follows MPSGraph's definition:
//
//	W_deq[r, c] = scales[idx] * (float64(wQuant[r, c]) - zeroPoints[idx])
//
// where idx is r when axis == 0 and c when axis == 1.
func dequantMatmulReference(a []float64, wQuant []int8, scales, zeroPoints []float64, m, k, n, axis int) []float64 {
	wDeq := make([]float64, k*n)
	for r := range k {
		for c := range n {
			idx := c
			if axis == 0 {
				idx = r
			}
			wDeq[r*n+c] = scales[idx] * (float64(wQuant[r*n+c]) - zeroPoints[idx])
		}
	}
	out := make([]float64, m*n)
	for i := range m {
		aRow := a[i*k : (i+1)*k]
		oRow := out[i*n : (i+1)*n]
		for p := range k {
			av := aRow[p]
			wRow := wDeq[p*n : (p+1)*n]
			for j := range n {
				oRow[j] += av * wRow[j]
			}
		}
	}
	return out
}

// deterministicInputs generates reproducible pseudo-random float32 values in [-amp, amp]
// using a simple splitmix64-based generator so tests and benchmarks are identical across runs.
func deterministicFloats(n int, seed uint64, amp float32) []float32 {
	out := make([]float32, n)
	x := seed
	for i := range out {
		x += 0x9e3779b97f4a7c15
		z := x
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z = z ^ (z >> 31)
		// Map to [-1, 1].
		u := float64(z>>11) * (1.0 / (1 << 53))
		out[i] = float32(2*u-1) * amp
	}
	return out
}

// deterministicInts generates reproducible signed integers in [lo, hi].
func deterministicInts(n int, seed uint64, lo, hi int8) []int8 {
	out := make([]int8, n)
	span := uint64(int(hi) - int(lo) + 1)
	x := seed
	for i := range out {
		x += 0x9e3779b97f4a7c15
		z := x
		z = (z ^ (z >> 30)) * 0xbf58476d1ce4e5b9
		z = (z ^ (z >> 27)) * 0x94d049bb133111eb
		z = z ^ (z >> 31)
		out[i] = int8(int(lo) + int(z%span))
	}
	return out
}
