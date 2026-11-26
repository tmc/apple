//go:build darwin

package metal4

import (
	"errors"
	"fmt"
	"time"

	"github.com/tmc/apple/metal"
)

const (
	// DefaultRingDepth is the default number of command allocator slots in a ring
	// (triple-buffered pipelining).
	DefaultRingDepth = 3

	// DefaultTimeout is the default GPU synchronization timeout used when a caller
	// passes a non-positive timeout to Wait, Acquire, CommitAndWait, or Drain.
	DefaultTimeout = 5 * time.Second
)

var (
	// ErrUnsupported is returned when a device does not support Metal 4.
	ErrUnsupported = errors.New("metal4: device does not support Metal 4")

	// ErrClosed is returned when an operation is attempted on a closed CommandContext or AllocatorPool.
	ErrClosed = errors.New("metal4: closed")

	// ErrTimeout is returned when waiting on a Metal shared event exceeds the timeout.
	ErrTimeout = errors.New("metal4: timed out waiting for GPU completion")
)

// Slot pairs a reusable MTL4CommandAllocator with its MTL4CommandBuffer.
type Slot struct {
	Index         int
	Allocator     metal.MTL4CommandAllocator
	CommandBuffer metal.MTL4CommandBuffer

	lastSignal uint64
}

// Begin resets the slot's command allocator and begins recording into its
// command buffer.
func (s *Slot) Begin() {
	s.Allocator.Reset()
	s.CommandBuffer.BeginCommandBufferWithAllocator(s.Allocator)
}

// End finishes recording into the slot's command buffer.
func (s *Slot) End() {
	s.CommandBuffer.EndCommandBuffer()
}

// AllocatedSize reports the current backing memory size in bytes of the slot's allocator.
func (s *Slot) AllocatedSize() uint64 {
	if s == nil || s.Allocator == nil || s.Allocator.GetID() == 0 {
		return 0
	}
	return s.Allocator.AllocatedSize()
}

// AllocatorPool manages a fixed-size ring of reusable MTL4CommandAllocator and
// MTL4CommandBuffer pairs synchronized by a single MTLSharedEvent.
//
// An AllocatorPool is not safe for concurrent use by multiple goroutines.
type AllocatorPool struct {
	slots    []Slot
	event    metal.MTLSharedEvent
	eventVal uint64
	cursor   int
	closed   bool
}

// NewAllocatorPool creates a ring of depth reusable command allocators and
// command buffers on dev. If depth is 0, [DefaultRingDepth] is used.
func NewAllocatorPool(dev metal.MTLDevice, depth int, label string) (*AllocatorPool, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metal4: nil device")
	}
	if !dev.SupportsFamily(metal.MTLGPUFamilyMetal4) {
		return nil, fmt.Errorf("%w (%s)", ErrUnsupported, dev.Name())
	}
	if depth == 0 {
		depth = DefaultRingDepth
	}
	if depth < 0 {
		return nil, fmt.Errorf("metal4: invalid ring depth %d", depth)
	}
	if label == "" {
		label = "metal4"
	}

	slots := make([]Slot, depth)
	for i := range depth {
		aDesc := metal.NewMTL4CommandAllocatorDescriptor()
		if aDesc.GetID() == 0 {
			return nil, fmt.Errorf("metal4: create allocator descriptor %d failed", i)
		}
		aDesc.SetLabel(fmt.Sprintf("%s-alloc-%d", label, i))
		alloc, err := dev.NewCommandAllocatorWithDescriptorError(aDesc)
		if err != nil {
			return nil, fmt.Errorf("metal4: create command allocator %d: %w", i, err)
		}
		if alloc == nil || alloc.GetID() == 0 {
			return nil, fmt.Errorf("metal4: create command allocator %d returned nil", i)
		}
		cb := dev.NewCommandBuffer()
		if cb == nil || cb.GetID() == 0 {
			return nil, fmt.Errorf("metal4: create command buffer %d returned nil", i)
		}
		slots[i] = Slot{
			Index:         i,
			Allocator:     alloc,
			CommandBuffer: cb,
		}
	}

	event := dev.NewSharedEvent()
	if event == nil || event.GetID() == 0 {
		return nil, errors.New("metal4: create MTLSharedEvent failed")
	}
	event.SetSignaledValue(0)

	return &AllocatorPool{
		slots: slots,
		event: event,
	}, nil
}

// Depth returns the number of slots in the ring.
func (p *AllocatorPool) Depth() int {
	if p == nil {
		return 0
	}
	return len(p.slots)
}

