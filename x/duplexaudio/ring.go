//go:build darwin

package duplexaudio

import "sync/atomic"

const defaultRingCapacity = 1024

// RingBuffer is a lock-free single-producer, single-consumer ring buffer of
// float32 audio samples.
//
// One producer goroutine calls [RingBuffer.Write] while one consumer (typically
// a Core Audio render callback or real-time worker) calls [RingBuffer.Read].
// Any goroutine may call [RingBuffer.Flush] to discard queued samples for
// instant barge-in silence; the consumer observes the flush watermark on its
// next [RingBuffer.Read] without racing against concurrent writes.
//
// [RingBuffer.Write], [RingBuffer.Read], and [RingBuffer.Flush] perform zero
// heap allocations. The zero value is not usable; create one with
// [NewRingBuffer].
type RingBuffer struct {
	buf  []float32
	mask uint64
	cap  uint64

	// Pad atomic cursors onto separate 64-byte cache lines to avoid false
	// sharing between producer, consumer, and barge-in control threads.
	_         [64]byte
	head      atomic.Uint64 // consumer read index (monotonically increasing)
	_         [56]byte
	tail      atomic.Uint64 // producer write index (monotonically increasing)
	_         [56]byte
	flushTo   atomic.Uint64 // barge-in flush watermark (monotonically increasing)
	_         [56]byte
	underruns atomic.Uint64
	overruns  atomic.Uint64
	flushes   atomic.Uint64
}

// NewRingBuffer allocates a lock-free float32 ring buffer with at least
// capacity samples. Capacity is rounded up to a power of two (minimum 2).
// If capacity <= 0, a default capacity of 1024 samples is used.
func NewRingBuffer(capacity int) *RingBuffer {
	if capacity <= 0 {
		capacity = defaultRingCapacity
	}
	n := nextPowerOfTwo(capacity)
	return &RingBuffer{
		buf:  make([]float32, n),
		mask: uint64(n - 1),
		cap:  uint64(n),
	}
}

func nextPowerOfTwo(n int) int {
	if n < 2 {
		return 2
	}
	p := 2
	for p < n {
		p <<= 1
	}
	return p
}

// Capacity returns the usable sample capacity of the ring buffer.
func (r *RingBuffer) Capacity() int {
	if r == nil {
		return 0
	}
	return int(r.cap)
}

// Available returns the number of unread, unflushed samples currently queued.
func (r *RingBuffer) Available() int {
	if r == nil {
		return 0
	}
	head := r.head.Load()
	flushTo := r.flushTo.Load()
	if flushTo > head {
		head = flushTo
	}
	tail := r.tail.Load()
	if tail <= head {
		return 0
	}
	return int(tail - head)
}

// Free returns the number of sample slots that can be written immediately
// without overwriting unread data.
func (r *RingBuffer) Free() int {
	if r == nil {
		return 0
	}
	head := r.head.Load()
	tail := r.tail.Load()
	used := tail - head
	if used >= r.cap {
		return 0
	}
	return int(r.cap - used)
}

// Write copies as many samples from src as fit into the ring buffer and returns
// the number of samples written. If len(src) exceeds available free space, the
// excess samples are dropped and [RingBuffer.Overruns] is incremented.
//
// Write performs zero allocations and is safe to call concurrently with one
// [RingBuffer.Read] caller and any [RingBuffer.Flush] caller.
func (r *RingBuffer) Write(src []float32) int {
	if r == nil || len(src) == 0 {
		return 0
	}
	head := r.head.Load()
	tail := r.tail.Load()
	used := tail - head
	if used >= r.cap {
		r.overruns.Add(1)
		return 0
	}
	free := int(r.cap - used)
	n := len(src)
	if n > free {
		n = free
		r.overruns.Add(1)
	}

	idx := int(tail & r.mask)
	first := int(r.cap) - idx
	if first > n {
		first = n
	}
	copy(r.buf[idx:idx+first], src[:first])
	if n > first {
		copy(r.buf[:n-first], src[first:n])
	}

	r.tail.Store(tail + uint64(n))
	return n
}

// Read drains up to len(dst) samples into dst and returns the number of
// non-silent samples read. If fewer than len(dst) samples are available, the
// remaining elements of dst are zero-filled (silence).
//
// If a [RingBuffer.Flush] occurred, Read advances past all flushed samples and
// outputs silence for any shortfall without counting the flush itself as an
// underrun. Normal short reads increment [RingBuffer.Underruns].
//
// Read performs zero allocations and is safe for real-time audio callbacks.
func (r *RingBuffer) Read(dst []float32) int {
	if r == nil {
		return 0
	}
	head := r.head.Load()
	flushTo := r.flushTo.Load()
	flushedNow := false
	if flushTo > head {
		head = flushTo
		r.head.Store(head)
		flushedNow = true
	}
	if len(dst) == 0 {
		return 0
	}

	tail := r.tail.Load()
	var avail int
	if tail > head {
		avail = int(tail - head)
	}
	if avail == 0 {
		clear(dst)
		if !flushedNow {
			r.underruns.Add(1)
		}
		return 0
	}

	n := len(dst)
	if n > avail {
		n = avail
	}

	idx := int(head & r.mask)
	first := int(r.cap) - idx
	if first > n {
		first = n
	}
	copy(dst[:first], r.buf[idx:idx+first])
	if n > first {
		copy(dst[first:n], r.buf[:n-first])
	}

	// Check if a concurrent Flush arrived while copying. If so, silence dst
	// and advance head to the flush watermark.
	if newFlush := r.flushTo.Load(); newFlush > head {
		clear(dst)
		r.head.Store(newFlush)
		return 0
	}

	r.head.Store(head + uint64(n))
	if n < len(dst) {
		clear(dst[n:])
		if !flushedNow {
			r.underruns.Add(1)
		}
	}
	return n
}

// Flush immediately discards all queued samples by advancing the atomic flush
// watermark to the current write cursor. [RingBuffer.Available] drops to 0
// immediately and the next [RingBuffer.Read] emits silence.
//
// Flush returns the number of queued samples discarded, performs zero
// allocations, and is safe to call concurrently with [RingBuffer.Write] and
// [RingBuffer.Read].
func (r *RingBuffer) Flush() int {
	if r == nil {
		return 0
	}
	tail := r.tail.Load()
	for {
		head := r.head.Load()
		cur := r.flushTo.Load()
		eff := head
		if cur > eff {
			eff = cur
		}
		if tail <= eff {
			return 0
		}
		if r.flushTo.CompareAndSwap(cur, tail) {
			r.flushes.Add(1)
			return int(tail - eff)
		}
	}
}

// Underruns returns the number of [RingBuffer.Read] calls that encountered
// fewer samples than requested (excluding intentional [RingBuffer.Flush]
// silences).
func (r *RingBuffer) Underruns() uint64 {
	if r == nil {
		return 0
	}
	return r.underruns.Load()
}

// Overruns returns the number of [RingBuffer.Write] calls that dropped samples
// because the ring buffer was full.
func (r *RingBuffer) Overruns() uint64 {
	if r == nil {
		return 0
	}
	return r.overruns.Load()
}

// Flushes returns the number of [RingBuffer.Flush] calls that discarded at
// least one queued sample.
func (r *RingBuffer) Flushes() uint64 {
	if r == nil {
		return 0
	}
	return r.flushes.Load()
}
