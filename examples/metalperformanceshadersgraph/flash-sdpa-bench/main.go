//go:build darwin

// Command flash-sdpa-bench is a zero-cgo Apple first-party numerical and speed
// oracle built on MPSGraphExecutable.
//
// It exercises two core LLM inference primitives through purego Metal and
// MetalPerformanceShadersGraph bindings:
//   - Fused causal Scaled Dot-Product Attention (SDPA) via
//     MPSGraph.ScaledDotProductAttentionWithQueryTensorKeyTensorValueTensorDescriptorName
//     with MPSGraphSDPADescriptor (SetIsCausal, optional SetSinksTensor).
//   - Quantized int4/int8 weight dequantization + matrix multiplication via
//     DequantizeTensorScaleTensorZeroPointTensorDataTypeAxisName and
//     MatrixMultiplicationWithPrimaryTensorSecondaryTensorName.
//
// Both primitives are verified against a pure-Go float64 CPU reference before
// running steady-state MPSGraphExecutable benchmarks.
package main

import (
	"encoding/binary"
	"errors"
	"flag"
	"fmt"
	"math"
	"os"
	"runtime"
	"strconv"
	"strings"
)

func init() {
	runtime.LockOSThread()
}

type benchFlags struct {
	seqList    string
	batch      int
	heads      int
	headDim    int
	dtypeStr   string
	sinks      bool
	warmup     int
	iters      int
	mmM        int
	mmK        int
	mmN        int
	verifyOnly bool
}

func main() {
	var f benchFlags
	flag.StringVar(&f.seqList, "seq", "256,1024,2048", "comma-separated sequence lengths for SDPA benchmarks")
	flag.IntVar(&f.batch, "batch", 1, "batch size for SDPA benchmarks")
	flag.IntVar(&f.heads, "heads", 16, "number of attention heads for SDPA benchmarks")
	flag.IntVar(&f.headDim, "head-dim", 128, "head dimension for SDPA benchmarks")
	flag.StringVar(&f.dtypeStr, "dtype", "both", "floating-point precision to benchmark: fp16, bf16, or both")
	flag.BoolVar(&f.sinks, "sinks", false, "also benchmark causal SDPA with attention sinks")
	flag.IntVar(&f.warmup, "warmup", 3, "warmup iterations per compiled executable")
	flag.IntVar(&f.iters, "iters", 10, "timed iterations per compiled executable")
	flag.IntVar(&f.mmM, "m", 1024, "M dimension for dequant+matmul benchmark")
	flag.IntVar(&f.mmK, "k", 4096, "K dimension for dequant+matmul benchmark")
	flag.IntVar(&f.mmN, "n", 4096, "N dimension for dequant+matmul benchmark")
	flag.BoolVar(&f.verifyOnly, "verify-only", false, "run numerical parity checks only")
	flag.Parse()

	if err := runCLI(f); err != nil {
		fmt.Fprintf(os.Stderr, "flash-sdpa-bench: %v\n", err)
		os.Exit(1)
	}
}

func parseSeqLengths(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		v, err := strconv.Atoi(p)
		if err != nil || v <= 0 {
			return nil, fmt.Errorf("invalid sequence length %q", p)
		}
		out = append(out, v)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("at least one sequence length is required")
	}
	return out, nil
}

func parseDTypes(s string) ([]floatDType, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "fp16":
		return []floatDType{dtypeFP16}, nil
	case "bf16":
		return []floatDType{dtypeBF16}, nil
	case "both":
		return []floatDType{dtypeFP16, dtypeBF16}, nil
	default:
		return nil, fmt.Errorf("unsupported -dtype %q (want fp16, bf16, or both)", s)
	}
}

