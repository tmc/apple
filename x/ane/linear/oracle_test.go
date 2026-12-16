//go:build darwin

package linear

import (
	"context"
	"errors"
	"math"
	"testing"

	"github.com/tmc/apple/x/ane"
)

func requireANE(t *testing.T) {
	t.Helper()
	info, err := ane.Probe()
	if errors.Is(err, ane.ErrNoANE) {
		t.Skip("no ANE available")
	}
	if err != nil {
		t.Fatalf("probe ANE: %v", err)
	}
	if !info.HasANE {
		t.Skip("no ANE available")
	}
}

func TestExecutorCPUOracle(t *testing.T) {
	requireANE(t)

	tests := []struct {
		name   string
		batch  int
		inDim  int
		outDim int
	}{
		{name: "3x5x7", batch: 3, inDim: 5, outDim: 7},
		{name: "4x12x6", batch: 4, inDim: 12, outDim: 6},
		{name: "2x7x11", batch: 2, inDim: 7, outDim: 11},
	}

	const (
		absTol = 2e-3
		relTol = 5e-3
	)

	ctx := context.Background()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec := New(Options{})
			defer exec.Close()

			x := makeDistinctMatrix(tt.batch, tt.inDim, 11)
			w1 := makeDistinctMatrix(tt.outDim, tt.inDim, 22)
			want1 := linearCPUF64(x, w1, tt.batch, tt.inDim, tt.outDim)

			if tt.batch >= 2 && slicesEqualF64(want1[:tt.outDim], want1[tt.outDim:2*tt.outDim]) {
				t.Fatal("reference output rows 0 and 1 are identical; test input is degenerate")
			}

			got1, st1, err := exec.LinearWithStats(ctx, x, w1, tt.batch, tt.inDim, tt.outDim)
			if err != nil {
				t.Fatalf("LinearWithStats(w1): %v", err)
			}
			if !st1.Compiled {
				t.Errorf("first call Compiled=false, want true")
			}
			assertFiniteWithinTol(t, "LinearWithStats(w1)", got1, want1, absTol, relTol)

			// Same weights must hit cache.
			dst := make([]float32, tt.batch*tt.outDim)
			st2, err := exec.LinearIntoWithStats(ctx, dst, x, w1, tt.batch, tt.inDim, tt.outDim)
			if err != nil {
				t.Fatalf("LinearIntoWithStats(w1): %v", err)
			}
			if st2.Compiled {
				t.Errorf("second call with same weights Compiled=true, want false")
			}
			assertFiniteWithinTol(t, "LinearIntoWithStats(w1)", dst, want1, absTol, relTol)

			// Different weights on static Executor must compile a second kernel.
			w2 := makeDistinctMatrix(tt.outDim, tt.inDim, 33)
			want2 := linearCPUF64(x, w2, tt.batch, tt.inDim, tt.outDim)
			got2, st3, err := exec.LinearWithStats(ctx, x, w2, tt.batch, tt.inDim, tt.outDim)
			if err != nil {
				t.Fatalf("LinearWithStats(w2): %v", err)
			}
			if !st3.Compiled {
				t.Errorf("call with new weights Compiled=false, want true")
			}
			assertFiniteWithinTol(t, "LinearWithStats(w2)", got2, want2, absTol, relTol)

			stats := exec.Stats()
			if stats.Compiles != 2 || stats.Kernels != 2 || stats.CacheHits != 1 {
				t.Errorf("Stats() = %+v, want Compiles=2 Kernels=2 CacheHits=1", stats)
			}
		})
	}
}

