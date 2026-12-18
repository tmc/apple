//go:build darwin

package ane

import (
	"context"
	"math"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/tmc/apple/x/ane/mil"
)

// TestLifecycleStressCompileEvalClose exercises repeated compile/evaluate/close
// cycles well past the device's ~15 live program ceiling, interleaved with
// deliberate compile failures, asserting zero leaked staging directories and
// idempotent Close.
func TestLifecycleStressCompileEvalClose(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	cycles := 50
	if testing.Short() {
		cycles = 24
	}

	beforeSet := stagingDirSet(t)

	for i := range cycles {
		// Periodically inject compile failures (preflight and ANE compiler errors)
		// to verify error paths never leak staging directories or break recovery.
		if i%5 == 2 {
			if _, err := c.Compile(CompileOptions{
				ModelType: ModelTypeMIL,
				MILText:   []byte("program(1.3) { invalid syntax !!! }"),
			}); err == nil {
				t.Fatalf("cycle %d: invalid MIL unexpectedly compiled", i)
			}
			if leaked := newStagingDirs(t, beforeSet); len(leaked) != 0 {
				t.Fatalf("cycle %d: leaked %d staging dirs after invalid MIL compile: %v", i, len(leaked), leaked)
			}
		}

		ch, sp := lifecycleIdentityShape(i, 13)
		m, err := compileIdentity(t, c, ch, sp)
		if err != nil {
			t.Fatalf("cycle %d/%d compileIdentity(ch=%d, sp=%d): %v", i+1, cycles, ch, sp, err)
		}
		dir := m.tmpDir
		if dir == "" {
			m.Close()
			t.Fatalf("cycle %d: model has empty staging dir", i)
		}
		if _, err := os.Stat(dir); err != nil {
			m.Close()
			t.Fatalf("cycle %d: staging dir missing while model live: %v", i, err)
		}

		// Write, evaluate, and verify output on every cycle.
		in := make([]float32, ch*sp)
		for j := range in {
			in[j] = float32(j+1) * 0.25
		}
		if err := m.WriteInputF32(0, in); err != nil {
			m.Close()
			t.Fatalf("cycle %d WriteInputF32: %v", i, err)
		}
		if err := m.Eval(); err != nil {
			m.Close()
			t.Fatalf("cycle %d Eval: %v", i, err)
		}
		got := make([]float32, ch*sp)
		if err := m.ReadOutputF32(0, got); err != nil {
			m.Close()
			t.Fatalf("cycle %d ReadOutputF32: %v", i, err)
		}
		for j, want := range in {
			if math.Abs(float64(got[j]-want)) > 1e-2 {
				m.Close()
				t.Fatalf("cycle %d output[%d] = %g, want %g", i, j, got[j], want)
			}
		}

		if err := m.Close(); err != nil {
			t.Fatalf("cycle %d Close: %v", i, err)
		}
		// Second Close must be a safe no-op.
		if err := m.Close(); err != nil {
			t.Fatalf("cycle %d second Close: %v", i, err)
		}
		if _, err := os.Stat(dir); !os.IsNotExist(err) {
			t.Fatalf("cycle %d: staging dir %s survived Close (err=%v)", i, dir, err)
		}
	}

	if leaked := newStagingDirs(t, beforeSet); len(leaked) != 0 {
		t.Fatalf("after %d cycles: leaked %d staging dirs: %v", cycles, len(leaked), leaked)
	}
}

func stagingDirSet(t *testing.T) map[string]struct{} {
	t.Helper()
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	set := make(map[string]struct{})
	for _, e := range entries {
		if e.IsDir() && isStagingDirName(e.Name()) {
			set[e.Name()] = struct{}{}
		}
	}
	return set
}

func newStagingDirs(t *testing.T, before map[string]struct{}) []string {
	t.Helper()
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var added []string
	for _, e := range entries {
		if e.IsDir() && isStagingDirName(e.Name()) {
			if _, existed := before[e.Name()]; !existed {
				added = append(added, e.Name())
			}
		}
	}
	return added
}

