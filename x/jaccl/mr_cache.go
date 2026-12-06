package jaccl

import (
	"container/list"
	"errors"
	"fmt"
	"os"
	"sync"
)

// defaultMRCacheCap stays well below the Apple Thunderbolt RDMA provider's
// ~100 MR limit per protection domain, leaving headroom for persistent per-link
// staging MRs.
const (
	defaultMRCacheCap   = 64
	maxMRCacheCap       = 96
	maxMRCacheFailedCap = 256
)

// mrCacheKey identifies one registered memory region on a protection domain.
type mrCacheKey struct {
	pd         uintptr
	baseAddr   uintptr
	alignedLen uintptr
}

// mrHandle is the provider-agnostic representation of a registered MR.
type mrHandle struct {
	mr   uintptr
	lkey uint32
}

type mrRegisterFunc func(pd, addr, length uintptr) (mrHandle, error)
type mrDeregisterFunc func(mr uintptr) error

type mrCacheEntry struct {
	key      mrCacheKey
	handle   mrHandle
	pins     int
	evicting bool
	elem     *list.Element
}

// mrCache is a bounded LRU cache of registered RDMA memory regions keyed by
// (pd, baseAddr, alignedLen). Buffers whose start address or length is not
// page-aligned, zero-length buffers, or requests when all cached entries are
// pinned automatically fall back to the 512 KiB staging slots (Acquire returns
// ok=false, err=nil). Sub-ranges of any length inside a registered page-aligned
// parent MR still hit via Lookup.
type mrCache struct {
	mu           sync.Mutex
	cap          int
	pageSize     uintptr
	register     mrRegisterFunc
	deregister   mrDeregisterFunc
	entries      map[mrCacheKey]*mrCacheEntry
	failed       map[mrCacheKey]struct{} // bounded negative cache for unregisterable buffers
	lru          *list.List              // front = most recently used, back = least recently used
	inFlightRegs int
	closed       bool

	hits      uint64
	misses    uint64
	evictions uint64
	fallbacks uint64
}

func newMRCache(capacity int, pageSize uintptr, register mrRegisterFunc, deregister mrDeregisterFunc) (*mrCache, error) {
	if capacity <= 0 {
		capacity = defaultMRCacheCap
	}
	if capacity > maxMRCacheCap {
		return nil, fmt.Errorf("mr cache capacity %d exceeds provider safe cap %d: %w", capacity, maxMRCacheCap, ErrInvalidConfig)
	}
	if pageSize == 0 {
		pageSize = uintptr(os.Getpagesize())
	}
	if pageSize&(pageSize-1) != 0 {
		return nil, fmt.Errorf("mr cache page size %d is not a power of two: %w", pageSize, ErrInvalidConfig)
	}
	if register == nil || deregister == nil {
		return nil, fmt.Errorf("mr cache requires register and deregister hooks: %w", ErrInvalidConfig)
	}
	return &mrCache{
		cap:        capacity,
		pageSize:   pageSize,
		register:   register,
		deregister: deregister,
		entries:    make(map[mrCacheKey]*mrCacheEntry, capacity),
		failed:     make(map[mrCacheKey]struct{}, 16),
		lru:        list.New(),
	}, nil
}

// isAligned reports whether addr and length are both page-aligned,
// [addr, addr+length) is non-empty without uintptr wraparound, and the region
// is eligible for direct MR registration rather than staging fallback.
// Apple's IOUserRDMA provider accepts non-page-multiple lengths in ibv_reg_mr
// without error (4,000,000 B passed), yet fails sends with IBV_WC_LOC_PROT_ERR
// (status 4) and logs IOConnectUnmapMemory kr=0xe00002bc on some odd lengths
// (observed at 65,540 B = 4 pages + 4 B). Conservatively requiring a
// page-aligned length avoids runtime protection faults; callers with odd
// logical payloads can register the page-aligned backing slab and pass any
// sub-slice to collectives for zero-copy sub-range Lookup.
func (c *mrCache) isAligned(addr, length uintptr) bool {
	if addr == 0 || length == 0 || addr+length < addr {
		return false
	}
	mask := c.pageSize - 1
	return addr&mask == 0 && length&mask == 0
}

// rangesOverlap reports whether half-open intervals [aStart, aStart+aLen) and
// [bStart, bStart+bLen) overlap without uintptr wraparound.
func rangesOverlap(aStart, aLen, bStart, bLen uintptr) bool {
	if aLen == 0 || bLen == 0 {
		return false
	}
	if aStart < bStart {
		return bStart-aStart < aLen
	}
	return aStart-bStart < bLen
}