func runCLI(f benchFlags) error {
	seqs, err := parseSeqLengths(f.seqList)
	if err != nil {
		return err
	}
	dtypes, err := parseDTypes(f.dtypeStr)
	if err != nil {
		return err
	}

	ctx, err := newMetalContext()
	if err != nil {
		return err
	}
	sdpaPath := "maskTensor fallback (macOS < 27)"
	if hasSDPADescriptor() {
		sdpaPath = "MPSGraphSDPADescriptor (isCausal)"
	}
	fmt.Printf("device: %s (CGO_ENABLED=0 purego MPSGraphExecutable, sdpa=%s)\n\n", ctx.deviceName(), sdpaPath)

	fmt.Println("=== Numerical Parity vs float64 CPU Reference ===")
	if err := runAllParityChecks(ctx); err != nil {
		return err
	}
	if f.verifyOnly {
		return nil
	}

	fmt.Printf("\n=== Causal SDPA Steady-State Benchmark (B=%d H=%d D=%d, warmup=%d iters=%d) ===\n",
		f.batch, f.heads, f.headDim, f.warmup, f.iters)
	fmt.Printf("%-6s %-6s %-7s %10s %10s %10s %12s\n", "dtype", "sinks", "seqLen", "med_ms", "min_ms", "mean_ms", "eff_TFLOP/s")

	sinkModes := []bool{false}
	if f.sinks {
		sinkModes = append(sinkModes, true)
	}
	for _, dt := range dtypes {
		for _, useSinks := range sinkModes {
			for _, seq := range seqs {
				cfg := sdpaConfig{
					batch:    f.batch,
					heads:    f.heads,
					seqLen:   seq,
					headDim:  f.headDim,
					dtype:    dt,
					causal:   true,
					useSinks: useSinks,
				}
				n := cfg.batch * cfg.heads * cfg.seqLen * cfg.headDim
				q := dt.encode(deterministicFloats(n, 101, 0.5))
				k := dt.encode(deterministicFloats(n, 202, 0.5))
				v := dt.encode(deterministicFloats(n, 303, 0.5))
				var sinks []uint16
				if useSinks {
					sinks = dt.encode(deterministicFloats(cfg.heads, 404, 0.5))
				}
				compiled, err := compileSDPA(ctx, cfg, q, k, v, sinks)
				if err != nil {
					return fmt.Errorf("compile SDPA %s seq=%d sinks=%v: %w", dt, seq, useSinks, err)
				}
				res, err := benchmarkExecutable(ctx, compiled.exec, compiled.inputs, compiled.results, f.warmup, f.iters, compiled.flops())
				if err != nil {
					return fmt.Errorf("bench SDPA %s seq=%d: %w", dt, seq, err)
				}
				fmt.Printf("%-6s %-6v %-7d %10.3f %10.3f %10.3f %12.2f\n",
					dt, useSinks, seq, res.medianMs, res.minMs, res.meanMs, res.tflops)
			}
		}
	}

	fmt.Printf("\n=== Quantized Dequant+Matmul Steady-State Benchmark (M=%d K=%d N=%d, axis=1, warmup=%d iters=%d) ===\n",
		f.mmM, f.mmK, f.mmN, f.warmup, f.iters)
	fmt.Printf("%-6s %-6s %10s %10s %10s %12s\n", "quant", "dtype", "med_ms", "min_ms", "mean_ms", "eff_TFLOP/s")

	for _, qb := range []quantBits{quantInt8, quantInt4} {
		for _, dt := range dtypes {
			cfg := dequantMatmulConfig{
				m:     f.mmM,
				k:     f.mmK,
				n:     f.mmN,
				axis:  1,
				qbits: qb,
				dtype: dt,
			}
			aU16, wBytes, scaleU16, zpBytes, _, _, _, _ := makeDequantInputs(cfg, 505)
			compiled, err := compileDequantMatmul(ctx, cfg, aU16, wBytes, scaleU16, zpBytes)
			if err != nil {
				return fmt.Errorf("compile dequant+matmul %s/%s: %w", qb, dt, err)
			}
			res, err := benchmarkExecutable(ctx, compiled.exec, compiled.inputs, compiled.results, f.warmup, f.iters, compiled.flops())
			if err != nil {
				return fmt.Errorf("bench dequant+matmul %s/%s: %w", qb, dt, err)
			}
			fmt.Printf("%-6s %-6s %10.3f %10.3f %10.3f %12.2f\n",
				qb, dt, res.medianMs, res.minMs, res.meanMs, res.tflops)
		}
	}
	return nil
}

