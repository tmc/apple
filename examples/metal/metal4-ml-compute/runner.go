//go:build darwin

package main

import (
	"fmt"
	"slices"
	"time"
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/x/metal4"
)

// StepStats summarizes per-step latency and allocator memory behavior.
type StepStats struct {
	Label                string
	Steps                int
	Total                time.Duration
	EncodeMean           time.Duration
	Mean                 time.Duration
	Min                  time.Duration
	P50                  time.Duration
	P95                  time.Duration
	P99                  time.Duration
	Max                  time.Duration
	AllocatorBytesBefore uint64
	AllocatorBytesAfter  uint64
}

func summarizeDurations(label string, durs []time.Duration, encodeTotal time.Duration) StepStats {
	sorted := make([]time.Duration, len(durs))
	copy(sorted, durs)
	slices.Sort(sorted)

	var total time.Duration
	for _, d := range sorted {
		total += d
	}
	n := len(sorted)
	pct := func(p float64) time.Duration {
		if n == 0 {
			return 0
		}
		idx := int(float64(n-1) * p)
		if idx < 0 {
			idx = 0
		}
		if idx >= n {
			idx = n - 1
		}
		return sorted[idx]
	}

	var mean, encodeMean time.Duration
	if n > 0 {
		mean = total / time.Duration(n)
		encodeMean = encodeTotal / time.Duration(n)
	}
	return StepStats{
		Label:      label,
		Steps:      n,
		Total:      total,
		EncodeMean: encodeMean,
		Mean:       mean,
		Min:        pct(0),
		P50:        pct(0.50),
		P95:        pct(0.95),
		P99:        pct(0.99),
		Max:        pct(1.0),
	}
}

func rmsThreadgroupSize(hidden int, maxTG uint) uint {
	// Use a power-of-two threadgroup size <= 256 (matching shared memory size in kernel).
	tg := uint(256)
	if maxTG < tg {
		tg = maxTG
	}
	for tg > 32 && tg > uint(hidden) {
		tg >>= 1
	}
	return tg
}

// sharedBuffers holds the GPU buffers shared between Metal 3 and Metal 4 runners.
type sharedBuffers struct {
	x      metal.MTLBuffer
	weight metal.MTLBuffer
	norm   metal.MTLBuffer
	gate   metal.MTLBuffer
	up     metal.MTLBuffer
	out    metal.MTLBuffer
	rmsP   metal.MTLBuffer
	elemP  metal.MTLBuffer
	count  int
	batch  int
	hidden int
	layers int
	origX  []float32
}

func newSharedBuffers(device metal.MTLDevice, in decodeInputs) (*sharedBuffers, error) {
	n := in.Batch * in.Hidden
	floatBytes := uint(n * 4)
	weightBytes := uint(in.Hidden * 4)

	mkBuf := func(ptr unsafe.Pointer, size uint, name string) (metal.MTLBuffer, error) {
		var b metal.MTLBuffer
		if ptr != nil {
			b = device.NewBufferWithBytesLengthOptions(ptr, size, metal.MTLResourceStorageModeShared)
		} else {
			b = device.NewBufferWithLengthOptions(size, metal.MTLResourceStorageModeShared)
		}
		if b == nil || b.GetID() == 0 {
			return nil, fmt.Errorf("allocate buffer %s (%d bytes) failed", name, size)
		}
		return b, nil
	}

	xBuf, err := mkBuf(unsafe.Pointer(&in.X[0]), floatBytes, "x")
	if err != nil {
		return nil, err
	}
	wBuf, err := mkBuf(unsafe.Pointer(&in.Weight[0]), weightBytes, "weight")
	if err != nil {
		return nil, err
	}
	normBuf, err := mkBuf(nil, floatBytes, "norm")
	if err != nil {
		return nil, err
	}
	gateBuf, err := mkBuf(unsafe.Pointer(&in.Gate[0]), floatBytes, "gate")
	if err != nil {
		return nil, err
	}
	upBuf, err := mkBuf(unsafe.Pointer(&in.Up[0]), floatBytes, "up")
	if err != nil {
		return nil, err
	}
	outBuf, err := mkBuf(nil, floatBytes, "out")
	if err != nil {
		return nil, err
	}

	rp := rmsNormParams{Hidden: uint32(in.Hidden), Eps: in.Eps}
	rmsPBuf, err := mkBuf(unsafe.Pointer(&rp), uint(unsafe.Sizeof(rp)), "rmsParams")
	if err != nil {
		return nil, err
	}
	ep := elemParams{Count: uint32(n)}
	elemPBuf, err := mkBuf(unsafe.Pointer(&ep), uint(unsafe.Sizeof(ep)), "elemParams")
	if err != nil {
		return nil, err
	}

	origX := make([]float32, n)
	copy(origX, in.X)

	return &sharedBuffers{
		x:      xBuf,
		weight: wBuf,
		norm:   normBuf,
		gate:   gateBuf,
		up:     upBuf,
		out:    outBuf,
		rmsP:   rmsPBuf,
		elemP:  elemPBuf,
		count:  n,
		batch:  in.Batch,
		hidden: in.Hidden,
		layers: in.Layers,
		origX:  origX,
	}, nil
}

