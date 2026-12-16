//go:build darwin

package dynamicmatmul

import (
	"errors"
	"math"
	"testing"

	"github.com/tmc/apple/x/ane"
	"github.com/tmc/apple/x/ane/model"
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

func TestPackUnpackTile(t *testing.T) {
	const (
		batch      = 3
		inDim      = 4
		fullOutDim = 5
		outOffset  = 2
		tileOutDim = 3
	)
	x := makeDistinctMatrix(batch, inDim, 11)
	w := makeDistinctMatrix(inDim, fullOutDim, 22)

	packed := make([]float32, inDim*(batch+tileOutDim))
	packInputTile(packed, x, w, batch, inDim, fullOutDim, outOffset, tileOutDim)

	rowWidth := batch + tileOutDim
	for d := 0; d < inDim; d++ {
		for b := 0; b < batch; b++ {
			got := packed[d*rowWidth+b]
			want := x[b*inDim+d]
			if got != want {
				t.Fatalf("packed act[%d,%d] = %v, want %v", d, b, got, want)
			}
		}
		for c := 0; c < tileOutDim; c++ {
			got := packed[d*rowWidth+batch+c]
			want := w[d*fullOutDim+outOffset+c]
			if got != want {
				t.Fatalf("packed wt[%d,%d] = %v, want %v", d, c, got, want)
			}
		}
	}

	// Verify unpackOutputTile and copyOutputTileCF against known channel-first tile output.
	tileOut := make([]float32, tileOutDim*batch)
	for c := 0; c < tileOutDim; c++ {
		for b := 0; b < batch; b++ {
			tileOut[c*batch+b] = float32((c+1)*100 + b)
		}
	}
	dstRM := make([]float32, batch*fullOutDim)
	unpackOutputTile(dstRM, tileOut, batch, fullOutDim, outOffset, tileOutDim)
	for b := 0; b < batch; b++ {
		for c := 0; c < tileOutDim; c++ {
			got := dstRM[b*fullOutDim+outOffset+c]
			want := tileOut[c*batch+b]
			if got != want {
				t.Fatalf("unpack[%d,%d] = %v, want %v", b, outOffset+c, got, want)
			}
		}
	}

	dstCF := make([]float32, fullOutDim*batch)
	copyOutputTileCF(dstCF, tileOut, batch, fullOutDim, outOffset, tileOutDim)
	for c := 0; c < tileOutDim; c++ {
		for b := 0; b < batch; b++ {
			got := dstCF[(outOffset+c)*batch+b]
			want := tileOut[c*batch+b]
			if got != want {
				t.Fatalf("copyCF[%d,%d] = %v, want %v", outOffset+c, b, got, want)
			}
		}
	}
}

func TestStageOneHotActivations(t *testing.T) {
	const (
		batch      = 4
		inDim      = 6
		tileOutDim = 5
	)
	rowWidth := batch + tileOutDim
	buf := make([]float32, inDim*rowWidth)
	prev := initPrevOneHot(batch)
	cur1 := []int{0, 2, 5}
	stageOneHotActivations(buf, prev, cur1, batch, tileOutDim)
	updatePrevOneHot(prev, cur1)

	for b, idx := range cur1 {
		if got := buf[idx*rowWidth+b]; got != 1 {
			t.Fatalf("after first stage: buf[%d,%d] = %v, want 1", idx, b, got)
		}
	}

	cur2 := []int{1, 3}
	stageOneHotActivations(buf, prev, cur2, batch, tileOutDim)
	for d := 0; d < inDim; d++ {
		for b := 0; b < batch; b++ {
			want := float32(0)
			if b < len(cur2) && cur2[b] == d {
				want = 1
			}
			if got := buf[d*rowWidth+b]; got != want {
				t.Fatalf("after second stage: buf[%d,%d] = %v, want %v", d, b, got, want)
			}
		}
	}
}

func TestEvalCPUOracle(t *testing.T) {
	requireANE(t)

	tests := []struct {
		name    string
		batch   int
		inDim   int
		outDim  int
		tileOut int
	}{
		{name: "3x5x7_full", batch: 3, inDim: 5, outDim: 7},
		{name: "4x8x12_full", batch: 4, inDim: 8, outDim: 12},
		{name: "2x16x6_full", batch: 2, inDim: 16, outDim: 6},
		{name: "4x8x10_tiled4", batch: 4, inDim: 8, outDim: 10, tileOut: 4},
	}

	const (
		absTol = 2e-3
		relTol = 5e-3
	)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exec, err := New(tt.batch, tt.inDim, tt.outDim, Options{TileOut: tt.tileOut})
			if err != nil {
				t.Fatalf("New(%d,%d,%d, tileOut=%d): %v", tt.batch, tt.inDim, tt.outDim, tt.tileOut, err)
			}
			defer exec.Close()

			x := makeDistinctMatrix(tt.batch, tt.inDim, 101)
			w := makeDistinctMatrix(tt.inDim, tt.outDim, 202)
			want := matmulCPU(x, w, tt.batch, tt.inDim, tt.outDim)

			// Ensure reference has distinct rows so row/column swaps cannot hide.
			if tt.batch >= 2 && slicesEqualF64(want[:tt.outDim], want[tt.outDim:2*tt.outDim]) {
				t.Fatal("reference output rows 0 and 1 are identical; test input is degenerate")
			}

			got, err := exec.Eval(x, w)
			if err != nil {
				t.Fatalf("Eval: %v", err)
			}
			assertFiniteWithinTol(t, "Eval", got, want, absTol, relTol)

			gotStats, st, err := exec.EvalWithStats(x, w)
			if err != nil {
				t.Fatalf("EvalWithStats: %v", err)
			}
			assertFiniteWithinTol(t, "EvalWithStats", gotStats, want, absTol, relTol)
			if st.HWExecutionNS == 0 {
				t.Logf("EvalWithStats reported HWExecutionNS=0 (wall fallback may be sub-ns or unavailable)")
			}

			dst := make([]float32, tt.batch*tt.outDim)
			if _, err := exec.EvalInto(dst, x, w); err != nil {
				t.Fatalf("EvalInto: %v", err)
			}
			assertFiniteWithinTol(t, "EvalInto", dst, want, absTol, relTol)

			// Channel-first path with primed weights.
			if err := exec.PrimeWeightsIO(w); err != nil {
				t.Fatalf("PrimeWeightsIO: %v", err)
			}
			xCF := rowMajorToCF(x, tt.batch, tt.inDim)
			dstCF := make([]float32, tt.outDim*tt.batch)
			if _, err := exec.EvalCFIOInto(dstCF, xCF); err != nil {
				t.Fatalf("EvalCFIOInto: %v", err)
			}
			gotFromCF := cfToRowMajor(dstCF, tt.batch, tt.outDim)
			assertFiniteWithinTol(t, "EvalCFIOInto", gotFromCF, want, absTol, relTol)
		})
	}
}

