//go:build darwin

package metal4

import (
	"errors"
	"fmt"
	"time"

	"github.com/tmc/apple/metal"
)

// Options configures a [CommandContext]. The zero value selects sensible defaults.
type Options struct {
	// RingDepth is the number of reusable allocator/command-buffer slots.
	// Zero defaults to [DefaultRingDepth].
	RingDepth int

	// ResidencyCapacity is the initial capacity of the context's MTLResidencySet.
	// Zero defaults to 16.
	ResidencyCapacity uint

	// Label prefixes Metal object labels created by the context.
	Label string
}

// CommandContext owns a Metal 4 command queue, compiler, allocator ring, and
// residency set for low-overhead compute and ML dispatch loops.
//
// Call [CommandContext.Close] when finished to detach and end the residency set.
// A CommandContext is not safe for concurrent use by multiple goroutines.
type CommandContext struct {
	device       metal.MTLDevice
	queue        metal.MTL4CommandQueue
	compiler     metal.MTL4Compiler
	residencySet metal.MTLResidencySet
	pool         *AllocatorPool
	closed       bool
}

// NewCommandContext initializes a Metal 4 compute execution context on dev.
func NewCommandContext(dev metal.MTLDevice, opts Options) (*CommandContext, error) {
	if dev == nil || dev.GetID() == 0 {
		return nil, errors.New("metal4: nil device")
	}
	if !dev.SupportsFamily(metal.MTLGPUFamilyMetal4) {
		return nil, fmt.Errorf("%w (%s)", ErrUnsupported, dev.Name())
	}

	label := opts.Label
	if label == "" {
		label = "metal4"
	}
	resCap := opts.ResidencyCapacity
	if resCap == 0 {
		resCap = 16
	}

	queue := dev.NewMTL4CommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4CommandQueue failed")
	}

	compDesc := metal.NewMTL4CompilerDescriptor()
	if compDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4CompilerDescriptor failed")
	}
	compiler, err := dev.NewCompilerWithDescriptorError(compDesc)
	if err != nil {
		return nil, fmt.Errorf("metal4: create MTL4Compiler: %w", err)
	}
	if compiler == nil || compiler.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4Compiler returned nil")
	}

	rsDesc := metal.NewMTLResidencySetDescriptor()
	if rsDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTLResidencySetDescriptor failed")
	}
	rsDesc.SetLabel(label + "-residency")
	rsDesc.SetInitialCapacity(resCap)
	rs, err := dev.NewResidencySetWithDescriptorError(rsDesc)
	if err != nil {
		return nil, fmt.Errorf("metal4: create MTLResidencySet: %w", err)
	}
	if rs == nil || rs.GetID() == 0 {
		return nil, errors.New("metal4: create MTLResidencySet returned nil")
	}
	rs.Commit()
	rs.RequestResidency()
	queue.AddResidencySet(rs)

	pool, err := NewAllocatorPool(dev, opts.RingDepth, label)
	if err != nil {
		queue.RemoveResidencySet(rs)
		rs.EndResidency()
		return nil, err
	}

	return &CommandContext{
		device:       dev,
		queue:        queue,
		compiler:     compiler,
		residencySet: rs,
		pool:         pool,
	}, nil
}

// Device returns the underlying Metal device.
func (c *CommandContext) Device() metal.MTLDevice { return c.device }

// Queue returns the underlying MTL4CommandQueue.
func (c *CommandContext) Queue() metal.MTL4CommandQueue { return c.queue }

// Compiler returns the underlying MTL4Compiler.
func (c *CommandContext) Compiler() metal.MTL4Compiler { return c.compiler }

// ResidencySet returns the context's MTLResidencySet attached to the queue.
func (c *CommandContext) ResidencySet() metal.MTLResidencySet { return c.residencySet }

// Pool returns the context's reusable allocator ring.
func (c *CommandContext) Pool() *AllocatorPool { return c.pool }

// AddAllocations registers Metal allocations (buffers, tensors, textures, heaps)
// with the context's residency set and commits the update.
func (c *CommandContext) AddAllocations(allocs ...metal.MTLAllocation) error {
	if c == nil || c.closed {
		return ErrClosed
	}
	added := false
	for _, a := range allocs {
		if a == nil || a.GetID() == 0 {
			return errors.New("metal4: nil allocation")
		}
		c.residencySet.AddAllocation(a)
		added = true
	}
	if added {
		c.residencySet.Commit()
		c.residencySet.RequestResidency()
	}
	return nil
}

// RemoveAllocations removes Metal allocations from the context's residency set
// and commits the update.
func (c *CommandContext) RemoveAllocations(allocs ...metal.MTLAllocation) error {
	if c == nil || c.closed {
		return ErrClosed
	}
	removed := false
	for _, a := range allocs {
		if a == nil || a.GetID() == 0 {
			continue
		}
		c.residencySet.RemoveAllocation(a)
		removed = true
	}
	if removed {
		c.residencySet.Commit()
	}
	return nil
}

// NewArgumentTable creates an MTL4ArgumentTable sized for buffers and binds
// each buffer's GPU address at its corresponding index.
func (c *CommandContext) NewArgumentTable(label string, buffers ...metal.MTLBuffer) (metal.MTL4ArgumentTable, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	addrs := make([]metal.MTLGPUAddress, len(buffers))
	for i, b := range buffers {
		if b == nil || b.GetID() == 0 {
			return nil, fmt.Errorf("metal4: argument table %q: nil buffer at index %d", label, i)
		}
		addrs[i] = b.GpuAddress()
	}
	return c.NewArgumentTableWithAddresses(label, addrs...)
}