func TestDynamicExecutorCPUOracle(t *testing.T) {
	requireANE(t)

	tests := []struct {
		name   string
		batch  int
		inDim  int
		outDim int
	}{
		{name: "3x5x7", batch: 3, inDim: 5, outDim: 7},
		{name: "4x12x6", batch: 4, inDim: 12, outDim: 6},
		{name: "2x7x11", batch: 2, inDim: 7, outDim: 11},
	}

	const (
		absTol = 2e-3
		relTol = 5e-3
	)

	ctx := context.Background()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec := NewDynamic(Options{})
			defer exec.Close()

			x := makeDistinctMatrix(tt.batch, tt.inDim, 44)
			w1 := makeDistinctMatrix(tt.outDim, tt.inDim, 55)
			want1 := linearCPUF64(x, w1, tt.batch, tt.inDim, tt.outDim)

			got1, st1, err := exec.LinearWithStats(ctx, x, w1, tt.batch, tt.inDim, tt.outDim)
			if err != nil {
				t.Fatalf("LinearWithStats(w1): %v", err)
			}
			if !st1.Compiled {
				t.Errorf("first call Compiled=false, want true")
			}
			assertFiniteWithinTol(t, "Dynamic/Linear(w1)", got1, want1, absTol, relTol)

			// Different weights with the same shape must reuse the compiled kernel.
			w2 := makeDistinctMatrix(tt.outDim, tt.inDim, 66)
			want2 := linearCPUF64(x, w2, tt.batch, tt.inDim, tt.outDim)
			got2, st2, err := exec.LinearWithStats(ctx, x, w2, tt.batch, tt.inDim, tt.outDim)
			if err != nil {
				t.Fatalf("LinearWithStats(w2): %v", err)
			}
			if st2.Compiled {
				t.Errorf("second call with different weights Compiled=true, want false")
			}
			assertFiniteWithinTol(t, "Dynamic/Linear(w2)", got2, want2, absTol, relTol)

			// IO-layout fast path (wIO is [inDim, outDim]) must also reuse the same kernel.
			wIO := make([]float32, tt.inDim*tt.outDim)
			transposeWeightsRowMajorOIToIO(wIO, w2, tt.inDim, tt.outDim)
			dst := make([]float32, tt.batch*tt.outDim)
			st3, err := exec.LinearIOIntoWithStats(ctx, dst, x, wIO, tt.batch, tt.inDim, tt.outDim)
			if err != nil {
				t.Fatalf("LinearIOIntoWithStats(wIO): %v", err)
			}
			if st3.Compiled {
				t.Errorf("LinearIOIntoWithStats Compiled=true, want false")
			}
			assertFiniteWithinTol(t, "Dynamic/LinearIO(w2)", dst, want2, absTol, relTol)

			stats := exec.Stats()
			if stats.Compiles != 1 || stats.Kernels != 1 || stats.CacheHits != 2 {
				t.Errorf("Stats() = %+v, want Compiles=1 Kernels=1 CacheHits=2", stats)
			}
		})
	}
}

