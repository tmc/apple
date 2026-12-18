//go:build darwin

package linear

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func countStagingDirs(t *testing.T) int {
	t.Helper()
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() && isStagingDirName(e.Name()) {
			n++
		}
	}
	return n
}

func isStagingDirName(name string) bool {
	parts := strings.Split(name, "_")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if len(p) != 64 || strings.TrimLeft(p, "0123456789ABCDEF") != "" {
			return false
		}
	}
	return true
}

func TestPrepareAfterClose(t *testing.T) {
	requireANE(t)
	t.Setenv("ANE_PERF_STATS_MASK", "0")
	w := make([]float32, 35)
	for i := range w {
		w[i] = float32(i+1) / 35
	}
	// Keep the weights identical so all three compiles use the same program.
	for i := range 3 {
		e := New(Options{})
		err := e.Prepare(w, 3, 5, 7)
		e.Close()
		if err != nil {
			t.Fatalf("prepare %d: %v", i+1, err)
		}
	}
}

// TestLinearLifecycleContextCancellationAndStress verifies that pre-canceled
// contexts fail fast without compiling or leaking kernels, concurrent mixed
// live/canceled calls are race-free, and repeated executor create/eval/close
// cycles leave zero leaked staging directories.
func TestLinearLifecycleContextCancellationAndStress(t *testing.T) {
	requireANE(t)

	const (
		batch  = 3
		inDim  = 5
		outDim = 7
	)
	x := makeDistinctMatrix(batch, inDim, 42)
	w := makeDistinctMatrix(outDim, inDim, 43)
	wIO := make([]float32, inDim*outDim)
	transposeWeightsRowMajorOIToIO(wIO, w, inDim, outDim)
	dst := make([]float32, batch*outDim)

	// 1. Pre-canceled and expired-deadline contexts must reject before compile.
	t.Run("PreCanceledContexts", func(t *testing.T) {
		before := countStagingDirs(t)
		canceledCtx, cancel := context.WithCancel(context.Background())
		cancel()
		expiredCtx, cancelExpired := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
		defer cancelExpired()

		for _, tc := range []struct {
			name string
			ctx  context.Context
			want error
		}{
			{"canceled", canceledCtx, context.Canceled},
			{"deadline_exceeded", expiredCtx, context.DeadlineExceeded},
		} {
			staticExec := New(Options{})
			defer staticExec.Close()
			if _, err := staticExec.Linear(tc.ctx, x, w, batch, inDim, outDim); !errors.Is(err, tc.want) {
				t.Errorf("%s Static.Linear err = %v, want %v", tc.name, err, tc.want)
			}
			if _, err := staticExec.LinearIntoWithStats(tc.ctx, dst, x, w, batch, inDim, outDim); !errors.Is(err, tc.want) {
				t.Errorf("%s Static.LinearIntoWithStats err = %v, want %v", tc.name, err, tc.want)
			}
			if st := staticExec.Stats(); st.Compiles != 0 || st.Kernels != 0 {
				t.Errorf("%s Static compiled on canceled ctx: %+v", tc.name, st)
			}

			dynExec := NewDynamic(Options{})
			defer dynExec.Close()
			if _, err := dynExec.Linear(tc.ctx, x, w, batch, inDim, outDim); !errors.Is(err, tc.want) {
				t.Errorf("%s Dynamic.Linear err = %v, want %v", tc.name, err, tc.want)
			}
			if _, err := dynExec.LinearIOIntoWithStats(tc.ctx, dst, x, wIO, batch, inDim, outDim); !errors.Is(err, tc.want) {
				t.Errorf("%s Dynamic.LinearIOIntoWithStats err = %v, want %v", tc.name, err, tc.want)
			}
			if _, err := dynExec.LinearOneHotIOIntoWithStats(tc.ctx, dst, []int{0, 1}, batch, inDim, outDim); !errors.Is(err, tc.want) {
				t.Errorf("%s Dynamic.LinearOneHotIOIntoWithStats err = %v, want %v", tc.name, err, tc.want)
			}
			if st := dynExec.Stats(); st.Compiles != 0 || st.Kernels != 0 {
				t.Errorf("%s Dynamic compiled on canceled ctx: %+v", tc.name, st)
			}
		}
		if got := countStagingDirs(t) - before; got != 0 {
			t.Errorf("PreCanceledContexts leaked %d staging dirs", got)
		}
	})

	// 2. Concurrent mixed live and canceled requests under -race.
	t.Run("ConcurrentMixedLiveAndCanceled", func(t *testing.T) {
		staticExec := New(Options{})
		defer staticExec.Close()
		dynExec := NewDynamic(Options{})
		defer dynExec.Close()

		want := linearCPUF64(x, w, batch, inDim, outDim)

		workers := 8
		iters := 10
		if testing.Short() {
			workers = 4
			iters = 4
		}

		var wg sync.WaitGroup
		errCh := make(chan error, workers*iters*2)
		for g := range workers {
			wg.Add(1)
			go func(id int) {
				defer wg.Done()
				for i := range iters {
					if (id+i)%3 == 0 {
						cctx, cancel := context.WithCancel(context.Background())
						cancel()
						if _, err := staticExec.Linear(cctx, x, w, batch, inDim, outDim); !errors.Is(err, context.Canceled) {
							errCh <- err
						}
						if _, err := dynExec.Linear(cctx, x, w, batch, inDim, outDim); !errors.Is(err, context.Canceled) {
							errCh <- err
						}
						continue
					}
					gotS, err := staticExec.Linear(context.Background(), x, w, batch, inDim, outDim)
					if err != nil {
						errCh <- err
						return
					}
					if m := computeErrorMetrics(gotS, want); m.nonFiniteCount > 0 || m.maxAbsErr > 5e-3 {
						errCh <- errors.New("static concurrent mismatch")
						return
					}
					gotD, err := dynExec.Linear(context.Background(), x, w, batch, inDim, outDim)
					if err != nil {
						errCh <- err
						return
					}
					if m := computeErrorMetrics(gotD, want); m.nonFiniteCount > 0 || m.maxAbsErr > 5e-3 {
						errCh <- errors.New("dynamic concurrent mismatch")
						return
					}
				}
			}(g)
		}
		wg.Wait()
		close(errCh)
		for err := range errCh {
			t.Fatalf("concurrent worker error: %v", err)
		}
	})

	// 3. Repeated static Executor create -> compile -> eval -> close cycles.
	t.Run("RepeatedCreateEvalClose", func(t *testing.T) {
		before := countStagingDirs(t)
		cycles := 16
		if testing.Short() {
			cycles = 6
		}
		for i := range cycles {
			wi := makeDistinctMatrix(outDim, inDim, uint64(100+i))
			want := linearCPUF64(x, wi, batch, inDim, outDim)
			ex := New(Options{})
			got, err := ex.Linear(context.Background(), x, wi, batch, inDim, outDim)
			if err != nil {
				ex.Close()
				t.Fatalf("cycle %d Linear: %v", i, err)
			}
			assertFiniteWithinTol(t, "RepeatedCreateEvalClose", got, want, 2e-3, 5e-3)
			ex.Close()
			// Second Close must be idempotent.
			ex.Close()
			if st := ex.Stats(); st.Kernels != 0 {
				t.Fatalf("cycle %d after Close: Kernels=%d, want 0", i, st.Kernels)
			}
		}
		if got := countStagingDirs(t) - before; got != 0 {
			t.Fatalf("RepeatedCreateEvalClose leaked %d staging dirs", got)
		}
	})
}
