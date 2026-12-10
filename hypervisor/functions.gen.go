// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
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

var directSyscallArgsPool = sync.Pool{
	New: func() any { return new([8]uintptr) },
}

func directSyscallBool(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

var _hVGICConfigCreateSymbol uintptr
var _hVGICConfigCreateErr error

// TryHVGICConfigCreate is like [HVGICConfigCreate] but returns an error
// instead of panicking if hv_gic_config_create is unavailable at run time.
func TryHVGICConfigCreate() (unsafe.Pointer, error) {
	if _hVGICConfigCreateSymbol == 0 {
		return nil, symbolCallError("hv_gic_config_create", "15.0", _hVGICConfigCreateErr)
	}
	_r1, _, _ := purego.SyscallN(_hVGICConfigCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// HVGICConfigCreate creates a generic interrupt controller (GIC) configuration object.
//
// It panics if hv_gic_config_create is unavailable at run time;
// use [TryHVGICConfigCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_create()
func HVGICConfigCreate() unsafe.Pointer {
	result, callErr := TryHVGICConfigCreate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICConfigSetDistributorBaseSymbol uintptr
var _hVGICConfigSetDistributorBaseErr error

// TryHVGICConfigSetDistributorBase is like [HVGICConfigSetDistributorBase] but returns an error
// instead of panicking if hv_gic_config_set_distributor_base is unavailable at run time.
func TryHVGICConfigSetDistributorBase(config unsafe.Pointer, distributor_base_address HVIPA) (HVReturn, error) {
	if _hVGICConfigSetDistributorBaseSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_config_set_distributor_base", "15.0", _hVGICConfigSetDistributorBaseErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(distributor_base_address)
	_r1, _, _ := purego.SyscallN(_hVGICConfigSetDistributorBaseSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVGICConfigSetDistributorBase sets the generic interrupt controller (GIC) distributor region’s base address.
//
// It panics if hv_gic_config_set_distributor_base is unavailable at run time;
// use [TryHVGICConfigSetDistributorBase] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_distributor_base(_:_:)
func HVGICConfigSetDistributorBase(config unsafe.Pointer, distributor_base_address HVIPA) HVReturn {
	result, callErr := TryHVGICConfigSetDistributorBase(config, distributor_base_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICConfigSetMsiInterruptRangeSymbol uintptr
var _hVGICConfigSetMsiInterruptRangeErr error

// TryHVGICConfigSetMsiInterruptRange is like [HVGICConfigSetMsiInterruptRange] but returns an error
// instead of panicking if hv_gic_config_set_msi_interrupt_range is unavailable at run time.
func TryHVGICConfigSetMsiInterruptRange(config unsafe.Pointer, msi_intid_base uint32, msi_intid_count uint32) (HVReturn, error) {
	if _hVGICConfigSetMsiInterruptRangeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_config_set_msi_interrupt_range", "15.0", _hVGICConfigSetMsiInterruptRangeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(msi_intid_base)
	_args[2] = uintptr(msi_intid_count)
	_r1, _, _ := purego.SyscallN(_hVGICConfigSetMsiInterruptRangeSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVGICConfigSetMsiInterruptRange sets the range of message signaled interrupts (MSIs) the generic interrupt controller supports.
//
// It panics if hv_gic_config_set_msi_interrupt_range is unavailable at run time;
// use [TryHVGICConfigSetMsiInterruptRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_msi_interrupt_range(_:_:_:)
func HVGICConfigSetMsiInterruptRange(config unsafe.Pointer, msi_intid_base uint32, msi_intid_count uint32) HVReturn {
	result, callErr := TryHVGICConfigSetMsiInterruptRange(config, msi_intid_base, msi_intid_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICConfigSetMsiRegionBaseSymbol uintptr
var _hVGICConfigSetMsiRegionBaseErr error

// TryHVGICConfigSetMsiRegionBase is like [HVGICConfigSetMsiRegionBase] but returns an error
// instead of panicking if hv_gic_config_set_msi_region_base is unavailable at run time.
func TryHVGICConfigSetMsiRegionBase(config unsafe.Pointer, msi_region_base_address HVIPA) (HVReturn, error) {
	if _hVGICConfigSetMsiRegionBaseSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_config_set_msi_region_base", "15.0", _hVGICConfigSetMsiRegionBaseErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(msi_region_base_address)
	_r1, _, _ := purego.SyscallN(_hVGICConfigSetMsiRegionBaseSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVGICConfigSetMsiRegionBase sets the generic interrupt controllers message signaled interrupts (MSIs) region base address.
//
// It panics if hv_gic_config_set_msi_region_base is unavailable at run time;
// use [TryHVGICConfigSetMsiRegionBase] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_msi_region_base(_:_:)
func HVGICConfigSetMsiRegionBase(config unsafe.Pointer, msi_region_base_address HVIPA) HVReturn {
	result, callErr := TryHVGICConfigSetMsiRegionBase(config, msi_region_base_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICConfigSetRedistributorBaseSymbol uintptr
var _hVGICConfigSetRedistributorBaseErr error

// TryHVGICConfigSetRedistributorBase is like [HVGICConfigSetRedistributorBase] but returns an error
// instead of panicking if hv_gic_config_set_redistributor_base is unavailable at run time.
func TryHVGICConfigSetRedistributorBase(config unsafe.Pointer, redistributor_base_address HVIPA) (HVReturn, error) {
	if _hVGICConfigSetRedistributorBaseSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_config_set_redistributor_base", "15.0", _hVGICConfigSetRedistributorBaseErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(redistributor_base_address)
	_r1, _, _ := purego.SyscallN(_hVGICConfigSetRedistributorBaseSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVGICConfigSetRedistributorBase sets the generic interrupt controller (GIC) redistributor region base address.
//
// It panics if hv_gic_config_set_redistributor_base is unavailable at run time;
// use [TryHVGICConfigSetRedistributorBase] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_redistributor_base(_:_:)
func HVGICConfigSetRedistributorBase(config unsafe.Pointer, redistributor_base_address HVIPA) HVReturn {
	result, callErr := TryHVGICConfigSetRedistributorBase(config, redistributor_base_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICCreateSymbol uintptr
var _hVGICCreateErr error

// TryHVGICCreate is like [HVGICCreate] but returns an error
// instead of panicking if hv_gic_create is unavailable at run time.
func TryHVGICCreate(gic_config unsafe.Pointer) (HVReturn, error) {
	if _hVGICCreateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_create", "15.0", _hVGICCreateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(gic_config)
	_r1, _, _ := purego.SyscallN(_hVGICCreateSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(gic_config)
	return HVReturn(_r1), nil
}

// HVGICCreate creates a generic interrupt controller (GIC) v3 device for a VM configuration.
//
// It panics if hv_gic_create is unavailable at run time;
// use [TryHVGICCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_create(_:)
func HVGICCreate(gic_config unsafe.Pointer) HVReturn {
	result, callErr := TryHVGICCreate(gic_config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetDistributorBaseAlignmentSymbol uintptr
var _hVGICGetDistributorBaseAlignmentErr error

// TryHVGICGetDistributorBaseAlignment is like [HVGICGetDistributorBaseAlignment] but returns an error
// instead of panicking if hv_gic_get_distributor_base_alignment is unavailable at run time.
func TryHVGICGetDistributorBaseAlignment(distributor_base_alignment *uintptr) (HVReturn, error) {
	if _hVGICGetDistributorBaseAlignmentSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_distributor_base_alignment", "15.0", _hVGICGetDistributorBaseAlignmentErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(distributor_base_alignment))
	_r1, _, _ := purego.SyscallN(_hVGICGetDistributorBaseAlignmentSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(distributor_base_alignment)
	return HVReturn(_r1), nil
}

// HVGICGetDistributorBaseAlignment gets the alignment for the base address of the generic interrupt controller (GIC) distributor region, in bytes.
//
// It panics if hv_gic_get_distributor_base_alignment is unavailable at run time;
// use [TryHVGICGetDistributorBaseAlignment] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_distributor_base_alignment(_:)
func HVGICGetDistributorBaseAlignment(distributor_base_alignment *uintptr) HVReturn {
	result, callErr := TryHVGICGetDistributorBaseAlignment(distributor_base_alignment)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetDistributorRegSymbol uintptr
var _hVGICGetDistributorRegErr error

// TryHVGICGetDistributorReg is like [HVGICGetDistributorReg] but returns an error
// instead of panicking if hv_gic_get_distributor_reg is unavailable at run time.
func TryHVGICGetDistributorReg(reg HVGICDistributorReg, value *uint64) (HVReturn, error) {
	if _hVGICGetDistributorRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_distributor_reg", "15.0", _hVGICGetDistributorRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(reg)
	_args[1] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVGICGetDistributorRegSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVGICGetDistributorReg reads a generic interrupt controller (GIC) distributor register.
//
// It panics if hv_gic_get_distributor_reg is unavailable at run time;
// use [TryHVGICGetDistributorReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_distributor_reg(_:_:)
func HVGICGetDistributorReg(reg HVGICDistributorReg, value *uint64) HVReturn {
	result, callErr := TryHVGICGetDistributorReg(reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetDistributorSizeSymbol uintptr
var _hVGICGetDistributorSizeErr error

// TryHVGICGetDistributorSize is like [HVGICGetDistributorSize] but returns an error
// instead of panicking if hv_gic_get_distributor_size is unavailable at run time.
func TryHVGICGetDistributorSize(distributor_size *uintptr) (HVReturn, error) {
	if _hVGICGetDistributorSizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_distributor_size", "15.0", _hVGICGetDistributorSizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(distributor_size))
	_r1, _, _ := purego.SyscallN(_hVGICGetDistributorSizeSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(distributor_size)
	return HVReturn(_r1), nil
}

// HVGICGetDistributorSize gets the size of the generic interrupt controller (GIC) distributor region, in bytes.
//
// It panics if hv_gic_get_distributor_size is unavailable at run time;
// use [TryHVGICGetDistributorSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_distributor_size(_:)
func HVGICGetDistributorSize(distributor_size *uintptr) HVReturn {
	result, callErr := TryHVGICGetDistributorSize(distributor_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetIccRegSymbol uintptr
var _hVGICGetIccRegErr error

// TryHVGICGetIccReg is like [HVGICGetIccReg] but returns an error
// instead of panicking if hv_gic_get_icc_reg is unavailable at run time.
func TryHVGICGetIccReg(vcpu HVVCPU, reg HVGICIccReg, value *uint64) (HVReturn, error) {
	if _hVGICGetIccRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_icc_reg", "15.0", _hVGICGetIccRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVGICGetIccRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVGICGetIccReg reads a generic interrupt controller’s ICC CPU system register.
//
// It panics if hv_gic_get_icc_reg is unavailable at run time;
// use [TryHVGICGetIccReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_icc_reg(_:_:_:)
func HVGICGetIccReg(vcpu HVVCPU, reg HVGICIccReg, value *uint64) HVReturn {
	result, callErr := TryHVGICGetIccReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetIchRegSymbol uintptr
var _hVGICGetIchRegErr error

// TryHVGICGetIchReg is like [HVGICGetIchReg] but returns an error
// instead of panicking if hv_gic_get_ich_reg is unavailable at run time.
func TryHVGICGetIchReg(vcpu HVVCPU, reg HVGICIchReg, value *uint64) (HVReturn, error) {
	if _hVGICGetIchRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_ich_reg", "15.0", _hVGICGetIchRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVGICGetIchRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVGICGetIchReg reads a generic interrupt controller’s (GIC) ICH virtualization control system register.
//
// It panics if hv_gic_get_ich_reg is unavailable at run time;
// use [TryHVGICGetIchReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_ich_reg(_:_:_:)
func HVGICGetIchReg(vcpu HVVCPU, reg HVGICIchReg, value *uint64) HVReturn {
	result, callErr := TryHVGICGetIchReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetIcvRegSymbol uintptr
var _hVGICGetIcvRegErr error

// TryHVGICGetIcvReg is like [HVGICGetIcvReg] but returns an error
// instead of panicking if hv_gic_get_icv_reg is unavailable at run time.
func TryHVGICGetIcvReg(vcpu HVVCPU, reg HVGICIcvReg, value *uint64) (HVReturn, error) {
	if _hVGICGetIcvRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_icv_reg", "15.0", _hVGICGetIcvRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVGICGetIcvRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVGICGetIcvReg writes a generic interrupt controller’s (GIC) ICV system register.
//
// It panics if hv_gic_get_icv_reg is unavailable at run time;
// use [TryHVGICGetIcvReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_icv_reg(_:_:_:)
func HVGICGetIcvReg(vcpu HVVCPU, reg HVGICIcvReg, value *uint64) HVReturn {
	result, callErr := TryHVGICGetIcvReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetIntidSymbol uintptr
var _hVGICGetIntidErr error

// TryHVGICGetIntid is like [HVGICGetIntid] but returns an error
// instead of panicking if hv_gic_get_intid is unavailable at run time.
func TryHVGICGetIntid(interrupt HVGICIntid, intid *uint32) (HVReturn, error) {
	if _hVGICGetIntidSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_intid", "15.0", _hVGICGetIntidErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(interrupt)
	_args[1] = uintptr(unsafe.Pointer(intid))
	_r1, _, _ := purego.SyscallN(_hVGICGetIntidSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(intid)
	return HVReturn(_r1), nil
}

// HVGICGetIntid gets the interrupt ID for reserved interrupts.
//
// It panics if hv_gic_get_intid is unavailable at run time;
// use [TryHVGICGetIntid] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_intid(_:_:)
func HVGICGetIntid(interrupt HVGICIntid, intid *uint32) HVReturn {
	result, callErr := TryHVGICGetIntid(interrupt, intid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetMsiRegSymbol uintptr
var _hVGICGetMsiRegErr error

// TryHVGICGetMsiReg is like [HVGICGetMsiReg] but returns an error
// instead of panicking if hv_gic_get_msi_reg is unavailable at run time.
func TryHVGICGetMsiReg(reg HVGICMsiReg, value *uint64) (HVReturn, error) {
	if _hVGICGetMsiRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_msi_reg", "15.0", _hVGICGetMsiRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(reg)
	_args[1] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVGICGetMsiRegSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVGICGetMsiReg reads a generic interrupt controller (GIC) distributor message signaled interrupt (MSI) register.
//
// It panics if hv_gic_get_msi_reg is unavailable at run time;
// use [TryHVGICGetMsiReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_msi_reg(_:_:)
func HVGICGetMsiReg(reg HVGICMsiReg, value *uint64) HVReturn {
	result, callErr := TryHVGICGetMsiReg(reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetMsiRegionBaseAlignmentSymbol uintptr
var _hVGICGetMsiRegionBaseAlignmentErr error

// TryHVGICGetMsiRegionBaseAlignment is like [HVGICGetMsiRegionBaseAlignment] but returns an error
// instead of panicking if hv_gic_get_msi_region_base_alignment is unavailable at run time.
func TryHVGICGetMsiRegionBaseAlignment(msi_region_base_alignment *uintptr) (HVReturn, error) {
	if _hVGICGetMsiRegionBaseAlignmentSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_msi_region_base_alignment", "15.0", _hVGICGetMsiRegionBaseAlignmentErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(msi_region_base_alignment))
	_r1, _, _ := purego.SyscallN(_hVGICGetMsiRegionBaseAlignmentSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(msi_region_base_alignment)
	return HVReturn(_r1), nil
}

// HVGICGetMsiRegionBaseAlignment gets the alignment, in bytes, for the base address of the generic interrupt controller’s message signaled interrupts (MSI) region.
//
// It panics if hv_gic_get_msi_region_base_alignment is unavailable at run time;
// use [TryHVGICGetMsiRegionBaseAlignment] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_msi_region_base_alignment(_:)
func HVGICGetMsiRegionBaseAlignment(msi_region_base_alignment *uintptr) HVReturn {
	result, callErr := TryHVGICGetMsiRegionBaseAlignment(msi_region_base_alignment)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetMsiRegionSizeSymbol uintptr
var _hVGICGetMsiRegionSizeErr error

// TryHVGICGetMsiRegionSize is like [HVGICGetMsiRegionSize] but returns an error
// instead of panicking if hv_gic_get_msi_region_size is unavailable at run time.
func TryHVGICGetMsiRegionSize(msi_region_size *uintptr) (HVReturn, error) {
	if _hVGICGetMsiRegionSizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_msi_region_size", "15.0", _hVGICGetMsiRegionSizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(msi_region_size))
	_r1, _, _ := purego.SyscallN(_hVGICGetMsiRegionSizeSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(msi_region_size)
	return HVReturn(_r1), nil
}

// HVGICGetMsiRegionSize gets the size in bytes of the generic interrupt controller’s (GIC) message signaled interrupts (MSI) region.
//
// It panics if hv_gic_get_msi_region_size is unavailable at run time;
// use [TryHVGICGetMsiRegionSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_msi_region_size(_:)
func HVGICGetMsiRegionSize(msi_region_size *uintptr) HVReturn {
	result, callErr := TryHVGICGetMsiRegionSize(msi_region_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetRedistributorBaseSymbol uintptr
var _hVGICGetRedistributorBaseErr error

// TryHVGICGetRedistributorBase is like [HVGICGetRedistributorBase] but returns an error
// instead of panicking if hv_gic_get_redistributor_base is unavailable at run time.
func TryHVGICGetRedistributorBase(vcpu HVVCPU, redistributor_base_address *HVIPA) (HVReturn, error) {
	if _hVGICGetRedistributorBaseSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_redistributor_base", "15.0", _hVGICGetRedistributorBaseErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(redistributor_base_address))
	_r1, _, _ := purego.SyscallN(_hVGICGetRedistributorBaseSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(redistributor_base_address)
	return HVReturn(_r1), nil
}

// HVGICGetRedistributorBase gets the redistributor base guest physical address for the given vCPU.
//
// It panics if hv_gic_get_redistributor_base is unavailable at run time;
// use [TryHVGICGetRedistributorBase] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_base(_:_:)
func HVGICGetRedistributorBase(vcpu HVVCPU, redistributor_base_address *HVIPA) HVReturn {
	result, callErr := TryHVGICGetRedistributorBase(vcpu, redistributor_base_address)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetRedistributorBaseAlignmentSymbol uintptr
var _hVGICGetRedistributorBaseAlignmentErr error

// TryHVGICGetRedistributorBaseAlignment is like [HVGICGetRedistributorBaseAlignment] but returns an error
// instead of panicking if hv_gic_get_redistributor_base_alignment is unavailable at run time.
func TryHVGICGetRedistributorBaseAlignment(redistributor_base_alignment *uintptr) (HVReturn, error) {
	if _hVGICGetRedistributorBaseAlignmentSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_redistributor_base_alignment", "15.0", _hVGICGetRedistributorBaseAlignmentErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(redistributor_base_alignment))
	_r1, _, _ := purego.SyscallN(_hVGICGetRedistributorBaseAlignmentSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(redistributor_base_alignment)
	return HVReturn(_r1), nil
}

// HVGICGetRedistributorBaseAlignment gets the alignment for the base address of the generic interrupt controller (GIC) redistributor region, in bytes.
//
// It panics if hv_gic_get_redistributor_base_alignment is unavailable at run time;
// use [TryHVGICGetRedistributorBaseAlignment] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_base_alignment(_:)
func HVGICGetRedistributorBaseAlignment(redistributor_base_alignment *uintptr) HVReturn {
	result, callErr := TryHVGICGetRedistributorBaseAlignment(redistributor_base_alignment)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetRedistributorRegSymbol uintptr
var _hVGICGetRedistributorRegErr error

// TryHVGICGetRedistributorReg is like [HVGICGetRedistributorReg] but returns an error
// instead of panicking if hv_gic_get_redistributor_reg is unavailable at run time.
func TryHVGICGetRedistributorReg(vcpu HVVCPU, reg HVGICRedistributorReg, value *uint64) (HVReturn, error) {
	if _hVGICGetRedistributorRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_redistributor_reg", "15.0", _hVGICGetRedistributorRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVGICGetRedistributorRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVGICGetRedistributorReg read a generic interrupt controller (GIC) redistributor register.
//
// It panics if hv_gic_get_redistributor_reg is unavailable at run time;
// use [TryHVGICGetRedistributorReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_reg(_:_:_:)
func HVGICGetRedistributorReg(vcpu HVVCPU, reg HVGICRedistributorReg, value *uint64) HVReturn {
	result, callErr := TryHVGICGetRedistributorReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetRedistributorRegionSizeSymbol uintptr
var _hVGICGetRedistributorRegionSizeErr error

// TryHVGICGetRedistributorRegionSize is like [HVGICGetRedistributorRegionSize] but returns an error
// instead of panicking if hv_gic_get_redistributor_region_size is unavailable at run time.
func TryHVGICGetRedistributorRegionSize(redistributor_region_size *uintptr) (HVReturn, error) {
	if _hVGICGetRedistributorRegionSizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_redistributor_region_size", "15.0", _hVGICGetRedistributorRegionSizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(redistributor_region_size))
	_r1, _, _ := purego.SyscallN(_hVGICGetRedistributorRegionSizeSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(redistributor_region_size)
	return HVReturn(_r1), nil
}

// HVGICGetRedistributorRegionSize gets the total size in bytes of the generic interrupt controller (GIC) redistributor region.
//
// It panics if hv_gic_get_redistributor_region_size is unavailable at run time;
// use [TryHVGICGetRedistributorRegionSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_region_size(_:)
func HVGICGetRedistributorRegionSize(redistributor_region_size *uintptr) HVReturn {
	result, callErr := TryHVGICGetRedistributorRegionSize(redistributor_region_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetRedistributorSizeSymbol uintptr
var _hVGICGetRedistributorSizeErr error

// TryHVGICGetRedistributorSize is like [HVGICGetRedistributorSize] but returns an error
// instead of panicking if hv_gic_get_redistributor_size is unavailable at run time.
func TryHVGICGetRedistributorSize(redistributor_size *uintptr) (HVReturn, error) {
	if _hVGICGetRedistributorSizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_redistributor_size", "15.0", _hVGICGetRedistributorSizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(redistributor_size))
	_r1, _, _ := purego.SyscallN(_hVGICGetRedistributorSizeSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(redistributor_size)
	return HVReturn(_r1), nil
}

// HVGICGetRedistributorSize gets the size in bytes of a single generic interrupt controller (GIC) redistributor.
//
// It panics if hv_gic_get_redistributor_size is unavailable at run time;
// use [TryHVGICGetRedistributorSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_size(_:)
func HVGICGetRedistributorSize(redistributor_size *uintptr) HVReturn {
	result, callErr := TryHVGICGetRedistributorSize(redistributor_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICGetSpiInterruptRangeSymbol uintptr
var _hVGICGetSpiInterruptRangeErr error

// TryHVGICGetSpiInterruptRange is like [HVGICGetSpiInterruptRange] but returns an error
// instead of panicking if hv_gic_get_spi_interrupt_range is unavailable at run time.
func TryHVGICGetSpiInterruptRange(spi_intid_base *uint32, spi_intid_count *uint32) (HVReturn, error) {
	if _hVGICGetSpiInterruptRangeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_get_spi_interrupt_range", "15.0", _hVGICGetSpiInterruptRangeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(spi_intid_base))
	_args[1] = uintptr(unsafe.Pointer(spi_intid_count))
	_r1, _, _ := purego.SyscallN(_hVGICGetSpiInterruptRangeSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(spi_intid_base)
	runtime.KeepAlive(spi_intid_count)
	return HVReturn(_r1), nil
}

// HVGICGetSpiInterruptRange gets the range of shared peripheral interrupts (SPIs) the generic interrupt controller supports.
//
// It panics if hv_gic_get_spi_interrupt_range is unavailable at run time;
// use [TryHVGICGetSpiInterruptRange] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_spi_interrupt_range(_:_:)
func HVGICGetSpiInterruptRange(spi_intid_base *uint32, spi_intid_count *uint32) HVReturn {
	result, callErr := TryHVGICGetSpiInterruptRange(spi_intid_base, spi_intid_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICResetSymbol uintptr
var _hVGICResetErr error

// TryHVGICReset is like [HVGICReset] but returns an error
// instead of panicking if hv_gic_reset is unavailable at run time.
func TryHVGICReset() (HVReturn, error) {
	if _hVGICResetSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_reset", "15.0", _hVGICResetErr)
	}
	_r1, _, _ := purego.SyscallN(_hVGICResetSymbol)
	return HVReturn(_r1), nil
}

// HVGICReset resets the generic interrupt controller (GIC) device.
//
// It panics if hv_gic_reset is unavailable at run time;
// use [TryHVGICReset] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_reset()
func HVGICReset() HVReturn {
	result, callErr := TryHVGICReset()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSendMsiSymbol uintptr
var _hVGICSendMsiErr error

// TryHVGICSendMsi is like [HVGICSendMsi] but returns an error
// instead of panicking if hv_gic_send_msi is unavailable at run time.
func TryHVGICSendMsi(address HVIPA, intid uint32) (HVReturn, error) {
	if _hVGICSendMsiSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_send_msi", "15.0", _hVGICSendMsiErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(address)
	_args[1] = uintptr(intid)
	_r1, _, _ := purego.SyscallN(_hVGICSendMsiSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSendMsi sends a message signaled interrupt (MSI).
//
// It panics if hv_gic_send_msi is unavailable at run time;
// use [TryHVGICSendMsi] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_send_msi(_:_:)
func HVGICSendMsi(address HVIPA, intid uint32) HVReturn {
	result, callErr := TryHVGICSendMsi(address, intid)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetDistributorRegSymbol uintptr
var _hVGICSetDistributorRegErr error

// TryHVGICSetDistributorReg is like [HVGICSetDistributorReg] but returns an error
// instead of panicking if hv_gic_set_distributor_reg is unavailable at run time.
func TryHVGICSetDistributorReg(reg HVGICDistributorReg, value uint64) (HVReturn, error) {
	if _hVGICSetDistributorRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_distributor_reg", "15.0", _hVGICSetDistributorRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(reg)
	_args[1] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVGICSetDistributorRegSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetDistributorReg writes the provided value to a generic interrupt controller (GIC) distributor register you specify.
//
// It panics if hv_gic_set_distributor_reg is unavailable at run time;
// use [TryHVGICSetDistributorReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_distributor_reg(_:_:)
func HVGICSetDistributorReg(reg HVGICDistributorReg, value uint64) HVReturn {
	result, callErr := TryHVGICSetDistributorReg(reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetIccRegSymbol uintptr
var _hVGICSetIccRegErr error

// TryHVGICSetIccReg is like [HVGICSetIccReg] but returns an error
// instead of panicking if hv_gic_set_icc_reg is unavailable at run time.
func TryHVGICSetIccReg(vcpu HVVCPU, reg HVGICIccReg, value uint64) (HVReturn, error) {
	if _hVGICSetIccRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_icc_reg", "15.0", _hVGICSetIccRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVGICSetIccRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetIccReg writes to a generic interrupt controller (GIC) ICC cpu system register.
//
// It panics if hv_gic_set_icc_reg is unavailable at run time;
// use [TryHVGICSetIccReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_icc_reg(_:_:_:)
func HVGICSetIccReg(vcpu HVVCPU, reg HVGICIccReg, value uint64) HVReturn {
	result, callErr := TryHVGICSetIccReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetIchRegSymbol uintptr
var _hVGICSetIchRegErr error

// TryHVGICSetIchReg is like [HVGICSetIchReg] but returns an error
// instead of panicking if hv_gic_set_ich_reg is unavailable at run time.
func TryHVGICSetIchReg(vcpu HVVCPU, reg HVGICIchReg, value uint64) (HVReturn, error) {
	if _hVGICSetIchRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_ich_reg", "15.0", _hVGICSetIchRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVGICSetIchRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetIchReg writes to a generic interrupt controller (GIC) ICH virtualization control system register.
//
// It panics if hv_gic_set_ich_reg is unavailable at run time;
// use [TryHVGICSetIchReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_ich_reg(_:_:_:)
func HVGICSetIchReg(vcpu HVVCPU, reg HVGICIchReg, value uint64) HVReturn {
	result, callErr := TryHVGICSetIchReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetIcvRegSymbol uintptr
var _hVGICSetIcvRegErr error

// TryHVGICSetIcvReg is like [HVGICSetIcvReg] but returns an error
// instead of panicking if hv_gic_set_icv_reg is unavailable at run time.
func TryHVGICSetIcvReg(vcpu HVVCPU, reg HVGICIcvReg, value uint64) (HVReturn, error) {
	if _hVGICSetIcvRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_icv_reg", "15.0", _hVGICSetIcvRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVGICSetIcvRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetIcvReg writes to a generic interrupt controller (GIC) ICV system register.
//
// It panics if hv_gic_set_icv_reg is unavailable at run time;
// use [TryHVGICSetIcvReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_icv_reg(_:_:_:)
func HVGICSetIcvReg(vcpu HVVCPU, reg HVGICIcvReg, value uint64) HVReturn {
	result, callErr := TryHVGICSetIcvReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetMsiRegSymbol uintptr
var _hVGICSetMsiRegErr error

// TryHVGICSetMsiReg is like [HVGICSetMsiReg] but returns an error
// instead of panicking if hv_gic_set_msi_reg is unavailable at run time.
func TryHVGICSetMsiReg(reg HVGICMsiReg, value uint64) (HVReturn, error) {
	if _hVGICSetMsiRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_msi_reg", "15.0", _hVGICSetMsiRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(reg)
	_args[1] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVGICSetMsiRegSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetMsiReg writes to a generic interrupt controller distributor message signaled interrupt (MSI) register.
//
// It panics if hv_gic_set_msi_reg is unavailable at run time;
// use [TryHVGICSetMsiReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_msi_reg(_:_:)
func HVGICSetMsiReg(reg HVGICMsiReg, value uint64) HVReturn {
	result, callErr := TryHVGICSetMsiReg(reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetRedistributorRegSymbol uintptr
var _hVGICSetRedistributorRegErr error

// TryHVGICSetRedistributorReg is like [HVGICSetRedistributorReg] but returns an error
// instead of panicking if hv_gic_set_redistributor_reg is unavailable at run time.
func TryHVGICSetRedistributorReg(vcpu HVVCPU, reg HVGICRedistributorReg, value uint64) (HVReturn, error) {
	if _hVGICSetRedistributorRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_redistributor_reg", "15.0", _hVGICSetRedistributorRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVGICSetRedistributorRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetRedistributorReg writes to a GIC redistributor register.
//
// It panics if hv_gic_set_redistributor_reg is unavailable at run time;
// use [TryHVGICSetRedistributorReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_redistributor_reg(_:_:_:)
func HVGICSetRedistributorReg(vcpu HVVCPU, reg HVGICRedistributorReg, value uint64) HVReturn {
	result, callErr := TryHVGICSetRedistributorReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetSpiSymbol uintptr
var _hVGICSetSpiErr error

// TryHVGICSetSpi is like [HVGICSetSpi] but returns an error
// instead of panicking if hv_gic_set_spi is unavailable at run time.
func TryHVGICSetSpi(intid uint32, level bool) (HVReturn, error) {
	if _hVGICSetSpiSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_spi", "15.0", _hVGICSetSpiErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(intid)
	_args[1] = directSyscallBool(level)
	_r1, _, _ := purego.SyscallN(_hVGICSetSpiSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVGICSetSpi triggers a shared peripheral interrupt (SPI).
//
// It panics if hv_gic_set_spi is unavailable at run time;
// use [TryHVGICSetSpi] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_spi(_:_:)
func HVGICSetSpi(intid uint32, level bool) HVReturn {
	result, callErr := TryHVGICSetSpi(intid, level)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICSetStateSymbol uintptr
var _hVGICSetStateErr error

// TryHVGICSetState is like [HVGICSetState] but returns an error
// instead of panicking if hv_gic_set_state is unavailable at run time.
func TryHVGICSetState(gic_state_data unsafe.Pointer, gic_state_size uintptr) (HVReturn, error) {
	if _hVGICSetStateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_set_state", "15.0", _hVGICSetStateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(gic_state_data)
	_args[1] = gic_state_size
	_r1, _, _ := purego.SyscallN(_hVGICSetStateSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(gic_state_data)
	return HVReturn(_r1), nil
}

// HVGICSetState sets the state of a generic interrupt controller (GIC) device.
//
// It panics if hv_gic_set_state is unavailable at run time;
// use [TryHVGICSetState] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_state(_:_:)
func HVGICSetState(gic_state_data unsafe.Pointer, gic_state_size uintptr) HVReturn {
	result, callErr := TryHVGICSetState(gic_state_data, gic_state_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICStateCreateSymbol uintptr
var _hVGICStateCreateErr error

// TryHVGICStateCreate is like [HVGICStateCreate] but returns an error
// instead of panicking if hv_gic_state_create is unavailable at run time.
func TryHVGICStateCreate() (unsafe.Pointer, error) {
	if _hVGICStateCreateSymbol == 0 {
		return nil, symbolCallError("hv_gic_state_create", "15.0", _hVGICStateCreateErr)
	}
	_r1, _, _ := purego.SyscallN(_hVGICStateCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// HVGICStateCreate create a generic interrupt controller (GIC) state object.
//
// It panics if hv_gic_state_create is unavailable at run time;
// use [TryHVGICStateCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_state_create()
func HVGICStateCreate() unsafe.Pointer {
	result, callErr := TryHVGICStateCreate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICStateGetDataSymbol uintptr
var _hVGICStateGetDataErr error

// TryHVGICStateGetData is like [HVGICStateGetData] but returns an error
// instead of panicking if hv_gic_state_get_data is unavailable at run time.
func TryHVGICStateGetData(state unsafe.Pointer, gic_state_data unsafe.Pointer) (HVReturn, error) {
	if _hVGICStateGetDataSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_state_get_data", "15.0", _hVGICStateGetDataErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(state)
	_args[1] = uintptr(gic_state_data)
	_r1, _, _ := purego.SyscallN(_hVGICStateGetDataSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(state)
	runtime.KeepAlive(gic_state_data)
	return HVReturn(_r1), nil
}

// HVGICStateGetData gets the state data for generic interrupt controller (GIC).
//
// It panics if hv_gic_state_get_data is unavailable at run time;
// use [TryHVGICStateGetData] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_state_get_data(_:_:)
func HVGICStateGetData(state unsafe.Pointer, gic_state_data unsafe.Pointer) HVReturn {
	result, callErr := TryHVGICStateGetData(state, gic_state_data)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVGICStateGetSizeSymbol uintptr
var _hVGICStateGetSizeErr error

// TryHVGICStateGetSize is like [HVGICStateGetSize] but returns an error
// instead of panicking if hv_gic_state_get_size is unavailable at run time.
func TryHVGICStateGetSize(state unsafe.Pointer, gic_state_size *uintptr) (HVReturn, error) {
	if _hVGICStateGetSizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_gic_state_get_size", "15.0", _hVGICStateGetSizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(state)
	_args[1] = uintptr(unsafe.Pointer(gic_state_size))
	_r1, _, _ := purego.SyscallN(_hVGICStateGetSizeSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(state)
	runtime.KeepAlive(gic_state_size)
	return HVReturn(_r1), nil
}

// HVGICStateGetSize gets the size of the buffer required for generic interrupt controller (GIC) state.
//
// It panics if hv_gic_state_get_size is unavailable at run time;
// use [TryHVGICStateGetSize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_state_get_size(_:_:)
func HVGICStateGetSize(state unsafe.Pointer, gic_state_size *uintptr) HVReturn {
	result, callErr := TryHVGICStateGetSize(state, gic_state_size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVSMEConfigGetMaxSvlBytesSymbol uintptr
var _hVSMEConfigGetMaxSvlBytesErr error

// TryHVSMEConfigGetMaxSvlBytes is like [HVSMEConfigGetMaxSvlBytes] but returns an error
// instead of panicking if hv_sme_config_get_max_svl_bytes is unavailable at run time.
func TryHVSMEConfigGetMaxSvlBytes(value *uintptr) (HVReturn, error) {
	if _hVSMEConfigGetMaxSvlBytesSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_sme_config_get_max_svl_bytes", "15.2", _hVSMEConfigGetMaxSvlBytesErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVSMEConfigGetMaxSvlBytesSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVSMEConfigGetMaxSvlBytes.
//
// It panics if hv_sme_config_get_max_svl_bytes is unavailable at run time;
// use [TryHVSMEConfigGetMaxSvlBytes] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_sme_config_get_max_svl_bytes(_:)
func HVSMEConfigGetMaxSvlBytes(value *uintptr) HVReturn {
	result, callErr := TryHVSMEConfigGetMaxSvlBytes(value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUConfigCreateSymbol uintptr
var _hVVCPUConfigCreateErr error

// TryHVVCPUConfigCreate is like [HVVCPUConfigCreate] but returns an error
// instead of panicking if hv_vcpu_config_create is unavailable at run time.
func TryHVVCPUConfigCreate() (unsafe.Pointer, error) {
	if _hVVCPUConfigCreateSymbol == 0 {
		return nil, symbolCallError("hv_vcpu_config_create", "11.0", _hVVCPUConfigCreateErr)
	}
	_r1, _, _ := purego.SyscallN(_hVVCPUConfigCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// HVVCPUConfigCreate creates a vCPU configuration object.
//
// It panics if hv_vcpu_config_create is unavailable at run time;
// use [TryHVVCPUConfigCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_config_create()
func HVVCPUConfigCreate() unsafe.Pointer {
	result, callErr := TryHVVCPUConfigCreate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol uintptr
var _hVVCPUConfigGetCcsidrEl1SysRegValuesErr error

// TryHVVCPUConfigGetCcsidrEl1SysRegValues is like [HVVCPUConfigGetCcsidrEl1SysRegValues] but returns an error
// instead of panicking if hv_vcpu_config_get_ccsidr_el1_sys_reg_values is unavailable at run time.
func TryHVVCPUConfigGetCcsidrEl1SysRegValues(config unsafe.Pointer, cache_type HVCacheType, values *uint64) (HVReturn, error) {
	if _hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_config_get_ccsidr_el1_sys_reg_values", "11.0", _hVVCPUConfigGetCcsidrEl1SysRegValuesErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(cache_type)
	_args[2] = uintptr(unsafe.Pointer(values))
	_r1, _, _ := purego.SyscallN(_hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	runtime.KeepAlive(values)
	return HVReturn(_r1), nil
}

// HVVCPUConfigGetCcsidrEl1SysRegValues returns the Cache Size ID Register (CCSIDR_EL1) values for the vCPU configuration and cache type you specify.
//
// It panics if hv_vcpu_config_get_ccsidr_el1_sys_reg_values is unavailable at run time;
// use [TryHVVCPUConfigGetCcsidrEl1SysRegValues] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_config_get_ccsidr_el1_sys_reg_values(_:_:_:)
func HVVCPUConfigGetCcsidrEl1SysRegValues(config unsafe.Pointer, cache_type HVCacheType, values *uint64) HVReturn {
	result, callErr := TryHVVCPUConfigGetCcsidrEl1SysRegValues(config, cache_type, values)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUConfigGetFeatureRegSymbol uintptr
var _hVVCPUConfigGetFeatureRegErr error

// TryHVVCPUConfigGetFeatureReg is like [HVVCPUConfigGetFeatureReg] but returns an error
// instead of panicking if hv_vcpu_config_get_feature_reg is unavailable at run time.
func TryHVVCPUConfigGetFeatureReg(config unsafe.Pointer, feature_reg HVFeatureReg, value *uint64) (HVReturn, error) {
	if _hVVCPUConfigGetFeatureRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_config_get_feature_reg", "11.0", _hVVCPUConfigGetFeatureRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(feature_reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUConfigGetFeatureRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUConfigGetFeatureReg gets the value of a feature register.
//
// It panics if hv_vcpu_config_get_feature_reg is unavailable at run time;
// use [TryHVVCPUConfigGetFeatureReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_config_get_feature_reg(_:_:_:)
func HVVCPUConfigGetFeatureReg(config unsafe.Pointer, feature_reg HVFeatureReg, value *uint64) HVReturn {
	result, callErr := TryHVVCPUConfigGetFeatureReg(config, feature_reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUCreateSymbol uintptr
var _hVVCPUCreateErr error

// TryHVVCPUCreate is like [HVVCPUCreate] but returns an error
// instead of panicking if hv_vcpu_create is unavailable at run time.
func TryHVVCPUCreate(vcpu *HVVCPU, exit **HVVCPUExit, config unsafe.Pointer) (HVReturn, error) {
	if _hVVCPUCreateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_create", "11.0", _hVVCPUCreateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(vcpu))
	_args[1] = uintptr(unsafe.Pointer(exit))
	_args[2] = uintptr(config)
	_r1, _, _ := purego.SyscallN(_hVVCPUCreateSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(vcpu)
	runtime.KeepAlive(exit)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVVCPUCreate creates a vCPU instance for the current thread.
//
// It panics if hv_vcpu_create is unavailable at run time;
// use [TryHVVCPUCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_create(_:_:_:)
func HVVCPUCreate(vcpu *HVVCPU, exit **HVVCPUExit, config unsafe.Pointer) HVReturn {
	result, callErr := TryHVVCPUCreate(vcpu, exit, config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUDestroySymbol uintptr
var _hVVCPUDestroyErr error

// TryHVVCPUDestroy is like [HVVCPUDestroy] but returns an error
// instead of panicking if hv_vcpu_destroy is unavailable at run time.
func TryHVVCPUDestroy(vcpu HVVCPU) (HVReturn, error) {
	if _hVVCPUDestroySymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_destroy", "11.0", _hVVCPUDestroyErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_r1, _, _ := purego.SyscallN(_hVVCPUDestroySymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUDestroy destroys the vCPU instance associated with the current thread.
//
// It panics if hv_vcpu_destroy is unavailable at run time;
// use [TryHVVCPUDestroy] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_destroy(_:)
func HVVCPUDestroy(vcpu HVVCPU) HVReturn {
	result, callErr := TryHVVCPUDestroy(vcpu)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetExecTimeSymbol uintptr
var _hVVCPUGetExecTimeErr error

// TryHVVCPUGetExecTime is like [HVVCPUGetExecTime] but returns an error
// instead of panicking if hv_vcpu_get_exec_time is unavailable at run time.
func TryHVVCPUGetExecTime(vcpu HVVCPU, time *uint64) (HVReturn, error) {
	if _hVVCPUGetExecTimeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_exec_time", "11.0", _hVVCPUGetExecTimeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(time))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetExecTimeSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(time)
	return HVReturn(_r1), nil
}

// HVVCPUGetExecTime returns, by reference, the cumulative execution time of a vCPU, in nanoseconds.
//
// It panics if hv_vcpu_get_exec_time is unavailable at run time;
// use [TryHVVCPUGetExecTime] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_exec_time(_:_:)
func HVVCPUGetExecTime(vcpu HVVCPU, time *uint64) HVReturn {
	result, callErr := TryHVVCPUGetExecTime(vcpu, time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetPendingInterruptSymbol uintptr
var _hVVCPUGetPendingInterruptErr error

// TryHVVCPUGetPendingInterrupt is like [HVVCPUGetPendingInterrupt] but returns an error
// instead of panicking if hv_vcpu_get_pending_interrupt is unavailable at run time.
func TryHVVCPUGetPendingInterrupt(vcpu HVVCPU, type_ HVInterruptType, pending *bool) (HVReturn, error) {
	if _hVVCPUGetPendingInterruptSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_pending_interrupt", "11.0", _hVVCPUGetPendingInterruptErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(type_)
	_args[2] = uintptr(unsafe.Pointer(pending))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetPendingInterruptSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(pending)
	return HVReturn(_r1), nil
}

// HVVCPUGetPendingInterrupt gets pending interrupts for a vCPU.
//
// It panics if hv_vcpu_get_pending_interrupt is unavailable at run time;
// use [TryHVVCPUGetPendingInterrupt] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_pending_interrupt(_:_:_:)
func HVVCPUGetPendingInterrupt(vcpu HVVCPU, type_ HVInterruptType, pending *bool) HVReturn {
	result, callErr := TryHVVCPUGetPendingInterrupt(vcpu, type_, pending)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetRegSymbol uintptr
var _hVVCPUGetRegErr error

// TryHVVCPUGetReg is like [HVVCPUGetReg] but returns an error
// instead of panicking if hv_vcpu_get_reg is unavailable at run time.
func TryHVVCPUGetReg(vcpu HVVCPU, reg HVReg, value *uint64) (HVReturn, error) {
	if _hVVCPUGetRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_reg", "11.0", _hVVCPUGetRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUGetReg gets the current value of a vCPU register.
//
// It panics if hv_vcpu_get_reg is unavailable at run time;
// use [TryHVVCPUGetReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_reg(_:_:_:)
func HVVCPUGetReg(vcpu HVVCPU, reg HVReg, value *uint64) HVReturn {
	result, callErr := TryHVVCPUGetReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSerrorSymbol uintptr
var _hVVCPUGetSerrorErr error

// TryHVVCPUGetSerror is like [HVVCPUGetSerror] but returns an error
// instead of panicking if hv_vcpu_get_serror is unavailable at run time.
func TryHVVCPUGetSerror(vcpu HVVCPU, pending *bool) (HVReturn, error) {
	if _hVVCPUGetSerrorSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_serror", "", _hVVCPUGetSerrorErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(pending))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetSerrorSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(pending)
	return HVReturn(_r1), nil
}

// HVVCPUGetSerror gets pending SError for a vCPU.
//
// It panics if hv_vcpu_get_serror is unavailable at run time;
// use [TryHVVCPUGetSerror] to get an error instead.
func HVVCPUGetSerror(vcpu HVVCPU, pending *bool) HVReturn {
	result, callErr := TryHVVCPUGetSerror(vcpu, pending)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSIMDFPRegSymbol uintptr
var _hVVCPUGetSIMDFPRegErr error

// TryHVVCPUGetSIMDFPReg is like [HVVCPUGetSIMDFPReg] but returns an error
// instead of panicking if hv_vcpu_get_simd_fp_reg is unavailable at run time.
func TryHVVCPUGetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value *[16]byte) (HVReturn, error) {
	if _hVVCPUGetSIMDFPRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_simd_fp_reg", "11.0", _hVVCPUGetSIMDFPRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetSIMDFPRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUGetSIMDFPReg gets the current value of a vCPU SIMD and FP register.
//
// It panics if hv_vcpu_get_simd_fp_reg is unavailable at run time;
// use [TryHVVCPUGetSIMDFPReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_simd_fp_reg(_:_:_:)
func HVVCPUGetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value *[16]byte) HVReturn {
	result, callErr := TryHVVCPUGetSIMDFPReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSMEPReg func(vcpu HVVCPU, reg HVSMEPReg, value *byte, length uintptr) HVReturn
var _hVVCPUGetSMEPRegErr error

func tryHVVCPUGetSMEPReg(vcpu HVVCPU, reg HVSMEPReg, value []byte, length uintptr) (HVReturn, error) {
	if _hVVCPUGetSMEPReg == nil {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_sme_p_reg", "15.2", _hVVCPUGetSMEPRegErr)
	}
	return _hVVCPUGetSMEPReg(vcpu, reg, unsafe.SliceData(value), length), nil
}

// HVVCPUGetSMEPReg returns the value of a vCPU P predicate register in streaming Scalable Vector Extension (SVE) mode.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_p_reg(_:_:_:_:)
func HVVCPUGetSMEPReg(vcpu HVVCPU, reg HVSMEPReg, value []byte, length uintptr) HVReturn {
	result, callErr := tryHVVCPUGetSMEPReg(vcpu, reg, value, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSMEStateSymbol uintptr
var _hVVCPUGetSMEStateErr error

// TryHVVCPUGetSMEState is like [HVVCPUGetSMEState] but returns an error
// instead of panicking if hv_vcpu_get_sme_state is unavailable at run time.
func TryHVVCPUGetSMEState(vcpu HVVCPU, sme_state *HVVCPUSMEState) (HVReturn, error) {
	if _hVVCPUGetSMEStateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_sme_state", "15.2", _hVVCPUGetSMEStateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(sme_state))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetSMEStateSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(sme_state)
	return HVReturn(_r1), nil
}

// HVVCPUGetSMEState gets the current Scalable Matrix Extension (SME) state.
//
// It panics if hv_vcpu_get_sme_state is unavailable at run time;
// use [TryHVVCPUGetSMEState] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_state(_:_:)
func HVVCPUGetSMEState(vcpu HVVCPU, sme_state *HVVCPUSMEState) HVReturn {
	result, callErr := TryHVVCPUGetSMEState(vcpu, sme_state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSMEZReg func(vcpu HVVCPU, reg HVSMEZReg, value *byte, length uintptr) HVReturn
var _hVVCPUGetSMEZRegErr error

func tryHVVCPUGetSMEZReg(vcpu HVVCPU, reg HVSMEZReg, value []byte, length uintptr) (HVReturn, error) {
	if _hVVCPUGetSMEZReg == nil {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_sme_z_reg", "15.2", _hVVCPUGetSMEZRegErr)
	}
	return _hVVCPUGetSMEZReg(vcpu, reg, unsafe.SliceData(value), length), nil
}

// HVVCPUGetSMEZReg returns the value of a vCPU Z vector register in streaming Scalable Vector Extension (SVE) mode.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_z_reg(_:_:_:_:)
func HVVCPUGetSMEZReg(vcpu HVVCPU, reg HVSMEZReg, value []byte, length uintptr) HVReturn {
	result, callErr := tryHVVCPUGetSMEZReg(vcpu, reg, value, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSMEZaReg func(vcpu HVVCPU, value *byte, length uintptr) HVReturn
var _hVVCPUGetSMEZaRegErr error

func tryHVVCPUGetSMEZaReg(vcpu HVVCPU, value []byte, length uintptr) (HVReturn, error) {
	if _hVVCPUGetSMEZaReg == nil {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_sme_za_reg", "15.2", _hVVCPUGetSMEZaRegErr)
	}
	return _hVVCPUGetSMEZaReg(vcpu, unsafe.SliceData(value), length), nil
}

// HVVCPUGetSMEZaReg returns the value of the vCPU ZA matrix register in streaming Scalable Vector Extension (SVE) mode.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_za_reg(_:_:_:)
func HVVCPUGetSMEZaReg(vcpu HVVCPU, value []byte, length uintptr) HVReturn {
	result, callErr := tryHVVCPUGetSMEZaReg(vcpu, value, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSMEZt0RegSymbol uintptr
var _hVVCPUGetSMEZt0RegErr error

// TryHVVCPUGetSMEZt0Reg is like [HVVCPUGetSMEZt0Reg] but returns an error
// instead of panicking if hv_vcpu_get_sme_zt0_reg is unavailable at run time.
func TryHVVCPUGetSMEZt0Reg(vcpu HVVCPU, value *[64]byte) (HVReturn, error) {
	if _hVVCPUGetSMEZt0RegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_sme_zt0_reg", "15.2", _hVVCPUGetSMEZt0RegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetSMEZt0RegSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUGetSMEZt0Reg returns the current value of the vCPU ZT0 register in streaming Scalable Vector Extension (SVE) mode.
//
// It panics if hv_vcpu_get_sme_zt0_reg is unavailable at run time;
// use [TryHVVCPUGetSMEZt0Reg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_zt0_reg(_:_:)
func HVVCPUGetSMEZt0Reg(vcpu HVVCPU, value *[64]byte) HVReturn {
	result, callErr := TryHVVCPUGetSMEZt0Reg(vcpu, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetSysRegSymbol uintptr
var _hVVCPUGetSysRegErr error

// TryHVVCPUGetSysReg is like [HVVCPUGetSysReg] but returns an error
// instead of panicking if hv_vcpu_get_sys_reg is unavailable at run time.
func TryHVVCPUGetSysReg(vcpu HVVCPU, reg HVSysReg, value *uint64) (HVReturn, error) {
	if _hVVCPUGetSysRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_sys_reg", "11.0", _hVVCPUGetSysRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetSysRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUGetSysReg gets the current value of a vCPU system register.
//
// It panics if hv_vcpu_get_sys_reg is unavailable at run time;
// use [TryHVVCPUGetSysReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sys_reg(_:_:_:)
func HVVCPUGetSysReg(vcpu HVVCPU, reg HVSysReg, value *uint64) HVReturn {
	result, callErr := TryHVVCPUGetSysReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetTrapDebugExceptionsSymbol uintptr
var _hVVCPUGetTrapDebugExceptionsErr error

// TryHVVCPUGetTrapDebugExceptions is like [HVVCPUGetTrapDebugExceptions] but returns an error
// instead of panicking if hv_vcpu_get_trap_debug_exceptions is unavailable at run time.
func TryHVVCPUGetTrapDebugExceptions(vcpu HVVCPU, value *bool) (HVReturn, error) {
	if _hVVCPUGetTrapDebugExceptionsSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_trap_debug_exceptions", "11.0", _hVVCPUGetTrapDebugExceptionsErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetTrapDebugExceptionsSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUGetTrapDebugExceptions gets whether debug exceptions exit the guest.
//
// It panics if hv_vcpu_get_trap_debug_exceptions is unavailable at run time;
// use [TryHVVCPUGetTrapDebugExceptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_trap_debug_exceptions(_:_:)
func HVVCPUGetTrapDebugExceptions(vcpu HVVCPU, value *bool) HVReturn {
	result, callErr := TryHVVCPUGetTrapDebugExceptions(vcpu, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetTrapDebugRegAccessesSymbol uintptr
var _hVVCPUGetTrapDebugRegAccessesErr error

// TryHVVCPUGetTrapDebugRegAccesses is like [HVVCPUGetTrapDebugRegAccesses] but returns an error
// instead of panicking if hv_vcpu_get_trap_debug_reg_accesses is unavailable at run time.
func TryHVVCPUGetTrapDebugRegAccesses(vcpu HVVCPU, value *bool) (HVReturn, error) {
	if _hVVCPUGetTrapDebugRegAccessesSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_trap_debug_reg_accesses", "11.0", _hVVCPUGetTrapDebugRegAccessesErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetTrapDebugRegAccessesSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUGetTrapDebugRegAccesses gets whether debug-register accesses exit the guest.
//
// It panics if hv_vcpu_get_trap_debug_reg_accesses is unavailable at run time;
// use [TryHVVCPUGetTrapDebugRegAccesses] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_trap_debug_reg_accesses(_:_:)
func HVVCPUGetTrapDebugRegAccesses(vcpu HVVCPU, value *bool) HVReturn {
	result, callErr := TryHVVCPUGetTrapDebugRegAccesses(vcpu, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetVtimerMaskSymbol uintptr
var _hVVCPUGetVtimerMaskErr error

// TryHVVCPUGetVtimerMask is like [HVVCPUGetVtimerMask] but returns an error
// instead of panicking if hv_vcpu_get_vtimer_mask is unavailable at run time.
func TryHVVCPUGetVtimerMask(vcpu HVVCPU, vtimer_is_masked *bool) (HVReturn, error) {
	if _hVVCPUGetVtimerMaskSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_vtimer_mask", "11.0", _hVVCPUGetVtimerMaskErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(vtimer_is_masked))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetVtimerMaskSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(vtimer_is_masked)
	return HVReturn(_r1), nil
}

// HVVCPUGetVtimerMask gets the virtual timer mask.
//
// It panics if hv_vcpu_get_vtimer_mask is unavailable at run time;
// use [TryHVVCPUGetVtimerMask] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_vtimer_mask(_:_:)
func HVVCPUGetVtimerMask(vcpu HVVCPU, vtimer_is_masked *bool) HVReturn {
	result, callErr := TryHVVCPUGetVtimerMask(vcpu, vtimer_is_masked)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetVtimerOffsetSymbol uintptr
var _hVVCPUGetVtimerOffsetErr error

// TryHVVCPUGetVtimerOffset is like [HVVCPUGetVtimerOffset] but returns an error
// instead of panicking if hv_vcpu_get_vtimer_offset is unavailable at run time.
func TryHVVCPUGetVtimerOffset(vcpu HVVCPU, vtimer_offset *uint64) (HVReturn, error) {
	if _hVVCPUGetVtimerOffsetSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_vtimer_offset", "11.0", _hVVCPUGetVtimerOffsetErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(vtimer_offset))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetVtimerOffsetSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(vtimer_offset)
	return HVReturn(_r1), nil
}

// HVVCPUGetVtimerOffset returns the vTimer offset for the vCPU ID you specify.
//
// It panics if hv_vcpu_get_vtimer_offset is unavailable at run time;
// use [TryHVVCPUGetVtimerOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_vtimer_offset(_:_:)
func HVVCPUGetVtimerOffset(vcpu HVVCPU, vtimer_offset *uint64) HVReturn {
	result, callErr := TryHVVCPUGetVtimerOffset(vcpu, vtimer_offset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUGetWaitForInterruptTimeSymbol uintptr
var _hVVCPUGetWaitForInterruptTimeErr error

// TryHVVCPUGetWaitForInterruptTime is like [HVVCPUGetWaitForInterruptTime] but returns an error
// instead of panicking if hv_vcpu_get_wait_for_interrupt_time is unavailable at run time.
func TryHVVCPUGetWaitForInterruptTime(vcpu HVVCPU, time *uint64) (HVReturn, error) {
	if _hVVCPUGetWaitForInterruptTimeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_get_wait_for_interrupt_time", "", _hVVCPUGetWaitForInterruptTimeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(time))
	_r1, _, _ := purego.SyscallN(_hVVCPUGetWaitForInterruptTimeSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(time)
	return HVReturn(_r1), nil
}

// HVVCPUGetWaitForInterruptTime returns the cumulative wait time of a vCPU spent at WFI while waiting for interrupts.
//
// It panics if hv_vcpu_get_wait_for_interrupt_time is unavailable at run time;
// use [TryHVVCPUGetWaitForInterruptTime] to get an error instead.
func HVVCPUGetWaitForInterruptTime(vcpu HVVCPU, time *uint64) HVReturn {
	result, callErr := TryHVVCPUGetWaitForInterruptTime(vcpu, time)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUInvalidateTlbSymbol uintptr
var _hVVCPUInvalidateTlbErr error

// TryHVVCPUInvalidateTlb is like [HVVCPUInvalidateTlb] but returns an error
// instead of panicking if hv_vcpu_invalidate_tlb is unavailable at run time.
func TryHVVCPUInvalidateTlb(vcpu HVVCPU, op HVTlbiOp, param uint64) (HVReturn, error) {
	if _hVVCPUInvalidateTlbSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_invalidate_tlb", "", _hVVCPUInvalidateTlbErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(op)
	_args[2] = uintptr(param)
	_r1, _, _ := purego.SyscallN(_hVVCPUInvalidateTlbSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUInvalidateTlb invalidates TLB entries for a vCPU.
//
// It panics if hv_vcpu_invalidate_tlb is unavailable at run time;
// use [TryHVVCPUInvalidateTlb] to get an error instead.
func HVVCPUInvalidateTlb(vcpu HVVCPU, op HVTlbiOp, param uint64) HVReturn {
	result, callErr := TryHVVCPUInvalidateTlb(vcpu, op, param)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPURunSymbol uintptr
var _hVVCPURunErr error

// TryHVVCPURun is like [HVVCPURun] but returns an error
// instead of panicking if hv_vcpu_run is unavailable at run time.
func TryHVVCPURun(vcpu HVVCPU) (HVReturn, error) {
	if _hVVCPURunSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_run", "11.0", _hVVCPURunErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_r1, _, _ := purego.SyscallN(_hVVCPURunSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPURun starts the execution of a vCPU.
//
// It panics if hv_vcpu_run is unavailable at run time;
// use [TryHVVCPURun] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_run(_:)
func HVVCPURun(vcpu HVVCPU) HVReturn {
	result, callErr := TryHVVCPURun(vcpu)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetPendingInterruptSymbol uintptr
var _hVVCPUSetPendingInterruptErr error

// TryHVVCPUSetPendingInterrupt is like [HVVCPUSetPendingInterrupt] but returns an error
// instead of panicking if hv_vcpu_set_pending_interrupt is unavailable at run time.
func TryHVVCPUSetPendingInterrupt(vcpu HVVCPU, type_ HVInterruptType, pending bool) (HVReturn, error) {
	if _hVVCPUSetPendingInterruptSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_pending_interrupt", "11.0", _hVVCPUSetPendingInterruptErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(type_)
	_args[2] = directSyscallBool(pending)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetPendingInterruptSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetPendingInterrupt sets pending interrupts for a vCPU.
//
// It panics if hv_vcpu_set_pending_interrupt is unavailable at run time;
// use [TryHVVCPUSetPendingInterrupt] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_pending_interrupt(_:_:_:)
func HVVCPUSetPendingInterrupt(vcpu HVVCPU, type_ HVInterruptType, pending bool) HVReturn {
	result, callErr := TryHVVCPUSetPendingInterrupt(vcpu, type_, pending)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetRegSymbol uintptr
var _hVVCPUSetRegErr error

// TryHVVCPUSetReg is like [HVVCPUSetReg] but returns an error
// instead of panicking if hv_vcpu_set_reg is unavailable at run time.
func TryHVVCPUSetReg(vcpu HVVCPU, reg HVReg, value uint64) (HVReturn, error) {
	if _hVVCPUSetRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_reg", "11.0", _hVVCPUSetRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetReg sets the value of a vCPU register.
//
// It panics if hv_vcpu_set_reg is unavailable at run time;
// use [TryHVVCPUSetReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_reg(_:_:_:)
func HVVCPUSetReg(vcpu HVVCPU, reg HVReg, value uint64) HVReturn {
	result, callErr := TryHVVCPUSetReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSerrorSymbol uintptr
var _hVVCPUSetSerrorErr error

// TryHVVCPUSetSerror is like [HVVCPUSetSerror] but returns an error
// instead of panicking if hv_vcpu_set_serror is unavailable at run time.
func TryHVVCPUSetSerror(vcpu HVVCPU, pending bool) (HVReturn, error) {
	if _hVVCPUSetSerrorSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_serror", "", _hVVCPUSetSerrorErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = directSyscallBool(pending)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetSerrorSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetSerror sets pending SError for a vCPU.
//
// It panics if hv_vcpu_set_serror is unavailable at run time;
// use [TryHVVCPUSetSerror] to get an error instead.
func HVVCPUSetSerror(vcpu HVVCPU, pending bool) HVReturn {
	result, callErr := TryHVVCPUSetSerror(vcpu, pending)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSMEPReg func(vcpu HVVCPU, reg HVSMEPReg, value *byte, length uintptr) HVReturn
var _hVVCPUSetSMEPRegErr error

func tryHVVCPUSetSMEPReg(vcpu HVVCPU, reg HVSMEPReg, value []byte, length uintptr) (HVReturn, error) {
	if _hVVCPUSetSMEPReg == nil {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_sme_p_reg", "15.2", _hVVCPUSetSMEPRegErr)
	}
	return _hVVCPUSetSMEPReg(vcpu, reg, unsafe.SliceData(value), length), nil
}

// HVVCPUSetSMEPReg sets the value of a vCPU P predicate register in streaming Scalable Vector Extension (SVE) mode.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_p_reg(_:_:_:_:)
func HVVCPUSetSMEPReg(vcpu HVVCPU, reg HVSMEPReg, value []byte, length uintptr) HVReturn {
	result, callErr := tryHVVCPUSetSMEPReg(vcpu, reg, value, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSMEStateSymbol uintptr
var _hVVCPUSetSMEStateErr error

// TryHVVCPUSetSMEState is like [HVVCPUSetSMEState] but returns an error
// instead of panicking if hv_vcpu_set_sme_state is unavailable at run time.
func TryHVVCPUSetSMEState(vcpu HVVCPU, sme_state *HVVCPUSMEState) (HVReturn, error) {
	if _hVVCPUSetSMEStateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_sme_state", "15.2", _hVVCPUSetSMEStateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(sme_state))
	_r1, _, _ := purego.SyscallN(_hVVCPUSetSMEStateSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(sme_state)
	return HVReturn(_r1), nil
}

// HVVCPUSetSMEState sets the SME state consisting of the streaming Scalable Vector Extension (SVE) mode and ZA storage enable.
//
// It panics if hv_vcpu_set_sme_state is unavailable at run time;
// use [TryHVVCPUSetSMEState] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_state(_:_:)
func HVVCPUSetSMEState(vcpu HVVCPU, sme_state *HVVCPUSMEState) HVReturn {
	result, callErr := TryHVVCPUSetSMEState(vcpu, sme_state)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSMEZReg func(vcpu HVVCPU, reg HVSMEZReg, value *byte, length uintptr) HVReturn
var _hVVCPUSetSMEZRegErr error

func tryHVVCPUSetSMEZReg(vcpu HVVCPU, reg HVSMEZReg, value []byte, length uintptr) (HVReturn, error) {
	if _hVVCPUSetSMEZReg == nil {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_sme_z_reg", "15.2", _hVVCPUSetSMEZRegErr)
	}
	return _hVVCPUSetSMEZReg(vcpu, reg, unsafe.SliceData(value), length), nil
}

// HVVCPUSetSMEZReg sets the value of a vCPU Z vector register in streaming Scalable Vector Extension (SVE) mode.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_z_reg(_:_:_:_:)
func HVVCPUSetSMEZReg(vcpu HVVCPU, reg HVSMEZReg, value []byte, length uintptr) HVReturn {
	result, callErr := tryHVVCPUSetSMEZReg(vcpu, reg, value, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSMEZaReg func(vcpu HVVCPU, value *byte, length uintptr) HVReturn
var _hVVCPUSetSMEZaRegErr error

func tryHVVCPUSetSMEZaReg(vcpu HVVCPU, value []byte, length uintptr) (HVReturn, error) {
	if _hVVCPUSetSMEZaReg == nil {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_sme_za_reg", "15.2", _hVVCPUSetSMEZaRegErr)
	}
	return _hVVCPUSetSMEZaReg(vcpu, unsafe.SliceData(value), length), nil
}

// HVVCPUSetSMEZaReg sets the value of the vCPU ZA matrix register in streaming Scalable Vector Extension (SVE) mode.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_za_reg(_:_:_:)
func HVVCPUSetSMEZaReg(vcpu HVVCPU, value []byte, length uintptr) HVReturn {
	result, callErr := tryHVVCPUSetSMEZaReg(vcpu, value, length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSMEZt0RegSymbol uintptr
var _hVVCPUSetSMEZt0RegErr error

// TryHVVCPUSetSMEZt0Reg is like [HVVCPUSetSMEZt0Reg] but returns an error
// instead of panicking if hv_vcpu_set_sme_zt0_reg is unavailable at run time.
func TryHVVCPUSetSMEZt0Reg(vcpu HVVCPU, value *[64]byte) (HVReturn, error) {
	if _hVVCPUSetSMEZt0RegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_sme_zt0_reg", "15.2", _hVVCPUSetSMEZt0RegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(unsafe.Pointer(value))
	_r1, _, _ := purego.SyscallN(_hVVCPUSetSMEZt0RegSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(value)
	return HVReturn(_r1), nil
}

// HVVCPUSetSMEZt0Reg sets the value of the vCPU ZT0 register in streaming Scalable Vector Extension (SVE) mode.
//
// It panics if hv_vcpu_set_sme_zt0_reg is unavailable at run time;
// use [TryHVVCPUSetSMEZt0Reg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_zt0_reg(_:_:)
func HVVCPUSetSMEZt0Reg(vcpu HVVCPU, value *[64]byte) HVReturn {
	result, callErr := TryHVVCPUSetSMEZt0Reg(vcpu, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetSysRegSymbol uintptr
var _hVVCPUSetSysRegErr error

// TryHVVCPUSetSysReg is like [HVVCPUSetSysReg] but returns an error
// instead of panicking if hv_vcpu_set_sys_reg is unavailable at run time.
func TryHVVCPUSetSysReg(vcpu HVVCPU, reg HVSysReg, value uint64) (HVReturn, error) {
	if _hVVCPUSetSysRegSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_sys_reg", "11.0", _hVVCPUSetSysRegErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(reg)
	_args[2] = uintptr(value)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetSysRegSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetSysReg sets the value of a vCPU system register.
//
// It panics if hv_vcpu_set_sys_reg is unavailable at run time;
// use [TryHVVCPUSetSysReg] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sys_reg(_:_:_:)
func HVVCPUSetSysReg(vcpu HVVCPU, reg HVSysReg, value uint64) HVReturn {
	result, callErr := TryHVVCPUSetSysReg(vcpu, reg, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetTrapDebugExceptionsSymbol uintptr
var _hVVCPUSetTrapDebugExceptionsErr error

// TryHVVCPUSetTrapDebugExceptions is like [HVVCPUSetTrapDebugExceptions] but returns an error
// instead of panicking if hv_vcpu_set_trap_debug_exceptions is unavailable at run time.
func TryHVVCPUSetTrapDebugExceptions(vcpu HVVCPU, value bool) (HVReturn, error) {
	if _hVVCPUSetTrapDebugExceptionsSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_trap_debug_exceptions", "11.0", _hVVCPUSetTrapDebugExceptionsErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = directSyscallBool(value)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetTrapDebugExceptionsSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetTrapDebugExceptions sets whether debug exceptions exit the guest.
//
// It panics if hv_vcpu_set_trap_debug_exceptions is unavailable at run time;
// use [TryHVVCPUSetTrapDebugExceptions] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_trap_debug_exceptions(_:_:)
func HVVCPUSetTrapDebugExceptions(vcpu HVVCPU, value bool) HVReturn {
	result, callErr := TryHVVCPUSetTrapDebugExceptions(vcpu, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetTrapDebugRegAccessesSymbol uintptr
var _hVVCPUSetTrapDebugRegAccessesErr error

// TryHVVCPUSetTrapDebugRegAccesses is like [HVVCPUSetTrapDebugRegAccesses] but returns an error
// instead of panicking if hv_vcpu_set_trap_debug_reg_accesses is unavailable at run time.
func TryHVVCPUSetTrapDebugRegAccesses(vcpu HVVCPU, value bool) (HVReturn, error) {
	if _hVVCPUSetTrapDebugRegAccessesSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_trap_debug_reg_accesses", "11.0", _hVVCPUSetTrapDebugRegAccessesErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = directSyscallBool(value)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetTrapDebugRegAccessesSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetTrapDebugRegAccesses sets whether debug-register accesses exit the guest.
//
// It panics if hv_vcpu_set_trap_debug_reg_accesses is unavailable at run time;
// use [TryHVVCPUSetTrapDebugRegAccesses] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_trap_debug_reg_accesses(_:_:)
func HVVCPUSetTrapDebugRegAccesses(vcpu HVVCPU, value bool) HVReturn {
	result, callErr := TryHVVCPUSetTrapDebugRegAccesses(vcpu, value)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetVtimerMaskSymbol uintptr
var _hVVCPUSetVtimerMaskErr error

// TryHVVCPUSetVtimerMask is like [HVVCPUSetVtimerMask] but returns an error
// instead of panicking if hv_vcpu_set_vtimer_mask is unavailable at run time.
func TryHVVCPUSetVtimerMask(vcpu HVVCPU, vtimer_is_masked bool) (HVReturn, error) {
	if _hVVCPUSetVtimerMaskSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_vtimer_mask", "11.0", _hVVCPUSetVtimerMaskErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = directSyscallBool(vtimer_is_masked)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetVtimerMaskSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetVtimerMask sets or clears the virtual timer mask.
//
// It panics if hv_vcpu_set_vtimer_mask is unavailable at run time;
// use [TryHVVCPUSetVtimerMask] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_vtimer_mask(_:_:)
func HVVCPUSetVtimerMask(vcpu HVVCPU, vtimer_is_masked bool) HVReturn {
	result, callErr := TryHVVCPUSetVtimerMask(vcpu, vtimer_is_masked)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVCPUSetVtimerOffsetSymbol uintptr
var _hVVCPUSetVtimerOffsetErr error

// TryHVVCPUSetVtimerOffset is like [HVVCPUSetVtimerOffset] but returns an error
// instead of panicking if hv_vcpu_set_vtimer_offset is unavailable at run time.
func TryHVVCPUSetVtimerOffset(vcpu HVVCPU, vtimer_offset uint64) (HVReturn, error) {
	if _hVVCPUSetVtimerOffsetSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpu_set_vtimer_offset", "11.0", _hVVCPUSetVtimerOffsetErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(vcpu)
	_args[1] = uintptr(vtimer_offset)
	_r1, _, _ := purego.SyscallN(_hVVCPUSetVtimerOffsetSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVCPUSetVtimerOffset sets the vTimer offset to a value that you provide.
//
// It panics if hv_vcpu_set_vtimer_offset is unavailable at run time;
// use [TryHVVCPUSetVtimerOffset] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_vtimer_offset(_:_:)
func HVVCPUSetVtimerOffset(vcpu HVVCPU, vtimer_offset uint64) HVReturn {
	result, callErr := TryHVVCPUSetVtimerOffset(vcpu, vtimer_offset)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVcpusExitSymbol uintptr
var _hVVcpusExitErr error

// TryHVVcpusExit is like [HVVcpusExit] but returns an error
// instead of panicking if hv_vcpus_exit is unavailable at run time.
func TryHVVcpusExit(vcpus *HVVCPU, vcpu_count uint32) (HVReturn, error) {
	if _hVVcpusExitSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vcpus_exit", "11.0", _hVVcpusExitErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(vcpus))
	_args[1] = uintptr(vcpu_count)
	_r1, _, _ := purego.SyscallN(_hVVcpusExitSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(vcpus)
	return HVReturn(_r1), nil
}

// HVVcpusExit forces an immediate exit of a set of vCPUs of the VM.
//
// It panics if hv_vcpus_exit is unavailable at run time;
// use [TryHVVcpusExit] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpus_exit(_:_:)
func HVVcpusExit(vcpus *HVVCPU, vcpu_count uint32) HVReturn {
	result, callErr := TryHVVcpusExit(vcpus, vcpu_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmAllocateSymbol uintptr
var _hVVmAllocateErr error

// TryHVVmAllocate is like [HVVmAllocate] but returns an error
// instead of panicking if hv_vm_allocate is unavailable at run time.
func TryHVVmAllocate(uvap unsafe.Pointer, size uintptr, flags HVAllocateFlags) (HVReturn, error) {
	if _hVVmAllocateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_allocate", "12.1", _hVVmAllocateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(uvap)
	_args[1] = size
	_args[2] = uintptr(flags)
	_r1, _, _ := purego.SyscallN(_hVVmAllocateSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(uvap)
	return HVReturn(_r1), nil
}

// HVVmAllocate.
//
// It panics if hv_vm_allocate is unavailable at run time;
// use [TryHVVmAllocate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_allocate(_:_:_:)
func HVVmAllocate(uvap unsafe.Pointer, size uintptr, flags HVAllocateFlags) HVReturn {
	result, callErr := TryHVVmAllocate(uvap, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigCreateSymbol uintptr
var _hVVmConfigCreateErr error

// TryHVVmConfigCreate is like [HVVmConfigCreate] but returns an error
// instead of panicking if hv_vm_config_create is unavailable at run time.
func TryHVVmConfigCreate() (unsafe.Pointer, error) {
	if _hVVmConfigCreateSymbol == 0 {
		return nil, symbolCallError("hv_vm_config_create", "13.0", _hVVmConfigCreateErr)
	}
	_r1, _, _ := purego.SyscallN(_hVVmConfigCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1)), nil
}

// HVVmConfigCreate creates a virtual machine configuration object.
//
// It panics if hv_vm_config_create is unavailable at run time;
// use [TryHVVmConfigCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_create()
func HVVmConfigCreate() unsafe.Pointer {
	result, callErr := TryHVVmConfigCreate()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetDefaultIPAGranuleSymbol uintptr
var _hVVmConfigGetDefaultIPAGranuleErr error

// TryHVVmConfigGetDefaultIPAGranule is like [HVVmConfigGetDefaultIPAGranule] but returns an error
// instead of panicking if hv_vm_config_get_default_ipa_granule is unavailable at run time.
func TryHVVmConfigGetDefaultIPAGranule(granule *HVIPAGranule) (HVReturn, error) {
	if _hVVmConfigGetDefaultIPAGranuleSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_default_ipa_granule", "26.0", _hVVmConfigGetDefaultIPAGranuleErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(granule))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetDefaultIPAGranuleSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(granule)
	return HVReturn(_r1), nil
}

// HVVmConfigGetDefaultIPAGranule.
//
// It panics if hv_vm_config_get_default_ipa_granule is unavailable at run time;
// use [TryHVVmConfigGetDefaultIPAGranule] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_default_ipa_granule(_:)
func HVVmConfigGetDefaultIPAGranule(granule *HVIPAGranule) HVReturn {
	result, callErr := TryHVVmConfigGetDefaultIPAGranule(granule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetDefaultIPASizeSymbol uintptr
var _hVVmConfigGetDefaultIPASizeErr error

// TryHVVmConfigGetDefaultIPASize is like [HVVmConfigGetDefaultIPASize] but returns an error
// instead of panicking if hv_vm_config_get_default_ipa_size is unavailable at run time.
func TryHVVmConfigGetDefaultIPASize(ipa_bit_length *uint32) (HVReturn, error) {
	if _hVVmConfigGetDefaultIPASizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_default_ipa_size", "13.0", _hVVmConfigGetDefaultIPASizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(ipa_bit_length))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetDefaultIPASizeSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(ipa_bit_length)
	return HVReturn(_r1), nil
}

// HVVmConfigGetDefaultIPASize.
//
// It panics if hv_vm_config_get_default_ipa_size is unavailable at run time;
// use [TryHVVmConfigGetDefaultIPASize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_default_ipa_size(_:)
func HVVmConfigGetDefaultIPASize(ipa_bit_length *uint32) HVReturn {
	result, callErr := TryHVVmConfigGetDefaultIPASize(ipa_bit_length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetEl2EnabledSymbol uintptr
var _hVVmConfigGetEl2EnabledErr error

// TryHVVmConfigGetEl2Enabled is like [HVVmConfigGetEl2Enabled] but returns an error
// instead of panicking if hv_vm_config_get_el2_enabled is unavailable at run time.
func TryHVVmConfigGetEl2Enabled(config unsafe.Pointer, el2_enabled *bool) (HVReturn, error) {
	if _hVVmConfigGetEl2EnabledSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_el2_enabled", "15.0", _hVVmConfigGetEl2EnabledErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(unsafe.Pointer(el2_enabled))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetEl2EnabledSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	runtime.KeepAlive(el2_enabled)
	return HVReturn(_r1), nil
}

// HVVmConfigGetEl2Enabled return a status value that indicates whether the VM configuration enables support for Exception Level 2 (EL2).
//
// It panics if hv_vm_config_get_el2_enabled is unavailable at run time;
// use [TryHVVmConfigGetEl2Enabled] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_el2_enabled(_:_:)
func HVVmConfigGetEl2Enabled(config unsafe.Pointer, el2_enabled *bool) HVReturn {
	result, callErr := TryHVVmConfigGetEl2Enabled(config, el2_enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetEl2SupportedSymbol uintptr
var _hVVmConfigGetEl2SupportedErr error

// TryHVVmConfigGetEl2Supported is like [HVVmConfigGetEl2Supported] but returns an error
// instead of panicking if hv_vm_config_get_el2_supported is unavailable at run time.
func TryHVVmConfigGetEl2Supported(el2_supported *bool) (HVReturn, error) {
	if _hVVmConfigGetEl2SupportedSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_el2_supported", "15.0", _hVVmConfigGetEl2SupportedErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(el2_supported))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetEl2SupportedSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(el2_supported)
	return HVReturn(_r1), nil
}

// HVVmConfigGetEl2Supported returns a status value that indicates whether the current platform supports Exception Level 2 (EL2).
//
// It panics if hv_vm_config_get_el2_supported is unavailable at run time;
// use [TryHVVmConfigGetEl2Supported] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_el2_supported(_:)
func HVVmConfigGetEl2Supported(el2_supported *bool) HVReturn {
	result, callErr := TryHVVmConfigGetEl2Supported(el2_supported)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetIPAGranuleSymbol uintptr
var _hVVmConfigGetIPAGranuleErr error

// TryHVVmConfigGetIPAGranule is like [HVVmConfigGetIPAGranule] but returns an error
// instead of panicking if hv_vm_config_get_ipa_granule is unavailable at run time.
func TryHVVmConfigGetIPAGranule(config unsafe.Pointer, granule *HVIPAGranule) (HVReturn, error) {
	if _hVVmConfigGetIPAGranuleSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_ipa_granule", "26.0", _hVVmConfigGetIPAGranuleErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(unsafe.Pointer(granule))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetIPAGranuleSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	runtime.KeepAlive(granule)
	return HVReturn(_r1), nil
}

// HVVmConfigGetIPAGranule.
//
// It panics if hv_vm_config_get_ipa_granule is unavailable at run time;
// use [TryHVVmConfigGetIPAGranule] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_ipa_granule(_:_:)
func HVVmConfigGetIPAGranule(config unsafe.Pointer, granule *HVIPAGranule) HVReturn {
	result, callErr := TryHVVmConfigGetIPAGranule(config, granule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetIPASizeSymbol uintptr
var _hVVmConfigGetIPASizeErr error

// TryHVVmConfigGetIPASize is like [HVVmConfigGetIPASize] but returns an error
// instead of panicking if hv_vm_config_get_ipa_size is unavailable at run time.
func TryHVVmConfigGetIPASize(config unsafe.Pointer, ipa_bit_length *uint32) (HVReturn, error) {
	if _hVVmConfigGetIPASizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_ipa_size", "13.0", _hVVmConfigGetIPASizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(unsafe.Pointer(ipa_bit_length))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetIPASizeSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	runtime.KeepAlive(ipa_bit_length)
	return HVReturn(_r1), nil
}

// HVVmConfigGetIPASize.
//
// It panics if hv_vm_config_get_ipa_size is unavailable at run time;
// use [TryHVVmConfigGetIPASize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_ipa_size(_:_:)
func HVVmConfigGetIPASize(config unsafe.Pointer, ipa_bit_length *uint32) HVReturn {
	result, callErr := TryHVVmConfigGetIPASize(config, ipa_bit_length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigGetMaxIPASizeSymbol uintptr
var _hVVmConfigGetMaxIPASizeErr error

// TryHVVmConfigGetMaxIPASize is like [HVVmConfigGetMaxIPASize] but returns an error
// instead of panicking if hv_vm_config_get_max_ipa_size is unavailable at run time.
func TryHVVmConfigGetMaxIPASize(ipa_bit_length *uint32) (HVReturn, error) {
	if _hVVmConfigGetMaxIPASizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_get_max_ipa_size", "13.0", _hVVmConfigGetMaxIPASizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(ipa_bit_length))
	_r1, _, _ := purego.SyscallN(_hVVmConfigGetMaxIPASizeSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(ipa_bit_length)
	return HVReturn(_r1), nil
}

// HVVmConfigGetMaxIPASize.
//
// It panics if hv_vm_config_get_max_ipa_size is unavailable at run time;
// use [TryHVVmConfigGetMaxIPASize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_max_ipa_size(_:)
func HVVmConfigGetMaxIPASize(ipa_bit_length *uint32) HVReturn {
	result, callErr := TryHVVmConfigGetMaxIPASize(ipa_bit_length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigSetEl2EnabledSymbol uintptr
var _hVVmConfigSetEl2EnabledErr error

// TryHVVmConfigSetEl2Enabled is like [HVVmConfigSetEl2Enabled] but returns an error
// instead of panicking if hv_vm_config_set_el2_enabled is unavailable at run time.
func TryHVVmConfigSetEl2Enabled(config unsafe.Pointer, el2_enabled bool) (HVReturn, error) {
	if _hVVmConfigSetEl2EnabledSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_set_el2_enabled", "15.0", _hVVmConfigSetEl2EnabledErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = directSyscallBool(el2_enabled)
	_r1, _, _ := purego.SyscallN(_hVVmConfigSetEl2EnabledSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVVmConfigSetEl2Enabled sets whether the specified VM configuration enables support for Exception Level 2 (EL2).
//
// It panics if hv_vm_config_set_el2_enabled is unavailable at run time;
// use [TryHVVmConfigSetEl2Enabled] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_set_el2_enabled(_:_:)
func HVVmConfigSetEl2Enabled(config unsafe.Pointer, el2_enabled bool) HVReturn {
	result, callErr := TryHVVmConfigSetEl2Enabled(config, el2_enabled)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigSetIPAGranuleSymbol uintptr
var _hVVmConfigSetIPAGranuleErr error

// TryHVVmConfigSetIPAGranule is like [HVVmConfigSetIPAGranule] but returns an error
// instead of panicking if hv_vm_config_set_ipa_granule is unavailable at run time.
func TryHVVmConfigSetIPAGranule(config unsafe.Pointer, granule HVIPAGranule) (HVReturn, error) {
	if _hVVmConfigSetIPAGranuleSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_set_ipa_granule", "26.0", _hVVmConfigSetIPAGranuleErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(granule)
	_r1, _, _ := purego.SyscallN(_hVVmConfigSetIPAGranuleSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVVmConfigSetIPAGranule.
//
// It panics if hv_vm_config_set_ipa_granule is unavailable at run time;
// use [TryHVVmConfigSetIPAGranule] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_set_ipa_granule(_:_:)
func HVVmConfigSetIPAGranule(config unsafe.Pointer, granule HVIPAGranule) HVReturn {
	result, callErr := TryHVVmConfigSetIPAGranule(config, granule)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmConfigSetIPASizeSymbol uintptr
var _hVVmConfigSetIPASizeErr error

// TryHVVmConfigSetIPASize is like [HVVmConfigSetIPASize] but returns an error
// instead of panicking if hv_vm_config_set_ipa_size is unavailable at run time.
func TryHVVmConfigSetIPASize(config unsafe.Pointer, ipa_bit_length uint32) (HVReturn, error) {
	if _hVVmConfigSetIPASizeSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_config_set_ipa_size", "13.0", _hVVmConfigSetIPASizeErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_args[1] = uintptr(ipa_bit_length)
	_r1, _, _ := purego.SyscallN(_hVVmConfigSetIPASizeSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVVmConfigSetIPASize.
//
// It panics if hv_vm_config_set_ipa_size is unavailable at run time;
// use [TryHVVmConfigSetIPASize] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_set_ipa_size(_:_:)
func HVVmConfigSetIPASize(config unsafe.Pointer, ipa_bit_length uint32) HVReturn {
	result, callErr := TryHVVmConfigSetIPASize(config, ipa_bit_length)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmCreateSymbol uintptr
var _hVVmCreateErr error

// TryHVVmCreate is like [HVVmCreate] but returns an error
// instead of panicking if hv_vm_create is unavailable at run time.
func TryHVVmCreate(config unsafe.Pointer) (HVReturn, error) {
	if _hVVmCreateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_create", "11.0", _hVVmCreateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(config)
	_r1, _, _ := purego.SyscallN(_hVVmCreateSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(config)
	return HVReturn(_r1), nil
}

// HVVmCreate creates a VM instance for the current process.
//
// It panics if hv_vm_create is unavailable at run time;
// use [TryHVVmCreate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_create(_:)
func HVVmCreate(config unsafe.Pointer) HVReturn {
	result, callErr := TryHVVmCreate(config)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmDeallocateSymbol uintptr
var _hVVmDeallocateErr error

// TryHVVmDeallocate is like [HVVmDeallocate] but returns an error
// instead of panicking if hv_vm_deallocate is unavailable at run time.
func TryHVVmDeallocate(uva unsafe.Pointer, size uintptr) (HVReturn, error) {
	if _hVVmDeallocateSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_deallocate", "12.1", _hVVmDeallocateErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(uva)
	_args[1] = size
	_r1, _, _ := purego.SyscallN(_hVVmDeallocateSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(uva)
	return HVReturn(_r1), nil
}

// HVVmDeallocate.
//
// It panics if hv_vm_deallocate is unavailable at run time;
// use [TryHVVmDeallocate] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_deallocate(_:_:)
func HVVmDeallocate(uva unsafe.Pointer, size uintptr) HVReturn {
	result, callErr := TryHVVmDeallocate(uva, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmDestroySymbol uintptr
var _hVVmDestroyErr error

// TryHVVmDestroy is like [HVVmDestroy] but returns an error
// instead of panicking if hv_vm_destroy is unavailable at run time.
func TryHVVmDestroy() (HVReturn, error) {
	if _hVVmDestroySymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_destroy", "11.0", _hVVmDestroyErr)
	}
	_r1, _, _ := purego.SyscallN(_hVVmDestroySymbol)
	return HVReturn(_r1), nil
}

// HVVmDestroy destroys the VM instance associated with the current process.
//
// It panics if hv_vm_destroy is unavailable at run time;
// use [TryHVVmDestroy] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_destroy()
func HVVmDestroy() HVReturn {
	result, callErr := TryHVVmDestroy()
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmGetMaxVCPUCountSymbol uintptr
var _hVVmGetMaxVCPUCountErr error

// TryHVVmGetMaxVCPUCount is like [HVVmGetMaxVCPUCount] but returns an error
// instead of panicking if hv_vm_get_max_vcpu_count is unavailable at run time.
func TryHVVmGetMaxVCPUCount(max_vcpu_count *uint32) (HVReturn, error) {
	if _hVVmGetMaxVCPUCountSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_get_max_vcpu_count", "11.0", _hVVmGetMaxVCPUCountErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(unsafe.Pointer(max_vcpu_count))
	_r1, _, _ := purego.SyscallN(_hVVmGetMaxVCPUCountSymbol, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(max_vcpu_count)
	return HVReturn(_r1), nil
}

// HVVmGetMaxVCPUCount returns the maximum number of vCPUs that the hypervisor supports.
//
// It panics if hv_vm_get_max_vcpu_count is unavailable at run time;
// use [TryHVVmGetMaxVCPUCount] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_get_max_vcpu_count(_:)
func HVVmGetMaxVCPUCount(max_vcpu_count *uint32) HVReturn {
	result, callErr := TryHVVmGetMaxVCPUCount(max_vcpu_count)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmMapSymbol uintptr
var _hVVmMapErr error

// TryHVVmMap is like [HVVmMap] but returns an error
// instead of panicking if hv_vm_map is unavailable at run time.
func TryHVVmMap(addr unsafe.Pointer, ipa HVIPA, size uintptr, flags HVMemoryFlags) (HVReturn, error) {
	if _hVVmMapSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_map", "11.0", _hVVmMapErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(addr)
	_args[1] = uintptr(ipa)
	_args[2] = size
	_args[3] = uintptr(flags)
	_r1, _, _ := purego.SyscallN(_hVVmMapSymbol, _args[:4]...)
	directSyscallArgsPool.Put(_args)
	runtime.KeepAlive(addr)
	return HVReturn(_r1), nil
}

// HVVmMap maps a region in the virtual address space of the current process into the guest physical address space of the VM.
//
// It panics if hv_vm_map is unavailable at run time;
// use [TryHVVmMap] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_map(_:_:_:_:)
func HVVmMap(addr unsafe.Pointer, ipa HVIPA, size uintptr, flags HVMemoryFlags) HVReturn {
	result, callErr := TryHVVmMap(addr, ipa, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmProtectSymbol uintptr
var _hVVmProtectErr error

// TryHVVmProtect is like [HVVmProtect] but returns an error
// instead of panicking if hv_vm_protect is unavailable at run time.
func TryHVVmProtect(ipa HVIPA, size uintptr, flags HVMemoryFlags) (HVReturn, error) {
	if _hVVmProtectSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_protect", "11.0", _hVVmProtectErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(ipa)
	_args[1] = size
	_args[2] = uintptr(flags)
	_r1, _, _ := purego.SyscallN(_hVVmProtectSymbol, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVmProtect modifies the permissions of a region in the guest physical address space of the VM.
//
// It panics if hv_vm_protect is unavailable at run time;
// use [TryHVVmProtect] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_protect(_:_:_:)
func HVVmProtect(ipa HVIPA, size uintptr, flags HVMemoryFlags) HVReturn {
	result, callErr := TryHVVmProtect(ipa, size, flags)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

var _hVVmUnmapSymbol uintptr
var _hVVmUnmapErr error

// TryHVVmUnmap is like [HVVmUnmap] but returns an error
// instead of panicking if hv_vm_unmap is unavailable at run time.
func TryHVVmUnmap(ipa HVIPA, size uintptr) (HVReturn, error) {
	if _hVVmUnmapSymbol == 0 {
		return *new(HVReturn), symbolCallError("hv_vm_unmap", "11.0", _hVVmUnmapErr)
	}
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = uintptr(ipa)
	_args[1] = size
	_r1, _, _ := purego.SyscallN(_hVVmUnmapSymbol, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return HVReturn(_r1), nil
}

// HVVmUnmap unmaps a region in the guest physical address space of the VM.
//
// It panics if hv_vm_unmap is unavailable at run time;
// use [TryHVVmUnmap] to get an error instead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_unmap(_:_:)
func HVVmUnmap(ipa HVIPA, size uintptr) HVReturn {
	result, callErr := TryHVVmUnmap(ipa, size)
	if callErr != nil {
		panic(callErr)
	}
	return result
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_hVGICConfigCreateSymbol, &_hVGICConfigCreateErr, frameworkHandle, "hv_gic_config_create", "15.0")
	registerSymbol(&_hVGICConfigSetDistributorBaseSymbol, &_hVGICConfigSetDistributorBaseErr, frameworkHandle, "hv_gic_config_set_distributor_base", "15.0")
	registerSymbol(&_hVGICConfigSetMsiInterruptRangeSymbol, &_hVGICConfigSetMsiInterruptRangeErr, frameworkHandle, "hv_gic_config_set_msi_interrupt_range", "15.0")
	registerSymbol(&_hVGICConfigSetMsiRegionBaseSymbol, &_hVGICConfigSetMsiRegionBaseErr, frameworkHandle, "hv_gic_config_set_msi_region_base", "15.0")
	registerSymbol(&_hVGICConfigSetRedistributorBaseSymbol, &_hVGICConfigSetRedistributorBaseErr, frameworkHandle, "hv_gic_config_set_redistributor_base", "15.0")
	registerSymbol(&_hVGICCreateSymbol, &_hVGICCreateErr, frameworkHandle, "hv_gic_create", "15.0")
	registerSymbol(&_hVGICGetDistributorBaseAlignmentSymbol, &_hVGICGetDistributorBaseAlignmentErr, frameworkHandle, "hv_gic_get_distributor_base_alignment", "15.0")
	registerSymbol(&_hVGICGetDistributorRegSymbol, &_hVGICGetDistributorRegErr, frameworkHandle, "hv_gic_get_distributor_reg", "15.0")
	registerSymbol(&_hVGICGetDistributorSizeSymbol, &_hVGICGetDistributorSizeErr, frameworkHandle, "hv_gic_get_distributor_size", "15.0")
	registerSymbol(&_hVGICGetIccRegSymbol, &_hVGICGetIccRegErr, frameworkHandle, "hv_gic_get_icc_reg", "15.0")
	registerSymbol(&_hVGICGetIchRegSymbol, &_hVGICGetIchRegErr, frameworkHandle, "hv_gic_get_ich_reg", "15.0")
	registerSymbol(&_hVGICGetIcvRegSymbol, &_hVGICGetIcvRegErr, frameworkHandle, "hv_gic_get_icv_reg", "15.0")
	registerSymbol(&_hVGICGetIntidSymbol, &_hVGICGetIntidErr, frameworkHandle, "hv_gic_get_intid", "15.0")
	registerSymbol(&_hVGICGetMsiRegSymbol, &_hVGICGetMsiRegErr, frameworkHandle, "hv_gic_get_msi_reg", "15.0")
	registerSymbol(&_hVGICGetMsiRegionBaseAlignmentSymbol, &_hVGICGetMsiRegionBaseAlignmentErr, frameworkHandle, "hv_gic_get_msi_region_base_alignment", "15.0")
	registerSymbol(&_hVGICGetMsiRegionSizeSymbol, &_hVGICGetMsiRegionSizeErr, frameworkHandle, "hv_gic_get_msi_region_size", "15.0")
	registerSymbol(&_hVGICGetRedistributorBaseSymbol, &_hVGICGetRedistributorBaseErr, frameworkHandle, "hv_gic_get_redistributor_base", "15.0")
	registerSymbol(&_hVGICGetRedistributorBaseAlignmentSymbol, &_hVGICGetRedistributorBaseAlignmentErr, frameworkHandle, "hv_gic_get_redistributor_base_alignment", "15.0")
	registerSymbol(&_hVGICGetRedistributorRegSymbol, &_hVGICGetRedistributorRegErr, frameworkHandle, "hv_gic_get_redistributor_reg", "15.0")
	registerSymbol(&_hVGICGetRedistributorRegionSizeSymbol, &_hVGICGetRedistributorRegionSizeErr, frameworkHandle, "hv_gic_get_redistributor_region_size", "15.0")
	registerSymbol(&_hVGICGetRedistributorSizeSymbol, &_hVGICGetRedistributorSizeErr, frameworkHandle, "hv_gic_get_redistributor_size", "15.0")
	registerSymbol(&_hVGICGetSpiInterruptRangeSymbol, &_hVGICGetSpiInterruptRangeErr, frameworkHandle, "hv_gic_get_spi_interrupt_range", "15.0")
	registerSymbol(&_hVGICResetSymbol, &_hVGICResetErr, frameworkHandle, "hv_gic_reset", "15.0")
	registerSymbol(&_hVGICSendMsiSymbol, &_hVGICSendMsiErr, frameworkHandle, "hv_gic_send_msi", "15.0")
	registerSymbol(&_hVGICSetDistributorRegSymbol, &_hVGICSetDistributorRegErr, frameworkHandle, "hv_gic_set_distributor_reg", "15.0")
	registerSymbol(&_hVGICSetIccRegSymbol, &_hVGICSetIccRegErr, frameworkHandle, "hv_gic_set_icc_reg", "15.0")
	registerSymbol(&_hVGICSetIchRegSymbol, &_hVGICSetIchRegErr, frameworkHandle, "hv_gic_set_ich_reg", "15.0")
	registerSymbol(&_hVGICSetIcvRegSymbol, &_hVGICSetIcvRegErr, frameworkHandle, "hv_gic_set_icv_reg", "15.0")
	registerSymbol(&_hVGICSetMsiRegSymbol, &_hVGICSetMsiRegErr, frameworkHandle, "hv_gic_set_msi_reg", "15.0")
	registerSymbol(&_hVGICSetRedistributorRegSymbol, &_hVGICSetRedistributorRegErr, frameworkHandle, "hv_gic_set_redistributor_reg", "15.0")
	registerSymbol(&_hVGICSetSpiSymbol, &_hVGICSetSpiErr, frameworkHandle, "hv_gic_set_spi", "15.0")
	registerSymbol(&_hVGICSetStateSymbol, &_hVGICSetStateErr, frameworkHandle, "hv_gic_set_state", "15.0")
	registerSymbol(&_hVGICStateCreateSymbol, &_hVGICStateCreateErr, frameworkHandle, "hv_gic_state_create", "15.0")
	registerSymbol(&_hVGICStateGetDataSymbol, &_hVGICStateGetDataErr, frameworkHandle, "hv_gic_state_get_data", "15.0")
	registerSymbol(&_hVGICStateGetSizeSymbol, &_hVGICStateGetSizeErr, frameworkHandle, "hv_gic_state_get_size", "15.0")
	registerSymbol(&_hVSMEConfigGetMaxSvlBytesSymbol, &_hVSMEConfigGetMaxSvlBytesErr, frameworkHandle, "hv_sme_config_get_max_svl_bytes", "15.2")
	registerSymbol(&_hVVCPUConfigCreateSymbol, &_hVVCPUConfigCreateErr, frameworkHandle, "hv_vcpu_config_create", "11.0")
	registerSymbol(&_hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol, &_hVVCPUConfigGetCcsidrEl1SysRegValuesErr, frameworkHandle, "hv_vcpu_config_get_ccsidr_el1_sys_reg_values", "11.0")
	registerSymbol(&_hVVCPUConfigGetFeatureRegSymbol, &_hVVCPUConfigGetFeatureRegErr, frameworkHandle, "hv_vcpu_config_get_feature_reg", "11.0")
	registerSymbol(&_hVVCPUCreateSymbol, &_hVVCPUCreateErr, frameworkHandle, "hv_vcpu_create", "11.0")
	registerSymbol(&_hVVCPUDestroySymbol, &_hVVCPUDestroyErr, frameworkHandle, "hv_vcpu_destroy", "11.0")
	registerSymbol(&_hVVCPUGetExecTimeSymbol, &_hVVCPUGetExecTimeErr, frameworkHandle, "hv_vcpu_get_exec_time", "11.0")
	registerSymbol(&_hVVCPUGetPendingInterruptSymbol, &_hVVCPUGetPendingInterruptErr, frameworkHandle, "hv_vcpu_get_pending_interrupt", "11.0")
	registerSymbol(&_hVVCPUGetRegSymbol, &_hVVCPUGetRegErr, frameworkHandle, "hv_vcpu_get_reg", "11.0")
	registerSymbol(&_hVVCPUGetSerrorSymbol, &_hVVCPUGetSerrorErr, frameworkHandle, "hv_vcpu_get_serror", "")
	registerSymbol(&_hVVCPUGetSIMDFPRegSymbol, &_hVVCPUGetSIMDFPRegErr, frameworkHandle, "hv_vcpu_get_simd_fp_reg", "11.0")
	registerFunc(&_hVVCPUGetSMEPReg, &_hVVCPUGetSMEPRegErr, frameworkHandle, "hv_vcpu_get_sme_p_reg", "15.2")
	registerSymbol(&_hVVCPUGetSMEStateSymbol, &_hVVCPUGetSMEStateErr, frameworkHandle, "hv_vcpu_get_sme_state", "15.2")
	registerFunc(&_hVVCPUGetSMEZReg, &_hVVCPUGetSMEZRegErr, frameworkHandle, "hv_vcpu_get_sme_z_reg", "15.2")
	registerFunc(&_hVVCPUGetSMEZaReg, &_hVVCPUGetSMEZaRegErr, frameworkHandle, "hv_vcpu_get_sme_za_reg", "15.2")
	registerSymbol(&_hVVCPUGetSMEZt0RegSymbol, &_hVVCPUGetSMEZt0RegErr, frameworkHandle, "hv_vcpu_get_sme_zt0_reg", "15.2")
	registerSymbol(&_hVVCPUGetSysRegSymbol, &_hVVCPUGetSysRegErr, frameworkHandle, "hv_vcpu_get_sys_reg", "11.0")
	registerSymbol(&_hVVCPUGetTrapDebugExceptionsSymbol, &_hVVCPUGetTrapDebugExceptionsErr, frameworkHandle, "hv_vcpu_get_trap_debug_exceptions", "11.0")
	registerSymbol(&_hVVCPUGetTrapDebugRegAccessesSymbol, &_hVVCPUGetTrapDebugRegAccessesErr, frameworkHandle, "hv_vcpu_get_trap_debug_reg_accesses", "11.0")
	registerSymbol(&_hVVCPUGetVtimerMaskSymbol, &_hVVCPUGetVtimerMaskErr, frameworkHandle, "hv_vcpu_get_vtimer_mask", "11.0")
	registerSymbol(&_hVVCPUGetVtimerOffsetSymbol, &_hVVCPUGetVtimerOffsetErr, frameworkHandle, "hv_vcpu_get_vtimer_offset", "11.0")
	registerSymbol(&_hVVCPUGetWaitForInterruptTimeSymbol, &_hVVCPUGetWaitForInterruptTimeErr, frameworkHandle, "hv_vcpu_get_wait_for_interrupt_time", "")
	registerSymbol(&_hVVCPUInvalidateTlbSymbol, &_hVVCPUInvalidateTlbErr, frameworkHandle, "hv_vcpu_invalidate_tlb", "")
	registerSymbol(&_hVVCPURunSymbol, &_hVVCPURunErr, frameworkHandle, "hv_vcpu_run", "11.0")
	registerSymbol(&_hVVCPUSetPendingInterruptSymbol, &_hVVCPUSetPendingInterruptErr, frameworkHandle, "hv_vcpu_set_pending_interrupt", "11.0")
	registerSymbol(&_hVVCPUSetRegSymbol, &_hVVCPUSetRegErr, frameworkHandle, "hv_vcpu_set_reg", "11.0")
	registerSymbol(&_hVVCPUSetSerrorSymbol, &_hVVCPUSetSerrorErr, frameworkHandle, "hv_vcpu_set_serror", "")
	registerFunc(&_hVVCPUSetSMEPReg, &_hVVCPUSetSMEPRegErr, frameworkHandle, "hv_vcpu_set_sme_p_reg", "15.2")
	registerSymbol(&_hVVCPUSetSMEStateSymbol, &_hVVCPUSetSMEStateErr, frameworkHandle, "hv_vcpu_set_sme_state", "15.2")
	registerFunc(&_hVVCPUSetSMEZReg, &_hVVCPUSetSMEZRegErr, frameworkHandle, "hv_vcpu_set_sme_z_reg", "15.2")
	registerFunc(&_hVVCPUSetSMEZaReg, &_hVVCPUSetSMEZaRegErr, frameworkHandle, "hv_vcpu_set_sme_za_reg", "15.2")
	registerSymbol(&_hVVCPUSetSMEZt0RegSymbol, &_hVVCPUSetSMEZt0RegErr, frameworkHandle, "hv_vcpu_set_sme_zt0_reg", "15.2")
	registerSymbol(&_hVVCPUSetSysRegSymbol, &_hVVCPUSetSysRegErr, frameworkHandle, "hv_vcpu_set_sys_reg", "11.0")
	registerSymbol(&_hVVCPUSetTrapDebugExceptionsSymbol, &_hVVCPUSetTrapDebugExceptionsErr, frameworkHandle, "hv_vcpu_set_trap_debug_exceptions", "11.0")
	registerSymbol(&_hVVCPUSetTrapDebugRegAccessesSymbol, &_hVVCPUSetTrapDebugRegAccessesErr, frameworkHandle, "hv_vcpu_set_trap_debug_reg_accesses", "11.0")
	registerSymbol(&_hVVCPUSetVtimerMaskSymbol, &_hVVCPUSetVtimerMaskErr, frameworkHandle, "hv_vcpu_set_vtimer_mask", "11.0")
	registerSymbol(&_hVVCPUSetVtimerOffsetSymbol, &_hVVCPUSetVtimerOffsetErr, frameworkHandle, "hv_vcpu_set_vtimer_offset", "11.0")
	registerSymbol(&_hVVcpusExitSymbol, &_hVVcpusExitErr, frameworkHandle, "hv_vcpus_exit", "11.0")
	registerSymbol(&_hVVmAllocateSymbol, &_hVVmAllocateErr, frameworkHandle, "hv_vm_allocate", "12.1")
	registerSymbol(&_hVVmConfigCreateSymbol, &_hVVmConfigCreateErr, frameworkHandle, "hv_vm_config_create", "13.0")
	registerSymbol(&_hVVmConfigGetDefaultIPAGranuleSymbol, &_hVVmConfigGetDefaultIPAGranuleErr, frameworkHandle, "hv_vm_config_get_default_ipa_granule", "26.0")
	registerSymbol(&_hVVmConfigGetDefaultIPASizeSymbol, &_hVVmConfigGetDefaultIPASizeErr, frameworkHandle, "hv_vm_config_get_default_ipa_size", "13.0")
	registerSymbol(&_hVVmConfigGetEl2EnabledSymbol, &_hVVmConfigGetEl2EnabledErr, frameworkHandle, "hv_vm_config_get_el2_enabled", "15.0")
	registerSymbol(&_hVVmConfigGetEl2SupportedSymbol, &_hVVmConfigGetEl2SupportedErr, frameworkHandle, "hv_vm_config_get_el2_supported", "15.0")
	registerSymbol(&_hVVmConfigGetIPAGranuleSymbol, &_hVVmConfigGetIPAGranuleErr, frameworkHandle, "hv_vm_config_get_ipa_granule", "26.0")
	registerSymbol(&_hVVmConfigGetIPASizeSymbol, &_hVVmConfigGetIPASizeErr, frameworkHandle, "hv_vm_config_get_ipa_size", "13.0")
	registerSymbol(&_hVVmConfigGetMaxIPASizeSymbol, &_hVVmConfigGetMaxIPASizeErr, frameworkHandle, "hv_vm_config_get_max_ipa_size", "13.0")
	registerSymbol(&_hVVmConfigSetEl2EnabledSymbol, &_hVVmConfigSetEl2EnabledErr, frameworkHandle, "hv_vm_config_set_el2_enabled", "15.0")
	registerSymbol(&_hVVmConfigSetIPAGranuleSymbol, &_hVVmConfigSetIPAGranuleErr, frameworkHandle, "hv_vm_config_set_ipa_granule", "26.0")
	registerSymbol(&_hVVmConfigSetIPASizeSymbol, &_hVVmConfigSetIPASizeErr, frameworkHandle, "hv_vm_config_set_ipa_size", "13.0")
	registerSymbol(&_hVVmCreateSymbol, &_hVVmCreateErr, frameworkHandle, "hv_vm_create", "11.0")
	registerSymbol(&_hVVmDeallocateSymbol, &_hVVmDeallocateErr, frameworkHandle, "hv_vm_deallocate", "12.1")
	registerSymbol(&_hVVmDestroySymbol, &_hVVmDestroyErr, frameworkHandle, "hv_vm_destroy", "11.0")
	registerSymbol(&_hVVmGetMaxVCPUCountSymbol, &_hVVmGetMaxVCPUCountErr, frameworkHandle, "hv_vm_get_max_vcpu_count", "11.0")
	registerSymbol(&_hVVmMapSymbol, &_hVVmMapErr, frameworkHandle, "hv_vm_map", "11.0")
	registerSymbol(&_hVVmProtectSymbol, &_hVVmProtectErr, frameworkHandle, "hv_vm_protect", "11.0")
	registerSymbol(&_hVVmUnmapSymbol, &_hVVmUnmapErr, frameworkHandle, "hv_vm_unmap", "11.0")
}