func TestDynamicPrimeAndPatchWeightsABA(t *testing.T) {
	requireANE(t)

	const (
		batch  = 4
		inDim  = 6
		outDim = 9
		absTol = 2e-3
		relTol = 5e-3
	)

	ctx := context.Background()
	exec := NewDynamic(Options{})
	defer exec.Close()

	// Build non-square IO-layout weights [inDim, outDim] with distinct rows:
	// A, B1 (first row patched), B (first & last row patched), C & D (full replacement controls).
	wA := makeDistinctMatrix(inDim, outDim, 303)
	wB1 := append([]float32(nil), wA...)
	for c := 0; c < outDim; c++ {
		wB1[0*outDim+c] = -wA[0*outDim+c] + 0.75 + float32(c)*0.05
	}
	wB := append([]float32(nil), wB1...)
	lastRow := inDim - 1
	for c := 0; c < outDim; c++ {
		wB[lastRow*outDim+c] = -wA[lastRow*outDim+c] - 0.65 - float32(c)*0.04
	}
	wC := makeDistinctMatrix(inDim, outDim, 909)
	for i := range wC {
		wC[i] += 0.5
	}
	wD := makeDistinctMatrix(inDim, outDim, 1011)

	xs0 := []int{0, 1, 2, lastRow}
	xs1 := []int{3, 4}

	evalOneHotAll := func(label string) (out0, out1 []float32) {
		t.Helper()
		out0 = make([]float32, len(xs0)*outDim)
		st0, err := exec.LinearOneHotIOIntoWithStats(ctx, out0, xs0, batch, inDim, outDim)
		if err != nil {
			t.Fatalf("%s LinearOneHotIOIntoWithStats(xs0): %v", label, err)
		}
		if st0.Compiled {
			t.Errorf("%s xs0: Compiled=true, want false", label)
		}
		out1 = make([]float32, len(xs1)*outDim)
		st1, err := exec.LinearOneHotIOIntoWithStats(ctx, out1, xs1, batch, inDim, outDim)
		if err != nil {
			t.Fatalf("%s LinearOneHotIOIntoWithStats(xs1): %v", label, err)
		}
		if st1.Compiled {
			t.Errorf("%s xs1: Compiled=true, want false", label)
		}
		return out0, out1
	}

	// Step 1: Prime A (compiles once) and evaluate.
	if err := exec.PrimeWeightsIO(batch, inDim, outDim, wA); err != nil {
		t.Fatalf("PrimeWeightsIO(wA): %v", err)
	}
	if st := exec.Stats(); st.Compiles != 1 || st.Kernels != 1 {
		t.Fatalf("after PrimeWeightsIO(A): Stats() = %+v, want Compiles=1 Kernels=1", st)
	}
	gotA0, gotA1 := evalOneHotAll("A")
	assertFiniteWithinTol(t, "A/xs0", gotA0, oneHotOracle(wA, xs0, outDim), absTol, relTol)
	assertFiniteWithinTol(t, "A/xs1", gotA1, oneHotOracle(wA, xs1, outDim), absTol, relTol)

	// Step 2: Patch first row only -> B1.
	if err := exec.UpdateWeightsIORows(batch, inDim, outDim, wB1, []int{0}); err != nil {
		t.Fatalf("UpdateWeightsIORows(first row): %v", err)
	}
	gotB1_0, gotB1_1 := evalOneHotAll("B1")
	assertFiniteWithinTol(t, "B1/xs0", gotB1_0, oneHotOracle(wB1, xs0, outDim), absTol, relTol)
	assertFiniteWithinTol(t, "B1/xs1", gotB1_1, oneHotOracle(wB1, xs1, outDim), absTol, relTol)
	if rowMaxAbsDiff(gotB1_0, gotA0, 0, outDim) < 0.1 {
		t.Fatalf("patching first row did not change row 0 output")
	}
	for _, pos := range []int{1, 2, 3} {
		assertRowExact(t, "B1 untouched xs0", gotB1_0, gotA0, pos, outDim)
	}
	for _, pos := range []int{0, 1} {
		assertRowExact(t, "B1 untouched xs1", gotB1_1, gotA1, pos, outDim)
	}

	// Step 3: Patch last row separately -> B.
	if err := exec.UpdateWeightsIORows(batch, inDim, outDim, wB, []int{lastRow}); err != nil {
		t.Fatalf("UpdateWeightsIORows(last row): %v", err)
	}
	gotB0, gotB1 := evalOneHotAll("B")
	assertFiniteWithinTol(t, "B/xs0", gotB0, oneHotOracle(wB, xs0, outDim), absTol, relTol)
	assertFiniteWithinTol(t, "B/xs1", gotB1, oneHotOracle(wB, xs1, outDim), absTol, relTol)
	assertRowExact(t, "B row 0 matches B1", gotB0, gotB1_0, 0, outDim)
	if rowMaxAbsDiff(gotB0, gotA0, 3, outDim) < 0.1 {
		t.Fatalf("patching last row did not change last row output")
	}
	for _, pos := range []int{1, 2} {
		assertRowExact(t, "B untouched xs0", gotB0, gotA0, pos, outDim)
	}
	for _, pos := range []int{0, 1} {
		assertRowExact(t, "B untouched xs1", gotB1, gotA1, pos, outDim)
	}

	// Step 4: Restore A (A/B/A).
	if err := exec.UpdateWeightsIORows(batch, inDim, outDim, wA, []int{0, lastRow}); err != nil {
		t.Fatalf("UpdateWeightsIORows(restore A): %v", err)
	}
	gotABA0, gotABA1 := evalOneHotAll("ABA")
	assertFiniteWithinTol(t, "ABA/xs0", gotABA0, oneHotOracle(wA, xs0, outDim), absTol, relTol)
	assertFiniteWithinTol(t, "ABA/xs1", gotABA1, oneHotOracle(wA, xs1, outDim), absTol, relTol)
	for pos := range xs0 {
		assertRowExact(t, "ABA restored xs0", gotABA0, gotA0, pos, outDim)
	}
	for pos := range xs1 {
		assertRowExact(t, "ABA restored xs1", gotABA1, gotA1, pos, outDim)
	}

	// Step 5: Full weight replacement control via PrimeWeightsIO(wC).
	if err := exec.PrimeWeightsIO(batch, inDim, outDim, wC); err != nil {
		t.Fatalf("PrimeWeightsIO(wC): %v", err)
	}
	gotC0, gotC1 := evalOneHotAll("C")
	assertFiniteWithinTol(t, "C/xs0", gotC0, oneHotOracle(wC, xs0, outDim), absTol, relTol)
	assertFiniteWithinTol(t, "C/xs1", gotC1, oneHotOracle(wC, xs1, outDim), absTol, relTol)
	for pos := range xs0 {
		if rowMaxAbsDiff(gotC0, gotA0, pos, outDim) < 0.05 {
			t.Fatalf("full replacement control C did not move xs0 pos %d", pos)
		}
	}
	for pos := range xs1 {
		if rowMaxAbsDiff(gotC1, gotA1, pos, outDim) < 0.05 {
			t.Fatalf("full replacement control C did not move xs1 pos %d", pos)
		}
	}

	// Step 6: Dense full replacement control reusing the exact same cached kernel.
	xDense := makeDistinctMatrix(batch, inDim, 505)
	dstDense := make([]float32, batch*outDim)
	stDense, err := exec.LinearIOIntoWithStats(ctx, dstDense, xDense, wD, batch, inDim, outDim)
	if err != nil {
		t.Fatalf("LinearIOIntoWithStats(wD): %v", err)
	}
	if stDense.Compiled {
		t.Errorf("dense control Compiled=true, want false")
	}
	assertFiniteWithinTol(t, "Dense/D", dstDense, matmulIOCPUF64(xDense, wD, batch, inDim, outDim), absTol, relTol)

	// Confirm zero extra compiles across all weight updates and evaluations.
	finalStats := exec.Stats()
	if finalStats.Compiles != 1 || finalStats.Kernels != 1 {
		t.Errorf("final Stats() = %+v, want Compiles=1 Kernels=1", finalStats)
	}
	if finalStats.CacheHits < 14 {
		t.Errorf("final CacheHits = %d, want >= 14", finalStats.CacheHits)
	}
}

