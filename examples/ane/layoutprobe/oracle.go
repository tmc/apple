package main

import (
	"math"
	"slices"
	"time"
)

// parityMetrics summarizes numerical agreement between an ANE fp16 output
// and a float64 CPU oracle.
type parityMetrics struct {
	OK        bool    `json:"ok"`
	MaxAbsErr float64 `json:"max_abs_err"`
	RefPeak   float64 `json:"ref_peak"`
	Tolerance float64 `json:"tolerance"`
	NonFinite bool    `json:"non_finite,omitempty"`
}

// randomSlice returns n deterministic pseudo-random float32 values in
// [-spread, spread) using a xorshift64 generator seeded by seed.
func randomSlice(n int, spread float64, seed uint64) []float32 {
	state := seed*2862933555777941757 + 3037000493
	if state == 0 {
		state = 0x9e3779b97f4a7c15
	}
	next := func() float64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return float64(state>>11)/(1<<52) - 1
	}
	out := make([]float32, n)
	for i := range out {
		out[i] = float32(next() * spread)
	}
	return out
}

// cpuProject computes the float64 oracle for an OIHW 1x1 convolution:
// out[o*spatial+s] = sum_{i=0..inCh-1} weight[o*inCh+i] * x[i*spatial+s].
func cpuProject(x, weight []float32, outCh, inCh, spatial int) []float64 {
	out := make([]float64, outCh*spatial)
	for o := range outCh {
		wRow := weight[o*inCh : (o+1)*inCh]
		outRow := out[o*spatial : (o+1)*spatial]
		for s := range spatial {
			var acc float64
			for i := range inCh {
				acc += float64(wRow[i]) * float64(x[i*spatial+s])
			}
			outRow[s] = acc
		}
	}
	return out
}

// cpuSwiGLUFFN computes the float64 oracle for Wd(silu(Wg(x)) * Wu(x))
// in channel-first [dim, spatial] layout.
func cpuSwiGLUFFN(x, wg, wu, wd []float32, dim, hidden, spatial int) []float64 {
	gate := cpuProject(x, wg, hidden, dim, spatial)
	up := cpuProject(x, wu, hidden, dim, spatial)
	fused := make([]float64, hidden*spatial)
	for i := range fused {
		g := gate[i]
		sig := 1.0 / (1.0 + math.Exp(-g))
		fused[i] = (g * sig) * up[i]
	}
	out := make([]float64, dim*spatial)
	for o := range dim {
		wRow := wd[o*hidden : (o+1)*hidden]
		outRow := out[o*spatial : (o+1)*spatial]
		for s := range spatial {
			var acc float64
			for i := range hidden {
				acc += float64(wRow[i]) * fused[i*spatial+s]
			}
			outRow[s] = acc
		}
	}
	return out
}

// compareOracle compares an ANE fp16 output against a float64 CPU reference
// using a magnitude-scaled fp16 tolerance matching examples/ane/modelchain.
// When any output element is non-finite (or lengths differ), NonFinite is true
// and MaxAbsErr is -1 so the struct remains JSON-serializable.
func compareOracle(got []float32, want []float64) parityMetrics {
	if len(got) != len(want) {
		return parityMetrics{
			OK:        false,
			MaxAbsErr: -1,
			NonFinite: true,
		}
	}
	var worst, peak float64
	nonFinite := false
	for i, v := range want {
		peak = math.Max(peak, math.Abs(v))
		g := float64(got[i])
		if math.IsNaN(g) || math.IsInf(g, 0) {
			nonFinite = true
			continue
		}
		worst = math.Max(worst, math.Abs(g-v))
	}
	tol := 0.02*peak + 0.01
	if nonFinite {
		return parityMetrics{
			OK:        false,
			MaxAbsErr: -1,
			RefPeak:   peak,
			Tolerance: tol,
			NonFinite: true,
		}
	}
	return parityMetrics{
		OK:        worst <= tol,
		MaxAbsErr: worst,
		RefPeak:   peak,
		Tolerance: tol,
	}
}

// maxAbsDiffF32 returns the maximum absolute difference between two float32
// slices of equal length, or -1 on length mismatch or non-finite values.
func maxAbsDiffF32(a, b []float32) float64 {
	if len(a) != len(b) {
		return -1
	}
	var worst float64
	for i := range a {
		fa, fb := float64(a[i]), float64(b[i])
		if math.IsNaN(fa) || math.IsInf(fa, 0) || math.IsNaN(fb) || math.IsInf(fb, 0) {
			return -1
		}
		worst = math.Max(worst, math.Abs(fa-fb))
	}
	return worst
}

// medianDurationUS returns the median of samples in microseconds.
func medianDurationUS(samples []time.Duration) float64 {
	if len(samples) == 0 {
		return 0
	}
	cp := slices.Clone(samples)
	slices.Sort(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 1 {
		return float64(cp[mid].Nanoseconds()) / 1e3
	}
	return float64(cp[mid-1].Nanoseconds()+cp[mid].Nanoseconds()) / 2e3
}
