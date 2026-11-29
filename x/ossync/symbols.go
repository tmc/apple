//go:build darwin

package ossync

import (
	"errors"
	"fmt"
	"sync"
	"syscall"

	"github.com/ebitengine/purego"
)

var (
	// ErrTimeout reports that a timed wait expired (ETIMEDOUT).
	ErrTimeout = errors.New("ossync: wait timed out")

	// ErrInterrupted reports that a wait returned early due to a signal or
	// spurious wakeup (EINTR). Callers should re-check the guarded value
	// before retrying.
	ErrInterrupted = errors.New("ossync: wait interrupted")

	// ErrFault reports that the kernel could not read the wait address (EFAULT).
	ErrFault = errors.New("ossync: address fault")

	// ErrInvalid reports an invalid argument such as a nil or misaligned
	// address, non-positive timeout, invalid ring parameters, or mismatched
	// wait/wake flags (EINVAL).
	ErrInvalid = errors.New("ossync: invalid argument")

	// ErrUnsupported reports that required Darwin synchronization symbols
	// are unavailable on this macOS version (os_sync_wait_on_address requires
	// macOS 14.4 or later).
	ErrUnsupported = errors.New("ossync: unsupported on this system")
)

var (
	symsOnce           sync.Once
	symsErr            error
	unfairLockFlagsOK  bool
	fnError            func() *int32
)

func loadSymbols() error {
	symsOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			lib = purego.RTLD_DEFAULT
		}

		addr, err := purego.Dlsym(lib, "__error")
		if err != nil || addr == 0 {
			symsErr = ErrUnsupported
			return
		}
		purego.RegisterFunc(&fnError, addr)

		// Verify macOS 14.4+ wait-on-address symbols exist before calling into
		// github.com/tmc/apple/os, whose generated wrappers panic on missing symbols.
		for _, name := range []string{
			"os_sync_wait_on_address",
			"os_sync_wait_on_address_with_timeout",
			"os_sync_wake_by_address_any",
			"os_sync_wake_by_address_all",
		} {
			sym, err := purego.Dlsym(lib, name)
			if err != nil || sym == 0 {
				symsErr = ErrUnsupported
				return
			}
		}

		if sym, err := purego.Dlsym(lib, "os_unfair_lock_lock_with_flags"); err == nil && sym != 0 {
			unfairLockFlagsOK = true
		}
	})
	return symsErr
}

// getErrno reads the calling OS thread's errno via __error().
// The caller must hold runtime.LockOSThread().
func getErrno() syscall.Errno {
	return syscall.Errno(*fnError())
}

// clearErrno resets the calling OS thread's errno to 0.
// The caller must hold runtime.LockOSThread().
func clearErrno() {
	*fnError() = 0
}

func classifyErrno(e syscall.Errno) error {
	switch e {
	case syscall.ETIMEDOUT:
		return fmt.Errorf("%w: %w", ErrTimeout, e)
	case syscall.EINTR:
		return fmt.Errorf("%w: %w", ErrInterrupted, e)
	case syscall.EFAULT:
		return fmt.Errorf("%w: %w", ErrFault, e)
	case syscall.EINVAL:
		return fmt.Errorf("%w: %w", ErrInvalid, e)
	default:
		return fmt.Errorf("ossync: %w", e)
	}
}