// TestLifecycleStressBoundedExhaustionAndRecovery holds live models until the
// device hits its program-instance ceiling, verifies no staging dirs are
// orphaned on the failing compile, releases all models, and verifies full
// recovery on subsequent compiles and evaluations.
func TestLifecycleStressBoundedExhaustionAndRecovery(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	waves := 2
	if testing.Short() {
		waves = 1
	}

	beforeSet := stagingDirSet(t)

	for wave := range waves {
		var open []*Model
		exhausted := false
		for i := range 64 {
			ch, _ := lifecycleIdentityShape(i, 0)
			m, err := compileIdentity(t, c, ch, 1+wave*100+i)
			if err != nil {
				exhausted = true
				if added := newStagingDirs(t, beforeSet); len(added) > len(open) {
					for _, om := range open {
						om.Close()
					}
					t.Fatalf("wave %d: after exhaustion at %d live models, new staging dirs = %d, want <= %d",
						wave, len(open), len(added), len(open))
				}
				break
			}
			open = append(open, m)
		}

		// Close all held models.
		for idx, m := range open {
			if err := m.Close(); err != nil {
				t.Fatalf("wave %d close held model %d: %v", wave, idx, err)
			}
		}
		if leaked := newStagingDirs(t, beforeSet); len(leaked) != 0 {
			t.Fatalf("wave %d: %d staging dirs remained after closing all %d models: %v", wave, len(leaked), len(open), leaked)
		}

		// Verify full recovery: compile, evaluate, and close fresh models.
		for j := range 4 {
			m, err := compileIdentity(t, c, 3, 5+j)
			if err != nil {
				t.Fatalf("wave %d recovery compile %d failed: %v", wave, j, err)
			}
			in := make([]float32, 3*(5+j))
			for k := range in {
				in[k] = float32(k+1) * 0.5
			}
			if err := m.WriteInputF32(0, in); err != nil {
				m.Close()
				t.Fatalf("wave %d recovery WriteInputF32: %v", wave, err)
			}
			if err := m.Eval(); err != nil {
				m.Close()
				t.Fatalf("wave %d recovery Eval: %v", wave, err)
			}
			got := make([]float32, len(in))
			if err := m.ReadOutputF32(0, got); err != nil {
				m.Close()
				t.Fatalf("wave %d recovery ReadOutputF32: %v", wave, err)
			}
			for k, want := range in {
				if math.Abs(float64(got[k]-want)) > 1e-2 {
					m.Close()
					t.Fatalf("wave %d recovery output[%d] = %g, want %g", wave, k, got[k], want)
				}
			}
			if err := m.Close(); err != nil {
				t.Fatalf("wave %d recovery Close: %v", wave, err)
			}
		}

		if leaked := newStagingDirs(t, beforeSet); len(leaked) != 0 {
			t.Fatalf("wave %d: %d staging dirs remained after recovery: %v", wave, len(leaked), leaked)
		}
		if !exhausted {
			t.Logf("wave %d: device accepted all 64 live models without exhaustion; verified cleanup and recovery", wave)
		} else {
			t.Logf("wave %d: hit ceiling at %d live models, cleaned up and recovered cleanly", wave, len(open))
		}
	}
}

