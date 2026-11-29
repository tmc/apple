package jaccl

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
)

type fakeMRProvider struct {
	mu      sync.Mutex
	nextMR  uintptr
	active  map[uintptr]bool
	regCnt  atomic.Int64
	deregCt atomic.Int64
}

func newFakeMRProvider() *fakeMRProvider {
	return &fakeMRProvider{nextMR: 0x1000, active: make(map[uintptr]bool)}
}

func (p *fakeMRProvider) register(pd, addr, length uintptr) (mrHandle, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	mr := p.nextMR
	p.nextMR += 0x10
	p.active[mr] = true
	p.regCnt.Add(1)
	return mrHandle{mr: mr, lkey: uint32(mr)}, nil
}

func (p *fakeMRProvider) deregister(mr uintptr) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if !p.active[mr] {
		return errors.New("double deregister or unknown mr")
	}
	delete(p.active, mr)
	p.deregCt.Add(1)
	return nil
}

func (p *fakeMRProvider) activeCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.active)
}

func TestMRCacheLRUAndEviction(t *testing.T) {
	const (
		page = 16 << 10
		capN = 4
		pd   = uintptr(0xdeadbeef)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(capN, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}

	// Fill cache to capacity (4 entries), releasing each after acquire.
	for i := 1; i <= capN; i++ {
		addr := uintptr(i) * page
		h, ok, err := cache.Acquire(pd, addr, page)
		if err != nil || !ok || h.mr == 0 {
			t.Fatalf("Acquire[%d] = (%+v, %v, %v)", i, h, ok, err)
		}
		cache.Release(pd, addr, page)
	}
	if prov.activeCount() != capN {
		t.Fatalf("active = %d, want %d", prov.activeCount(), capN)
	}

	// Touch entry 1 so entry 2 becomes the LRU victim.
	addr1 := uintptr(1) * page
	h1, ok, err := cache.Acquire(pd, addr1, page)
	if err != nil || !ok {
		t.Fatalf("Acquire hit = (%+v, %v, %v)", h1, ok, err)
	}
	cache.Release(pd, addr1, page)
	if cache.hits != 1 {
		t.Fatalf("hits = %d, want 1", cache.hits)
	}

	// Insert entry 5 -> must evict entry 2, keeping active == capN.
	addr5 := uintptr(5) * page
	if _, ok, err := cache.Acquire(pd, addr5, page); err != nil || !ok {
		t.Fatalf("Acquire[5] = (%v, %v)", ok, err)
	}
	cache.Release(pd, addr5, page)
	if prov.activeCount() != capN {
		t.Fatalf("active after eviction = %d, want %d", prov.activeCount(), capN)
	}
	if cache.evictions != 1 {
		t.Fatalf("evictions = %d, want 1", cache.evictions)
	}

	// Entry 1 must still be a cache hit.
	if _, ok, err := cache.Acquire(pd, addr1, page); err != nil || !ok {
		t.Fatalf("Acquire[1] post-evict = (%v, %v)", ok, err)
	}
	cache.Release(pd, addr1, page)
	if cache.hits != 2 {
		t.Fatalf("hits = %d, want 2 (entry 1 should not have been evicted)", cache.hits)
	}

	// Close must deregister all remaining entries with zero leaks.
	if err := cache.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if prov.activeCount() != 0 {
		t.Fatalf("active after Close = %d, want 0 (MR leak)", prov.activeCount())
	}
	if _, _, err := cache.Acquire(pd, addr1, page); !errors.Is(err, ErrClosed) {
		t.Fatalf("Acquire after Close error = %v, want ErrClosed", err)
	}
}

func TestMRCacheInvalidation(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x1234)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(defaultMRCacheCap, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	addrA := uintptr(10) * page
	addrB := uintptr(11) * page
	addrC := uintptr(20) * page
	for _, addr := range []uintptr{addrA, addrB, addrC} {
		if _, ok, err := cache.Acquire(pd, addr, page); err != nil || !ok {
			t.Fatalf("Acquire(%#x): %v %v", addr, ok, err)
		}
	}

	// Invalidating a pinned entry must fail with ErrProtocol.
	if err := cache.Invalidate(pd, addrA, page); !errors.Is(err, ErrProtocol) {
		t.Fatalf("Invalidate pinned error = %v, want ErrProtocol", err)
	}
	cache.Release(pd, addrA, page)
	cache.Release(pd, addrB, page)
	cache.Release(pd, addrC, page)

	// Range invalidation covering [addrA, addrB+page) removes A and B, keeps C.
	if err := cache.InvalidateRange(pd, addrA, 2*page); err != nil {
		t.Fatalf("InvalidateRange: %v", err)
	}
	if cache.len() != 1 || prov.activeCount() != 1 {
		t.Fatalf("len=%d active=%d, want 1", cache.len(), prov.activeCount())
	}
	if err := cache.Invalidate(pd, addrC, page); err != nil {
		t.Fatalf("Invalidate(C): %v", err)
	}
	if cache.len() != 0 || prov.activeCount() != 0 {
		t.Fatalf("len=%d active=%d, want 0", cache.len(), prov.activeCount())
	}
}

func TestMRCachePinnedAndUnalignedFallback(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x5678)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(2, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := cache.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
		if prov.activeCount() != 0 {
			t.Errorf("active after Close = %d, want 0", prov.activeCount())
		}
	}()

	// Unaligned address and unaligned length must fall back cleanly (ok=false, err=nil).
	if _, ok, err := cache.Acquire(pd, page+64, page); err != nil || ok {
		t.Fatalf("unaligned addr = (%v, %v), want (false, nil)", ok, err)
	}
	if _, ok, err := cache.Acquire(pd, page, page+64); err != nil || ok {
		t.Fatalf("unaligned len = (%v, %v), want (false, nil)", ok, err)
	}

	// Pin both slots at capacity=2; a 3rd entry must fall back to staging slots.
	if _, ok, err := cache.Acquire(pd, 1*page, page); err != nil || !ok {
		t.Fatalf("pin 1: %v %v", ok, err)
	}
	if _, ok, err := cache.Acquire(pd, 2*page, page); err != nil || !ok {
		t.Fatalf("pin 2: %v %v", ok, err)
	}
	if _, ok, err := cache.Acquire(pd, 3*page, page); err != nil || ok {
		t.Fatalf("all-pinned Acquire = (%v, %v), want fallback (false, nil)", ok, err)
	}
	cache.Release(pd, 1*page, page)
	cache.Release(pd, 2*page, page)
	// Now slot is unpinned -> Acquire succeeds via eviction.
	if _, ok, err := cache.Acquire(pd, 3*page, page); err != nil || !ok {
		t.Fatalf("post-release Acquire = (%v, %v), want (true, nil)", ok, err)
	}
	cache.Release(pd, 3*page, page)
}

