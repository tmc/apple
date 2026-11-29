//go:build darwin

package metalcounters

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objectivec"
)

const (
	// DontSample is the Metal sentinel (MTLCounterDontSample) telling a pass
	// attachment not to sample at that boundary.
	DontSample = ^uint(0)

	// ErrorTimestamp is the Metal sentinel (MTLCounterErrorValue) written into
	// a resolved timestamp slot when the GPU did not record a valid sample.
	ErrorTimestamp = ^uint64(0)
)

var (
	// ErrUnsupported is returned when the device or sampler backend does not
	// support the requested timestamp counter operation.
	ErrUnsupported = errors.New("metalcounters: timestamp counter sampling unsupported")

	// ErrClosed is returned when a method is called on a closed Sampler.
	ErrClosed = errors.New("metalcounters: sampler closed")

	// ErrInvalidCapacity is returned when NewSampler or NewHeapSampler is given
	// a non-positive capacity.
	ErrInvalidCapacity = errors.New("metalcounters: capacity must be positive")

	// ErrIndexOutOfRange is returned when a sample index or range exceeds the
	// sampler's capacity.
	ErrIndexOutOfRange = errors.New("metalcounters: sample index out of range")

	// ErrInvalidSample is returned by ResolveNanos / ResolveRangeNanos when a
	// resolved slot contains ErrorTimestamp.
	ErrInvalidSample = errors.New("metalcounters: unresolved or error timestamp sample")
)

// Backend identifies the underlying Metal counter storage backing a [Sampler].
type Backend int

const (
	// BackendSampleBuffer uses a Metal 3 MTLCounterSampleBuffer.
	BackendSampleBuffer Backend = iota + 1

	// BackendCounterHeap uses a Metal 4 MTL4CounterHeap.
	BackendCounterHeap
)

func (b Backend) String() string {
	switch b {
	case BackendSampleBuffer:
		return "MTLCounterSampleBuffer"
	case BackendCounterHeap:
		return "MTL4CounterHeap"
	default:
		return fmt.Sprintf("Backend(%d)", int(b))
	}
}

// Sampler manages a fixed-capacity Metal GPU timestamp buffer (either a Metal 3
// [metal.MTLCounterSampleBuffer] or a Metal 4 [metal.MTL4CounterHeap]).
type Sampler struct {
	mu            sync.Mutex
	backend       Backend
	capacity      int
	timestampFreq uint64
	closed        bool

	sampleBuf metal.MTLCounterSampleBuffer
	heap      metal.MTL4CounterHeap
}

// NewSampler allocates a Metal 3 shared [metal.MTLCounterSampleBuffer] for the
// device's timestamp counter set with room for capacity samples.
//
// It returns [ErrUnsupported] if dev is nil or does not expose the timestamp
// counter set.
func NewSampler(dev metal.MTLDevice, capacity int) (*Sampler, error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	if dev == nil || dev.GetID() == 0 {
		return nil, fmt.Errorf("new sampler: %w", ErrUnsupported)
	}
	tsSet := findTimestampCounterSet(dev)
	if tsSet == nil {
		return nil, fmt.Errorf("new sampler: %w", ErrUnsupported)
	}

	desc := metal.NewMTLCounterSampleBufferDescriptor()
	if desc.GetID() == 0 {
		return nil, fmt.Errorf("new sampler: allocate descriptor: %w", ErrUnsupported)
	}
	defer desc.Release()

	desc.SetCounterSet(tsSet)
	desc.SetSampleCount(uint(capacity))
	desc.SetStorageMode(metal.MTLStorageModeShared)
	desc.SetLabel("metalcounters.Sampler")

	sb, err := dev.NewCounterSampleBufferWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("new sampler: %w", err)
	}
	if sb == nil || sb.GetID() == 0 {
		return nil, fmt.Errorf("new sampler: driver returned nil buffer: %w", ErrUnsupported)
	}

	return &Sampler{
		backend:   BackendSampleBuffer,
		capacity:  capacity,
		sampleBuf: sb,
	}, nil
}

