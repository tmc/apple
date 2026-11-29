//go:build darwin

package daemon

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"

	cf "github.com/tmc/apple/corefoundation"
)

// SleepAssertionKind selects the IOKit power management assertion type
// passed to IOPMAssertionCreateWithName.
type SleepAssertionKind string

const (
	// PreventUserIdleSystemSleep prevents the system from sleeping due to
	// user inactivity while allowing the display to dim or sleep.
	PreventUserIdleSystemSleep SleepAssertionKind = "PreventUserIdleSystemSleep"

	// PreventSystemSleep prevents the system from entering sleep.
	PreventSystemSleep SleepAssertionKind = "PreventSystemSleep"
)

const (
	iopmAssertionLevelOn uint32 = 255
	ioReturnSuccess      int32  = 0
)

var (
	iopmOnce sync.Once
	iopmErr  error

	iopmAssertionCreateWithName func(assertionType cf.CFStringRef, assertionLevel uint32, assertionName cf.CFStringRef, assertionID *uint32) int32
	iopmAssertionRelease        func(assertionID uint32) int32
)

func iopmInit() error {
	iopmOnce.Do(func() {
		lib, err := purego.Dlopen("/System/Library/Frameworks/IOKit.framework/IOKit", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			iopmErr = fmt.Errorf("daemon: load IOKit: %w", err)
			return
		}
		for _, s := range []struct {
			name string
			fn   any
		}{
			{"IOPMAssertionCreateWithName", &iopmAssertionCreateWithName},
			{"IOPMAssertionRelease", &iopmAssertionRelease},
		} {
			if _, err := purego.Dlsym(lib, s.name); err != nil {
				iopmErr = fmt.Errorf("daemon: resolve %s: %w", s.name, err)
				return
			}
			purego.RegisterLibFunc(s.fn, lib, s.name)
		}
	})
	return iopmErr
}

// Assertion represents an active IOKit power management assertion created
// with IOPMAssertionCreateWithName.
// Call [Assertion.Release] when the assertion is no longer needed.
// A zero Assertion is not usable; construct one with [AcquireSleepAssertion].
type Assertion struct {
	mu       sync.Mutex
	id       uint32
	kind     SleepAssertionKind
	name     string
	released bool
}

// AcquireSleepAssertion creates an active IOKit sleep assertion of the given
// kind and human-readable name. The assertion appears in "pmset -g assertions"
// until [Assertion.Release] is called or the process exits.
func AcquireSleepAssertion(kind SleepAssertionKind, name string) (*Assertion, error) {
	switch kind {
	case PreventUserIdleSystemSleep, PreventSystemSleep:
	default:
		return nil, fmt.Errorf("daemon: unsupported sleep assertion kind %q", kind)
	}
	if name == "" {
		return nil, errors.New("daemon: assertion name must not be empty")
	}
	if err := iopmInit(); err != nil {
		return nil, err
	}

	typeRef := cfString(string(kind))
	if typeRef == 0 {
		return nil, errors.New("daemon: allocate CFString for assertion type")
	}
	defer cf.CFRelease(cfPtr(uintptr(typeRef)))

	nameRef := cfString(name)
	if nameRef == 0 {
		return nil, errors.New("daemon: allocate CFString for assertion name")
	}
	defer cf.CFRelease(cfPtr(uintptr(nameRef)))

	var id uint32
	if ret := iopmAssertionCreateWithName(typeRef, iopmAssertionLevelOn, nameRef, &id); ret != ioReturnSuccess {
		return nil, fmt.Errorf("daemon: IOPMAssertionCreateWithName(%s): IOReturn 0x%x", kind, uint32(ret))
	}
	return &Assertion{
		id:   id,
		kind: kind,
		name: name,
	}, nil
}

// ID returns the IOKit IOPMAssertionID assigned to this assertion.
func (a *Assertion) ID() uint32 {
	if a == nil {
		return 0
	}
	return a.id
}

// Kind returns the [SleepAssertionKind] requested when acquiring the assertion.
func (a *Assertion) Kind() SleepAssertionKind {
	if a == nil {
		return ""
	}
	return a.kind
}

// Name returns the human-readable assertion name.
func (a *Assertion) Name() string {
	if a == nil {
		return ""
	}
	return a.name
}

// Release releases the IOKit power management assertion.
// Release is safe to call multiple times or concurrently.
func (a *Assertion) Release() error {
	if a == nil {
		return nil
	}
	a.mu.Lock()
	if a.released {
		a.mu.Unlock()
		return nil
	}
	a.released = true
	id := a.id
	a.mu.Unlock()

	if ret := iopmAssertionRelease(id); ret != ioReturnSuccess {
		return fmt.Errorf("daemon: IOPMAssertionRelease(%d): IOReturn 0x%x", id, uint32(ret))
	}
	return nil
}

func cfString(s string) cf.CFStringRef {
	return cf.CFStringCreateWithCString(0, s, uint32(cf.KCFStringEncodingUTF8))
}

func cfPtr(ref uintptr) cf.CFTypeRef {
	return *(*cf.CFTypeRef)(unsafe.Pointer(&ref))
}
