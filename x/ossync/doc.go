//go:build darwin

// Package ossync provides zero-cgo Go bindings for Darwin's futex-equivalent
// wait-on-address primitives (os_sync_wait_on_address, macOS 14.4+) and
// os_unfair_lock, along with a lock-free cross-process [Ring] over shared
// memory.
//
// All blocking wait operations pin the calling goroutine with
// [runtime.LockOSThread] so thread-local errno can be read accurately via
// __error() and classified into [ErrTimeout], [ErrInterrupted], [ErrFault],
// or [ErrInvalid].
//
// Pass [Local] when synchronizing threads within a single process, or [Shared]
// when synchronizing across processes over a shared mmap region. The same
// [Flags] value and word size (4 or 8 bytes) must be used for matching wait
// and wake calls on an address.
//
// Basic usage:
//
//	var state uint32
//	go func() {
//		atomic.StoreUint32(&state, 1)
//		_ = ossync.WakeOne(&state, ossync.Local)
//	}()
//	for atomic.LoadUint32(&state) == 0 {
//		if err := ossync.WaitUint32(&state, 0, ossync.Local); err != nil && !errors.Is(err, ossync.ErrInterrupted) {
//			log.Fatal(err)
//		}
//	}
package ossync