func TestFP16CancellationAndAccumulationOrder(t *testing.T) {
	requireANE(t)

	const (
		batch   = 4
		triples = 16
		inDim   = triples * 3
		outDim  = 4
	)

	// wOI has shape [outDim, inDim]; each output channel scales the dot product
	// by a small exact dyadic factor so exact outputs are [16, 8, -4, 32].
	colScales := []float32{1.0, 0.5, -0.25, 2.0}
	wOI := make([]float32, outDim*inDim)
	for o := 0; o < outDim; o++ {
		for d := 0; d < inDim; d++ {
			wOI[o*inDim+d] = colScales[o]
		}
	}

	buildInput := func(mag float32) []float32 {
		x := make([]float32, batch*inDim)
		// Batch 0: grouped cancellation [+M, -M, ..., 1, 1, ...]
		for i := 0; i < triples; i++ {
			x[0*inDim+2*i] = mag
			x[0*inDim+2*i+1] = -mag
		}
		for i := 0; i < triples; i++ {
			x[0*inDim+2*triples+i] = 1.0
		}
		// Batch 1: interleaved triples [+M, -M, 1, ...]
		for i := 0; i < triples; i++ {
			x[1*inDim+3*i] = mag
			x[1*inDim+3*i+1] = -mag
			x[1*inDim+3*i+2] = 1.0
		}
		// Batch 2: split ends [+M x 16, 1 x 16, -M x 16]
		for i := 0; i < triples; i++ {
			x[2*inDim+i] = mag
			x[2*inDim+triples+i] = 1.0
			x[2*inDim+2*triples+i] = -mag
		}
		// Batch 3: small first [1 x 16, +M x 16, -M x 16]
		for i := 0; i < triples; i++ {
			x[3*inDim+i] = 1.0
			x[3*inDim+triples+i] = mag
			x[3*inDim+2*triples+i] = -mag
		}
		return x
	}

	orderNames := []string{"grouped", "interleaved", "split_ends", "small_first"}
	ctx := context.Background()

	staticExec := New(Options{})
	defer staticExec.Close()
	dynExec := NewDynamic(Options{})
	defer dynExec.Close()

	executors := []struct {
		name string
		eval func(x []float32) ([]float32, error)
	}{
		{
			name: "StaticExecutor",
			eval: func(x []float32) ([]float32, error) {
				return staticExec.Linear(ctx, x, wOI, batch, inDim, outDim)
			},
		},
		{
			name: "DynamicExecutor",
			eval: func(x []float32) ([]float32, error) {
				return dynExec.Linear(ctx, x, wOI, batch, inDim, outDim)
			},
		},
	}

	for _, ex := range executors {
		// Ordinary finite-value regime strictly inside the ANE FP16 multiply-accumulate
		// interior partial-sum ceiling (< 2^15 = 32768): at mag=768 and max colScale=2.0,
		// the largest uncancelled partial in split_ends/small_first is 16*768*2 = 24576.
		t.Run(ex.name+"/ModerateCancellation", func(t *testing.T) {
			for _, mag := range []float32{64, 512, 768} {
				x := buildInput(mag)
				want := linearCPUF64(x, wOI, batch, inDim, outDim)
				got, err := ex.eval(x)
				if err != nil {
					t.Fatalf("mag=%g eval: %v", mag, err)
				}
				m := computeErrorMetrics(got, want)
				t.Logf("mag=%g: maxAbsErr=%.6g maxRelErr=%.6g nonFinite=%d",
					mag, m.maxAbsErr, m.maxRelErr, m.nonFiniteCount)
				for b, name := range orderNames {
					rowM := computeErrorMetrics(got[b*outDim:(b+1)*outDim], want[b*outDim:(b+1)*outDim])
					t.Logf("  order=%s got=%v maxAbsErr=%.6g maxRelErr=%.6g nonFinite=%d",
						name, got[b*outDim:(b+1)*outDim], rowM.maxAbsErr, rowM.maxRelErr, rowM.nonFiniteCount)
				}
				if m.nonFiniteCount != 0 {
					t.Errorf("mag=%g: got %d non-finite outputs", mag, m.nonFiniteCount)
				}
				if m.maxAbsErr > 0.05 || m.maxRelErr > 0.01 {
					t.Errorf("mag=%g: error exceeds moderate cancellation tolerance (maxAbsErr=%.6g, maxRelErr=%.6g)",
						mag, m.maxAbsErr, m.maxRelErr)
				}
			}
		})

		// Extreme cancellation and FP16 accumulator partial-sum saturation observations
		// kept strictly separate from ordinary finite-value tolerances.
		//
		// On Apple Silicon ANE (observed on M4 Max as well as M1/H13), the
		// multiply-accumulate path saturates interior partials at 2^15 = 32768:
		// in split_ends and small_first, 16 consecutive +mag terms reach
		// 16*mag*colScale >= 32768 (e.g. col 3 at mag=1024; cols 0 and 3 at mag=2048)
		// and saturate to +Inf even though the subsequent -mag terms would cancel,
		// whereas grouped and interleaved cancel early and stay exact.
		t.Run(ex.name+"/EdgeCaseObservations", func(t *testing.T) {
			for _, mag := range []float32{1024, 2048, 4096, 8192, 16384} {
				x := buildInput(mag)
				want := linearCPUF64(x, wOI, batch, inDim, outDim)
				got, err := ex.eval(x)
				if err != nil {
					t.Fatalf("mag=%g eval: %v", mag, err)
				}
				m := computeErrorMetrics(got, want)
				t.Logf("observation mag=%g: maxAbsErr=%.6g maxRelErr=%.6g nonFinite=%d",
					mag, m.maxAbsErr, m.maxRelErr, m.nonFiniteCount)
				for b, name := range orderNames {
					rowGot := got[b*outDim : (b+1)*outDim]
					rowWant := want[b*outDim : (b+1)*outDim]
					rowM := computeErrorMetrics(rowGot, rowWant)
					t.Logf("  order=%s got=%v want=%v maxAbsErr=%.6g maxRelErr=%.6g nonFinite=%d",
						name, rowGot, rowWant, rowM.maxAbsErr, rowM.maxRelErr, rowM.nonFiniteCount)
				}
				for i, v := range got {
					if math.IsNaN(float64(v)) {
						t.Errorf("mag=%g: unexpected NaN at index %d", mag, i)
					}
				}
			}
		})
	}
}