func (b *sharedBuffers) resetInput() {
	dst := unsafe.Slice((*float32)(b.x.Contents()), b.count)
	copy(dst, b.origX)
}

func (b *sharedBuffers) readOutput() []float32 {
	// After L layers with ping-pong (layer 0 writes out, layer 1 writes x, ...),
	// final result is in out when layers is odd, in x when layers is even.
	srcBuf := b.out
	if b.layers%2 == 0 {
		srcBuf = b.x
	}
	src := unsafe.Slice((*float32)(srcBuf.Contents()), b.count)
	res := make([]float32, b.count)
	copy(res, src)
	return res
}

func (b *sharedBuffers) allAllocations() []metal.MTLAllocation {
	return []metal.MTLAllocation{
		b.x, b.weight, b.norm, b.gate, b.up, b.out, b.rmsP, b.elemP,
	}
}

// Metal3Runner executes the decode micro-step using standard Metal 3 MTLCommandQueue
// and per-step MTLCommandBuffer allocation.
type Metal3Runner struct {
	queue   metal.MTLCommandQueue
	rmsPSO  metal.MTLComputePipelineState
	siluPSO metal.MTLComputePipelineState
	bufs    *sharedBuffers
	rmsTG   uint
	elemTG  uint
}

func NewMetal3Runner(device metal.MTLDevice, lib metal.MTLLibrary, in decodeInputs) (*Metal3Runner, error) {
	queue := device.NewCommandQueue()
	if queue == nil || queue.GetID() == 0 {
		return nil, fmt.Errorf("metal3: failed to create MTLCommandQueue")
	}
	rmsFn := lib.NewFunctionWithName("rmsnorm")
	if rmsFn == nil || rmsFn.GetID() == 0 {
		return nil, fmt.Errorf("metal3: rmsnorm function not found")
	}
	siluFn := lib.NewFunctionWithName("silu_gate_residual")
	if siluFn == nil || siluFn.GetID() == 0 {
		return nil, fmt.Errorf("metal3: silu_gate_residual function not found")
	}
	rmsPSO, err := device.NewComputePipelineStateWithFunctionError(rmsFn)
	if err != nil {
		return nil, fmt.Errorf("metal3: rmsnorm pipeline: %w", err)
	}
	siluPSO, err := device.NewComputePipelineStateWithFunctionError(siluFn)
	if err != nil {
		return nil, fmt.Errorf("metal3: silu pipeline: %w", err)
	}

	bufs, err := newSharedBuffers(device, in)
	if err != nil {
		return nil, err
	}

	rmsTG := rmsThreadgroupSize(in.Hidden, rmsPSO.MaxTotalThreadsPerThreadgroup())
	elemTG := min(uint(256), siluPSO.MaxTotalThreadsPerThreadgroup(), uint(bufs.count))

	return &Metal3Runner{
		queue:   queue,
		rmsPSO:  rmsPSO,
		siluPSO: siluPSO,
		bufs:    bufs,
		rmsTG:   rmsTG,
		elemTG:  elemTG,
	}, nil
}