// NewArgumentTableWithAddresses creates an MTL4ArgumentTable and binds each GPU
// address at its slice index.
func (c *CommandContext) NewArgumentTableWithAddresses(label string, addrs ...metal.MTLGPUAddress) (metal.MTL4ArgumentTable, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	atDesc := metal.NewMTL4ArgumentTableDescriptor()
	if atDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4ArgumentTableDescriptor failed")
	}
	bindCount := uint(len(addrs))
	if bindCount == 0 {
		bindCount = 1
	}
	atDesc.SetMaxBufferBindCount(bindCount)
	if label != "" {
		atDesc.SetLabel(label)
	}
	table, err := c.device.NewArgumentTableWithDescriptorError(atDesc)
	if err != nil {
		return nil, fmt.Errorf("metal4: create argument table %q: %w", label, err)
	}
	if table == nil || table.GetID() == 0 {
		return nil, fmt.Errorf("metal4: create argument table %q returned nil", label)
	}
	for i, addr := range addrs {
		table.SetAddressAtIndex(addr, uint(i))
	}
	return table, nil
}

// NewComputePipeline compiles the named compute function from lib using the
// context's MTL4Compiler.
func (c *CommandContext) NewComputePipeline(lib metal.MTLLibrary, fnName string) (metal.MTLComputePipelineState, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	if lib == nil || lib.GetID() == 0 {
		return nil, errors.New("metal4: nil library")
	}
	if fnName == "" {
		return nil, errors.New("metal4: empty function name")
	}

	fnDesc := metal.NewMTL4LibraryFunctionDescriptor()
	if fnDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4LibraryFunctionDescriptor failed")
	}
	fnDesc.SetLibrary(lib)
	fnDesc.SetName(fnName)

	pipeDesc := metal.NewMTL4ComputePipelineDescriptor()
	if pipeDesc.GetID() == 0 {
		return nil, errors.New("metal4: create MTL4ComputePipelineDescriptor failed")
	}
	pipeDesc.SetComputeFunctionDescriptor(fnDesc)

	pso, err := c.compiler.NewComputePipelineStateWithDescriptorCompilerTaskOptionsError(pipeDesc, nil)
	if err != nil {
		return nil, fmt.Errorf("metal4: compile compute pipeline %q: %w", fnName, err)
	}
	if pso == nil || pso.GetID() == 0 {
		return nil, fmt.Errorf("metal4: compile compute pipeline %q returned nil", fnName)
	}
	return pso, nil
}

// Acquire returns the next slot in the allocator ring, waiting up to timeout
// if that slot's previous submission is still in flight.
func (c *CommandContext) Acquire(timeout time.Duration) (*Slot, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	return c.pool.Acquire(timeout)
}

// AcquireSlot returns slot index in the allocator ring, waiting up to timeout
// if that slot's previous submission is still in flight.
func (c *CommandContext) AcquireSlot(index int, timeout time.Duration) (*Slot, error) {
	if c == nil || c.closed {
		return nil, ErrClosed
	}
	return c.pool.AcquireSlot(index, timeout)
}

// Commit submits slot's recorded command buffer to the context's queue and
// returns the shared-event signal value tracking its completion.
func (c *CommandContext) Commit(slot *Slot) (uint64, error) {
	if c == nil || c.closed {
		return 0, ErrClosed
	}
	return c.pool.Commit(c.queue, slot)
}

// CommitAndWait submits slot's command buffer and waits up to timeout for GPU
// completion.
func (c *CommandContext) CommitAndWait(slot *Slot, timeout time.Duration) error {
	sig, err := c.Commit(slot)
	if err != nil {
		return err
	}
	return c.Wait(sig, timeout)
}

// Wait blocks until signal completes on the GPU or timeout elapses.
func (c *CommandContext) Wait(signal uint64, timeout time.Duration) error {
	if c == nil || c.closed {
		return ErrClosed
	}
	return c.pool.Wait(signal, timeout)
}

// Drain waits for all in-flight submissions on the context to complete.
func (c *CommandContext) Drain(timeout time.Duration) error {
	if c == nil || c.closed {
		return ErrClosed
	}
	return c.pool.Drain(timeout)
}

// Close drains in-flight work, detaches and ends the residency set, and closes
// the allocator pool. Close is idempotent and safe on a nil receiver.
func (c *CommandContext) Close() error {
	if c == nil || c.closed {
		return nil
	}
	c.closed = true

	var firstErr error
	if c.pool != nil {
		if err := c.pool.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if c.residencySet != nil && c.residencySet.GetID() != 0 {
		if c.queue != nil && c.queue.GetID() != 0 {
			c.queue.RemoveResidencySet(c.residencySet)
		}
		c.residencySet.EndResidency()
	}
	return firstErr
}

// DispatchBarrier inserts a device-visible intra-pass compute dispatch barrier
// on enc so subsequent dispatches observe writes from earlier dispatches.
func DispatchBarrier(enc metal.MTL4ComputeCommandEncoder) {
	if enc == nil || enc.GetID() == 0 {
		return
	}
	enc.BarrierAfterEncoderStagesBeforeEncoderStagesVisibilityOptions(
		metal.MTLStageDispatch,
		metal.MTLStageDispatch,
		metal.MTL4VisibilityOptionDevice,
	)
}
