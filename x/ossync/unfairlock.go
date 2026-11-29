//go:build darwin

package ossync

import (
	"runtime"
	"unsafe"

	"github.com/tmc/apple/os"
)

// noCopy may be added to structs which must not be copied after the first use.
// See https://golang.org/issues/8005#issuecomment-190753527.
type noCopy struct{}

func (*noCopy) Lock()   {}
func (*noCopy) Unlock() {}

// UnfairLock is a mutual exclusion lock backed by Darwin's os_unfair_lock.
// The zero value is an unlocked lock ready for use.
//
// Because os_unfair_lock records the owning OS thread in the kernel for
// priority inheritance, [UnfairLock.Lock] and a successful [UnfairLock.TryLock]
// pin the calling goroutine to its OS thread with [runtime.LockOSThread], and
// [UnfairLock.Unlock] releases that pin. Unlock must be called from the same
// goroutine that acquired the lock.
//
// An UnfairLock must not be copied after first use.
type UnfairLock struct {
	_    noCopy
	lock os.OSUnfairLockS
}

// Lock acquires the lock, blocking until it is available.
func (l *UnfairLock) Lock() {
	runtime.LockOSThread()
	os.OSUnfairLockLock(unsafe.Pointer(&l.lock))
}

// LockAdaptive acquires the lock using OS_UNFAIR_LOCK_FLAG_ADAPTIVE_SPIN when
// supported (macOS 15+), falling back to [UnfairLock.Lock] on earlier systems.
func (l *UnfairLock) LockAdaptive() {
	_ = loadSymbols()
	runtime.LockOSThread()
	if unfairLockFlagsOK {
		os.OSUnfairLockLockWithFlags(unsafe.Pointer(&l.lock), os.OSUnfairLockFlagAdaptiveSpin)
		return
	}
	os.OSUnfairLockLock(unsafe.Pointer(&l.lock))
}

// TryLock attempts to acquire the lock without blocking. It reports whether
// the lock was acquired.
func (l *UnfairLock) TryLock() bool {
	runtime.LockOSThread()
	if !os.OSUnfairLockTrylock(unsafe.Pointer(&l.lock)) {
		runtime.UnlockOSThread()
		return false
	}
	return true
}

// Unlock releases the lock. It must be called by the goroutine holding l.
func (l *UnfairLock) Unlock() {
	os.OSUnfairLockUnlock(unsafe.Pointer(&l.lock))
	runtime.UnlockOSThread()
}