// findContainingLocked scans the bounded LRU list (<= maxMRCacheCap entries)
// for an entry on pd whose registered range [baseAddr, baseAddr+alignedLen)
// contains [addr, addr+length). When requirePinned is false, evicting entries
// are skipped; when requirePinned is true, only entries with pins > 0 match.
func (c *mrCache) findContainingLocked(pd, addr, length uintptr, requirePinned bool) *mrCacheEntry {
	if addr == 0 || length == 0 || addr+length < addr {
		return nil
	}
	end := addr + length
	for elem := c.lru.Front(); elem != nil; elem = elem.Next() {
		entry := elem.Value.(*mrCacheEntry)
		if entry.key.pd != pd {
			continue
		}
		if requirePinned {
			if entry.pins == 0 {
				continue
			}
		} else if entry.evicting {
			continue
		}
		if addr >= entry.key.baseAddr && end <= entry.key.baseAddr+entry.key.alignedLen {
			return entry
		}
	}
	return nil
}

// Lookup returns a pinned MR handle for (pd, addr, length) if it is already
// registered in the cache, either as an exact key or as a sub-range contained
// within a registered parent MR on pd. Sub-ranges do not need to be
// page-aligned because RDMA ibv_sge accepts any byte range inside a registered
// MR using the parent MR's lkey. Lookup performs no provider syscalls and never
// allocates, making it safe on latency-sensitive UC hot paths where asymmetric
// ibv_reg_mr syscalls could cause un-armed receive drops. Every call that
// returns ok=true must be balanced by a matching Release call.
func (c *mrCache) Lookup(pd, addr, length uintptr) (mrHandle, bool) {
	if c == nil || pd == 0 {
		return mrHandle{}, false
	}
	c.mu.Lock()
	if c.closed || addr == 0 || length == 0 || addr+length < addr {
		c.fallbacks++
		c.mu.Unlock()
		return mrHandle{}, false
	}
	key := mrCacheKey{pd: pd, baseAddr: addr, alignedLen: length}
	entry, ok := c.entries[key]
	if !ok || entry.evicting {
		entry = c.findContainingLocked(pd, addr, length, false)
	}
	if entry == nil {
		c.fallbacks++
		c.mu.Unlock()
		return mrHandle{}, false
	}
	entry.pins++
	c.lru.MoveToFront(entry.elem)
	c.hits++
	handle := entry.handle
	c.mu.Unlock()
	return handle, true
}

// Acquire returns a pinned MR handle for (pd, addr, length).
//
// If the buffer is unaligned or all cached entries are currently pinned at
// capacity, Acquire returns (mrHandle{}, false, nil) so the caller falls back
// cleanly to the 512 KiB staging slots. Every call that returns ok=true must
// be balanced by a matching Release call.
//
// Provider register/deregister syscalls run without holding c.mu.
func (c *mrCache) Acquire(pd, addr, length uintptr) (mrHandle, bool, error) {
	if c == nil || pd == 0 {
		return mrHandle{}, false, nil
	}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return mrHandle{}, false, ErrClosed
	}
	if !c.isAligned(addr, length) {
		c.fallbacks++
		c.mu.Unlock()
		return mrHandle{}, false, nil
	}
	key := mrCacheKey{pd: pd, baseAddr: addr, alignedLen: length}
	if _, bad := c.failed[key]; bad {
		c.fallbacks++
		c.mu.Unlock()
		return mrHandle{}, false, nil
	}
	for {
		if c.closed {
			c.mu.Unlock()
			return mrHandle{}, false, ErrClosed
		}
		if entry, ok := c.entries[key]; ok {
			if entry.evicting {
				c.fallbacks++
				c.mu.Unlock()
				return mrHandle{}, false, nil
			}
			entry.pins++
			c.lru.MoveToFront(entry.elem)
			c.hits++
			handle := entry.handle
			c.mu.Unlock()
			return handle, true, nil
		}
		if len(c.entries)+c.inFlightRegs < c.cap {
			c.inFlightRegs++
			c.mu.Unlock()
			break
		}
		victim := c.pickEvictVictimLocked()
		if victim == nil {
			// All entries are currently pinned or evicting; fall back to staging slots.
			c.fallbacks++
			c.mu.Unlock()
			return mrHandle{}, false, nil
		}
		victim.evicting = true
		c.mu.Unlock()

		err := c.deregister(victim.handle.mr)

		c.mu.Lock()
		if err != nil {
			// Retain entry so the provider MR handle is never leaked and still
			// counts against capacity.
			victim.evicting = false
			c.mu.Unlock()
			return mrHandle{}, false, err
		}
		if c.entries[victim.key] == victim {
			delete(c.entries, victim.key)
		}
		c.lru.Remove(victim.elem)
		c.evictions++
	}

	handle, err := c.register(pd, addr, length)

	c.mu.Lock()
	c.inFlightRegs--
	if err != nil {
		if len(c.failed) >= maxMRCacheFailedCap {
			clear(c.failed)
		}
		c.failed[key] = struct{}{}
		c.fallbacks++
		c.mu.Unlock()
		return mrHandle{}, false, err
	}
	if c.closed {
		c.mu.Unlock()
		_ = c.deregister(handle.mr)
		return mrHandle{}, false, ErrClosed
	}
	if existing, ok := c.entries[key]; ok {
		if existing.evicting {
			c.fallbacks++
			c.mu.Unlock()
			_ = c.deregister(handle.mr)
			return mrHandle{}, false, nil
		}
		existing.pins++
		c.lru.MoveToFront(existing.elem)
		c.hits++
		existingHandle := existing.handle
		c.mu.Unlock()
		_ = c.deregister(handle.mr)
		return existingHandle, true, nil
	}
	entry := &mrCacheEntry{key: key, handle: handle, pins: 1}
	entry.elem = c.lru.PushFront(entry)
	c.entries[key] = entry
	c.misses++
	c.mu.Unlock()
	return handle, true, nil
}