func (r *Metal3Runner) encodeStep() (metal.MTLCommandBuffer, time.Duration) {
	t0 := time.Now()
	cb := r.queue.CommandBuffer()
	enc := cb.ComputeCommandEncoder()

	curIn, curOut := r.bufs.x, r.bufs.out
	for range r.bufs.layers {
		enc.SetComputePipelineState(r.rmsPSO)
		enc.SetBufferWithOffsetAtIndex(curIn, 0, 0)
		enc.SetBufferWithOffsetAtIndex(r.bufs.weight, 0, 1)
		enc.SetBufferWithOffsetAtIndex(r.bufs.norm, 0, 2)
		enc.SetBufferWithOffsetAtIndex(r.bufs.rmsP, 0, 3)
		enc.DispatchThreadgroupsThreadsPerThreadgroup(
			metal.MTLSize{Width: uint(r.bufs.batch), Height: 1, Depth: 1},
			metal.MTLSize{Width: r.rmsTG, Height: 1, Depth: 1},
		)

		enc.SetComputePipelineState(r.siluPSO)
		enc.SetBufferWithOffsetAtIndex(r.bufs.norm, 0, 0)
		enc.SetBufferWithOffsetAtIndex(r.bufs.gate, 0, 1)
		enc.SetBufferWithOffsetAtIndex(r.bufs.up, 0, 2)
		enc.SetBufferWithOffsetAtIndex(curIn, 0, 3)
		enc.SetBufferWithOffsetAtIndex(curOut, 0, 4)
		enc.SetBufferWithOffsetAtIndex(r.bufs.elemP, 0, 5)
		enc.DispatchThreadsThreadsPerThreadgroup(
			metal.MTLSize{Width: uint(r.bufs.count), Height: 1, Depth: 1},
			metal.MTLSize{Width: r.elemTG, Height: 1, Depth: 1},
		)

		curIn, curOut = curOut, curIn
	}
	enc.EndEncoding()
	return cb, time.Since(t0)
}

// RunOnce resets the input buffer, executes one decode micro-step, and returns the output.
func (r *Metal3Runner) RunOnce() []float32 {
	r.bufs.resetInput()
	cb, _ := r.encodeStep()
	cb.Commit()
	cb.WaitUntilCompleted()
	return r.bufs.readOutput()
}

// BenchmarkSync measures synchronous per-step latency (encode + commit + GPU wait).
func (r *Metal3Runner) BenchmarkSync(warmup, steps int) StepStats {
	r.bufs.resetInput()
	for range warmup {
		cb, _ := r.encodeStep()
		cb.Commit()
		cb.WaitUntilCompleted()
	}

	durs := make([]time.Duration, steps)
	var encodeTotal time.Duration
	for i := range steps {
		t0 := time.Now()
		cb, encDur := r.encodeStep()
		cb.Commit()
		cb.WaitUntilCompleted()
		durs[i] = time.Since(t0)
		encodeTotal += encDur
	}
	return summarizeDurations("Metal 3 (sync)", durs, encodeTotal)
}

// BenchmarkPipelined commits N command buffers back-to-back and waits on the last one,
// measuring amortized per-step throughput.
func (r *Metal3Runner) BenchmarkPipelined(warmup, steps int) StepStats {
	r.bufs.resetInput()
	for range warmup {
		cb, _ := r.encodeStep()
		cb.Commit()
		cb.WaitUntilCompleted()
	}

	var encodeTotal time.Duration
	var lastCB metal.MTLCommandBuffer
	t0 := time.Now()
	for range steps {
		cb, encDur := r.encodeStep()
		cb.Commit()
		encodeTotal += encDur
		lastCB = cb
	}
	if lastCB != nil {
		lastCB.WaitUntilCompleted()
	}
	total := time.Since(t0)
	mean := total / time.Duration(steps)
	return StepStats{
		Label:      "Metal 3 (pipelined)",
		Steps:      steps,
		Total:      total,
		EncodeMean: encodeTotal / time.Duration(steps),
		Mean:       mean,
		Min:        mean,
		P50:        mean,
		P95:        mean,
		P99:        mean,
		Max:        mean,
	}
}

