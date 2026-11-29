//go:build darwin

package metalheap

import (
	"errors"
	"fmt"
	"sync"

	"github.com/tmc/apple/metal"
)

// ResidencyConfig configures a [Residency] set backed by a
// [metal.MTLResidencySet].
type ResidencyConfig struct {
	// Label is an optional debug label attached to the residency set.
	Label string

	// InitialCapacity hints the initial allocation capacity so Metal avoids
	// resizing the internal table when staging allocations. Zero uses Metal's
	// default starting capacity.
	InitialCapacity uint
}

// Residency manages bulk [metal.MTLResidencySet] staging and commits for heaps
// and buffers.
type Residency struct {
	mu        sync.Mutex
	set       metal.MTLResidencySet
	requested bool
	closed    bool
}

// NewResidency creates a new [metal.MTLResidencySet] on dev.
func NewResidency(dev metal.MTLDevice, cfg ResidencyConfig) (*Residency, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, fmt.Errorf("new residency set: %w", ErrUnsupported)
	}

	desc := metal.NewMTLResidencySetDescriptor()
	if desc.GetID() == 0 {
		return nil, errors.New("metalheap: allocate residency set descriptor failed")
	}
	defer desc.Release()

	if cfg.Label != "" {
		desc.SetLabel(cfg.Label)
	}
	if cfg.InitialCapacity > 0 {
		desc.SetInitialCapacity(cfg.InitialCapacity)
	}

	rs, err := dev.NewResidencySetWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("new residency set: %w", err)
	}
	if rs == nil || rs.GetID() == 0 {
		return nil, fmt.Errorf("new residency set: %w", ErrUnsupported)
	}

	return &Residency{set: rs}, nil
}

// Add stages one or more Metal allocations (heaps, buffers, or textures) to
// join the residency set. Call [Residency.Commit] to apply staged changes.
func (r *Residency) Add(allocs ...metal.MTLAllocation) error {
	if r == nil {
		return ErrClosed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	for _, a := range allocs {
		if a == nil || a.GetID() == 0 {
			continue
		}
		r.set.AddAllocation(a)
	}
	return nil
}

// AddHeap stages h's underlying [metal.MTLHeap] to join the residency set.
// Call [Residency.Commit] to apply staged changes.
func (r *Residency) AddHeap(h *Heap) error {
	if h == nil {
		return ErrClosed
	}
	mh := h.MTLHeap()
	if mh == nil || mh.GetID() == 0 {
		return ErrClosed
	}
	return r.Add(mh)
}

// AddBuffer stages b's underlying [metal.MTLBuffer] to join the residency set.
// Call [Residency.Commit] to apply staged changes.
func (r *Residency) AddBuffer(b *Buffer) error {
	if b == nil {
		return ErrInvalidBuffer
	}
	mb := b.MTLBuffer()
	if mb == nil || mb.GetID() == 0 {
		return ErrInvalidBuffer
	}
	return r.Add(mb)
}

// Remove stages one or more allocations to leave the residency set. Call
// [Residency.Commit] to apply staged changes.
func (r *Residency) Remove(allocs ...metal.MTLAllocation) error {
	if r == nil {
		return ErrClosed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	for _, a := range allocs {
		if a == nil || a.GetID() == 0 {
			continue
		}
		r.set.RemoveAllocation(a)
	}
	return nil
}

// RemoveAll stages all allocations for removal from the residency set. Call
// [Residency.Commit] to apply staged changes.
func (r *Residency) RemoveAll() error {
	if r == nil {
		return ErrClosed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	r.set.RemoveAllAllocations()
	return nil
}

// Commit applies all staged additions and removals to the residency set.
func (r *Residency) Commit() error {
	if r == nil {
		return ErrClosed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	r.set.Commit()
	return nil
}

// RequestResidency asks Metal to make the committed allocations resident.
func (r *Residency) RequestResidency() error {
	if r == nil {
		return ErrClosed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	r.set.RequestResidency()
	r.requested = true
	return nil
}

// EndResidency informs Metal that the residency set's allocations no longer
// need to remain resident.
func (r *Residency) EndResidency() error {
	if r == nil {
		return ErrClosed
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return ErrClosed
	}
	if r.requested {
		r.set.EndResidency()
		r.requested = false
	}
	return nil
}

// Contains reports whether alloc is currently in the committed residency set.
func (r *Residency) Contains(alloc metal.MTLAllocation) bool {
	if r == nil || alloc == nil || alloc.GetID() == 0 {
		return false
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return false
	}
	return r.set.ContainsAllocation(alloc)
}

// AllocationCount returns the number of committed allocations in the set.
func (r *Residency) AllocationCount() uint {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return 0
	}
	return r.set.AllocationCount()
}

// AllocatedSize returns the total resident memory in bytes reported by Metal
// for the committed residency set.
func (r *Residency) AllocatedSize() uint64 {
	if r == nil {
		return 0
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return 0
	}
	return r.set.AllocatedSize()
}

// MTLResidencySet returns the underlying [metal.MTLResidencySet], or nil if r
// is nil or closed.
func (r *Residency) MTLResidencySet() metal.MTLResidencySet {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	return r.set
}

// Close ends residency if active and releases the underlying
// [metal.MTLResidencySet]. Close is idempotent.
func (r *Residency) Close() error {
	if r == nil {
		return nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.closed {
		return nil
	}
	r.closed = true
	if r.set != nil {
		if r.requested {
			r.set.EndResidency()
			r.requested = false
		}
		releaseObject(r.set)
		r.set = nil
	}
	return nil
}