// Release decrements the pin count for (pd, addr, length), making the entry
// eligible for LRU eviction once its pin count reaches zero. If (pd, addr, length)
// is not an exact key, Release falls back to unpinning a pinned containing
// parent entry on pd.
func (c *mrCache) Release(pd, addr, length uintptr) {
	if c == nil || pd == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	key := mrCacheKey{pd: pd, baseAddr: addr, alignedLen: length}
	if entry, ok := c.entries[key]; ok && entry.pins > 0 {
		entry.pins--
		return
	}
	if entry := c.findContainingLocked(pd, addr, length, true); entry != nil {
		entry.pins--
	}
}

// RegisterOnPDs pre-registers [addr, addr+length) on every unique non-zero
// protection domain in pds and releases the temporary pin so the entries remain
// cached for Lookup. If registration fails on a later PD, any PDs registered
// earlier in the call are invalidated before returning the error.
func (c *mrCache) RegisterOnPDs(pds []uintptr, addr, length uintptr) error {
	if c == nil || len(pds) == 0 {
		return nil
	}
	registered := make([]uintptr, 0, len(pds))
	for i, pd := range pds {
		if pd == 0 || containsPD(pds[:i], pd) {
			continue
		}
		_, ok, err := c.Acquire(pd, addr, length)
		if err != nil {
			errs := []error{err}
			for _, prevPD := range registered {
				if invErr := c.Invalidate(prevPD, addr, length); invErr != nil {
					errs = append(errs, invErr)
				}
			}
			return errors.Join(errs...)
		}
		if ok {
			c.Release(pd, addr, length)
			registered = append(registered, pd)
		}
	}
	return nil
}