func runAllParityChecks(ctx *metalContext) error {
	sdpaCases := []struct {
		name string
		cfg  sdpaConfig
	}{
		{"causal-sdpa-fp16", sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeFP16, causal: true}},
		{"causal-sdpa-bf16", sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeBF16, causal: true}},
		{"causal-sdpa-sinks-fp16", sdpaConfig{batch: 1, heads: 4, seqLen: 64, headDim: 64, dtype: dtypeFP16, causal: true, useSinks: true}},
	}
	for _, tc := range sdpaCases {
		st, err := verifySDPA(ctx, tc.cfg)
		if errors.Is(err, errSinksRequiresMacOS27) {
			fmt.Printf("  %-26s SKIP (%v)\n", tc.name, err)
			continue
		}
		if err != nil {
			return fmt.Errorf("%s: %w", tc.name, err)
		}
		tol := tc.cfg.dtype.maxAbsTol()
		status := "PASS"
		if st.maxAbs >= tol {
			status = "FAIL"
		}
		fmt.Printf("  %-26s maxAbs=%.6f (tol<%.0e) meanAbs=%.6f rmse=%.6f [%s]\n",
			tc.name, st.maxAbs, tol, st.meanAbs, st.rmse, status)
		if st.maxAbs >= tol {
			return fmt.Errorf("%s maxAbs %.6f >= tol %.6f", tc.name, st.maxAbs, tol)
		}
	}

	dqCases := []struct {
		name string
		cfg  dequantMatmulConfig
		tol  float64
	}{
		{"dequant-int8-matmul-fp16", dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt8, dtype: dtypeFP16}, 1e-2},
		{"dequant-int4-matmul-fp16", dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt4, dtype: dtypeFP16}, 1e-2},
		{"dequant-int8-matmul-bf16", dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt8, dtype: dtypeBF16}, 3e-2},
		{"dequant-int4-matmul-bf16", dequantMatmulConfig{m: 32, k: 64, n: 48, axis: 1, qbits: quantInt4, dtype: dtypeBF16}, 3e-2},
	}
	for _, tc := range dqCases {
		st, err := verifyDequantMatmul(ctx, tc.cfg)
		if err != nil {
			return fmt.Errorf("%s: %w", tc.name, err)
		}
		status := "PASS"
		if st.maxAbs >= tc.tol {
			status = "FAIL"
		}
		fmt.Printf("  %-26s maxAbs=%.6f (tol<%.0e) meanAbs=%.6f rmse=%.6f [%s]\n",
			tc.name, st.maxAbs, tc.tol, st.meanAbs, st.rmse, status)
		if st.maxAbs >= tc.tol {
			return fmt.Errorf("%s maxAbs %.6f >= tol %.6f", tc.name, st.maxAbs, tc.tol)
		}
	}
	return nil
}

func verifySDPA(ctx *metalContext, cfg sdpaConfig) (errorStats, error) {
	n := cfg.batch * cfg.heads * cfg.seqLen * cfg.headDim
	qU16 := cfg.dtype.encode(deterministicFloats(n, 11, 0.5))
	kU16 := cfg.dtype.encode(deterministicFloats(n, 22, 0.5))
	vU16 := cfg.dtype.encode(deterministicFloats(n, 33, 0.5))
	var sinksU16 []uint16
	var sinksF64 []float64
	if cfg.useSinks {
		sinksU16 = cfg.dtype.encode(deterministicFloats(cfg.heads, 44, 0.75))
		sinksF64 = cfg.dtype.decodeToFloat64(sinksU16)
	}

	compiled, err := compileSDPA(ctx, cfg, qU16, kU16, vU16, sinksU16)
	if err != nil {
		return errorStats{}, err
	}
	gotU16, err := compiled.run(ctx)
	if err != nil {
		return errorStats{}, err
	}

	qF64 := cfg.dtype.decodeToFloat64(qU16)
	kF64 := cfg.dtype.decodeToFloat64(kU16)
	vF64 := cfg.dtype.decodeToFloat64(vU16)
	gotF64 := cfg.dtype.decodeToFloat64(gotU16)

	scale := 1.0 / math.Sqrt(float64(cfg.headDim))
	wantF64 := sdpaReference(qF64, kF64, vF64, sinksF64, cfg.batch, cfg.heads, cfg.seqLen, cfg.headDim, scale, cfg.causal)
	return compareSlices(gotF64, wantF64), nil
}

