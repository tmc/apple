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

	// Unaligned start address must fall back cleanly (ok=false, err=nil).
	if _, ok, err := cache.Acquire(pd, page+64, page); err != nil || ok {
		t.Fatalf("unaligned addr = (%v, %v), want (false, nil)", ok, err)
	}
	// Non-page-multiple lengths (e.g. 65540 B = 4 pages + 4 B) must fall back
	// cleanly rather than registering a partial tail page (Apple IOUserRDMA
	// accepts them in ibv_reg_mr but fails sends with IBV_WC_LOC_PROT_ERR).
	for _, oddLen := range []uintptr{4*page + 4, 1000 * 1000 * 4} {
		if _, ok, err := cache.Acquire(pd, 10*page, oddLen); err != nil || ok {
			t.Fatalf("non-page-multiple len %d = (%v, %v), want (false, nil)", oddLen, ok, err)
		}
	}
	// Registering the page-aligned backing slab lets odd-length sub-slices and
	// their 2-wire halves hit via sub-range Lookup.
	const oddLen = 4*page + 4
	const backingLen = 5 * page
	hBacking, ok, err := cache.Acquire(pd, 10*page, backingLen)
	if err != nil || !ok {
		t.Fatalf("page-aligned backing slab = (%v, %v), want (true, nil)", ok, err)
	}
	hSub, okSub := cache.Lookup(pd, 10*page, oddLen)
	hHalf0, ok0 := cache.Lookup(pd, 10*page, oddLen/2)
	hHalf1, ok1 := cache.Lookup(pd, 10*page+oddLen/2, oddLen/2)
	if !okSub || !ok0 || !ok1 || hSub != hBacking || hHalf0 != hBacking || hHalf1 != hBacking {
		t.Fatalf("odd-len sub-range Lookup = (%v,%v,%v), want all true matching %+v",
			okSub, ok0, ok1, hBacking)
	}
	cache.Release(pd, 10*page, oddLen)
	cache.Release(pd, 10*page, oddLen/2)
	cache.Release(pd, 10*page+oddLen/2, oddLen/2)
	cache.Release(pd, 10*page, backingLen)
	if err := cache.Invalidate(pd, 10*page, backingLen); err != nil {
		t.Fatalf("Invalidate backing slab: %v", err)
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

func TestMRCacheSubRangeLookupAndRelease(t *testing.T) {
	const (
		page = 16 << 10
		size = 1 << 20
		pd   = uintptr(0xaaaa)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(4, page, prov.register, prov.deregister)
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

	base := uintptr(0x1000000)
	parent, ok, err := cache.Acquire(pd, base, size)
	if err != nil || !ok {
		t.Fatalf("Acquire parent = (%+v, %v, %v)", parent, ok, err)
	}
	cache.Release(pd, base, size)

	cases := []struct {
		name   string
		offset uintptr
		length uintptr
	}{
		{"2-wire half 0", 0, size / 2},
		{"2-wire half 1", size / 2, size / 2},
		{"4-wire quarter 0", 0, size / 4},
		{"4-wire quarter 1", size / 4, size / 4},
		{"4-wire quarter 2", size / 2, size / 4},
		{"4-wire quarter 3", 3 * size / 4, size / 4},
		{"unaligned head byte", 1, 7},
		{"unaligned middle slice", 123, 65537},
		{"unaligned tail byte", size - 1, 1},
		{"non-page-multiple length", 4096, 100000},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := cache.Lookup(pd, base+tc.offset, tc.length)
			if !ok || got != parent {
				t.Fatalf("Lookup(%#x, %d) = (%+v, %v), want (%+v, true)", base+tc.offset, tc.length, got, ok, parent)
			}
			cache.Release(pd, base+tc.offset, tc.length)
		})
	}
	if prov.regCnt.Load() != 1 {
		t.Fatalf("regCnt = %d, want 1 (sub-range lookups must reuse parent MR)", prov.regCnt.Load())
	}
	if err := cache.Invalidate(pd, base, size); err != nil {
		t.Fatalf("Invalidate after sub-range releases = %v", err)
	}
}

