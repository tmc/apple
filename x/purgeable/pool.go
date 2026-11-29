//go:build darwin

package purgeable

import (
	"errors"
	"fmt"
	"sync"
)

var (
	// ErrPoolExhausted is returned by [Pool.Acquire] when all capacity slabs
	// are currently checked out.
	ErrPoolExhausted = errors.New("purgeable: pool exhausted")

	// ErrPoolClosed is returned when operating on a [Pool] after [Pool.Close].
	ErrPoolClosed = errors.New("purgeable: pool is closed")
)

// PoolConfig configures a [Pool] of fixed-size purgeable slabs.
type PoolConfig struct {
	// SlabSize is the size of each slab in bytes. Must be positive.
	SlabSize int
	// Capacity is the maximum number of slabs managed by the pool. Must be positive.
	Capacity int
	// Preallocate allocates all Capacity slabs during [NewPool] and marks them
	// volatile so they are immediately available for acquisition.
	Preallocate bool
	// Options configures each slab allocated by the pool.
	Options Options
}

// PoolStats reports current slab counts and cumulative activity for a [Pool].
type PoolStats struct {
	Total       int    // slabs currently allocated and managed by the pool
	InUse       int    // slabs currently checked out (NonVolatile)
	Idle        int    // slabs currently idle in the pool (Volatile or Empty)
	Acquires    uint64 // total successful Acquire calls
	Hits        uint64 // Acquire calls that re-acquired an intact idle slab
	Purged      uint64 // Acquire calls that detected a kernel-purged idle slab
	Allocations uint64 // total slabs allocated via Alloc
}

// Pool manages a bounded collection of fixed-size purgeable [Slab] allocations.
// Slabs checked out via [Pool.Acquire] are [NonVolatile]; slabs returned via
// [Pool.Release] are marked [Volatile] so the kernel can reclaim their pages
// under memory pressure.
type Pool struct {
	mu          sync.Mutex
	cfg         PoolConfig
	idle        []*Slab
	inUse       map[*Slab]struct{}
	acquires    uint64
	hits        uint64
	purged      uint64
	allocations uint64
	closed      bool
}

// NewPool creates a [Pool] with the given configuration.
func NewPool(cfg PoolConfig) (*Pool, error) {
	if cfg.SlabSize <= 0 {
		return nil, fmt.Errorf("purgeable: pool slab size must be positive, got %d", cfg.SlabSize)
	}
	if cfg.Capacity <= 0 {
		return nil, fmt.Errorf("purgeable: pool capacity must be positive, got %d", cfg.Capacity)
	}
	if err := cfg.Options.validate(); err != nil {
		return nil, err
	}

	p := &Pool{
		cfg:   cfg,
		idle:  make([]*Slab, 0, cfg.Capacity),
		inUse: make(map[*Slab]struct{}, cfg.Capacity),
	}

	if cfg.Preallocate {
		for range cfg.Capacity {
			slab, err := Alloc(cfg.SlabSize, cfg.Options)
			if err != nil {
				_ = p.Close()
				return nil, err
			}
			if err := slab.MarkVolatile(cfg.Options.Behavior); err != nil {
				_ = slab.Close()
				_ = p.Close()
				return nil, err
			}
			p.idle = append(p.idle, slab)
			p.allocations++
		}
	}

	return p, nil
}

// Acquire returns a [NonVolatile] slab from the pool.
//
// If an idle slab is available, Acquire transitions it from [Volatile] to
// [NonVolatile] via [Slab.MarkNonVolatile]. When purged is true, the kernel
// discarded the slab's pages while it was idle and the caller must repopulate
// its contents. If no idle slab is available and fewer than Capacity slabs have
// been allocated, Acquire allocates a new slab (with purged == false).
func (p *Pool) Acquire() (slab *Slab, purged bool, err error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, false, ErrPoolClosed
	}

	if n := len(p.idle); n > 0 {
		slab = p.idle[n-1]
		p.idle[n-1] = nil
		p.idle = p.idle[:n-1]

		purged, err = slab.MarkNonVolatile()
		if err != nil {
			p.idle = append(p.idle, slab)
			return nil, false, err
		}
		p.inUse[slab] = struct{}{}
		p.acquires++
		if purged {
			p.purged++
		} else {
			p.hits++
		}
		return slab, purged, nil
	}

	if len(p.inUse) >= p.cfg.Capacity {
		return nil, false, ErrPoolExhausted
	}

	slab, err = Alloc(p.cfg.SlabSize, p.cfg.Options)
	if err != nil {
		return nil, false, err
	}
	p.inUse[slab] = struct{}{}
	p.allocations++
	p.acquires++
	return slab, false, nil
}

// Release marks slab [Volatile] with the given eviction behavior and returns it
// to the pool's idle list.
func (p *Pool) Release(slab *Slab, behavior Behavior) error {
	if slab == nil {
		return fmt.Errorf("purgeable: release nil slab")
	}

	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrPoolClosed
	}
	if _, ok := p.inUse[slab]; !ok {
		return fmt.Errorf("purgeable: slab does not belong to pool or is not in use")
	}
	if err := slab.MarkVolatile(behavior); err != nil {
		return err
	}
	delete(p.inUse, slab)
	p.idle = append(p.idle, slab)
	return nil
}

// MarkAllEmpty transitions every currently idle slab in the pool to [Empty],
// immediately discarding their physical pages while retaining their virtual
// address reservations. Subsequent [Pool.Acquire] calls on those slabs will
// report purged == true.
func (p *Pool) MarkAllEmpty() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return ErrPoolClosed
	}
	var firstErr error
	for _, slab := range p.idle {
		if err := slab.MarkEmpty(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// Stats returns a snapshot of the pool's current slab counts and cumulative
// counters.
func (p *Pool) Stats() PoolStats {
	p.mu.Lock()
	defer p.mu.Unlock()
	return PoolStats{
		Total:       len(p.idle) + len(p.inUse),
		InUse:       len(p.inUse),
		Idle:        len(p.idle),
		Acquires:    p.acquires,
		Hits:        p.hits,
		Purged:      p.purged,
		Allocations: p.allocations,
	}
}

// Close deallocates all slabs managed by the pool. Calling Close more than once
// is a no-op and returns nil.
func (p *Pool) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil
	}
	p.closed = true

	var firstErr error
	for _, slab := range p.idle {
		if err := slab.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	p.idle = nil

	for slab := range p.inUse {
		if err := slab.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	p.inUse = nil
	return firstErr
}
