//go:build darwin

package model

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/tmc/apple/x/ane/mil"
)

type fakeSharedOwner struct {
	key        string
	active     atomic.Int64
	closes     atomic.Int64
	badClose   atomic.Int64
	unmaps     atomic.Int64
}

func (o *fakeSharedOwner) close() {
	if o.active.Load() > 0 {
		o.badClose.Add(1)
	}
	o.closes.Add(1)
}

func newFakeHandle(prog *sharedMILProgram, o *fakeSharedOwner) *sharedMILHandle {
	o.active.Add(1)
	return &sharedMILHandle{
		program: prog,
		unmapFn: func() {
			o.unmaps.Add(1)
			o.active.Add(-1)
		},
	}
}

func TestSharedMILCacheConcurrentClones(t *testing.T) {
	c := newSharedMILProgramCache(4)

	var compiles atomic.Int64
	var owner *fakeSharedOwner
	var ownerMu sync.Mutex

	const workers = 16
	start := make(chan struct{})
	handles := make([]*sharedMILHandle, workers)
	progs := make([]*sharedMILProgram, workers)
	errs := make([]error, workers)

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := range workers {
		go func(idx int) {
			defer wg.Done()
			<-start
			prog, _, _, err := c.acquire("shared-key", func() (*sharedMILProgram, CompileStats, error) {
				compiles.Add(1)
				o := &fakeSharedOwner{key: "shared-key"}
				ownerMu.Lock()
				owner = o
				ownerMu.Unlock()
				return &sharedMILProgram{
					closeFn: o.close,
				}, CompileStats{}, nil
			})
			if err != nil {
				errs[idx] = err
				return
			}
			ownerMu.Lock()
			o := owner
			ownerMu.Unlock()
			progs[idx] = prog
			handles[idx] = newFakeHandle(prog, o)
		}(i)
	}
	close(start)
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d acquire failed: %v", i, err)
		}
	}
	if got := compiles.Load(); got != 1 {
		t.Fatalf("compile count = %d, want 1", got)
	}
	for i := 1; i < workers; i++ {
		if progs[i] != progs[0] {
			t.Fatalf("worker %d got distinct program instance", i)
		}
	}

	entries, active, idle, pending := c.stats()
	if entries != 1 || active != 1 || idle != 0 || pending != 0 {
		t.Fatalf("stats while active = (%d,%d,%d,%d), want (1,1,0,0)", entries, active, idle, pending)
	}
	if got := owner.closes.Load(); got != 0 {
		t.Fatalf("owner closed prematurely (%d times)", got)
	}

	// Closing all clones concurrently must leave the entry idle and not closed yet (cap=4).
	wg.Add(workers)
	for i := range workers {
		go func(h *sharedMILHandle) {
			defer wg.Done()
			h.close()
			h.close() // repeated close must be idempotent
		}(handles[i])
	}
	wg.Wait()

	if got := owner.unmaps.Load(); got != workers {
		t.Fatalf("unmaps = %d, want %d", got, workers)
	}
	if got := owner.closes.Load(); got != 0 {
		t.Fatalf("owner closed while within cap (%d times)", got)
	}
	entries, active, idle, pending = c.stats()
	if entries != 1 || active != 0 || idle != 1 || pending != 0 {
		t.Fatalf("stats after close = (%d,%d,%d,%d), want (1,0,1,0)", entries, active, idle, pending)
	}

	if drained := c.drainIdle(); drained != 1 {
		t.Fatalf("drainIdle = %d, want 1", drained)
	}
	if got := owner.closes.Load(); got != 1 {
		t.Fatalf("owner closes after drain = %d, want 1", got)
	}
	if got := owner.badClose.Load(); got != 0 {
		t.Fatalf("owner closed while active (%d times)", got)
	}
}

