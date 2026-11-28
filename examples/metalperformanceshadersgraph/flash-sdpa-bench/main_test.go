//go:build darwin

package main

import (
	"errors"
	"math"
	"testing"
)

func TestFP16RoundTrip(t *testing.T) {
	tests := []float32{0, -0, 1, -1, 0.5, -0.25, 3.140625, 65504, 1e-4, -1e-4}
	for _, want := range tests {
		h := float32ToFP16(want)
		got := fp16ToFloat32(h)
		if math.Abs(float64(got-want)) > 1e-3*math.Max(1, math.Abs(float64(want))) {
			t.Errorf("fp16 roundtrip(%v): got %v (bits=0x%04x)", want, got, h)
		}
	}
}

func TestBF16RoundTrip(t *testing.T) {
	tests := []float32{0, -0, 1, -1, 0.5, -0.25, 3.140625, 1e10, -1e-10}
	for _, want := range tests {
		h := float32ToBF16(want)
		got := bf16ToFloat32(h)
		if math.Abs(float64(got-want)) > 1e-2*math.Max(1, math.Abs(float64(want))) {
			t.Errorf("bf16 roundtrip(%v): got %v (bits=0x%04x)", want, got, h)
		}
	}
}

func TestInt4PackUnpack(t *testing.T) {
	want := []int8{-8, -7, -1, 0, 1, 6, 7, -4, 3}
	packed := packInt4(want)
	if len(packed) != 5 {
		t.Fatalf("len(packed) = %d, want 5", len(packed))
	}
	got := unpackInt4(packed, len(want))
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("index %d: got %d, want %d", i, got[i], want[i])
		}
	}
}

func TestCausalSDPAParity(t *testing.T) {
	ctx, err := newMetalContext()
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}

	cases := []struct {
		name string
		cfg  sdpaConfig
		tol  float64
	}{
		{
			name: "fp16",
			cfg:  sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeFP16, causal: true},
			tol:  1e-2,
		},
		{
			name: "bf16",
			cfg:  sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeBF16, causal: true},
			tol:  2e-2,
		},
		{
			name: "fp16_sinks",
			cfg:  sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeFP16, causal: true, useSinks: true},
			tol:  1e-2,
		},
		{
			name: "bf16_sinks",
			cfg:  sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeBF16, causal: true, useSinks: true},
			tol:  2e-2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, err := verifySDPA(ctx, tc.cfg)
			if errors.Is(err, errSinksRequiresMacOS27) {
				t.Skip(err)
			}
			if err != nil {
				t.Fatalf("verifySDPA(%s): %v", tc.name, err)
			}
			t.Logf("%s: maxAbs=%.6f meanAbs=%.6f rmse=%.6f (tol<%.0e)",
				tc.name, st.maxAbs, st.meanAbs, st.rmse, tc.tol)
			if st.maxAbs >= tc.tol {
				t.Errorf("%s: maxAbs=%.6f >= tol=%.6f (at idx %d)", tc.name, st.maxAbs, tc.tol, st.maxIdx)
			}
		})
	}
}

func TestDequantMatmulParity(t *testing.T) {
	ctx, err := newMetalContext()
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}

	cases := []struct {
		name string
		cfg  dequantMatmulConfig
		tol  float64
	}{
		{
			name: "int8_fp16_axis1",
			cfg:  dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt8, dtype: dtypeFP16},
			tol:  1e-2,
		},
		{
			name: "int4_fp16_axis1",
			cfg:  dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt4, dtype: dtypeFP16},
			tol:  1e-2,
		},
		{
			name: "int8_bf16_axis1",
			cfg:  dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt8, dtype: dtypeBF16},
			tol:  3e-2,
		},
		{
			name: "int4_bf16_axis1",
			cfg:  dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt4, dtype: dtypeBF16},
			tol:  3e-2,
		},
		{
			name: "int8_fp16_axis0",
			cfg:  dequantMatmulConfig{m: 16, k: 64, n: 32, axis: 0, qbits: quantInt8, dtype: dtypeFP16},
			tol:  1e-2,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			st, err := verifyDequantMatmul(ctx, tc.cfg)
			if err != nil {
				t.Fatalf("verifyDequantMatmul(%s): %v", tc.name, err)
			}
			t.Logf("%s: maxAbs=%.6f meanAbs=%.6f rmse=%.6f (tol<%.0e)",
				tc.name, st.maxAbs, st.meanAbs, st.rmse, tc.tol)
			if st.maxAbs >= tc.tol {
				t.Errorf("%s: maxAbs=%.6f >= tol=%.6f (at idx %d)", tc.name, st.maxAbs, tc.tol, st.maxIdx)
			}
		})
	}
}

func TestBenchmarkSmoke(t *testing.T) {
	ctx, err := newMetalContext()
	if err != nil {
		t.Skipf("Metal unavailable: %v", err)
	}
	cfg := sdpaConfig{batch: 1, heads: 4, seqLen: 256, headDim: 64, dtype: dtypeFP16, causal: true}
	n := cfg.batch * cfg.heads * cfg.seqLen * cfg.headDim
	q := cfg.dtype.encode(deterministicFloats(n, 1, 0.5))
	k := cfg.dtype.encode(deterministicFloats(n, 2, 0.5))
	v := cfg.dtype.encode(deterministicFloats(n, 3, 0.5))
	compiled, err := compileSDPA(ctx, cfg, q, k, v, nil)
	if err != nil {
		t.Fatalf("compileSDPA: %v", err)
	}
	res, err := benchmarkExecutable(ctx, compiled.exec, compiled.inputs, compiled.results, 1, 2, compiled.flops())
	if err != nil {
		t.Fatalf("benchmarkExecutable: %v", err)
	}
	if res.medianMs <= 0 || res.tflops <= 0 {
		t.Fatalf("invalid timing result: %+v", res)
	}
	t.Logf("smoke SDPA seq=256: median=%.3f ms, eff=%.2f TFLOP/s", res.medianMs, res.tflops)
}