// UnregisterOnPDs invalidates [addr, addr+length) on every unique non-zero
// protection domain in pds.
func (c *mrCache) UnregisterOnPDs(pds []uintptr, addr, length uintptr) error {
	if c == nil || len(pds) == 0 {
		return nil
	}
	var errs []error
	for i, pd := range pds {
		if pd == 0 || containsPD(pds[:i], pd) {
			continue
		}
		if err := c.Invalidate(pd, addr, length); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

func containsPD(pds []uintptr, pd uintptr) bool {
	for _, existing := range pds {
		if existing == pd {
			return true
		}
	}
	return false
}

// Invalidate removes and deregisters the exact cached MR for (pd, addr, length).
// If the entry is currently pinned, it returns ErrProtocol.
func (c *mrCache) Invalidate(pd, addr, length uintptr) error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	key := mrCacheKey{pd: pd, baseAddr: addr, alignedLen: length}
	delete(c.failed, key)
	entry, ok := c.entries[key]
	if !ok || entry.evicting {
		c.mu.Unlock()
		return nil
	}
	if entry.pins > 0 {
		pins := entry.pins
		c.mu.Unlock()
		return fmt.Errorf("invalidate pinned mr addr=%#x len=%d (pins=%d): %w", addr, length, pins, ErrProtocol)
	}
	entry.evicting = true
	c.mu.Unlock()

	err := c.deregister(entry.handle.mr)

	c.mu.Lock()
	if err != nil {
		entry.evicting = false
		c.mu.Unlock()
		return err
	}
	delete(c.entries, entry.key)
	c.lru.Remove(entry.elem)
	c.mu.Unlock()
	return nil
}

// InvalidateRange removes and deregisters every unpinned cached MR on pd whose
// address range overlaps [addr, addr+length). Callers invoke this hook when an
// MLX/Metal buffer is freed or unmapped.
func (c *mrCache) InvalidateRange(pd, addr, length uintptr) error {
	if c == nil || length == 0 {
		return nil
	}
	c.mu.Lock()
	for fkey := range c.failed {
		if fkey.pd == pd && rangesOverlap(fkey.baseAddr, fkey.alignedLen, addr, length) {
			delete(c.failed, fkey)
		}
	}
	var errs []error
	var victims []*mrCacheEntry
	for _, entry := range c.entries {
		if entry.key.pd != pd || entry.evicting {
			continue
		}
		if !rangesOverlap(entry.key.baseAddr, entry.key.alignedLen, addr, length) {
			continue
		}
		if entry.pins > 0 {
			errs = append(errs, fmt.Errorf("invalidate pinned mr addr=%#x len=%d: %w", entry.key.baseAddr, entry.key.alignedLen, ErrProtocol))
			continue
		}
		entry.evicting = true
		victims = append(victims, entry)
	}
	c.mu.Unlock()

	errs = append(errs, c.deregisterVictims(victims)...)
	return errors.Join(errs...)
}

// Close prevents future registrations and deregisters every unpinned cached MR.
// If any cached entry is still pinned, Close leaves it registered and returns
// ErrProtocol so an in-flight RDMA operation is never invalidated under the NIC.
// Calling Close again after releasing pins drains any remaining entries.
func (c *mrCache) Close() error {
	if c == nil {
		return nil
	}
	c.mu.Lock()
	c.closed = true
	clear(c.failed)
	var errs []error
	var victims []*mrCacheEntry
	for elem := c.lru.Back(); elem != nil; elem = elem.Prev() {
		entry := elem.Value.(*mrCacheEntry)
		if entry.evicting {
			continue
		}
		if entry.pins > 0 {
			errs = append(errs, fmt.Errorf("close mr cache with pinned mr addr=%#x len=%d (pins=%d): %w",
				entry.key.baseAddr, entry.key.alignedLen, entry.pins, ErrProtocol))
			continue
		}
		entry.evicting = true
		victims = append(victims, entry)
	}
	c.mu.Unlock()

	errs = append(errs, c.deregisterVictims(victims)...)
	return errors.Join(errs...)
}

func (c *mrCache) deregisterVictims(victims []*mrCacheEntry) []error {
	if len(victims) == 0 {
		return nil
	}
	deregErrs := make([]error, len(victims))
	for i, entry := range victims {
		deregErrs[i] = c.deregister(entry.handle.mr)
	}
	c.mu.Lock()
	var errs []error
	for i, entry := range victims {
		if deregErrs[i] != nil {
			entry.evicting = false
			errs = append(errs, deregErrs[i])
			continue
		}
		delete(c.entries, entry.key)
		c.lru.Remove(entry.elem)
	}
	c.mu.Unlock()
	return errs
}

func (c *mrCache) len() int {
	if c == nil {
		return 0
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.entries)
}

func (c *mrCache) pickEvictVictimLocked() *mrCacheEntry {
	for elem := c.lru.Back(); elem != nil; elem = elem.Prev() {
		entry := elem.Value.(*mrCacheEntry)
		if entry.pins > 0 || entry.evicting {
			continue
		}
		return entry
	}
	return nil
}

// mrCacheStats is a snapshot of MR cache counters.
type mrCacheStats struct {
	Hits      uint64
	Misses    uint64
	Evictions uint64
	Fallbacks uint64
}

// stats returns a snapshot of the cache counters.
func (c *mrCache) stats() mrCacheStats {
	if c == nil {
		return mrCacheStats{}
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return mrCacheStats{Hits: c.hits, Misses: c.misses, Evictions: c.evictions, Fallbacks: c.fallbacks}
}