func TestSharedMILCachePendingWaitersRaceWithEvictionAndClose(t *testing.T) {
	// Cap of 0 forces immediate eviction as soon as refs drops to 0.
	// This maximizes pressure on the handoff between the compiling goroutine
	// releasing its ref and pending waiters waking up.
	c := newSharedMILProgramCache(0)

	compileStarted := make(chan struct{})
	releaseCompile := make(chan struct{})

	var owner *fakeSharedOwner
	var ownerMu sync.Mutex

	const numWaiters = 8
	waiterProgs := make([]*sharedMILProgram, numWaiters)
	waiterErrs := make([]error, numWaiters)
	waiterDone := make(chan struct{}, numWaiters)

	// Start compiler goroutine.
	compilerDone := make(chan struct{})
	var compilerErr error
	go func() {
		defer close(compilerDone)
		prog, _, _, err := c.acquire("hot-key", func() (*sharedMILProgram, CompileStats, error) {
			close(compileStarted)
			<-releaseCompile
			o := &fakeSharedOwner{key: "hot-key"}
			ownerMu.Lock()
			owner = o
			ownerMu.Unlock()
			return &sharedMILProgram{
				closeFn: o.close,
			}, CompileStats{}, nil
		})
		if err != nil {
			compilerErr = err
			return
		}
		// Immediately release compiler's own ref before waiters even finish waking up.
		prog.release()
	}()

	<-compileStarted

	// Launch waiters while compilation is in flight.
	for i := range numWaiters {
		go func(idx int) {
			prog, _, _, err := c.acquire("hot-key", func() (*sharedMILProgram, CompileStats, error) {
				return nil, CompileStats{}, errors.New("unexpected secondary compile")
			})
			waiterProgs[idx] = prog
			waiterErrs[idx] = err
			waiterDone <- struct{}{}
		}(i)
	}

	// Wait until all waiters are registered on the pending entry.
	for {
		c.mu.Lock()
		p := c.p["hot-key"]
		w := 0
		if p != nil {
			w = p.waiters
		}
		c.mu.Unlock()
		if w == numWaiters {
			break
		}
	}

	close(releaseCompile)
	<-compilerDone
	if compilerErr != nil {
		t.Fatalf("compiler failed: %v", compilerErr)
	}

	for range numWaiters {
		<-waiterDone
	}

	ownerMu.Lock()
	o := owner
	ownerMu.Unlock()

	if o == nil {
		t.Fatal("expected owner to be created")
	}
	// Even though cap == 0 and the compiler already released its ref,
	// the owner must NOT be closed while waiters still hold their reserved refs.
	if got := o.closes.Load(); got != 0 {
		t.Fatalf("owner closed while %d waiters still held refs (closes=%d)", numWaiters, got)
	}

	for i := range numWaiters {
		if waiterErrs[i] != nil {
			t.Fatalf("waiter %d failed: %v", i, waiterErrs[i])
		}
		if waiterProgs[i] == nil {
			t.Fatalf("waiter %d got nil program", i)
		}
	}

	// Release all waiter refs except the last; owner must remain open.
	for i := 0; i < numWaiters-1; i++ {
		waiterProgs[i].release()
	}
	if got := o.closes.Load(); got != 0 {
		t.Fatalf("owner closed with 1 waiter ref remaining (closes=%d)", got)
	}

	// Releasing the final waiter ref triggers immediate eviction (cap=0).
	waiterProgs[numWaiters-1].release()
	if got := o.closes.Load(); got != 1 {
		t.Fatalf("owner closes after final release = %d, want 1", got)
	}
	entries, active, idle, pending := c.stats()
	if entries != 0 || active != 0 || idle != 0 || pending != 0 {
		t.Fatalf("stats after all released = (%d,%d,%d,%d), want (0,0,0,0)", entries, active, idle, pending)
	}
}