func makeDequantInputs(cfg dequantMatmulConfig, seed uint64) (
	aU16 []uint16, wBytes []byte, scaleBytes []byte, zpBytes []byte,
	aF64 []float64, wI8 []int8, scaleF64 []float64, zpF64 []float64,
) {
	aU16 = cfg.dtype.encode(deterministicFloats(cfg.m*cfg.k, seed+1, 0.5))
	aF64 = cfg.dtype.decodeToFloat64(aU16)

	axisLen := cfg.n
	if cfg.axis == 0 {
		axisLen = cfg.k
	}

	var lo, hi int8
	var scaleAmp float32
	if cfg.qbits == quantInt4 {
		lo, hi = -8, 7
		scaleAmp = 0.05
	} else {
		lo, hi = -128, 127
		scaleAmp = 0.004
	}
	wI8 = deterministicInts(cfg.k*cfg.n, seed+2, lo, hi)
	zpI8 := deterministicInts(axisLen, seed+3, lo/2, hi/2)

	// Keep scales strictly positive and bounded.
	rawScales := deterministicFloats(axisLen, seed+4, scaleAmp)
	for i, v := range rawScales {
		if v < 0 {
			v = -v
		}
		rawScales[i] = v + scaleAmp*0.25
	}
	if cfg.qbits == quantInt4 && cfg.dtype == dtypeBF16 {
		scaleBytes = make([]byte, len(rawScales)*4)
		scaleF64 = make([]float64, len(rawScales))
		for i, v := range rawScales {
			binary.LittleEndian.PutUint32(scaleBytes[i*4:], math.Float32bits(v))
			scaleF64[i] = float64(v)
		}
	} else {
		scaleU16 := cfg.dtype.encode(rawScales)
		scaleBytes = make([]byte, len(scaleU16)*2)
		for i, u := range scaleU16 {
			binary.LittleEndian.PutUint16(scaleBytes[i*2:], u)
		}
		scaleF64 = cfg.dtype.decodeToFloat64(scaleU16)
	}

	zpF64 = make([]float64, axisLen)
	for i, z := range zpI8 {
		zpF64[i] = float64(z)
	}

	if cfg.qbits == quantInt4 {
		wBytes = packInt4(wI8)
		zpBytes = packInt4(zpI8)
	} else {
		wBytes = make([]byte, len(wI8))
		for i, v := range wI8 {
			wBytes[i] = byte(v)
		}
		zpBytes = make([]byte, len(zpI8))
		for i, v := range zpI8 {
			zpBytes[i] = byte(v)
		}
	}
	return aU16, wBytes, scaleBytes, zpBytes, aF64, wI8, scaleF64, zpF64
}

func verifyDequantMatmul(ctx *metalContext, cfg dequantMatmulConfig) (errorStats, error) {
	aU16, wBytes, scaleU16, zpBytes, aF64, wI8, scaleF64, zpF64 := makeDequantInputs(cfg, 77)
	compiled, err := compileDequantMatmul(ctx, cfg, aU16, wBytes, scaleU16, zpBytes)
	if err != nil {
		return errorStats{}, err
	}
	gotU16, err := compiled.run(ctx)
	if err != nil {
		return errorStats{}, err
	}
	gotF64 := cfg.dtype.decodeToFloat64(gotU16)
	wantF64 := dequantMatmulReference(aF64, wI8, scaleF64, zpF64, cfg.m, cfg.k, cfg.n, cfg.axis)
	return compareSlices(gotF64, wantF64), nil
}