func TestDynamicMixedDenseAndOneHot(t *testing.T) {
	requireANE(t)

	const (
		batch  = 4
		inDim  = 6
		outDim = 9
		absTol = 2e-3
		relTol = 5e-3
	)

	ctx := context.Background()
	exec := NewDynamic(Options{})
	defer exec.Close()

	xDense := makeDistinctMatrix(batch, inDim, 801)
	wOI := makeDistinctMatrix(outDim, inDim, 802)
	wA := makeDistinctMatrix(inDim, outDim, 803)
	wB := makeDistinctMatrix(inDim, outDim, 804)
	xs := []int{0, 2, 4, 5}

	// 1. Dense Linear populates activation lanes on the cached dynamic kernel.
	gotDense, st1, err := exec.LinearWithStats(ctx, xDense, wOI, batch, inDim, outDim)
	if err != nil {
		t.Fatalf("LinearWithStats: %v", err)
	}
	if !st1.Compiled {
		t.Errorf("first call Compiled=false, want true")
	}
	assertFiniteWithinTol(t, "Linear(dense)", gotDense, linearCPUF64(xDense, wOI, batch, inDim, outDim), absTol, relTol)

	// 2. PrimeWeightsIO + LinearOneHotIOIntoWithStats on the same cached shape
	// must not read stale activations left by Linear.
	if err := exec.PrimeWeightsIO(batch, inDim, outDim, wA); err != nil {
		t.Fatalf("PrimeWeightsIO(wA): %v", err)
	}
	gotOH1 := make([]float32, len(xs)*outDim)
	st2, err := exec.LinearOneHotIOIntoWithStats(ctx, gotOH1, xs, batch, inDim, outDim)
	if err != nil {
		t.Fatalf("LinearOneHotIOIntoWithStats(1): %v", err)
	}
	if st2.Compiled {
		t.Errorf("one-hot call Compiled=true, want false")
	}
	assertFiniteWithinTol(t, "OneHot after Linear", gotOH1, oneHotOracle(wA, xs, outDim), absTol, relTol)

	// 3. Dense LinearIOIntoWithStats reuses the same cached kernel and dirties activations.
	dstDense := make([]float32, batch*outDim)
	st3, err := exec.LinearIOIntoWithStats(ctx, dstDense, xDense, wB, batch, inDim, outDim)
	if err != nil {
		t.Fatalf("LinearIOIntoWithStats: %v", err)
	}
	if st3.Compiled {
		t.Errorf("LinearIOIntoWithStats Compiled=true, want false")
	}
	assertFiniteWithinTol(t, "LinearIO(wB)", dstDense, matmulIOCPUF64(xDense, wB, batch, inDim, outDim), absTol, relTol)

	// 4. Re-priming wA and running one-hot again must match step 2 bit-for-bit.
	if err := exec.PrimeWeightsIO(batch, inDim, outDim, wA); err != nil {
		t.Fatalf("second PrimeWeightsIO(wA): %v", err)
	}
	gotOH2 := make([]float32, len(xs)*outDim)
	st4, err := exec.LinearOneHotIOIntoWithStats(ctx, gotOH2, xs, batch, inDim, outDim)
	if err != nil {
		t.Fatalf("LinearOneHotIOIntoWithStats(2): %v", err)
	}
	if st4.Compiled {
		t.Errorf("second one-hot call Compiled=true, want false")
	}
	for pos := range xs {
		assertRowExact(t, "OneHot after LinearIO matches initial", gotOH2, gotOH1, pos, outDim)
	}

	if st := exec.Stats(); st.Compiles != 1 || st.Kernels != 1 {
		t.Errorf("Stats() = %+v, want Compiles=1 Kernels=1", st)
	}
}

