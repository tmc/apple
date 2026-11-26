//go:build darwin

package main

import (
	"fmt"
	"math"
)

// decodeKernelSource defines a two-stage decode micro-step in Metal Shading Language:
//
//  1. rmsnorm: per-row RMS normalization using threadgroup parallel reduction.
//  2. silu_gate_residual: SwiGLU-style SiLU gating plus residual connection:
//     out[i] = silu(norm[i] * gate[i]) * up[i] + x[i].
//
// Both Metal 3 and Metal 4 execute the exact same shader source and buffer layouts.
const decodeKernelSource = `
#include <metal_stdlib>
using namespace metal;

struct RMSNormParams {
    uint hidden;
    float eps;
    uint _pad0;
    uint _pad1;
};

struct ElemParams {
    uint count;
    uint _pad0;
    uint _pad1;
    uint _pad2;
};

// One threadgroup processes one batch row (gid = batch row index).
kernel void rmsnorm(
    device const float *x      [[buffer(0)]],
    device const float *weight [[buffer(1)]],
    device float       *norm   [[buffer(2)]],
    constant RMSNormParams &p  [[buffer(3)]],
    uint row   [[threadgroup_position_in_grid]],
    uint tid   [[thread_index_in_threadgroup]],
    uint tgdim [[threads_per_threadgroup]])
{
    threadgroup float partial[256];

    const uint base = row * p.hidden;
    float sum_sq = 0.0f;
    for (uint i = tid; i < p.hidden; i += tgdim) {
        float v = x[base + i];
        sum_sq += v * v;
    }
    partial[tid] = sum_sq;
    threadgroup_barrier(mem_flags::mem_threadgroup);

    for (uint stride = tgdim >> 1; stride > 0; stride >>= 1) {
        if (tid < stride) {
            partial[tid] += partial[tid + stride];
        }
        threadgroup_barrier(mem_flags::mem_threadgroup);
    }

    float inv_rms = rsqrt(partial[0] / float(p.hidden) + p.eps);
    for (uint i = tid; i < p.hidden; i += tgdim) {
        norm[base + i] = x[base + i] * inv_rms * weight[i];
    }
}

kernel void silu_gate_residual(
    device const float *norm [[buffer(0)]],
    device const float *gate [[buffer(1)]],
    device const float *up   [[buffer(2)]],
    device const float *x    [[buffer(3)]],
    device float       *out  [[buffer(4)]],
    constant ElemParams &p   [[buffer(5)]],
    uint gid [[thread_position_in_grid]])
{
    if (gid >= p.count) {
        return;
    }
    float g = norm[gid] * gate[gid];
    float silu = g / (1.0f + exp(-g));
    out[gid] = silu * up[gid] + x[gid];
}
`

type rmsNormParams struct {
	Hidden uint32
	Eps    float32
	_      [2]uint32
}

type elemParams struct {
	Count uint32
	_     [3]uint32
}

// decodeInputs holds deterministic host-side inputs for the decode micro-step.
type decodeInputs struct {
	Batch  int
	Hidden int
	Layers int
	Eps    float32

	X      []float32 // [batch * hidden]
	Weight []float32 // [hidden]
	Gate   []float32 // [batch * hidden]
	Up     []float32 // [batch * hidden]
}

func makeDecodeInputs(batch, hidden, layers int, eps float32) decodeInputs {
	n := batch * hidden
	in := decodeInputs{
		Batch:  batch,
		Hidden: hidden,
		Layers: layers,
		Eps:    eps,
		X:      make([]float32, n),
		Weight: make([]float32, hidden),
		Gate:   make([]float32, n),
		Up:     make([]float32, n),
	}
	for i := range in.X {
		// Small bounded values so multi-layer residual stays well-conditioned.
		in.X[i] = float32(math.Sin(float64(i)*0.013+0.1)) * 0.5
		in.Gate[i] = float32(math.Cos(float64(i)*0.017+0.3)) * 0.4
		in.Up[i] = float32(math.Sin(float64(i)*0.029-0.2)) * 0.3
	}
	for i := range in.Weight {
		in.Weight[i] = 0.8 + 0.4*float32(i%17)/16.0
	}
	return in
}

// cpuDecodeMicroStep computes the exact CPU reference for Layers iterations of
// RMSNorm followed by SiLU-gated residual.
func cpuDecodeMicroStep(in decodeInputs) []float32 {
	n := in.Batch * in.Hidden
	cur := make([]float32, n)
	copy(cur, in.X)
	norm := make([]float32, n)
	next := make([]float32, n)

	for range in.Layers {
		for b := range in.Batch {
			base := b * in.Hidden
			var sumSq float64
			for i := range in.Hidden {
				v := float64(cur[base+i])
				sumSq += v * v
			}
			invRMS := float32(1.0 / math.Sqrt(sumSq/float64(in.Hidden)+float64(in.Eps)))
			for i := range in.Hidden {
				norm[base+i] = cur[base+i] * invRMS * in.Weight[i]
			}
		}
		for i := range n {
			g := norm[i] * in.Gate[i]
			silu := g / (1.0 + float32(math.Exp(float64(-g))))
			next[i] = silu*in.Up[i] + cur[i]
		}
		cur, next = next, cur
	}
	return cur
}

type parityReport struct {
	MaxAbsErr float64
	MaxRelErr float64
	WorstIdx  int
	GotAt     float32
	WantAt    float32
}

func (p parityReport) String() string {
	return fmt.Sprintf("max_abs=%.2e max_rel=%.2e (idx=%d got=%g want=%g)",
		p.MaxAbsErr, p.MaxRelErr, p.WorstIdx, p.GotAt, p.WantAt)
}

func compareSlices(got, want []float32) parityReport {
	var r parityReport
	for i := range want {
		absErr := math.Abs(float64(got[i]) - float64(want[i]))
		denom := math.Max(1e-6, math.Abs(float64(want[i])))
		relErr := absErr / denom
		if absErr > r.MaxAbsErr {
			r.MaxAbsErr = absErr
			r.WorstIdx = i
			r.GotAt = got[i]
			r.WantAt = want[i]
		}
		if relErr > r.MaxRelErr {
			r.MaxRelErr = relErr
		}
	}
	return r
}