func TestMRCacheSubRangeRejectsPartialAndOutOfBounds(t *testing.T) {
	const (
		page = 16 << 10
		size = 64 << 10
		pd1  = uintptr(0xbbbb)
		pd2  = uintptr(0xcccc)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(4, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cache.Close() }()

	base := uintptr(0x2000000)
	if _, ok, err := cache.Acquire(pd1, base, size); err != nil || !ok {
		t.Fatalf("Acquire parent: %v %v", ok, err)
	}
	cache.Release(pd1, base, size)

	misses := []struct {
		name   string
		pd     uintptr
		addr   uintptr
		length uintptr
	}{
		{"partial left overlap", pd1, base - 4096, 8192},
		{"partial right overlap", pd1, base + size - 4096, 8192},
		{"superset", pd1, base - 4096, size + 8192},
		{"adjacent before", pd1, base - 4096, 4096},
		{"adjacent after", pd1, base + size, 4096},
		{"wrong pd", pd2, base, size / 2},
		{"zero addr", pd1, 0, 4096},
		{"zero length", pd1, base, 0},
		{"uintptr wraparound", pd1, ^uintptr(0) - 15, 32},
	}
	for _, tc := range misses {
		t.Run(tc.name, func(t *testing.T) {
			if h, ok := cache.Lookup(tc.pd, tc.addr, tc.length); ok || h.mr != 0 {
				t.Fatalf("Lookup(%#x, %#x, %d) = (%+v, %v), want (zero, false)", tc.pd, tc.addr, tc.length, h, ok)
			}
		})
	}
	st := cache.stats()
	if st.Hits != 0 {
		t.Fatalf("hits = %d, want 0", st.Hits)
	}
	if st.Fallbacks != uint64(len(misses)) {
		t.Fatalf("fallbacks = %d, want %d", st.Fallbacks, len(misses))
	}
}

func TestMRCacheSubRangeEvictionProtection(t *testing.T) {
	const (
		page = 16 << 10
		size = 1 << 20
		pd   = uintptr(0xdddd)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(1, page, prov.register, prov.deregister)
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

	baseA := uintptr(0x3000000)
	baseB := uintptr(0x4000000)
	if _, ok, err := cache.Acquire(pd, baseA, size); err != nil || !ok {
		t.Fatalf("Acquire A: %v %v", ok, err)
	}
	cache.Release(pd, baseA, size)

	// Pin both halves concurrently (2-wire stripe).
	if _, ok := cache.Lookup(pd, baseA, size/2); !ok {
		t.Fatal("Lookup half 0 missed")
	}
	if _, ok := cache.Lookup(pd, baseA+size/2, size/2); !ok {
		t.Fatal("Lookup half 1 missed")
	}

	// Eviction and Invalidate must both be blocked while sub-ranges are pinned.
	if _, ok, err := cache.Acquire(pd, baseB, size); err != nil || ok {
		t.Fatalf("Acquire B while A pinned = (%v, %v), want (false, nil)", ok, err)
	}
	if err := cache.Invalidate(pd, baseA, size); !errors.Is(err, ErrProtocol) {
		t.Fatalf("Invalidate A while pinned = %v, want ErrProtocol", err)
	}

	// Releasing only half 0 must still protect A until half 1 is released.
	cache.Release(pd, baseA, size/2)
	if _, ok, err := cache.Acquire(pd, baseB, size); err != nil || ok {
		t.Fatalf("Acquire B with half 1 still pinned = (%v, %v), want (false, nil)", ok, err)
	}

	// Releasing half 1 unpins A completely so B can evict A.
	cache.Release(pd, baseA+size/2, size/2)
	if _, ok, err := cache.Acquire(pd, baseB, size); err != nil || !ok {
		t.Fatalf("Acquire B after full release = (%v, %v), want (true, nil)", ok, err)
	}
	cache.Release(pd, baseB, size)
	if st := cache.stats(); st.Evictions != 1 {
		t.Fatalf("evictions = %d, want 1", st.Evictions)
	}
}

func TestMRCacheSubRangeLookupZeroAlloc(t *testing.T) {
	const (
		page = 16 << 10
		size = 1 << 20
		pd   = uintptr(0xeeee)
	)
	prov := newFakeMRProvider()
	cache, err := newMRCache(4, page, prov.register, prov.deregister)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cache.Close() }()

	base := uintptr(0x5000000)
	parent, ok, err := cache.Acquire(pd, base, size)
	if err != nil || !ok {
		t.Fatalf("Acquire parent: %v %v", ok, err)
	}
	cache.Release(pd, base, size)

	checks := []struct {
		name   string
		addr   uintptr
		length uintptr
	}{
		{"exact", base, size},
		{"2-wire half 1", base + size/2, size / 2},
		{"unaligned sub-range", base + 77, 131073},
	}
	for _, tc := range checks {
		t.Run(tc.name, func(t *testing.T) {
			allocs := testing.AllocsPerRun(50, func() {
				got, ok := cache.Lookup(pd, tc.addr, tc.length)
				if !ok || got != parent {
					t.Fatalf("Lookup = (%+v, %v), want (%+v, true)", got, ok, parent)
				}
				cache.Release(pd, tc.addr, tc.length)
			})
			if allocs != 0 {
				t.Fatalf("%s Lookup+Release allocs/op = %.2f, want 0", tc.name, allocs)
			}
		})
	}
}

func TestMRCacheMultiPDRegisterAndRollback(t *testing.T) {
	const (
		page = 16 << 10
		size = 1 << 20
		pd1  = uintptr(0x1001)
		pd2  = uintptr(0x1002)
		pd3  = uintptr(0x1003)
	)
	prov := newFakeMRProvider()
	var failPD atomic.Uintptr
	errInjected := errors.New("injected pd register failure")
	cache, err := newMRCache(8, page,
		func(pd, addr, length uintptr) (mrHandle, error) {
			if pd == failPD.Load() {
				return mrHandle{}, errInjected
			}
			return prov.register(pd, addr, length)
		},
		prov.deregister,
	)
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

	base := uintptr(0x6000000)
	// Duplicate PDs and zero PD must be deduplicated/skipped.
	if err := cache.RegisterOnPDs([]uintptr{pd1, pd2, pd1, 0, pd3}, base, size); err != nil {
		t.Fatalf("RegisterOnPDs: %v", err)
	}
	if prov.regCnt.Load() != 3 || prov.activeCount() != 3 {
		t.Fatalf("regCnt=%d active=%d, want 3", prov.regCnt.Load(), prov.activeCount())
	}

	// Every PD must resolve sub-range lookups to its own MR handle.
	h1, ok1 := cache.Lookup(pd1, base, size/2)
	h2, ok2 := cache.Lookup(pd2, base+size/2, size/2)
	h3, ok3 := cache.Lookup(pd3, base+128, 32768)
	if !ok1 || !ok2 || !ok3 {
		t.Fatalf("multi-PD sub-range Lookup ok=(%v,%v,%v), want all true", ok1, ok2, ok3)
	}
	if h1 == h2 || h2 == h3 || h1 == h3 {
		t.Fatalf("expected distinct MR handles per PD, got %+v %+v %+v", h1, h2, h3)
	}
	cache.Release(pd1, base, size/2)
	cache.Release(pd2, base+size/2, size/2)
	cache.Release(pd3, base+128, 32768)

	if err := cache.UnregisterOnPDs([]uintptr{pd1, pd2, pd2, 0, pd3}, base, size); err != nil {
		t.Fatalf("UnregisterOnPDs: %v", err)
	}
	if prov.activeCount() != 0 || cache.len() != 0 {
		t.Fatalf("after UnregisterOnPDs active=%d len=%d, want 0", prov.activeCount(), cache.len())
	}

	// Failure on pd3 must roll back pd1 and pd2 so no partial registrations remain.
	failPD.Store(pd3)
	base2 := uintptr(0x7000000)
	if err := cache.RegisterOnPDs([]uintptr{pd1, pd2, pd3}, base2, size); !errors.Is(err, errInjected) {
		t.Fatalf("RegisterOnPDs rollback err = %v, want %v", err, errInjected)
	}
	if prov.activeCount() != 0 || cache.len() != 0 {
		t.Fatalf("after rollback active=%d len=%d, want 0", prov.activeCount(), cache.len())
	}
}