// NewHeapSampler allocates a Metal 4 [metal.MTL4CounterHeap] of type
// [metal.MTL4CounterHeapTypeTimestamp] with room for capacity samples.
//
// It returns [ErrUnsupported] if dev is nil or does not support Metal 4
// counter heaps.
func NewHeapSampler(dev metal.MTLDevice, capacity int) (*Sampler, error) {
	if capacity <= 0 {
		return nil, ErrInvalidCapacity
	}
	if dev == nil || dev.GetID() == 0 || !dev.SupportsFamily(metal.MTLGPUFamilyMetal4) {
		return nil, fmt.Errorf("new heap sampler: %w", ErrUnsupported)
	}

	desc := metal.NewMTL4CounterHeapDescriptor()
	if desc.GetID() == 0 {
		return nil, fmt.Errorf("new heap sampler: allocate descriptor: %w", ErrUnsupported)
	}
	defer desc.Release()

	desc.SetType(metal.MTL4CounterHeapTypeTimestamp)
	desc.SetCount(uint(capacity))

	heap, err := dev.NewCounterHeapWithDescriptorError(desc)
	if err != nil {
		return nil, fmt.Errorf("new heap sampler: %w", err)
	}
	if heap == nil || heap.GetID() == 0 {
		return nil, fmt.Errorf("new heap sampler: driver returned nil heap: %w", ErrUnsupported)
	}
	heap.SetLabel("metalcounters.HeapSampler")

	return &Sampler{
		backend:       BackendCounterHeap,
		capacity:      capacity,
		timestampFreq: dev.QueryTimestampFrequency(),
		heap:          heap,
	}, nil
}

// TimestampFrequency returns the GPU timestamp tick frequency in Hz reported by
// [metal.MTLDevice.QueryTimestampFrequency] for Metal 4 counter heaps, or 0 for
// Metal 3 sample buffers (whose resolved timestamps are already in the
// SampleTimestamps GPU domain).
func (s *Sampler) TimestampFrequency() uint64 {
	if s == nil {
		return 0
	}
	return s.timestampFreq
}

// Backend reports whether s is backed by Metal 3 MTLCounterSampleBuffer or
// Metal 4 MTL4CounterHeap.
func (s *Sampler) Backend() Backend {
	if s == nil {
		return 0
	}
	return s.backend
}

// Capacity returns the number of timestamp slots in s.
func (s *Sampler) Capacity() int {
	if s == nil {
		return 0
	}
	return s.capacity
}

// SampleBuffer returns the underlying Metal 3 [metal.MTLCounterSampleBuffer],
// or nil if s is closed or backed by a Metal 4 counter heap.
func (s *Sampler) SampleBuffer() metal.MTLCounterSampleBuffer {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	return s.sampleBuf
}

// CounterHeap returns the underlying Metal 4 [metal.MTL4CounterHeap],
// or nil if s is closed or backed by a Metal 3 sample buffer.
func (s *Sampler) CounterHeap() metal.MTL4CounterHeap {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	return s.heap
}

// Sample encodes a GPU timestamp sample at index on enc with barrier=true.
// It requires a Metal 3 [BackendSampleBuffer] sampler.
func (s *Sampler) Sample(enc metal.MTLComputeCommandEncoder, index int) error {
	return s.SampleWithBarrier(enc, index, true)
}

