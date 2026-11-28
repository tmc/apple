//go:build darwin

package ossync

import (
	"encoding/binary"
	"errors"
	"fmt"
	"sync/atomic"
	"time"
	"unsafe"
)

const (
	ringMagic   uint32 = 0x4F535247 // "OSRG"
	ringVersion uint32 = 1

	// RingHeaderSize is the byte size of the cache-line-padded control header
	// preceding the slot data in a [Ring] backing slice.
	//
	// Layout (128-byte cache-line separation for Apple Silicon):
	//   [0..128)   immutable metadata: magic, version, capacity, slotSize, flags
	//   [128..256) producer cache line: head (uint32), prodWait (uint32)
	//   [256..384) consumer cache line: tail (uint32), consWait (uint32)
	//   [384..)    capacity * slotSize bytes of slot storage
	RingHeaderSize = 384

	offHead     = 128
	offProdWait = 132
	offTail     = 256
	offConsWait = 260
)

// RingSize returns the total backing buffer size in bytes required for a [Ring]
// with the given power-of-two capacity and slotSize, or 0 if the parameters
// are invalid.
func RingSize(capacity, slotSize int) int {
	if !isPowerOfTwo(capacity) || slotSize <= 0 {
		return 0
	}
	n := int64(RingHeaderSize) + int64(capacity)*int64(slotSize)
	if n <= RingHeaderSize || n > int64(^uint(0)>>1) {
		return 0
	}
	return int(n)
}

func isPowerOfTwo(n int) bool {
	return n >= 2 && (n&(n-1)) == 0
}

// Ring is a lock-free single-producer, single-consumer (SPSC) ring buffer over
// a caller-supplied byte slice, using Darwin wait-on-address ([WaitUint32],
// [WaitTimeout], [WakeOne]) for blocking when empty or full.
//
// When backed by a shared mmap region and initialized with [Shared], one
// process may call [InitRing] and push items while another process calls
// [OpenRing] on the same mapping and pops items with zero copies through the
// kernel.
type Ring struct {
	buf      []byte
	slots    []byte
	capacity uint32
	mask     uint32
	slotSize int
	flags    Flags

	head     *uint32
	prodWait *uint32
	tail     *uint32
	consWait *uint32
}

// InitRing initializes a new [Ring] in buf with the given power-of-two capacity
// (at least 2) and fixed slotSize in bytes. buf must be at least
// [RingSize](capacity, slotSize) bytes long and 4-byte aligned.
func InitRing(buf []byte, capacity, slotSize int, flags Flags) (*Ring, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	if !flags.valid() {
		return nil, fmt.Errorf("%w: unknown flags %d", ErrInvalid, flags)
	}
	need := RingSize(capacity, slotSize)
	if need == 0 {
		return nil, fmt.Errorf("%w: capacity (%d) must be a power of 2 >= 2 and slotSize (%d) > 0", ErrInvalid, capacity, slotSize)
	}
	if len(buf) < need {
		return nil, fmt.Errorf("%w: buffer too small (%d < %d)", ErrInvalid, len(buf), need)
	}
	if uintptr(unsafe.Pointer(&buf[0]))&3 != 0 {
		return nil, fmt.Errorf("%w: buffer must be 4-byte aligned", ErrInvalid)
	}

	clear(buf[:RingHeaderSize])
	binary.LittleEndian.PutUint32(buf[0:4], ringMagic)
	binary.LittleEndian.PutUint32(buf[4:8], ringVersion)
	binary.LittleEndian.PutUint32(buf[8:12], uint32(capacity))
	binary.LittleEndian.PutUint32(buf[12:16], uint32(slotSize))
	binary.LittleEndian.PutUint32(buf[16:20], uint32(flags))

	return attachRing(buf, capacity, slotSize, flags), nil
}

