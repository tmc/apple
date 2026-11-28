//go:build darwin

package ossync

import (
	"fmt"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"github.com/tmc/apple/os"
)

// Flags controls whether wait and wake operations apply to a single process
// or to shared memory mapped into multiple processes.
type Flags uint32

const (
	// Local restricts wait/wake to threads in the current process.
	Local Flags = Flags(os.OSSyncWaitOnAddressNone)

	// Shared enables cross-process wait/wake on an address inside a shared
	// memory mapping (such as MAP_SHARED mmap).
	Shared Flags = Flags(os.OSSyncWaitOnAddressShared)
)

// Word is an integer type supported by Darwin's wait-on-address APIs
// (32-bit or 64-bit).
type Word interface {
	~uint32 | ~uint64
}

func (f Flags) valid() bool {
	return f == Local || f == Shared
}

func (f Flags) waitFlags() os.OSSyncWaitOnAddressFlags {
	if f == Shared {
		return os.OSSyncWaitOnAddressShared
	}
	return os.OSSyncWaitOnAddressNone
}

func (f Flags) wakeFlags() os.OSSyncWakeByAddressFlags {
	if f == Shared {
		return os.OSSyncWakeByAddressShared
	}
	return os.OSSyncWakeByAddressNone
}

// WaitUint32 atomically compares *addr with expected and blocks the calling
// goroutine until woken by [WakeOne] or [WakeAll], or until *addr differs from
// expected.
//
// It returns nil on a wake or value mismatch, or an error wrapping
// [ErrInterrupted], [ErrFault], [ErrInvalid], or [ErrUnsupported].
func WaitUint32(addr *uint32, expected uint32, flags Flags) error {
	return waitOnAddress(unsafe.Pointer(addr), uint64(expected), 4, flags)
}

// WaitUint64 atomically compares *addr with expected and blocks the calling
// goroutine until woken by [WakeOne] or [WakeAll], or until *addr differs from
// expected.
//
// It returns nil on a wake or value mismatch, or an error wrapping
// [ErrInterrupted], [ErrFault], [ErrInvalid], or [ErrUnsupported].
func WaitUint64(addr *uint64, expected uint64, flags Flags) error {
	return waitOnAddress(unsafe.Pointer(addr), expected, 8, flags)
}

// WaitTimeout atomically compares *addr with expected and blocks until woken,
// until *addr differs from expected, or until timeout elapses.
//
// If timeout expires before a wake, WaitTimeout returns an error wrapping
// [ErrTimeout] and [syscall.ETIMEDOUT]. A non-positive timeout returns
// [ErrInvalid].
func WaitTimeout[T Word](addr *T, expected T, timeout time.Duration, flags Flags) error {
	if timeout <= 0 {
		return fmt.Errorf("%w: timeout must be positive", ErrInvalid)
	}
	size := unsafe.Sizeof(*addr)
	return waitOnAddressTimeout(unsafe.Pointer(addr), uint64(expected), size, timeout, flags)
}

// WakeOne wakes at most one waiter blocked on addr.
// If no waiter is currently blocked on addr (ENOENT), WakeOne returns nil.
func WakeOne[T Word](addr *T, flags Flags) error {
	return wakeByAddress(unsafe.Pointer(addr), unsafe.Sizeof(*addr), flags, false)
}

// WakeAll wakes all waiters blocked on addr.
// If no waiters are currently blocked on addr (ENOENT), WakeAll returns nil.
func WakeAll[T Word](addr *T, flags Flags) error {
	return wakeByAddress(unsafe.Pointer(addr), unsafe.Sizeof(*addr), flags, true)
}

func validateAddr(addr unsafe.Pointer, size uintptr, flags Flags) error {
	if addr == nil {
		return fmt.Errorf("%w: nil address", ErrInvalid)
	}
	if size != 4 && size != 8 {
		return fmt.Errorf("%w: unsupported size %d", ErrInvalid, size)
	}
	if uintptr(addr)&(size-1) != 0 {
		return fmt.Errorf("%w: misaligned %d-byte address", ErrInvalid, size)
	}
	if !flags.valid() {
		return fmt.Errorf("%w: unknown flags %d", ErrInvalid, flags)
	}
	return nil
}

func waitOnAddress(addr unsafe.Pointer, expected uint64, size uintptr, flags Flags) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	if err := validateAddr(addr, size, flags); err != nil {
		return err
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	clearErrno()
	ret := os.OSSyncWaitOnAddress(addr, expected, size, flags.waitFlags())
	if ret >= 0 {
		return nil
	}
	return classifyErrno(getErrno())
}

func waitOnAddressTimeout(addr unsafe.Pointer, expected uint64, size uintptr, timeout time.Duration, flags Flags) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	if err := validateAddr(addr, size, flags); err != nil {
		return err
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	clearErrno()
	ret := os.OSSyncWaitOnAddressWithTimeout(
		addr,
		expected,
		size,
		flags.waitFlags(),
		os.OSClockMachAbsoluteTime,
		uint64(timeout.Nanoseconds()),
	)
	if ret >= 0 {
		return nil
	}
	return classifyErrno(getErrno())
}

func wakeByAddress(addr unsafe.Pointer, size uintptr, flags Flags, all bool) error {
	if err := loadSymbols(); err != nil {
		return err
	}
	if err := validateAddr(addr, size, flags); err != nil {
		return err
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	clearErrno()
	var ret int32
	if all {
		ret = os.OSSyncWakeByAddressAll(addr, size, flags.wakeFlags())
	} else {
		ret = os.OSSyncWakeByAddressAny(addr, size, flags.wakeFlags())
	}
	if ret >= 0 {
		return nil
	}
	e := getErrno()
	if e == syscall.ENOENT {
		return nil
	}
	return classifyErrno(e)
}