// Event returns the underlying MTLSharedEvent used to track in-flight slots.
func (p *AllocatorPool) Event() metal.MTLSharedEvent {
	if p == nil {
		return nil
	}
	return p.event
}

// LastSignal returns the highest shared-event value committed through the pool.
func (p *AllocatorPool) LastSignal() uint64 {
	if p == nil {
		return 0
	}
	return p.eventVal
}

// AllocatedSize returns the sum of AllocatedSize across all allocators in the ring.
func (p *AllocatorPool) AllocatedSize() uint64 {
	if p == nil {
		return 0
	}
	var total uint64
	for i := range p.slots {
		total += p.slots[i].AllocatedSize()
	}
	return total
}

// SlotAllocatedSize returns the current allocated size in bytes of slot index,
// or 0 if index is out of range.
func (p *AllocatorPool) SlotAllocatedSize(index int) uint64 {
	if p == nil || index < 0 || index >= len(p.slots) {
		return 0
	}
	return p.slots[index].AllocatedSize()
}

// Acquire returns the next slot in the ring, waiting up to timeout if the
// previous submission using that slot is still in flight on the GPU.
// A non-positive timeout uses [DefaultTimeout].
func (p *AllocatorPool) Acquire(timeout time.Duration) (*Slot, error) {
	if p == nil || p.closed {
		return nil, ErrClosed
	}
	idx := p.cursor % len(p.slots)
	p.cursor++
	return p.AcquireSlot(idx, timeout)
}

// AcquireSlot returns the specific slot at index, waiting up to timeout if its
// previous submission is still in flight on the GPU.
// A non-positive timeout uses [DefaultTimeout].
func (p *AllocatorPool) AcquireSlot(index int, timeout time.Duration) (*Slot, error) {
	if p == nil || p.closed {
		return nil, ErrClosed
	}
	if index < 0 || index >= len(p.slots) {
		return nil, fmt.Errorf("metal4: slot index %d out of range [0,%d)", index, len(p.slots))
	}
	slot := &p.slots[index]
	if slot.lastSignal > 0 {
		if err := p.Wait(slot.lastSignal, timeout); err != nil {
			return nil, err
		}
	}
	return slot, nil
}

// Commit submits slot's command buffer to queue and signals the pool's shared
// event with the next monotonic value, returning that signal value.
func (p *AllocatorPool) Commit(queue metal.MTL4CommandQueue, slot *Slot) (uint64, error) {
	if p == nil || p.closed {
		return 0, ErrClosed
	}
	if queue == nil || queue.GetID() == 0 {
		return 0, errors.New("metal4: nil command queue")
	}
	if slot == nil || slot.Index < 0 || slot.Index >= len(p.slots) || slot.CommandBuffer == nil || slot.CommandBuffer.GetID() == 0 {
		return 0, errors.New("metal4: invalid slot")
	}

	p.eventVal++
	target := p.eventVal
	queue.CommitCount([]metal.MTL4CommandBuffer{slot.CommandBuffer}, 1)
	queue.SignalEventValue(p.event, target)
	p.slots[slot.Index].lastSignal = target
	return target, nil
}

// Wait blocks until the pool's shared event reaches signal or timeout elapses.
// A non-positive timeout uses [DefaultTimeout].
func (p *AllocatorPool) Wait(signal uint64, timeout time.Duration) error {
	if p == nil || p.closed {
		return ErrClosed
	}
	if signal == 0 {
		return nil
	}
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	ms := uint64(timeout.Milliseconds())
	if ms == 0 {
		ms = 1
	}
	if !p.event.WaitUntilSignaledValueTimeoutMS(signal, ms) {
		return fmt.Errorf("%w (signal=%d timeout=%s)", ErrTimeout, signal, timeout)
	}
	return nil
}

// Drain waits for all submissions committed through the pool to complete.
func (p *AllocatorPool) Drain(timeout time.Duration) error {
	if p == nil || p.closed {
		return ErrClosed
	}
	return p.Wait(p.eventVal, timeout)
}

// Close marks the pool closed and resets all allocators after waiting for any
// in-flight submissions to finish. Close is idempotent.
func (p *AllocatorPool) Close() error {
	if p == nil || p.closed {
		return nil
	}
	err := p.Drain(DefaultTimeout)
	if err == nil {
		for i := range p.slots {
			if p.slots[i].Allocator != nil && p.slots[i].Allocator.GetID() != 0 {
				p.slots[i].Allocator.Reset()
			}
		}
	}
	p.closed = true
	return err
}