func TestPrimeAndPatchWeightsABA(t *testing.T) {
	requireANE(t)

	const (
		batch  = 4
		inDim  = 6
		outDim = 9
		absTol = 2e-3
		relTol = 5e-3
	)

	configs := []struct {
		name    string
		tileOut int
	}{
		{name: "full", tileOut: 0},
		{name: "tiled4", tileOut: 4},
	}

	// Build distinct matrices A, B1 (row 0 patched), B (rows 0 and last patched),
	// and C (full weight replacement control).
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

	// Probe batches covering all 6 input rows:
	// xs0 probes row 0 (first), rows 1 & 2 (middle), and row 5 (last).
	// xs1 probes rows 3 & 4 (remaining middle rows, also testing len(xs) < batch).
	xs0 := []int{0, 1, 2, lastRow}
	xs1 := []int{3, 4}

	evalOneHotAll := func(t *testing.T, exec *Executor) (out0, out1 []float32) {
		t.Helper()
		out0 = make([]float32, len(xs0)*outDim)
		if _, err := exec.EvalOneHotIOInto(out0, xs0); err != nil {
			t.Fatalf("EvalOneHotIOInto(xs0): %v", err)
		}
		out1 = make([]float32, len(xs1)*outDim)
		if _, err := exec.EvalOneHotIOInto(out1, xs1); err != nil {
			t.Fatalf("EvalOneHotIOInto(xs1): %v", err)
		}
		return out0, out1
	}

	for _, cfg := range configs {
		t.Run("OneHot_"+cfg.name, func(t *testing.T) {
			exec, err := New(batch, inDim, outDim, Options{TileOut: cfg.tileOut})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			defer exec.Close()

			initKernels := snapshotTileKernels(exec)
			if len(initKernels) == 0 {
				t.Fatal("expected at least one compiled tile kernel")
			}

			// Step 1: Prime A and evaluate.
			if err := exec.PrimeWeightsIO(wA); err != nil {
				t.Fatalf("PrimeWeightsIO(wA): %v", err)
			}
			gotA0, gotA1 := evalOneHotAll(t, exec)
			assertFiniteWithinTol(t, "A/xs0", gotA0, oneHotOracle(wA, xs0, outDim), absTol, relTol)
			assertFiniteWithinTol(t, "A/xs1", gotA1, oneHotOracle(wA, xs1, outDim), absTol, relTol)
			assertSameTileKernels(t, "after PrimeWeightsIO(A)", exec, initKernels)

			// Step 2: Patch first row only (row 0 -> B1).
			if err := exec.UpdateWeightsIORows(wB1, []int{0}); err != nil {
				t.Fatalf("UpdateWeightsIORows(first row): %v", err)
			}
			gotB1_0, gotB1_1 := evalOneHotAll(t, exec)
			assertFiniteWithinTol(t, "B1/xs0", gotB1_0, oneHotOracle(wB1, xs0, outDim), absTol, relTol)
			assertFiniteWithinTol(t, "B1/xs1", gotB1_1, oneHotOracle(wB1, xs1, outDim), absTol, relTol)
			// Row 0 must have moved; untouched rows (1, 2, 5 in xs0; 3, 4 in xs1) must be exact.
			if rowMaxAbsDiff(gotB1_0, gotA0, 0, outDim) < 0.1 {
				t.Fatalf("patching row 0 did not change row 0 output")
			}
			for _, pos := range []int{1, 2, 3} {
				assertRowExact(t, "B1 untouched xs0", gotB1_0, gotA0, pos, outDim)
			}
			for _, pos := range []int{0, 1} {
				assertRowExact(t, "B1 untouched xs1", gotB1_1, gotA1, pos, outDim)
			}
			assertSameTileKernels(t, "after patching first row", exec, initKernels)

			// Step 3: Patch last row separately (row inDim-1 -> B).
			if err := exec.UpdateWeightsIORows(wB, []int{lastRow}); err != nil {
				t.Fatalf("UpdateWeightsIORows(last row): %v", err)
			}
			gotB0, gotB1 := evalOneHotAll(t, exec)
			assertFiniteWithinTol(t, "B/xs0", gotB0, oneHotOracle(wB, xs0, outDim), absTol, relTol)
			assertFiniteWithinTol(t, "B/xs1", gotB1, oneHotOracle(wB, xs1, outDim), absTol, relTol)
			// First row remains at B1, last row moved, middle rows 1..4 remain bit-exact with A.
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
			assertSameTileKernels(t, "after patching last row", exec, initKernels)

			// Step 4: Restore A (A/B/A) by patching first and last rows back.
			if err := exec.UpdateWeightsIORows(wA, []int{0, lastRow}); err != nil {
				t.Fatalf("UpdateWeightsIORows(restore A): %v", err)
			}
			gotABA0, gotABA1 := evalOneHotAll(t, exec)
			assertFiniteWithinTol(t, "ABA/xs0", gotABA0, oneHotOracle(wA, xs0, outDim), absTol, relTol)
			assertFiniteWithinTol(t, "ABA/xs1", gotABA1, oneHotOracle(wA, xs1, outDim), absTol, relTol)
			for pos := range xs0 {
				assertRowExact(t, "ABA restored xs0", gotABA0, gotA0, pos, outDim)
			}
			for pos := range xs1 {
				assertRowExact(t, "ABA restored xs1", gotABA1, gotA1, pos, outDim)
			}
			assertSameTileKernels(t, "after restoring A", exec, initKernels)

			// Step 5: Full weight replacement control (PrimeWeightsIO with wC).
			if err := exec.PrimeWeightsIO(wC); err != nil {
				t.Fatalf("PrimeWeightsIO(wC): %v", err)
			}
			gotC0, gotC1 := evalOneHotAll(t, exec)
			assertFiniteWithinTol(t, "C/xs0", gotC0, oneHotOracle(wC, xs0, outDim), absTol, relTol)
			assertFiniteWithinTol(t, "C/xs1", gotC1, oneHotOracle(wC, xs1, outDim), absTol, relTol)
			for pos := range xs0 {
				if rowMaxAbsDiff(gotC0, gotA0, pos, outDim) < 0.05 {
					t.Fatalf("full replacement control did not move xs0 pos %d", pos)
				}
			}
			for pos := range xs1 {
				if rowMaxAbsDiff(gotC1, gotA1, pos, outDim) < 0.05 {
					t.Fatalf("full replacement control did not move xs1 pos %d", pos)
				}
			}
			assertSameTileKernels(t, "after full replacement C", exec, initKernels)
		})
	}

	// Dense channel-first A/B/A control on a fresh executor.
	t.Run("DenseCF_ABA", func(t *testing.T) {
		exec, err := New(batch, inDim, outDim, Options{})
		if err != nil {
			t.Fatalf("New: %v", err)
		}
		defer exec.Close()

		initKernels := snapshotTileKernels(exec)
		x := makeDistinctMatrix(batch, inDim, 404)
		xCF := rowMajorToCF(x, batch, inDim)
		dstCF := make([]float32, outDim*batch)

		evalCF := func(label string, w []float32) []float32 {
			t.Helper()
			if _, err := exec.EvalCFIOInto(dstCF, xCF); err != nil {
				t.Fatalf("%s EvalCFIOInto: %v", label, err)
			}
			got := cfToRowMajor(dstCF, batch, outDim)
			assertFiniteWithinTol(t, label, got, matmulCPU(x, w, batch, inDim, outDim), absTol, relTol)
			assertSameTileKernels(t, label, exec, initKernels)
			return got
		}

		if err := exec.PrimeWeightsIO(wA); err != nil {
			t.Fatalf("PrimeWeightsIO(wA): %v", err)
		}
		gotA := evalCF("DenseCF/A", wA)

		if err := exec.UpdateWeightsIORows(wB1, []int{0}); err != nil {
			t.Fatalf("UpdateWeightsIORows(row 0): %v", err)
		}
		evalCF("DenseCF/B1", wB1)

		if err := exec.UpdateWeightsIORows(wB, []int{lastRow}); err != nil {
			t.Fatalf("UpdateWeightsIORows(last row): %v", err)
		}
		evalCF("DenseCF/B", wB)

		if err := exec.UpdateWeightsIORows(wA, []int{0, lastRow}); err != nil {
			t.Fatalf("UpdateWeightsIORows(restore A): %v", err)
		}
		gotABA := evalCF("DenseCF/ABA", wA)
		for b := 0; b < batch; b++ {
			assertRowExact(t, "DenseCF ABA restored", gotABA, gotA, b, outDim)
		}

		if err := exec.PrimeWeightsIO(wC); err != nil {
			t.Fatalf("PrimeWeightsIO(wC): %v", err)
		}
		evalCF("DenseCF/C", wC)
	})
}

