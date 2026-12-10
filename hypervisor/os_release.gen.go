// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	osReleaseOnce sync.Once
	_osRelease    func(object unsafe.Pointer)
	_osReleaseErr error
)

func initOSRelease() {
	osReleaseOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			_osReleaseErr = fmt.Errorf("Hypervisor: load libSystem for os_release: %w", err)
			return
		}
		registerFunc(&_osRelease, &_osReleaseErr, lib, "os_release", "10.10")
	})
}

// TryOSRelease releases a retained Hypervisor os_object (such as objects
// returned by [HVVmConfigCreate], [HVVCPUConfigCreate], [HVGICConfigCreate],
// and [HVGICStateCreate]). Passing nil is a no-op.
//
// It returns an error instead of panicking if os_release is unavailable at run time.
//
// os_release is exported by /usr/lib/libSystem.B.dylib rather than
// Hypervisor.framework.
func TryOSRelease(object unsafe.Pointer) error {
	if object == nil {
		return nil
	}
	initOSRelease()
	if _osRelease == nil {
		return symbolCallError("os_release", "10.10", _osReleaseErr)
	}
	_osRelease(object)
	return nil
}

// OSRelease releases a retained Hypervisor os_object (such as objects
// returned by [HVVmConfigCreate], [HVVCPUConfigCreate], [HVGICConfigCreate],
// and [HVGICStateCreate]). Passing nil is a no-op.
//
// It panics if os_release is unavailable at run time; use [TryOSRelease] to get
// an error instead.
func OSRelease(object unsafe.Pointer) {
	if err := TryOSRelease(object); err != nil {
		panic(err)
	}
}
