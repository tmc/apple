//go:build darwin

package linear

import (
	"context"
	"testing"
	"time"
)

func TestPrepareAndEvalAfterCloseWithOptInPerfCounters(t *testing.T) {
	requireANE(t)

	const (
		batch  = 3
		inDim  = 5
		outDim = 7
		cycles = 4
	)

	w := make([]float32, outDim*inDim)
	for i := range w {
		w[i] = float32(i+1) / float32(len(w))
	}
	x := make([]float32, batch*inDim)
	for i := range x {
		x[i] = float32(i+1) * 0.25
	}
	wantCPU := linearCPU(x, w, batch, inDim, outDim)

	var baseline []float32
	cases := []struct {
		name  string
		mask  string
		bench string
	}{
		{"default_disabled", "0", ""},
		{"optin_mask1", "1", ""},
		{"optin_maskF", "0xF", ""},
		{"optin_bench", "", "1"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ANE_PERF_STATS_MASK", tc.mask)
			t.Setenv("ANE_BENCH", tc.bench)

			// Identical weights on every cycle exercise repeated program compile/eval/close.
			for cycle := range cycles {
				e := New(Options{})
				if err := e.Prepare(w, batch, inDim, outDim); err != nil {
					e.Close()
					t.Fatalf("cycle %d: prepare: %v", cycle, err)
				}
				out, st, err := e.LinearWithStats(context.Background(), x, w, batch, inDim, outDim)
				e.Close()
				if err != nil {
					t.Fatalf("cycle %d: LinearWithStats: %v", cycle, err)
				}
				if st.Compiled {
					t.Errorf("cycle %d: Compiled=true after Prepare, want false", cycle)
				}
				if tc.mask == "0" && tc.bench == "" && st.HWExecutionNS != 0 {
					t.Errorf("cycle %d: HWExecutionNS=%d with counters disabled, want 0", cycle, st.HWExecutionNS)
				}
				if st.HWExecutionNS > uint64(time.Second) {
					t.Errorf("cycle %d: implausible HWExecutionNS=%d (> 1s)", cycle, st.HWExecutionNS)
				}

				if diff := maxAbsDiff(out, wantCPU); diff > 0.02 {
					t.Errorf("cycle %d: maxAbsDiff vs CPU = %g, want <= 0.02", cycle, diff)
				}
				if tc.mask == "0" && tc.bench == "" && cycle == 0 {
					baseline = out
				} else if baseline != nil {
					if diff := maxAbsDiff(out, baseline); diff > 1e-5 {
						t.Errorf("cycle %d: parity maxAbsDiff vs counters-disabled = %g, want <= 1e-5", cycle, diff)
					}
				}
				if cycle == 0 {
					t.Logf("mask=%q bench=%q hwNS=%d", tc.mask, tc.bench, st.HWExecutionNS)
				}
			}
		})
	}
}