func TestSharedMILCachePendingWaitersCompileError(t *testing.T) {
	c := newSharedMILProgramCache(4)

	compileStarted := make(chan struct{})
	releaseCompile := make(chan struct{})
	wantErr := errors.New("boom")

	const numWaiters = 4
	var wg sync.WaitGroup
	wg.Add(1 + numWaiters)

	errs := make([]error, 1+numWaiters)
	go func() {
		defer wg.Done()
		_, _, _, errs[0] = c.acquire("err-key", func() (*sharedMILProgram, CompileStats, error) {
			close(compileStarted)
			<-releaseCompile
			return nil, CompileStats{}, wantErr
		})
	}()

	<-compileStarted
	for i := range numWaiters {
		go func(idx int) {
			defer wg.Done()
			_, _, _, errs[idx] = c.acquire("err-key", func() (*sharedMILProgram, CompileStats, error) {
				return nil, CompileStats{}, errors.New("unexpected compile")
			})
		}(i + 1)
	}

	for {
		c.mu.Lock()
		p := c.p["err-key"]
		w := 0
		if p != nil {
			w = p.waiters
		}
		c.mu.Unlock()
		if w == numWaiters {
			break
		}
	}

	close(releaseCompile)
	wg.Wait()

	for i, err := range errs {
		if !errors.Is(err, wantErr) {
			t.Fatalf("caller %d err = %v, want %v", i, err, wantErr)
		}
	}
	entries, active, idle, pending := c.stats()
	if entries != 0 || active != 0 || idle != 0 || pending != 0 {
		t.Fatalf("stats after failed compile = (%d,%d,%d,%d), want (0,0,0,0)", entries, active, idle, pending)
	}
}

func TestSharedMILCacheLRUEvictionSkipsActiveAndClosesIdle(t *testing.T) {
	c := newSharedMILProgramCache(2)
	owners := make(map[string]*fakeSharedOwner)

	acquire := func(key string) *sharedMILProgram {
		t.Helper()
		prog, _, _, err := c.acquire(key, func() (*sharedMILProgram, CompileStats, error) {
			o := &fakeSharedOwner{key: key}
			owners[key] = o
			return &sharedMILProgram{closeFn: o.close}, CompileStats{}, nil
		})
		if err != nil {
			t.Fatalf("acquire(%q): %v", key, err)
		}
		return prog
	}

	// Insert k1 (kept active) and k2 (released -> idle).
	p1 := acquire("k1")
	p2 := acquire("k2")
	p2.release()

	// Insert k3: len becomes 3 > cap 2. k1 is active so it must be skipped; k2 is idle so k2 is evicted.
	p3 := acquire("k3")
	if got := owners["k1"].closes.Load(); got != 0 {
		t.Fatalf("active k1 was closed (%d)", got)
	}
	if got := owners["k2"].closes.Load(); got != 1 {
		t.Fatalf("idle k2 closes = %d, want 1", got)
	}
	if got := owners["k3"].closes.Load(); got != 0 {
		t.Fatalf("active k3 was closed (%d)", got)
	}

	// Insert k4 while k1 and k3 are both active: len temporarily becomes 3 because none are idle.
	p4 := acquire("k4")
	entries, active, idle, _ := c.stats()
	if entries != 3 || active != 3 || idle != 0 {
		t.Fatalf("stats with 3 active = (%d,%d,%d), want (3,3,0)", entries, active, idle)
	}

	// Touch k1 so k1 becomes MRU; k3 is now LRU among {k1, k3, k4}.
	p1Clone := acquire("k1")
	p1Clone.release()

	// Release k3: now len == 3 > 2 and k3 is idle -> k3 is evicted immediately.
	p3.release()
	if got := owners["k3"].closes.Load(); got != 1 {
		t.Fatalf("k3 closes after release = %d, want 1", got)
	}
	entries, active, idle, _ = c.stats()
	if entries != 2 || active != 2 || idle != 0 {
		t.Fatalf("stats after k3 evicted = (%d,%d,%d), want (2,2,0)", entries, active, idle)
	}

	p1.release()
	p4.release()
	if got := owners["k1"].closes.Load(); got != 0 {
		t.Fatalf("k1 closed while within cap (%d)", got)
	}
	if got := owners["k4"].closes.Load(); got != 0 {
		t.Fatalf("k4 closed while within cap (%d)", got)
	}

	// Lower cap to 1: k4 is LRU (k1 was touched after k4? Wait: k4 was inserted, then k1 was touched, so k4 is LRU).
	restore := c.setMaxEntries(1)
	defer restore()
	if got := owners["k4"].closes.Load(); got != 1 {
		t.Fatalf("LRU k4 closes after cap lowered = %d, want 1", got)
	}
	if got := owners["k1"].closes.Load(); got != 0 {
		t.Fatalf("MRU k1 closed after cap lowered (%d)", got)
	}
}

