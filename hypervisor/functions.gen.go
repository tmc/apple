// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/internal/appleffi"
)

type unavailableSymbolError struct {
	symbol     string
	introduced string
	cause      error
}

func (e *unavailableSymbolError) Error() string {
	if e == nil {
		return ""
	}
	if e.introduced != "" {
		return fmt.Sprintf("Hypervisor: symbol %s unavailable on this system (introduced in macOS %s)", e.symbol, e.introduced)
	}
	return fmt.Sprintf("Hypervisor: symbol %s unavailable on this system", e.symbol)
}

func (e *unavailableSymbolError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.cause
}

func missingSymbolError(name, introduced string, cause error) error {
	return &unavailableSymbolError{
		symbol:     name,
		introduced: introduced,
		cause:      cause,
	}
}

func symbolCallError(name, introduced string, err error) error {
	if err != nil {
		return err
	}
	if frameworkHandle == 0 {
		return fmt.Errorf("Hypervisor: symbol %s unavailable because the framework could not be loaded", name)
	}
	return missingSymbolError(name, introduced, nil)
}

// registerFunc resolves a framework symbol and registers it as a Go function.
func registerFunc(fptr any, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	defer func() {
		if r := recover(); r != nil {
			*errDst = fmt.Errorf("Hypervisor: register symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	*errDst = nil
}

// registerSymbol resolves a framework symbol and stores its raw address.
func registerSymbol(dst *uintptr, errDst *error, handle uintptr, name, introduced string) {
	sym, err := purego.Dlsym(handle, name)
	if err != nil || sym == 0 {
		*errDst = missingSymbolError(name, introduced, err)
		return
	}
	*dst = sym
	*errDst = nil
}

// SymbolAddress returns the address of name in Hypervisor, whether or not
// this package generated a binding for it.
//
// What is generated is bounded by what is documented, and for a private
// framework that is whatever a manifest happened to enumerate. The dylib
// usually exports far more. Without this, a symbol nobody wrote down is
// unreachable from a package that has already loaded the image holding it, and
// the generated surface becomes a ceiling instead of a floor.
//
// The lookup is scoped to this framework's handle, not RTLD_DEFAULT, so a
// symbol some other loaded image exports is not reported as this one's.
func SymbolAddress(name string) (uintptr, error) {
	if frameworkHandle == 0 {
		return 0, fmt.Errorf("Hypervisor: symbol %s unavailable because the framework could not be loaded", name)
	}
	sym, err := purego.Dlsym(frameworkHandle, name)
	if err != nil || sym == 0 {
		return 0, missingSymbolError(name, "", err)
	}
	return sym, nil
}

// SymbolAvailable reports whether the Hypervisor C symbol name was resolved
// in the loaded framework at startup.
func SymbolAvailable(name string) bool {
	_, err := SymbolAddress(name)
	return err == nil
}

// SymbolError returns the error from resolving the Hypervisor C symbol name,
// or nil if the symbol is available.
func SymbolError(name string) error {
	_, err := SymbolAddress(name)
	return err
}

// BindFunc binds the Hypervisor symbol name into fptr, which must be a
// pointer to a func variable.
//
// The caller supplies the signature, and nothing checks it. A dylib records no
// argument count or types for a C symbol, so a wrong signature here is not a
// type error: it is the wrong number of machine words moved on a live stack,
// and the failure surfaces somewhere else entirely. Prefer a generated binding,
// whose signature carries recorded evidence, and reach for this only for a
// symbol that has none.
// purego.RegisterFunc panics on a signature it cannot lower; that is recovered
// and returned, because an escape hatch that takes down the process on a
// mistyped experiment is not one anybody can experiment with.
func BindFunc(fptr any, name string) (err error) {
	sym, err := SymbolAddress(name)
	if err != nil {
		return err
	}
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("Hypervisor: bind symbol %s: %v", name, r)
		}
	}()
	purego.RegisterFunc(fptr, sym)
	return nil
}

func ffiBoolToUintptr(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

var (
	_osReleaseOnce sync.Once
	_osReleaseSym  uintptr
	_osReleaseErr  error
)

func initOSRelease() {
	_osReleaseOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libSystem.B.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			_osReleaseErr = fmt.Errorf("Hypervisor: load /usr/lib/libSystem.B.dylib for os_release: %w", err)
			return
		}
		registerSymbol(&_osReleaseSym, &_osReleaseErr, lib, "os_release", "10.10")
	})
}

// OSRelease releases a retained Hypervisor os_object (such as objects
// returned by [HVVmConfigCreate], [HVVCPUConfigCreate], [HVGICConfigCreate],
// and [HVGICStateCreate]). Passing nil is a no-op.
//
// os_release is exported by /usr/lib/libSystem.B.dylib rather than
// Hypervisor.framework.
func OSRelease(object unsafe.Pointer) {
	if object == nil {
		return
	}
	initOSRelease()
	if _osReleaseSym == 0 {
		panic(symbolCallError("os_release", "10.10", _osReleaseErr))
	}
	appleffi.Call1(_osReleaseSym, uintptr(object))
}

var _hVVmAllocateSymbol uintptr
var _hVVmAllocateErr error

// HVVmAllocate.
//
// Introduced in macOS 12.1.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_allocate(_:_:_:)
func HVVmAllocate(uvap unsafe.Pointer, size uintptr, flags HVAllocateFlags) HVReturn {
	if _hVVmAllocateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmAllocateSymbol, uintptr(uvap), size, uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmDeallocateSymbol uintptr
var _hVVmDeallocateErr error

// HVVmDeallocate.
//
// Introduced in macOS 12.1.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_deallocate(_:_:)
func HVVmDeallocate(uva unsafe.Pointer, size uintptr) HVReturn {
	if _hVVmDeallocateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmDeallocateSymbol, uintptr(uva), size)
	return HVReturn(_r1)
}

var _hVVmDestroySymbol uintptr
var _hVVmDestroyErr error

// HVVmDestroy destroys the VM instance associated with the current process.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_destroy()
func HVVmDestroy() HVReturn {
	if _hVVmDestroySymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call0(_hVVmDestroySymbol)
	return HVReturn(_r1)
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_hVVmAllocateSymbol, &_hVVmAllocateErr, frameworkHandle, "hv_vm_allocate", "12.1")
	registerSymbol(&_hVVmDeallocateSymbol, &_hVVmDeallocateErr, frameworkHandle, "hv_vm_deallocate", "12.1")
	registerSymbol(&_hVVmDestroySymbol, &_hVVmDestroyErr, frameworkHandle, "hv_vm_destroy", "11.0")
}