func TestMRCacheConcurrent(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x9999)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(16, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for g := 0; g < 8; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 200; i++ {
				addr := uintptr((id*7+i)%32+1) * page
				if _, ok, err := cache.Acquire(pd, addr, page); err != nil {
					t.Errorf("Acquire: %v", err)
					return
				} else if ok {
					cache.Release(pd, addr, page)
				}
			}
		}(g)
	}
	wg.Wait()
	if err := cache.Close(); err != nil {
		t.Fatal(err)
	}
	if prov.activeCount() != 0 {
		t.Fatalf("active after concurrent Close = %d, want 0", prov.activeCount())
	}
}

func TestMRCacheCloseRefusesPinnedEntries(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x2222)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(4, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}

	pinnedAddr := uintptr(1) * page
	unpinnedAddr := uintptr(2) * page
	if _, ok, err := cache.Acquire(pd, pinnedAddr, page); err != nil || !ok {
		t.Fatalf("Acquire pinned: %v %v", ok, err)
	}
	if _, ok, err := cache.Acquire(pd, unpinnedAddr, page); err != nil || !ok {
		t.Fatalf("Acquire unpinned: %v %v", ok, err)
	}
	cache.Release(pd, unpinnedAddr, page)

	// Close must deregister the unpinned entry, leave the pinned entry active,
	// and return ErrProtocol.
	if err := cache.Close(); !errors.Is(err, ErrProtocol) {
		t.Fatalf("Close with pinned entry error = %v, want ErrProtocol", err)
	}
	if prov.activeCount() != 1 || cache.len() != 1 {
		t.Fatalf("active=%d len=%d after pinned Close, want 1", prov.activeCount(), cache.len())
	}
	if _, _, err := cache.Acquire(pd, uintptr(3)*page, page); !errors.Is(err, ErrClosed) {
		t.Fatalf("Acquire after Close error = %v, want ErrClosed", err)
	}

	// Releasing the pin and calling Close again drains the remaining entry.
	cache.Release(pd, pinnedAddr, page)
	if err := cache.Close(); err != nil {
		t.Fatalf("second Close after release: %v", err)
	}
	if prov.activeCount() != 0 || cache.len() != 0 {
		t.Fatalf("active=%d len=%d after final Close, want 0", prov.activeCount(), cache.len())
	}
}