func TestSharedMILCacheRepeatedCloseIdempotent(t *testing.T) {
	c := newSharedMILProgramCache(0)
	var owner *fakeSharedOwner
	prog, _, _, err := c.acquire("once-key", func() (*sharedMILProgram, CompileStats, error) {
		owner = &fakeSharedOwner{key: "once-key"}
		return &sharedMILProgram{closeFn: owner.close}, CompileStats{}, nil
	})
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	k := &Kernel{
		shared: newFakeHandle(prog, owner),
	}

	const closers = 12
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(closers)
	for range closers {
		go func() {
			defer wg.Done()
			<-start
			k.Close()
		}()
	}
	close(start)
	wg.Wait()

	if got := owner.unmaps.Load(); got != 1 {
		t.Fatalf("unmaps = %d, want 1", got)
	}
	if got := owner.closes.Load(); got != 1 {
		t.Fatalf("owner closes = %d, want 1", got)
	}
	if got := owner.badClose.Load(); got != 0 {
		t.Fatalf("owner closed while active (%d)", got)
	}
}

func TestSharedMILCacheManyUniqueKeysRace(t *testing.T) {
	const (
		maxEntries = 8
		numWorkers = 16
		uniqueKeys = 120
	)
	c := newSharedMILProgramCache(maxEntries)

	var (
		mu       sync.Mutex
		allOwner []*fakeSharedOwner
		compiled atomic.Int64
	)

	var wg sync.WaitGroup
	wg.Add(numWorkers)
	for w := range numWorkers {
		go func(workerID int) {
			defer wg.Done()
			for i := range uniqueKeys {
				// Mix unique keys and overlapping keys across workers.
				key := fmt.Sprintf("key-%d", (i+workerID*7)%uniqueKeys)
				prog, _, _, err := c.acquire(key, func() (*sharedMILProgram, CompileStats, error) {
					compiled.Add(1)
					o := &fakeSharedOwner{key: key}
					mu.Lock()
					allOwner = append(allOwner, o)
					mu.Unlock()
					return &sharedMILProgram{
						closeFn: o.close,
					}, CompileStats{}, nil
				})
				if err != nil {
					t.Errorf("worker %d key %s: %v", workerID, key, err)
					return
				}
				h := &sharedMILHandle{
					program: prog,
					unmapFn: func() {},
				}
				h.close()
				h.close()
			}
		}(w)
	}
	wg.Wait()

	entries, active, idle, pending := c.stats()
	if entries > maxEntries {
		t.Fatalf("cache entries = %d, want <= %d", entries, maxEntries)
	}
	if active != 0 || pending != 0 {
		t.Fatalf("expected zero active/pending after workers finish, got active=%d pending=%d (idle=%d)", active, pending, idle)
	}

	c.drainIdle()
	entries, active, idle, pending = c.stats()
	if entries != 0 || active != 0 || idle != 0 || pending != 0 {
		t.Fatalf("stats after drainIdle = (%d,%d,%d,%d), want (0,0,0,0)", entries, active, idle, pending)
	}

	var totalClosed int64
	for _, o := range allOwner {
		if got := o.badClose.Load(); got != 0 {
			t.Fatalf("owner %q closed while active (%d)", o.key, got)
		}
		if got := o.closes.Load(); got != 1 {
			t.Fatalf("owner %q close count = %d, want 1", o.key, got)
		}
		totalClosed += o.closes.Load()
	}
	if totalClosed != compiled.Load() {
		t.Fatalf("totalClosed = %d, compiled = %d", totalClosed, compiled.Load())
	}
}