type errorMetrics struct {
	maxAbsErr      float64
	maxRelErr      float64
	nonFiniteCount int
	peakRef        float64
}

func computeErrorMetrics(got []float32, want []float64) errorMetrics {
	var m errorMetrics
	for i := range want {
		w := want[i]
		aw := math.Abs(w)
		if aw > m.peakRef {
			m.peakRef = aw
		}
		g := float64(got[i])
		if math.IsNaN(g) || math.IsInf(g, 0) {
			m.nonFiniteCount++
			continue
		}
		absErr := math.Abs(g - w)
		if absErr > m.maxAbsErr {
			m.maxAbsErr = absErr
		}
		if aw >= 1e-3 {
			relErr := absErr / aw
			if relErr > m.maxRelErr {
				m.maxRelErr = relErr
			}
		}
	}
	return m
}

func assertFiniteWithinTol(t *testing.T, label string, got []float32, want []float64, absTol, relTol float64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("%s: len(got)=%d want=%d", label, len(got), len(want))
	}
	m := computeErrorMetrics(got, want)
	if m.nonFiniteCount > 0 {
		t.Fatalf("%s: got %d non-finite values", label, m.nonFiniteCount)
	}
	limit := absTol + relTol*m.peakRef
	if m.maxAbsErr > limit {
		t.Errorf("%s: maxAbsErr=%.6g exceeds tol=%.6g (maxRelErr=%.6g, peakRef=%.6g)",
			label, m.maxAbsErr, limit, m.maxRelErr, m.peakRef)
	}
}