func TestMRCacheInvalidateRangeOverflowSafe(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x3333)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(4, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	defer cache.Close()

	lowAddr := uintptr(2) * page
	highAddr := (^uintptr(0) &^ (page - 1)) - page // highest page-aligned addr that fits [highAddr, highAddr+page)
	if _, ok, err := cache.Acquire(pd, lowAddr, page); err != nil || !ok {
		t.Fatalf("Acquire low: %v %v", ok, err)
	}
	cache.Release(pd, lowAddr, page)
	if _, ok, err := cache.Acquire(pd, highAddr, page); err != nil || !ok {
		t.Fatalf("Acquire high: %v %v", ok, err)
	}
	cache.Release(pd, highAddr, page)

	// InvalidateRange with addr+length wrapping past ^uintptr(0) must still
	// remove highAddr and must not touch lowAddr.
	if err := cache.InvalidateRange(pd, highAddr, 4*page); err != nil {
		t.Fatalf("InvalidateRange near max uintptr: %v", err)
	}
	if cache.len() != 1 || prov.activeCount() != 1 {
		t.Fatalf("len=%d active=%d after overflow-safe InvalidateRange, want 1", cache.len(), prov.activeCount())
	}
	// lowAddr must still be cached (cache hit).
	if _, ok, err := cache.Acquire(pd, lowAddr, page); err != nil || !ok {
		t.Fatalf("Acquire low after high invalidate: %v %v", ok, err)
	}
	cache.Release(pd, lowAddr, page)
	if cache.hits != 1 {
		t.Fatalf("hits = %d, want 1 (lowAddr should remain cached)", cache.hits)
	}
}

func TestMRCacheDeregisterErrorRetainsEntry(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x4444)
	)
	prov := newFakeMRProvider()
	var failDereg atomic.Bool
	failDereg.Store(true)
	errDereg := errors.New("injected deregister failure")

	cache, err := newMRCache(2, page, prov.register, func(mr uintptr) error {
		if failDereg.Load() {
			return errDereg
		}
		return prov.deregister(mr)
	})
	if err != nil {
		t.Fatal(err)
	}

	// Fill to capacity=2 and release both.
	for i := uintptr(1); i <= 2; i++ {
		if _, ok, err := cache.Acquire(pd, i*page, page); err != nil || !ok {
			t.Fatalf("Acquire[%d]: %v %v", i, ok, err)
		}
		cache.Release(pd, i*page, page)
	}

	// Eviction fails deregister -> must return error AND retain entry (no leak).
	if _, _, err := cache.Acquire(pd, 3*page, page); !errors.Is(err, errDereg) {
		t.Fatalf("evict error = %v, want %v", err, errDereg)
	}
	if cache.len() != 2 || prov.activeCount() != 2 {
		t.Fatalf("after failed evict: len=%d active=%d, want 2", cache.len(), prov.activeCount())
	}

	// Once deregister recovers, Close cleans up both retained MRs.
	failDereg.Store(false)
	if err := cache.Close(); err != nil {
		t.Fatalf("Close after recovery: %v", err)
	}
	if cache.len() != 0 || prov.activeCount() != 0 {
		t.Fatalf("after recovery Close: len=%d active=%d, want 0", cache.len(), prov.activeCount())
	}
}