// SampleWithBarrier encodes a GPU timestamp sample at index on enc with the
// requested barrier flag. When barrier is false, the GPU may overlap adjacent
// dispatches across the sample point on concurrent encoders.
func (s *Sampler) SampleWithBarrier(enc metal.MTLComputeCommandEncoder, index int, barrier bool) error {
	if s == nil {
		return ErrClosed
	}
	if enc == nil || enc.GetID() == 0 {
		return errors.New("metalcounters: nil compute command encoder")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.backend != BackendSampleBuffer || s.sampleBuf == nil {
		return fmt.Errorf("sample compute encoder: %w", ErrUnsupported)
	}
	if index < 0 || index >= s.capacity {
		return fmt.Errorf("sample index %d (capacity %d): %w", index, s.capacity, ErrIndexOutOfRange)
	}
	enc.SampleCountersInBufferAtSampleIndexWithBarrier(s.sampleBuf, uint(index), barrier)
	return nil
}

// SampleBlit encodes a GPU timestamp sample at index on a blit command encoder.
func (s *Sampler) SampleBlit(enc metal.MTLBlitCommandEncoder, index int, barrier bool) error {
	if s == nil {
		return ErrClosed
	}
	if enc == nil || enc.GetID() == 0 {
		return errors.New("metalcounters: nil blit command encoder")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.backend != BackendSampleBuffer || s.sampleBuf == nil {
		return fmt.Errorf("sample blit encoder: %w", ErrUnsupported)
	}
	if index < 0 || index >= s.capacity {
		return fmt.Errorf("sample index %d (capacity %d): %w", index, s.capacity, ErrIndexOutOfRange)
	}
	enc.SampleCountersInBufferAtSampleIndexWithBarrier(s.sampleBuf, uint(index), barrier)
	return nil
}

// AttachComputePass configures attachment 0 of desc to sample start and end
// timestamps into s. Pass a negative index for startIndex or endIndex to skip
// sampling that boundary (translated to [DontSample]).
func (s *Sampler) AttachComputePass(desc metal.IMTLComputePassDescriptor, startIndex, endIndex int) error {
	return s.AttachComputePassAt(desc, 0, startIndex, endIndex)
}

// AttachComputePassAt configures the given attachment index of desc to sample
// start and end timestamps into s. Pass a negative index for startIndex or
// endIndex to skip sampling that boundary.
func (s *Sampler) AttachComputePassAt(desc metal.IMTLComputePassDescriptor, attachmentIndex uint, startIndex, endIndex int) error {
	if s == nil {
		return ErrClosed
	}
	if desc == nil || desc.GetID() == 0 {
		return errors.New("metalcounters: nil compute pass descriptor")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.backend != BackendSampleBuffer || s.sampleBuf == nil {
		return fmt.Errorf("attach compute pass: %w", ErrUnsupported)
	}

	startSlot := DontSample
	if startIndex >= 0 {
		if startIndex >= s.capacity {
			return fmt.Errorf("start index %d (capacity %d): %w", startIndex, s.capacity, ErrIndexOutOfRange)
		}
		startSlot = uint(startIndex)
	}
	endSlot := DontSample
	if endIndex >= 0 {
		if endIndex >= s.capacity {
			return fmt.Errorf("end index %d (capacity %d): %w", endIndex, s.capacity, ErrIndexOutOfRange)
		}
		endSlot = uint(endIndex)
	}

	att := desc.SampleBufferAttachments().ObjectAtIndexedSubscript(attachmentIndex)
	if att == nil || att.GetID() == 0 {
		return errors.New("metalcounters: nil sample buffer attachment descriptor")
	}
	att.SetSampleBuffer(s.sampleBuf)
	att.SetStartOfEncoderSampleIndex(startSlot)
	att.SetEndOfEncoderSampleIndex(endSlot)
	return nil
}

// WriteTimestamp encodes a Metal 4 GPU timestamp write into s at index on enc.
// It requires a [BackendCounterHeap] sampler created with [NewHeapSampler].
func (s *Sampler) WriteTimestamp(enc metal.MTL4ComputeCommandEncoder, granularity metal.MTL4TimestampGranularity, index int) error {
	if s == nil {
		return ErrClosed
	}
	if enc == nil || enc.GetID() == 0 {
		return errors.New("metalcounters: nil metal4 compute command encoder")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.backend != BackendCounterHeap || s.heap == nil {
		return fmt.Errorf("write timestamp: %w", ErrUnsupported)
	}
	if index < 0 || index >= s.capacity {
		return fmt.Errorf("sample index %d (capacity %d): %w", index, s.capacity, ErrIndexOutOfRange)
	}
	enc.WriteTimestampWithGranularityIntoHeapAtIndex(granularity, s.heap, uint(index))
	return nil
}

// WriteCommandBufferTimestamp encodes a Metal 4 GPU timestamp write directly on
// a [metal.MTL4CommandBuffer] at index. It requires a [BackendCounterHeap] sampler.
func (s *Sampler) WriteCommandBufferTimestamp(cb metal.MTL4CommandBuffer, index int) error {
	if s == nil {
		return ErrClosed
	}
	if cb == nil || cb.GetID() == 0 {
		return errors.New("metalcounters: nil metal4 command buffer")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.backend != BackendCounterHeap || s.heap == nil {
		return fmt.Errorf("write command buffer timestamp: %w", ErrUnsupported)
	}
	if index < 0 || index >= s.capacity {
		return fmt.Errorf("sample index %d (capacity %d): %w", index, s.capacity, ErrIndexOutOfRange)
	}
	cb.WriteTimestampIntoHeapAtIndex(s.heap, uint(index))
	return nil
}

// Invalidate invalidates entries [start, start+count) in a Metal 4 counter heap.
// The GPU must not be using the heap when this is called.
func (s *Sampler) Invalidate(start, count int) error {
	if s == nil {
		return ErrClosed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return ErrClosed
	}
	if s.backend != BackendCounterHeap || s.heap == nil {
		return fmt.Errorf("invalidate: %w", ErrUnsupported)
	}
	if start < 0 || count < 0 || start+count > s.capacity {
		return fmt.Errorf("range [%d, %d) (capacity %d): %w", start, start+count, s.capacity, ErrIndexOutOfRange)
	}
	if count == 0 {
		return nil
	}
	s.heap.InvalidateCounterRange(foundation.NSRange{
		Location: uint(start),
		Length:   uint(count),
	})
	return nil
}

// Resolve resolves all capacity raw GPU timestamps from s on the CPU timeline.
// Callers must ensure GPU work writing into s has completed before calling Resolve.
func (s *Sampler) Resolve() ([]uint64, error) {
	if s == nil {
		return nil, ErrClosed
	}
	return s.ResolveRange(0, s.capacity)
}

// ResolveRange resolves raw GPU timestamps for slots [start, start+count).
// Callers must ensure GPU work writing into s has completed first.
func (s *Sampler) ResolveRange(start, count int) ([]uint64, error) {
	if s == nil {
		return nil, ErrClosed
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil, ErrClosed
	}
	if start < 0 || count < 0 || start+count > s.capacity {
		return nil, fmt.Errorf("resolve range [%d, %d) (capacity %d): %w", start, start+count, s.capacity, ErrIndexOutOfRange)
	}
	if count == 0 {
		return []uint64{}, nil
	}

	rng := foundation.NSRange{
		Location: uint(start),
		Length:   uint(count),
	}

	var data foundation.NSData
	switch s.backend {
	case BackendSampleBuffer:
		if s.sampleBuf == nil {
			return nil, ErrClosed
		}
		data = s.sampleBuf.ResolveCounterRange(rng)
	case BackendCounterHeap:
		if s.heap == nil {
			return nil, ErrClosed
		}
		data = s.heap.ResolveCounterRange(rng)
	default:
		return nil, ErrUnsupported
	}

	if data.GetID() == 0 {
		return nil, errors.New("metalcounters: resolve returned nil data")
	}
	byteLen := int(data.Length())
	needBytes := count * 8
	if byteLen < needBytes {
		return nil, fmt.Errorf("metalcounters: resolved %d bytes, want at least %d", byteLen, needBytes)
	}
	ptr := data.Bytes()
	if ptr == nil {
		return nil, errors.New("metalcounters: resolved data has nil bytes")
	}

	raw := unsafe.Slice((*byte)(ptr), needBytes)
	out := make([]uint64, count)
	for i := range count {
		out[i] = binary.LittleEndian.Uint64(raw[i*8 : (i+1)*8])
	}
	return out, nil
}

// ResolveNanos resolves all capacity timestamps and converts them to CPU-domain
// nanoseconds using cal. It returns [ErrInvalidSample] if any slot contains
// [ErrorTimestamp].
func (s *Sampler) ResolveNanos(cal Calibration) ([]uint64, error) {
	if s == nil {
		return nil, ErrClosed
	}
	return s.ResolveRangeNanos(cal, 0, s.capacity)
}

// ResolveRangeNanos resolves timestamps in [start, start+count) and converts
// them to CPU-domain nanoseconds using cal. It returns [ErrInvalidSample] if
// any slot in the range contains [ErrorTimestamp].
func (s *Sampler) ResolveRangeNanos(cal Calibration, start, count int) ([]uint64, error) {
	raw, err := s.ResolveRange(start, count)
	if err != nil {
		return nil, err
	}
	freq := s.timestampFreq
	isHeap := s.backend == BackendCounterHeap
	out := make([]uint64, len(raw))
	for i, ts := range raw {
		if ts == ErrorTimestamp {
			return nil, fmt.Errorf("slot %d: %w", start+i, ErrInvalidSample)
		}
		if isHeap && freq > 0 && freq != 1_000_000_000 {
			ts = ticksToNanos(ts, freq)
		}
		out[i] = cal.ToNanos(ts)
	}
	return out, nil
}

func ticksToNanos(ticks, freq uint64) uint64 {
	sec := ticks / freq
	rem := ticks % freq
	return sec*1_000_000_000 + (rem*1_000_000_000+freq/2)/freq
}

// Close releases the underlying Metal counter buffer or heap.
// Close is idempotent.
func (s *Sampler) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	s.closed = true
	if s.sampleBuf != nil {
		releaseObject(s.sampleBuf)
		s.sampleBuf = nil
	}
	if s.heap != nil {
		releaseObject(s.heap)
		s.heap = nil
	}
	return nil
}

func releaseObject(obj objectivec.IObject) {
	if obj != nil && obj.GetID() != 0 {
		objectivec.ObjectFromID(obj.GetID()).Release()
	}
}