// TestLifecycleStressRequestPoolAndSurfaces repeatedly creates, evaluates, and
// closes RequestPools including invalid-depth error paths.
func TestLifecycleStressRequestPoolAndSurfaces(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	const ch, sp = 5, 9
	blob, err := mil.BuildIdentityWeightBlob(ch)
	if err != nil {
		t.Fatal(err)
	}
	m, err := c.Compile(CompileOptions{
		ModelType:  ModelTypeMIL,
		MILText:    []byte(mil.GenIdentityFP16IO(ch, sp)),
		WeightBlob: blob,
	})
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	defer m.Close()

	// Invalid depths must fail cleanly without leaking.
	for _, badDepth := range []int{-1, 0, maxPoolDepth + 1} {
		if _, err := NewRequestPool(m, badDepth); err == nil {
			t.Fatalf("NewRequestPool(depth=%d) succeeded, want error", badDepth)
		}
	}

	rounds := 12
	if testing.Short() {
		rounds = 4
	}
	in := make([]float32, ch*sp)
	got := make([]float32, ch*sp)

	for r := range rounds {
		depth := 2 + (r % 5)
		pool, err := NewRequestPool(m, depth)
		if err != nil {
			t.Fatalf("round %d NewRequestPool(depth=%d): %v", r, depth, err)
		}
		for s := range depth * 2 {
			for i := range in {
				in[i] = float32((r+s+i)%17) * 0.25
			}
			if err := m.WriteInputFP16(0, in); err != nil {
				pool.Close()
				t.Fatalf("round %d slot %d WriteInputFP16: %v", r, s, err)
			}
			pr := pool.Acquire()
			if err := pr.Eval(); err != nil {
				pr.Release()
				pool.Close()
				t.Fatalf("round %d slot %d Eval: %v", r, s, err)
			}
			pr.Release()
			if err := m.ReadOutputFP16(0, got); err != nil {
				pool.Close()
				t.Fatalf("round %d slot %d ReadOutputFP16: %v", r, s, err)
			}
			for i, want := range in {
				if math.Abs(float64(got[i]-want)) > 1e-2 {
					pool.Close()
					t.Fatalf("round %d slot %d output[%d] = %g, want %g", r, s, i, got[i], want)
				}
			}
		}
		if err := pool.Close(); err != nil {
			t.Fatalf("round %d pool.Close: %v", r, err)
		}
		// Second Close must be safe.
		if err := pool.Close(); err != nil {
			t.Fatalf("round %d second pool.Close: %v", r, err)
		}
	}
}

// TestLifecycleStressAsyncEvalAndCancellation exercises EvalAsync and
// EvalAsyncWithCallback under repeated cycles and waiter context cancellation,
// verifying every in-flight evaluation drains cleanly before Close.
func TestLifecycleStressAsyncEvalAndCancellation(t *testing.T) {
	c := openOrSkip(t)
	defer c.Close()

	beforeSet := stagingDirSet(t)

	const ch, sp = 4, 8
	m, err := compileIdentity(t, c, ch, sp)
	if err != nil {
		t.Fatalf("compileIdentity: %v", err)
	}
	defer func() {
		if err := m.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
		if leaked := newStagingDirs(t, beforeSet); len(leaked) != 0 {
			t.Errorf("leaked %d staging dirs: %v", len(leaked), leaked)
		}
	}()

	in := make([]float32, ch*sp)
	for i := range in {
		in[i] = float32(i+1) * 0.5
	}
	if err := m.WriteInputF32(0, in); err != nil {
		t.Fatal(err)
	}

	iters := 20
	if testing.Short() {
		iters = 8
	}

	for i := range iters {
		// Alternate between normal completion and pre-canceled waiter context;
		// always drain the underlying channel before closing or reusing model.
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if i%2 == 1 {
			cancel()
		}
		chErr := m.EvalAsync()
		select {
		case err := <-chErr:
			if err != nil {
				cancel()
				t.Fatalf("iter %d EvalAsync: %v", i, err)
			}
		case <-ctx.Done():
			// Waiter gave up on ctx; drain the buffered result before next use.
			if err := <-chErr; err != nil {
				cancel()
				t.Fatalf("iter %d drained EvalAsync after cancel: %v", i, err)
			}
		}
		cancel()

		// Also exercise EvalAsyncWithCallback.
		var wg sync.WaitGroup
		var cbErr error
		wg.Add(1)
		m.EvalAsyncWithCallback(func(err error) {
			cbErr = err
			wg.Done()
		})
		wg.Wait()
		if cbErr != nil {
			t.Fatalf("iter %d EvalAsyncWithCallback: %v", i, cbErr)
		}
	}
}