func TestFP16CancellationAndAccumulationOrder(t *testing.T) {
	requireANE(t)

	// 48 input channels = 16 triples of (+M, -M, 1.0) arranged in 4 distinct
	// accumulation orders across the 4 batch rows.
	// Weights are small exact dyadic values so the large magnitude lives only
	// in the activations (act_begin offset 0) and exact outputs are distinct
	// and away from zero: [16, 8, -4, 32].
	const (
		batch   = 4
		triples = 16
		inDim   = triples * 3
		outDim  = 4
	)

	exec, err := New(batch, inDim, outDim, Options{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer exec.Close()

	colScales := []float32{1.0, 0.5, -0.25, 2.0}
	w := make([]float32, inDim*outDim)
	for d := 0; d < inDim; d++ {
		for c := 0; c < outDim; c++ {
			w[d*outDim+c] = colScales[c]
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
		// Batch 1: interleaved triples [+M, -M, 1, +M, -M, 1, ...]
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

	// Ordinary finite-value regime strictly inside the ANE FP16 multiply-accumulate
	// interior partial-sum ceiling (< 2^15 = 32768): at mag=768 and max colScale=2.0,
	// the largest uncancelled partial in split_ends/small_first is 16*768*2 = 24576.
	t.Run("ModerateCancellation", func(t *testing.T) {
		for _, mag := range []float32{64, 512, 768} {
			x := buildInput(mag)
			want := matmulCPU(x, w, batch, inDim, outDim)
			got, err := exec.Eval(x, w)
			if err != nil {
				t.Fatalf("mag=%g Eval: %v", mag, err)
			}
			m := computeErrorMetrics(got, want)
			t.Logf("mag=%g: maxAbsErr=%.6g maxRelErr=%.6g nonFinite=%d", mag, m.maxAbsErr, m.maxRelErr, m.nonFiniteCount)
			for b, name := range orderNames {
				rowM := computeErrorMetrics(got[b*outDim:(b+1)*outDim], want[b*outDim:(b+1)*outDim])
				t.Logf("  order=%s got=%v maxAbsErr=%.6g maxRelErr=%.6g nonFinite=%d",
					name, got[b*outDim:(b+1)*outDim], rowM.maxAbsErr, rowM.maxRelErr, rowM.nonFiniteCount)
			}
			// Keep ordinary tolerance strict: wide accumulator must keep all 16 ones intact.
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
	t.Run("EdgeCaseObservations", func(t *testing.T) {
		for _, mag := range []float32{1024, 2048, 4096, 8192, 16384} {
			x := buildInput(mag)
			want := matmulCPU(x, w, batch, inDim, outDim)
			got, err := exec.Eval(x, w)
			if err != nil {
				t.Fatalf("mag=%g Eval: %v", mag, err)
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
			// Do not assert ordinary tolerances here; only record observations and
			// ensure NaNs are never silently produced.
			for i, v := range got {
				if math.IsNaN(float64(v)) {
					t.Errorf("mag=%g: unexpected NaN at index %d", mag, i)
				}
			}
		}
	})
}

func TestMixedDenseAndOneHot(t *testing.T) {
	requireANE(t)

	const (
		batch  = 4
		inDim  = 6
		outDim = 9
		absTol = 2e-3
		relTol = 5e-3
	)

	xDense := makeDistinctMatrix(batch, inDim, 701)
	xCF := rowMajorToCF(xDense, batch, inDim)
	wDense := makeDistinctMatrix(inDim, outDim, 702)
	wA := makeDistinctMatrix(inDim, outDim, 703)
	xs0 := []int{0, 2, 4, 5}
	xs1 := []int{1, 3}

	for _, tc := range []struct {
		name    string
		tileOut int
	}{
		{name: "full", tileOut: 0},
		{name: "tiled4", tileOut: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exec, err := New(batch, inDim, outDim, Options{TileOut: tc.tileOut})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			defer exec.Close()

			initKernels := snapshotTileKernels(exec)

			// 1. Dense Eval populates all activation lanes in tile.inputPacked.
			gotDense, err := exec.Eval(xDense, wDense)
			if err != nil {
				t.Fatalf("Eval(dense): %v", err)
			}
			assertFiniteWithinTol(t, "Eval(dense)", gotDense, matmulCPU(xDense, wDense, batch, inDim, outDim), absTol, relTol)

			// 2. PrimeWeightsIO + EvalOneHotIOInto must not see stale dense activations.
			if err := exec.PrimeWeightsIO(wA); err != nil {
				t.Fatalf("PrimeWeightsIO(wA): %v", err)
			}
			gotOH0 := make([]float32, len(xs0)*outDim)
			if _, err := exec.EvalOneHotIOInto(gotOH0, xs0); err != nil {
				t.Fatalf("EvalOneHotIOInto(xs0): %v", err)
			}
			assertFiniteWithinTol(t, "OneHot after Eval", gotOH0, oneHotOracle(wA, xs0, outDim), absTol, relTol)

			// 3. Dense EvalCFIOInto reuses primed wA and dirties activation lanes.
			dstCF := make([]float32, outDim*batch)
			if _, err := exec.EvalCFIOInto(dstCF, xCF); err != nil {
				t.Fatalf("EvalCFIOInto: %v", err)
			}
			assertFiniteWithinTol(t, "EvalCFIOInto", cfToRowMajor(dstCF, batch, outDim), matmulCPU(xDense, wA, batch, inDim, outDim), absTol, relTol)

			// 4. EvalOneHotIOInto without re-priming must clear stale CF activations
			// while preserving primed weights wA.
			gotOH1 := make([]float32, len(xs1)*outDim)
			if _, err := exec.EvalOneHotIOInto(gotOH1, xs1); err != nil {
				t.Fatalf("EvalOneHotIOInto(xs1 after EvalCF): %v", err)
			}
			assertFiniteWithinTol(t, "OneHot after EvalCF", gotOH1, oneHotOracle(wA, xs1, outDim), absTol, relTol)

			// 5. Subsequent one-hot eval (fast path) must match step 2 bit-for-bit.
			gotOH0Again := make([]float32, len(xs0)*outDim)
			if _, err := exec.EvalOneHotIOInto(gotOH0Again, xs0); err != nil {
				t.Fatalf("EvalOneHotIOInto(xs0 repeat): %v", err)
			}
			for pos := range xs0 {
				assertRowExact(t, "OneHot repeat matches initial", gotOH0Again, gotOH0, pos, outDim)
			}

			// 6. Dense Eval clobbers primed weights, so EvalOneHotIOInto must fail
			// until PrimeWeightsIO is called again, after which it matches step 2.
			if _, err := exec.Eval(xDense, wDense); err != nil {
				t.Fatalf("second Eval(dense): %v", err)
			}
			if _, err := exec.EvalOneHotIOInto(gotOH0Again, xs0); err == nil {
				t.Fatal("EvalOneHotIOInto succeeded after Eval clobbered primed weights, want error")
			}
			if err := exec.PrimeWeightsIO(wA); err != nil {
				t.Fatalf("second PrimeWeightsIO(wA): %v", err)
			}
			if _, err := exec.EvalOneHotIOInto(gotOH0Again, xs0); err != nil {
				t.Fatalf("EvalOneHotIOInto after re-prime: %v", err)
			}
			for pos := range xs0 {
				assertRowExact(t, "OneHot after re-prime matches initial", gotOH0Again, gotOH0, pos, outDim)
			}

			assertSameTileKernels(t, "mixed dense and one-hot", exec, initKernels)
		})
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

func matmulCPU(x, w []float32, batch, inDim, outDim int) []float64 {
	y := make([]float64, batch*outDim)
	for b := 0; b < batch; b++ {
		for o := 0; o < outDim; o++ {
			var sum float64
			for d := 0; d < inDim; d++ {
				sum += float64(x[b*inDim+d]) * float64(w[d*outDim+o])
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

func rowMajorToCF(src []float32, batch, dim int) []float32 {
	dst := make([]float32, dim*batch)
	for b := 0; b < batch; b++ {
		for d := 0; d < dim; d++ {
			dst[d*batch+b] = src[b*dim+d]
		}
	}
	return dst
}

func cfToRowMajor(src []float32, batch, dim int) []float32 {
	dst := make([]float32, batch*dim)
	for b := 0; b < batch; b++ {
		for d := 0; d < dim; d++ {
			dst[b*dim+d] = src[d*batch+b]
		}
	}
	return dst
}

func snapshotTileKernels(e *Executor) []*model.Kernel {
	e.mu.Lock()
	defer e.mu.Unlock()
	out := make([]*model.Kernel, len(e.tiles))
	for i := range e.tiles {
		out[i] = e.tiles[i].k
	}
	return out
}

func assertSameTileKernels(t *testing.T, label string, e *Executor, want []*model.Kernel) {
	t.Helper()
	got := snapshotTileKernels(e)
	if len(got) != len(want) {
		t.Fatalf("%s: tile count changed from %d to %d", label, len(want), len(got))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("%s: tile %d kernel pointer changed (unexpected recompile)", label, i)
		}
	}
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