// Metal4Runner executes the same decode micro-step using x/metal4's reusable
// CommandContext (allocator ring, residency set, pre-populated argument tables,
// and shared-event synchronization).
type Metal4Runner struct {
	ctx           *metal4.CommandContext
	rmsPSO        metal.MTLComputePipelineState
	siluPSO       metal.MTLComputePipelineState
	rmsArgTables  [2]metal.MTL4ArgumentTable
	siluArgTables [2]metal.MTL4ArgumentTable
	bufs          *sharedBuffers
	rmsTG         uint
	elemTG        uint
}

func NewMetal4Runner(device metal.MTLDevice, lib metal.MTLLibrary, in decodeInputs) (*Metal4Runner, error) {
	bufs, err := newSharedBuffers(device, in)
	if err != nil {
		return nil, err
	}

	ctx, err := metal4.NewCommandContext(device, metal4.Options{
		RingDepth:         metal4.DefaultRingDepth,
		ResidencyCapacity: uint(len(bufs.allAllocations())),
		Label:             "metal4-ml-compute",
	})
	if err != nil {
		return nil, err
	}

	rmsPSO, err := ctx.NewComputePipeline(lib, "rmsnorm")
	if err != nil {
		ctx.Close()
		return nil, err
	}
	siluPSO, err := ctx.NewComputePipeline(lib, "silu_gate_residual")
	if err != nil {
		ctx.Close()
		return nil, err
	}

	if err := ctx.AddAllocations(bufs.allAllocations()...); err != nil {
		ctx.Close()
		return nil, err
	}

	// Pre-populate reusable MTL4ArgumentTables for both ping-pong polarities:
	// [0] = x -> out (even layer), [1] = out -> x (odd layer).
	var rmsArgTables [2]metal.MTL4ArgumentTable
	var siluArgTables [2]metal.MTL4ArgumentTable
	pairs := [2][2]metal.MTLBuffer{{bufs.x, bufs.out}, {bufs.out, bufs.x}}
	for p := range 2 {
		curIn, curOut := pairs[p][0], pairs[p][1]
		rt, err := ctx.NewArgumentTable(fmt.Sprintf("metal4-rms-args-%d", p),
			curIn, bufs.weight, bufs.norm, bufs.rmsP)
		if err != nil {
			ctx.Close()
			return nil, err
		}
		rmsArgTables[p] = rt

		st, err := ctx.NewArgumentTable(fmt.Sprintf("metal4-silu-args-%d", p),
			bufs.norm, bufs.gate, bufs.up, curIn, curOut, bufs.elemP)
		if err != nil {
			ctx.Close()
			return nil, err
		}
		siluArgTables[p] = st
	}

	rmsTG := rmsThreadgroupSize(in.Hidden, rmsPSO.MaxTotalThreadsPerThreadgroup())
	elemTG := min(uint(256), siluPSO.MaxTotalThreadsPerThreadgroup(), uint(bufs.count))

	return &Metal4Runner{
		ctx:           ctx,
		rmsPSO:        rmsPSO,
		siluPSO:       siluPSO,
		rmsArgTables:  rmsArgTables,
		siluArgTables: siluArgTables,
		bufs:          bufs,
		rmsTG:         rmsTG,
		elemTG:        elemTG,
	}, nil
}

// Close releases the underlying Metal 4 command context and residency set.
func (r *Metal4Runner) Close() {
	_ = r.ctx.Close()
}