// OpenRing attaches to an existing [Ring] previously initialized in buf by
// [InitRing] (potentially in another process sharing the same mmap).
func OpenRing(buf []byte) (*Ring, error) {
	if err := loadSymbols(); err != nil {
		return nil, err
	}
	if len(buf) < RingHeaderSize {
		return nil, fmt.Errorf("%w: buffer too small for ring header", ErrInvalid)
	}
	if uintptr(unsafe.Pointer(&buf[0]))&3 != 0 {
		return nil, fmt.Errorf("%w: buffer must be 4-byte aligned", ErrInvalid)
	}
	if magic := binary.LittleEndian.Uint32(buf[0:4]); magic != ringMagic {
		return nil, fmt.Errorf("%w: bad ring magic 0x%x", ErrInvalid, magic)
	}
	if ver := binary.LittleEndian.Uint32(buf[4:8]); ver != ringVersion {
		return nil, fmt.Errorf("%w: unsupported ring version %d", ErrInvalid, ver)
	}
	capacity := int(binary.LittleEndian.Uint32(buf[8:12]))
	slotSize := int(binary.LittleEndian.Uint32(buf[12:16]))
	flags := Flags(binary.LittleEndian.Uint32(buf[16:20]))
	if !flags.valid() {
		return nil, fmt.Errorf("%w: unknown ring flags %d", ErrInvalid, flags)
	}
	need := RingSize(capacity, slotSize)
	if need == 0 || len(buf) < need {
		return nil, fmt.Errorf("%w: invalid ring geometry (capacity=%d slotSize=%d len=%d)", ErrInvalid, capacity, slotSize, len(buf))
	}
	return attachRing(buf, capacity, slotSize, flags), nil
}

func attachRing(buf []byte, capacity, slotSize int, flags Flags) *Ring {
	base := unsafe.Pointer(&buf[0])
	return &Ring{
		buf:      buf,
		slots:    buf[RingHeaderSize : RingHeaderSize+capacity*slotSize],
		capacity: uint32(capacity),
		mask:     uint32(capacity - 1),
		slotSize: slotSize,
		flags:    flags,
		head:     (*uint32)(unsafe.Add(base, offHead)),
		prodWait: (*uint32)(unsafe.Add(base, offProdWait)),
		tail:     (*uint32)(unsafe.Add(base, offTail)),
		consWait: (*uint32)(unsafe.Add(base, offConsWait)),
	}
}

// Capacity returns the number of slots in the ring.
func (r *Ring) Capacity() int { return int(r.capacity) }

// SlotSize returns the byte size of each slot.
func (r *Ring) SlotSize() int { return r.slotSize }

// Flags returns the synchronization flags ([Local] or [Shared]) of the ring.
func (r *Ring) Flags() Flags { return r.flags }

// Len returns the approximate number of items currently queued in the ring.
func (r *Ring) Len() int {
	h := atomic.LoadUint32(r.head)
	t := atomic.LoadUint32(r.tail)
	return int(h - t)
}

// TryPush writes src into the next available slot without blocking.
// It reports false if the ring is full. len(src) must equal [Ring.SlotSize].
func (r *Ring) TryPush(src []byte) (bool, error) {
	if len(src) != r.slotSize {
		return false, fmt.Errorf("%w: push size %d != slot size %d", ErrInvalid, len(src), r.slotSize)
	}
	head := atomic.LoadUint32(r.head)
	tail := atomic.LoadUint32(r.tail)
	if head-tail >= r.capacity {
		return false, nil
	}
	r.writeSlot(head, src)
	return true, nil
}

// Push writes src into the ring, blocking until a slot is available.
// len(src) must equal [Ring.SlotSize].
func (r *Ring) Push(src []byte) error {
	if len(src) != r.slotSize {
		return fmt.Errorf("%w: push size %d != slot size %d", ErrInvalid, len(src), r.slotSize)
	}
	for {
		head := atomic.LoadUint32(r.head)
		tail := atomic.LoadUint32(r.tail)
		if head-tail < r.capacity {
			r.writeSlot(head, src)
			return nil
		}
		atomic.SwapUint32(r.prodWait, 1)
		tail = atomic.LoadUint32(r.tail)
		if head-tail >= r.capacity {
			err := WaitUint32(r.tail, tail, r.flags)
			atomic.StoreUint32(r.prodWait, 0)
			if err != nil && !errors.Is(err, ErrInterrupted) {
				return err
			}
		} else {
			atomic.StoreUint32(r.prodWait, 0)
		}
	}
}