func TestMRCacheSyscallsDoNotHoldLock(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x5555)
	)
	prov := newFakeMRProvider()
	var cache *mrCache
	var err error
	cache, err = newMRCache(
		1,
		page,
		func(pd, addr, length uintptr) (mrHandle, error) {
			// Re-entering cache.len() acquires c.mu; would deadlock if c.mu were held.
			_ = cache.len()
			return prov.register(pd, addr, length)
		},
		func(mr uintptr) error {
			_ = cache.len()
			return prov.deregister(mr)
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok, err := cache.Acquire(pd, 1*page, page); err != nil || !ok {
		t.Fatalf("Acquire 1: %v %v", ok, err)
	}
	cache.Release(pd, 1*page, page)
	if _, ok, err := cache.Acquire(pd, 2*page, page); err != nil || !ok {
		t.Fatalf("Acquire 2 (evicts 1): %v %v", ok, err)
	}
	cache.Release(pd, 2*page, page)
	if err := cache.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}

func TestMRCacheNegativeCachesRegisterFailure(t *testing.T) {
	const page = 16 << 10
	const pd = uintptr(0x700)
	regErr := errors.New("provider rejected buffer")
	var regCalls int
	cache, err := newMRCache(4, page,
		func(pd, addr, length uintptr) (mrHandle, error) {
			regCalls++
			return mrHandle{}, regErr
		},
		func(mr uintptr) error { return nil },
	)
	if err != nil {
		t.Fatalf("newMRCache: %v", err)
	}
	defer func() { _ = cache.Close() }()

	addr := uintptr(0x100000)
	if _, ok, err := cache.Acquire(pd, addr, 64<<10); !errors.Is(err, regErr) || ok {
		t.Fatalf("first Acquire = (%v, %v), want (false, %v)", ok, err, regErr)
	}
	if regCalls != 1 {
		t.Fatalf("first Acquire regCalls = %d, want 1", regCalls)
	}

	// Subsequent calls hit the negative cache with 0 register calls and 0 allocs.
	allocs := testing.AllocsPerRun(50, func() {
		if _, ok, err := cache.Acquire(pd, addr, 64<<10); err != nil || ok {
			t.Fatalf("cached Acquire = (%v, %v), want (false, nil)", ok, err)
		}
	})
	if regCalls != 1 {
		t.Fatalf("negative-cached Acquire regCalls = %d, want 1", regCalls)
	}
	if allocs != 0 {
		t.Fatalf("negative-cached Acquire allocs = %.2f, want 0", allocs)
	}

	// Invalidate clears the negative-cache entry so registration is retried.
	if err := cache.Invalidate(pd, addr, 64<<10); err != nil {
		t.Fatalf("Invalidate: %v", err)
	}
	if _, _, err := cache.Acquire(pd, addr, 64<<10); !errors.Is(err, regErr) {
		t.Fatalf("post-Invalidate Acquire err = %v, want %v", err, regErr)
	}
	if regCalls != 2 {
		t.Fatalf("post-Invalidate regCalls = %d, want 2", regCalls)
	}
}

func TestMRCacheLookupZeroAlloc(t *testing.T) {
	const (
		page = 16 << 10
		pd   = uintptr(0x8888)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(4, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cache.Close() }()

	addr := uintptr(0x200000)
	// Lookup on an unregistered buffer must miss without calling register.
	if h, ok := cache.Lookup(pd, addr, 64<<10); ok || h.mr != 0 {
		t.Fatalf("Lookup unregistered = (%+v, %v), want (zero, false)", h, ok)
	}
	if prov.regCnt.Load() != 0 {
		t.Fatalf("Lookup triggered register: regCnt=%d, want 0", prov.regCnt.Load())
	}

	// Pre-register via Acquire + Release.
	want, ok, err := cache.Acquire(pd, addr, 64<<10)
	if err != nil || !ok {
		t.Fatalf("Acquire = (%+v, %v, %v)", want, ok, err)
	}
	cache.Release(pd, addr, 64<<10)

	// Lookup must hit, pin the entry, and allocate 0 bytes.
	allocs := testing.AllocsPerRun(50, func() {
		got, ok := cache.Lookup(pd, addr, 64<<10)
		if !ok || got != want {
			t.Fatalf("Lookup = (%+v, %v), want (%+v, true)", got, ok, want)
		}
		cache.Release(pd, addr, 64<<10)
	})
	if allocs != 0 {
		t.Fatalf("Lookup allocs/op = %.2f, want 0", allocs)
	}
	if prov.regCnt.Load() != 1 {
		t.Fatalf("regCnt = %d, want 1", prov.regCnt.Load())
	}

	// Pin via Lookup and verify Invalidate refuses while pinned.
	if _, ok := cache.Lookup(pd, addr, 64<<10); !ok {
		t.Fatal("Lookup expected hit")
	}
	if err := cache.Invalidate(pd, addr, 64<<10); !errors.Is(err, ErrProtocol) {
		t.Fatalf("Invalidate while Lookup-pinned = %v, want ErrProtocol", err)
	}
	cache.Release(pd, addr, 64<<10)
	if err := cache.Invalidate(pd, addr, 64<<10); err != nil {
		t.Fatalf("Invalidate after Release = %v", err)
	}
	if _, ok := cache.Lookup(pd, addr, 64<<10); ok {
		t.Fatal("Lookup after Invalidate unexpectedly hit")
	}
}