// linearCPUF64 computes y = x * w^T in float64 where x is [batch, inDim] and w is [outDim, inDim].
func linearCPUF64(x, w []float32, batch, inDim, outDim int) []float64 {
	y := make([]float64, batch*outDim)
	for b := 0; b < batch; b++ {
		for o := 0; o < outDim; o++ {
			var sum float64
			for i := 0; i < inDim; i++ {
				sum += float64(x[b*inDim+i]) * float64(w[o*inDim+i])
			}
			y[b*outDim+o] = sum
		}
	}
	return y
}

// matmulIOCPUF64 computes y = x * wIO in float64 where x is [batch, inDim] and wIO is [inDim, outDim].
func matmulIOCPUF64(x, wIO []float32, batch, inDim, outDim int) []float64 {
	y := make([]float64, batch*outDim)
	for b := 0; b < batch; b++ {
		for o := 0; o < outDim; o++ {
			var sum float64
			for i := 0; i < inDim; i++ {
				sum += float64(x[b*inDim+i]) * float64(wIO[i*outDim+o])
			}
			y[b*outDim+o] = sum
		}
	}
	return y
}

func oneHotOracle(wIO []float32, xs []int, outDim int) []float64 {
	out := make([]float64, len(xs)*outDim)
	for b, row := range xs {
		for c := 0; c < outDim; c++ {
			out[b*outDim+c] = float64(wIO[row*outDim+c])
		}
	}
	return out
}

func makeDistinctMatrix(rows, cols int, seed uint64) []float32 {
	state := seed*2862933555777941757 + 3037000493
	next := func() float64 {
		state ^= state << 13
		state ^= state >> 7
		state ^= state << 17
		return float64(state>>11)/(1<<52) - 1
	}
	out := make([]float32, rows*cols)
	for r := 0; r < rows; r++ {
		rowBias := float64(r+1) * 0.07
		for c := 0; c < cols; c++ {
			colBias := float64(c+1) * 0.03
			out[r*cols+c] = float32(next()*0.4 + rowBias - colBias)
		}
	}
	return out
}

func assertRowExact(t *testing.T, label string, got, want []float32, row, cols int) {
	t.Helper()
	for c := 0; c < cols; c++ {
		idx := row*cols + c
		if math.Float32bits(got[idx]) != math.Float32bits(want[idx]) {
			t.Errorf("%s: row %d col %d changed from %v to %v", label, row, c, want[idx], got[idx])
		}
	}
}

func rowMaxAbsDiff(a, b []float32, row, cols int) float64 {
	var maxDiff float64
	for c := 0; c < cols; c++ {
		d := math.Abs(float64(a[row*cols+c] - b[row*cols+c]))
		if d > maxDiff {
			maxDiff = d
		}
	}
	return maxDiff
}

func slicesEqualF64(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