// PushTimeout writes src into the ring, blocking up to timeout if the ring is
// full. It returns an error wrapping [ErrTimeout] if timeout elapses first.
func (r *Ring) PushTimeout(src []byte, timeout time.Duration) error {
	if len(src) != r.slotSize {
		return fmt.Errorf("%w: push size %d != slot size %d", ErrInvalid, len(src), r.slotSize)
	}
	if timeout <= 0 {
		return fmt.Errorf("%w: timeout must be positive", ErrInvalid)
	}
	deadline := time.Now().Add(timeout)
	for {
		head := atomic.LoadUint32(r.head)
		tail := atomic.LoadUint32(r.tail)
		if head-tail < r.capacity {
			r.writeSlot(head, src)
			return nil
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			return ErrTimeout
		}
		atomic.SwapUint32(r.prodWait, 1)
		tail = atomic.LoadUint32(r.tail)
		if head-tail >= r.capacity {
			err := WaitTimeout(r.tail, tail, rem, r.flags)
			atomic.StoreUint32(r.prodWait, 0)
			if err != nil && !errors.Is(err, ErrInterrupted) {
				return err
			}
		} else {
			atomic.StoreUint32(r.prodWait, 0)
		}
	}
}

// TryPop reads the next queued slot into dst without blocking.
// It reports false if the ring is empty. len(dst) must equal [Ring.SlotSize].
func (r *Ring) TryPop(dst []byte) (bool, error) {
	if len(dst) != r.slotSize {
		return false, fmt.Errorf("%w: pop size %d != slot size %d", ErrInvalid, len(dst), r.slotSize)
	}
	tail := atomic.LoadUint32(r.tail)
	head := atomic.LoadUint32(r.head)
	if head == tail {
		return false, nil
	}
	r.readSlot(tail, dst)
	return true, nil
}

// Pop reads the next queued slot into dst, blocking until an item is available.
// len(dst) must equal [Ring.SlotSize].
func (r *Ring) Pop(dst []byte) error {
	if len(dst) != r.slotSize {
		return fmt.Errorf("%w: pop size %d != slot size %d", ErrInvalid, len(dst), r.slotSize)
	}
	for {
		tail := atomic.LoadUint32(r.tail)
		head := atomic.LoadUint32(r.head)
		if head != tail {
			r.readSlot(tail, dst)
			return nil
		}
		atomic.SwapUint32(r.consWait, 1)
		head = atomic.LoadUint32(r.head)
		if head == tail {
			err := WaitUint32(r.head, head, r.flags)
			atomic.StoreUint32(r.consWait, 0)
			if err != nil && !errors.Is(err, ErrInterrupted) {
				return err
			}
		} else {
			atomic.StoreUint32(r.consWait, 0)
		}
	}
}

// PopTimeout reads the next queued slot into dst, blocking up to timeout if
// the ring is empty. It returns an error wrapping [ErrTimeout] and
// [syscall.ETIMEDOUT] if timeout elapses before an item arrives.
func (r *Ring) PopTimeout(dst []byte, timeout time.Duration) error {
	if len(dst) != r.slotSize {
		return fmt.Errorf("%w: pop size %d != slot size %d", ErrInvalid, len(dst), r.slotSize)
	}
	if timeout <= 0 {
		return fmt.Errorf("%w: timeout must be positive", ErrInvalid)
	}
	deadline := time.Now().Add(timeout)
	for {
		tail := atomic.LoadUint32(r.tail)
		head := atomic.LoadUint32(r.head)
		if head != tail {
			r.readSlot(tail, dst)
			return nil
		}
		rem := time.Until(deadline)
		if rem <= 0 {
			return ErrTimeout
		}
		atomic.SwapUint32(r.consWait, 1)
		head = atomic.LoadUint32(r.head)
		if head == tail {
			err := WaitTimeout(r.head, head, rem, r.flags)
			atomic.StoreUint32(r.consWait, 0)
			if err != nil && !errors.Is(err, ErrInterrupted) {
				return err
			}
		} else {
			atomic.StoreUint32(r.consWait, 0)
		}
	}
}

func (r *Ring) writeSlot(head uint32, src []byte) {
	off := int(head&r.mask) * r.slotSize
	copy(r.slots[off:off+r.slotSize], src)
	atomic.StoreUint32(r.head, head+1)
	if atomic.LoadUint32(r.consWait) != 0 {
		_ = WakeOne(r.head, r.flags)
	}
}

func (r *Ring) readSlot(tail uint32, dst []byte) {
	off := int(tail&r.mask) * r.slotSize
	copy(dst, r.slots[off:off+r.slotSize])
	atomic.StoreUint32(r.tail, tail+1)
	if atomic.LoadUint32(r.prodWait) != 0 {
		_ = WakeOne(r.tail, r.flags)
	}
}