func (r *Metal4Runner) encodeSlot(slot *metal4.Slot) time.Duration {
	t0 := time.Now()
	slot.Begin()
	enc := slot.CommandBuffer.ComputeCommandEncoder()

	for layer := range r.bufs.layers {
		if layer > 0 {
			metal4.DispatchBarrier(enc)
		}
		p := layer & 1

		enc.SetComputePipelineState(r.rmsPSO)
		enc.SetArgumentTable(r.rmsArgTables[p])
		enc.DispatchThreadgroupsThreadsPerThreadgroup(
			metal.MTLSize{Width: uint(r.bufs.batch), Height: 1, Depth: 1},
			metal.MTLSize{Width: r.rmsTG, Height: 1, Depth: 1},
		)

		// Explicit intra-pass barrier: silu_gate_residual reads norm written by rmsnorm.
		metal4.DispatchBarrier(enc)

		enc.SetComputePipelineState(r.siluPSO)
		enc.SetArgumentTable(r.siluArgTables[p])
		enc.DispatchThreadsThreadsPerThreadgroup(
			metal.MTLSize{Width: uint(r.bufs.count), Height: 1, Depth: 1},
			metal.MTLSize{Width: r.elemTG, Height: 1, Depth: 1},
		)
	}

	enc.EndEncoding()
	slot.End()
	return time.Since(t0)
}

// RunOnce resets the input buffer, executes one decode micro-step, and returns the output.
func (r *Metal4Runner) RunOnce() ([]float32, error) {
	r.bufs.resetInput()
	slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
	if err != nil {
		return nil, err
	}
	r.encodeSlot(slot)
	if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
		return nil, err
	}
	return r.bufs.readOutput(), nil
}

// BenchmarkSync measures synchronous per-step latency with single-allocator reset/reuse.
func (r *Metal4Runner) BenchmarkSync(warmup, steps int) (StepStats, error) {
	r.bufs.resetInput()
	for range warmup {
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		r.encodeSlot(slot)
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
	}

	beforeBytes := r.ctx.Pool().SlotAllocatedSize(0)
	durs := make([]time.Duration, steps)
	var encodeTotal time.Duration
	for i := range steps {
		t0 := time.Now()
		slot, err := r.ctx.AcquireSlot(0, metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		encDur := r.encodeSlot(slot)
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
		durs[i] = time.Since(t0)
		encodeTotal += encDur
	}
	afterBytes := r.ctx.Pool().SlotAllocatedSize(0)

	st := summarizeDurations("Metal 4 (sync, 1-alloc reuse)", durs, encodeTotal)
	st.AllocatorBytesBefore = beforeBytes
	st.AllocatorBytesAfter = afterBytes
	return st, nil
}

// BenchmarkPipelined pipelines N steps across a ring of 3 MTL4CommandAllocators,
// waiting only when wrapping around the ring.
func (r *Metal4Runner) BenchmarkPipelined(warmup, steps int) (StepStats, error) {
	r.bufs.resetInput()
	for range warmup {
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		r.encodeSlot(slot)
		if err := r.ctx.CommitAndWait(slot, metal4.DefaultTimeout); err != nil {
			return StepStats{}, err
		}
	}

	beforeBytes := r.ctx.Pool().AllocatedSize()

	var encodeTotal time.Duration
	t0 := time.Now()
	for range steps {
		slot, err := r.ctx.Acquire(metal4.DefaultTimeout)
		if err != nil {
			return StepStats{}, err
		}
		encodeTotal += r.encodeSlot(slot)
		if _, err := r.ctx.Commit(slot); err != nil {
			return StepStats{}, err
		}
	}
	if err := r.ctx.Drain(metal4.DefaultTimeout); err != nil {
		return StepStats{}, err
	}
	total := time.Since(t0)

	afterBytes := r.ctx.Pool().AllocatedSize()

	mean := total / time.Duration(steps)
	return StepStats{
		Label:                "Metal 4 (pipelined, 3-alloc ring)",
		Steps:                steps,
		Total:                total,
		EncodeMean:           encodeTotal / time.Duration(steps),
		Mean:                 mean,
		Min:                  mean,
		P50:                  mean,
		P95:                  mean,
		P99:                  mean,
		Max:                  mean,
		AllocatorBytesBefore: beforeBytes,
		AllocatorBytesAfter:  afterBytes,
	}, nil
}
