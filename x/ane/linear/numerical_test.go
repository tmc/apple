//go:build darwin

package linear

import (
	"context"
	"fmt"
	"math"
	"math/rand/v2"
	"testing"
)

// TestLinearRandomizedShapesCPUOracle tests both static Executor and
// DynamicExecutor across deterministic seeded prime/odd and non-multiple-of-16
// tensor shapes, plus FP16 edge-value inputs, compared against an independent
// float64 CPU reference.
func TestLinearRandomizedShapesCPUOracle(t *testing.T) {
	requireANE(t)

	type shapeCase struct {
		batch, inDim, outDim int
	}
	shapes := []shapeCase{
		{1, 1, 1},
		{3, 5, 7},
		{5, 17, 19},
		{7, 33, 13},
	}
	if !testing.Short() {
		shapes = append(shapes,
			shapeCase{13, 19, 37},
			shapeCase{17, 65, 31},
			shapeCase{9, 47, 23},
		)
	}

	rng := rand.New(rand.NewPCG(0x114E_A205, 0x2026_1217))
	ctx := context.Background()

	for _, sh := range shapes {
		name := fmt.Sprintf("B%d_I%d_O%d", sh.batch, sh.inDim, sh.outDim)
		t.Run(name, func(t *testing.T) {
			x := make([]float32, sh.batch*sh.inDim)
			for i := range x {
				x[i] = float32((rng.Float64()*2 - 1) * 0.6)
			}
			w := make([]float32, sh.outDim*sh.inDim)
			for i := range w {
				w[i] = float32((rng.Float64()*2 - 1) * 0.6)
			}

			// Inject FP16 edge values (negative zero, subnormal-adjacent, exact dyadics)
			// into early elements while staying well inside FP16 accumulator ceiling.
			if len(x) >= 3 {
				x[0] = float32(math.Copysign(0, -1))
				x[1] = float32(math.Ldexp(1, -14)) // fp16 min normal
				x[2] = -0.375
			}
			if len(w) >= 3 {
				w[0] = 1.0
				w[1] = -0.5
				w[2] = float32(math.Ldexp(1, -14))
			}

			want := linearCPUF64(x, w, sh.batch, sh.inDim, sh.outDim)
			// FP16 quantization error scales with O(sqrt(inDim) * eps_16), eps_16 = 2^-10.
			absTol := 2e-3 + 1e-3*math.Sqrt(float64(sh.inDim))
			const relTol = 5e-3

			staticExec := New(Options{})
			defer staticExec.Close()
			gotStatic, err := staticExec.Linear(ctx, x, w, sh.batch, sh.inDim, sh.outDim)
			if err != nil {
				t.Fatalf("StaticExecutor.Linear: %v", err)
			}
			assertFiniteWithinTol(t, "StaticExecutor", gotStatic, want, absTol, relTol)

			dynExec := NewDynamic(Options{})
			defer dynExec.Close()
			gotDyn, err := dynExec.Linear(ctx, x, w, sh.batch, sh.inDim, sh.outDim)
			if err != nil {
				t.Fatalf("DynamicExecutor.Linear: %v", err)
			}
			assertFiniteWithinTol(t, "DynamicExecutor", gotDyn, want, absTol, relTol)
		})
	}
}
