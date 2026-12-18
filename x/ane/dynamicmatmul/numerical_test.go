//go:build darwin

package dynamicmatmul

import (
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// TestDynamicMatmulRandomizedShapesAndTiling exercises deterministic seeded
// prime/odd tensor shapes and non-divisible TileOut tails (e.g. outDim=17
// tiled by 5 -> 5,5,5,2; outDim=33 tiled by 13 -> 13,13,7) across Eval,
// EvalCFIOInto, and partial-batch EvalOneHotIOInto against an independent
// float64 CPU reference.
func TestDynamicMatmulRandomizedShapesAndTiling(t *testing.T) {
	requireANE(t)

	type tileCase struct {
		batch, inDim, outDim, tileOut int
	}
	cases := []tileCase{
		{3, 5, 17, 5},   // tiles: 5, 5, 5, 2
		{5, 13, 19, 7},  // tiles: 7, 7, 5
		{7, 17, 33, 13}, // tiles: 13, 13, 7
	}
	if !testing.Short() {
		cases = append(cases,
			tileCase{9, 19, 65, 32}, // tiles: 32, 32, 1 (single-channel tail)
			tileCase{11, 23, 37, 0}, // untiled prime dimensions
		)
	}

	rng := rand.New(rand.NewPCG(0xD14A_4A70, 0x0005_2026))
	for _, tc := range cases {
		name := fmt.Sprintf("B%d_I%d_O%d_T%d", tc.batch, tc.inDim, tc.outDim, tc.tileOut)
		t.Run(name, func(t *testing.T) {
			exec, err := New(tc.batch, tc.inDim, tc.outDim, Options{TileOut: tc.tileOut})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			defer exec.Close()

			x := make([]float32, tc.batch*tc.inDim)
			for i := range x {
				x[i] = float32((rng.Float64()*2 - 1) * 0.5)
			}
			w := make([]float32, tc.inDim*tc.outDim)
			for i := range w {
				w[i] = float32((rng.Float64()*2 - 1) * 0.5)
			}
			// Inject FP16 edge values into activations and weights.
			x[0] = float32(math.Copysign(0, -1))
			x[1] = float32(math.Ldexp(1, -14))
			w[0] = -1.0
			w[len(w)-1] = 0.75

			want := matmulCPU(x, w, tc.batch, tc.inDim, tc.outDim)
			absTol := 2e-3 + 1e-3*math.Sqrt(float64(tc.inDim))
			const relTol = 5e-3

			// 1. Dense Eval.
			got, err := exec.Eval(x, w)
			if err != nil {
				t.Fatalf("Eval: %v", err)
			}
			assertFiniteWithinTol(t, "Eval", got, want, absTol, relTol)

			// 2. Primed weights + channel-first EvalCFIOInto.
			if err := exec.PrimeWeightsIO(w); err != nil {
				t.Fatalf("PrimeWeightsIO: %v", err)
			}
			xCF := rowMajorToCF(x, tc.batch, tc.inDim)
			dstCF := make([]float32, tc.outDim*tc.batch)
			if _, err := exec.EvalCFIOInto(dstCF, xCF); err != nil {
				t.Fatalf("EvalCFIOInto: %v", err)
			}
			assertFiniteWithinTol(t, "EvalCFIOInto", cfToRowMajor(dstCF, tc.batch, tc.outDim), want, absTol, relTol)

			// 3. Partial-batch one-hot evaluation (len(xs) < batch) hitting first,
			//    middle, and last input rows across all tiles including the tail tile.
			xs := []int{0, tc.inDim / 2, tc.inDim - 1}
			if len(xs) > tc.batch {
				xs = xs[:tc.batch]
			}
			gotOH := make([]float32, len(xs)*tc.outDim)
			if _, err := exec.EvalOneHotIOInto(gotOH, xs); err != nil {
				t.Fatalf("EvalOneHotIOInto: %v", err)
			}
			assertFiniteWithinTol(t, "EvalOneHotIOInto", gotOH, oneHotOracle(w, xs, tc.outDim), absTol, relTol)
		})
	}
}