// TestSharedMILCacheEvictionReclaimsStagingDirsAndSurfaces exercises the real
// ANE shared MIL compile path with a small cache cap, verifying that evicting
// idle shared programs closes their owners and reclaims staging directories
// and IOSurfaces.
func TestSharedMILCacheEvictionReclaimsStagingDirsAndSurfaces(t *testing.T) {
	requireANE(t)
	initTestCF()
	if testCFRetainFn == nil || testCFReleaseFn == nil || testCFCountFn == nil {
		t.Skip("CoreFoundation retain-count symbols unavailable")
	}

	drainIdleSharedMILCache()
	restoreCap := setSharedMILCacheMaxEntries(2)
	defer func() {
		drainIdleSharedMILCache()
		restoreCap()
	}()

	beforeDirs := countStagingDirs(t)

	blob, err := mil.BuildIdentityWeightBlob(4)
	if err != nil {
		t.Fatal(err)
	}

	// Compile 5 distinct shared MIL keys (varying spatial width) with cap=2.
	widths := []int{4, 5, 6, 7, 8}
	for _, w := range widths {
		milText := mil.GenIdentity(4, w)
		// Open two concurrent clones for the same key.
		k1, err := Compile(CompileOptions{
			MILText:     milText,
			WeightBlob:  blob,
			SharedModel: true,
		})
		if err != nil {
			t.Fatalf("Compile(w=%d) #1: %v", w, err)
		}
		k2, err := Compile(CompileOptions{
			MILText:     milText,
			WeightBlob:  blob,
			SharedModel: true,
		})
		if err != nil {
			k1.Close()
			t.Fatalf("Compile(w=%d) #2: %v", w, err)
		}

		inSurf1 := uintptr(k1.InputSurface(0))
		outSurf1 := uintptr(k1.OutputSurface(0))
		testCFRetainFn(inSurf1)
		testCFRetainFn(outSurf1)
		beforeInRC := testCFCountFn(inSurf1)
		beforeOutRC := testCFCountFn(outSurf1)

		in := make([]float32, 4*w)
		for i := range in {
			in[i] = float32(i+1) * 0.25
		}
		if err := k1.WriteInputF32(0, in); err != nil {
			testCFReleaseFn(inSurf1)
			testCFReleaseFn(outSurf1)
			k1.Close()
			k2.Close()
			t.Fatalf("WriteInputF32(w=%d): %v", w, err)
		}
		if err := k1.Eval(); err != nil {
			testCFReleaseFn(inSurf1)
			testCFReleaseFn(outSurf1)
			k1.Close()
			k2.Close()
			t.Fatalf("Eval(w=%d) k1: %v", w, err)
		}
		if err := k2.WriteInputF32(0, in); err != nil {
			testCFReleaseFn(inSurf1)
			testCFReleaseFn(outSurf1)
			k1.Close()
			k2.Close()
			t.Fatalf("WriteInputF32(w=%d) k2: %v", w, err)
		}
		if err := k2.Eval(); err != nil {
			testCFReleaseFn(inSurf1)
			testCFReleaseFn(outSurf1)
			k1.Close()
			k2.Close()
			t.Fatalf("Eval(w=%d) k2: %v", w, err)
		}

		// Close k1 concurrently from two goroutines to verify idempotency under -race.
		var wg sync.WaitGroup
		wg.Add(2)
		for range 2 {
			go func() {
				defer wg.Done()
				k1.Close()
			}()
		}
		wg.Wait()

		afterInRC := testCFCountFn(inSurf1)
		afterOutRC := testCFCountFn(outSurf1)
		testCFReleaseFn(inSurf1)
		testCFReleaseFn(outSurf1)
		if afterInRC >= beforeInRC {
			k2.Close()
			t.Fatalf("w=%d: input surface leaked on Close (before=%d after=%d)", w, beforeInRC, afterInRC)
		}
		if afterOutRC >= beforeOutRC {
			k2.Close()
			t.Fatalf("w=%d: output surface leaked on Close (before=%d after=%d)", w, beforeOutRC, afterOutRC)
		}

		k2.Close()
		k2.Close()
	}

	entries, active, idle, pending := sharedMILCacheStats()
	if entries > 2 {
		t.Fatalf("sharedMILCache entries = %d, want <= 2", entries)
	}
	if active != 0 || pending != 0 {
		t.Fatalf("sharedMILCache active=%d pending=%d, want 0, 0 (idle=%d)", active, pending, idle)
	}
	if gotDirs := countStagingDirs(t) - beforeDirs; gotDirs > 2 {
		t.Fatalf("staging dirs grew by %d, want <= 2 (cap=2)", gotDirs)
	}

	// Draining remaining idle entries must reclaim all staging dirs.
	drainIdleSharedMILCache()
	if gotDirs := countStagingDirs(t) - beforeDirs; gotDirs != 0 {
		t.Fatalf("leaked %d staging dirs after draining idle shared MIL cache", gotDirs)
	}
}
