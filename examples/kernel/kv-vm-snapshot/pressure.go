//go:build darwin

package main

import (
	"fmt"
	"sort"
	"sync"

	"github.com/tmc/apple/x/mempressure"
)

// SlabEntry tracks a KV-cache slab managed by SlabPool.
type SlabEntry struct {
	ID      string
	Slab    *Slab
	Seed    uint64
	Refs    int
	lastSeq uint64
	Evicted bool
}

// PoolStats is a snapshot of SlabPool occupancy.
type PoolStats struct {
	ActiveCount  int
	CachedCount  int
	EvictedCount int
	ActiveBytes  uint64
	CachedBytes  uint64
}

// SlabPool manages KV-cache slabs with reference counting and LRU eviction.
// Slabs with Refs > 0 represent active decoding branches and are never evicted.
// Slabs with Refs == 0 are cached prefix slabs eligible for eviction when
// Evict is invoked by a mempressure.Controller.
type SlabPool struct {
	mu          sync.Mutex
	entries     map[string]*SlabEntry
	seq         uint64
	lastEvicted []string
}

// NewSlabPool creates an empty KV-cache slab pool.
func NewSlabPool() *SlabPool {
	return &SlabPool{
		entries: make(map[string]*SlabEntry),
	}
}

// Register adds a slab to the pool. If pinned is true, its refcount starts at 1.
func (p *SlabPool) Register(id string, slab *Slab, seed uint64, pinned bool) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if _, exists := p.entries[id]; exists {
		return fmt.Errorf("slab pool: duplicate id %q", id)
	}
	p.seq++
	refs := 0
	if pinned {
		refs = 1
	}
	p.entries[id] = &SlabEntry{
		ID:      id,
		Slab:    slab,
		Seed:    seed,
		Refs:    refs,
		lastSeq: p.seq,
	}
	return nil
}

// Pin increments the refcount of id and marks it most-recently-used.
func (p *SlabPool) Pin(id string) (*Slab, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.entries[id]
	if !ok || e.Evicted {
		return nil, false
	}
	e.Refs++
	p.seq++
	e.lastSeq = p.seq
	return e.Slab, true
}

// Unpin decrements the refcount of id and marks it most-recently-used.
func (p *SlabPool) Unpin(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	e, ok := p.entries[id]
	if !ok || e.Evicted || e.Refs == 0 {
		return
	}
	e.Refs--
	p.seq++
	e.lastSeq = p.seq
}

// Touch updates the LRU position of id without changing its refcount.
func (p *SlabPool) Touch(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if e, ok := p.entries[id]; ok && !e.Evicted {
		p.seq++
		e.lastSeq = p.seq
	}
}

// Evict sheds unpinned slabs in LRU order according to level and returns the
// number of bytes unmapped. Pinned slabs (Refs > 0) are never evicted:
//   - Warn: evict oldest 50% of unpinned slabs (at least 1 if any exist).
//   - Critical: evict all unpinned slabs.
//   - Normal: evict nothing.
func (p *SlabPool) Evict(level mempressure.Level) uint64 {
	p.mu.Lock()
	var unpinned []*SlabEntry
	for _, e := range p.entries {
		if !e.Evicted && e.Refs == 0 {
			unpinned = append(unpinned, e)
		}
	}
	sort.Slice(unpinned, func(i, j int) bool {
		return unpinned[i].lastSeq < unpinned[j].lastSeq
	})

	var evictCount int
	switch level {
	case mempressure.Critical:
		evictCount = len(unpinned)
	case mempressure.Warn:
		if len(unpinned) > 0 {
			evictCount = len(unpinned) / 2
			if evictCount == 0 {
				evictCount = 1
			}
		}
	}

	var toClose []*Slab
	evictedIDs := make([]string, 0, evictCount)
	var freed uint64
	for i := 0; i < evictCount; i++ {
		e := unpinned[i]
		e.Evicted = true
		evictedIDs = append(evictedIDs, e.ID)
		freed += uint64(e.Slab.Size())
		toClose = append(toClose, e.Slab)
	}
	p.lastEvicted = evictedIDs
	p.mu.Unlock()

	for _, s := range toClose {
		_ = s.Close()
	}
	return freed
}

// LastEvicted returns the slab IDs evicted by the most recent Evict call.
func (p *SlabPool) LastEvicted() []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]string, len(p.lastEvicted))
	copy(out, p.lastEvicted)
	return out
}

// VerifyActive verifies the prefix integrity of every pinned (active) slab.
func (p *SlabPool) VerifyActive() error {
	p.mu.Lock()
	var active []*SlabEntry
	for _, e := range p.entries {
		if !e.Evicted && e.Refs > 0 {
			active = append(active, e)
		}
	}
	p.mu.Unlock()

	for _, e := range active {
		if err := e.Slab.VerifyPrefix(e.Seed); err != nil {
			return fmt.Errorf("active slab %q corrupted: %w", e.ID, err)
		}
	}
	return nil
}

// Stats returns a point-in-time summary of the pool.
func (p *SlabPool) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	var st PoolStats
	for _, e := range p.entries {
		if e.Evicted {
			st.EvictedCount++
			continue
		}
		if e.Refs > 0 {
			st.ActiveCount++
			st.ActiveBytes += uint64(e.Slab.Size())
		} else {
			st.CachedCount++
			st.CachedBytes += uint64(e.Slab.Size())
		}
	}
	return st
}

// CloseAll unmaps all remaining slabs in the pool.
func (p *SlabPool) CloseAll() {
	p.mu.Lock()
	var slabs []*Slab
	for _, e := range p.entries {
		if !e.Evicted {
			e.Evicted = true
			slabs = append(slabs, e.Slab)
		}
	}
	p.mu.Unlock()

	for _, s := range slabs {
		_ = s.Close()
	}
}
