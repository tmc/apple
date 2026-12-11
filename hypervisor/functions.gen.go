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

var directSyscallArgsPool = sync.Pool{
	New: func() any { return new([8]uintptr) },
}

func directSyscallBool(b bool) uintptr {
	if b {
		return 1
	}
	return 0
}

//go:uintptrescapes
func directSyscall1(fn, a1 uintptr) uintptr {
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = a1
	_r1, _, _ := purego.SyscallN(fn, _args[:1]...)
	directSyscallArgsPool.Put(_args)
	return _r1
}

//go:uintptrescapes
func directSyscall2(fn, a1, a2 uintptr) uintptr {
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = a1
	_args[1] = a2
	_r1, _, _ := purego.SyscallN(fn, _args[:2]...)
	directSyscallArgsPool.Put(_args)
	return _r1
}

//go:uintptrescapes
func directSyscall3(fn, a1, a2, a3 uintptr) uintptr {
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = a1
	_args[1] = a2
	_args[2] = a3
	_r1, _, _ := purego.SyscallN(fn, _args[:3]...)
	directSyscallArgsPool.Put(_args)
	return _r1
}

//go:uintptrescapes
func directSyscall4(fn, a1, a2, a3, a4 uintptr) uintptr {
	_args := directSyscallArgsPool.Get().(*[8]uintptr)
	_args[0] = a1
	_args[1] = a2
	_args[2] = a3
	_args[3] = a4
	_r1, _, _ := purego.SyscallN(fn, _args[:4]...)
	directSyscallArgsPool.Put(_args)
	return _r1
}


var _hVGICConfigCreateSymbol uintptr
var _hVGICConfigCreateErr error

// HVGICConfigCreate creates a generic interrupt controller (GIC) configuration object.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_create()
func HVGICConfigCreate() unsafe.Pointer {
	if _hVGICConfigCreateSymbol == 0 {
		return nil
	}
	_r1, _, _ := purego.SyscallN(_hVGICConfigCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1))
}

var _hVGICConfigSetDistributorBaseSymbol uintptr
var _hVGICConfigSetDistributorBaseErr error

// HVGICConfigSetDistributorBase sets the generic interrupt controller (GIC) distributor region’s base address.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_distributor_base(_:_:)
func HVGICConfigSetDistributorBase(config unsafe.Pointer, distributor_base_address HVIPA) HVReturn {
	if _hVGICConfigSetDistributorBaseSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICConfigSetDistributorBaseSymbol, uintptr(config), uintptr(distributor_base_address))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVGICConfigSetMsiInterruptRangeSymbol uintptr
var _hVGICConfigSetMsiInterruptRangeErr error

// HVGICConfigSetMsiInterruptRange sets the range of message signaled interrupts (MSIs) the generic interrupt controller supports.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_msi_interrupt_range(_:_:_:)
func HVGICConfigSetMsiInterruptRange(config unsafe.Pointer, msi_intid_base uint32, msi_intid_count uint32) HVReturn {
	if _hVGICConfigSetMsiInterruptRangeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICConfigSetMsiInterruptRangeSymbol, uintptr(config), uintptr(msi_intid_base), uintptr(msi_intid_count))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVGICConfigSetMsiRegionBaseSymbol uintptr
var _hVGICConfigSetMsiRegionBaseErr error

// HVGICConfigSetMsiRegionBase sets the generic interrupt controllers message signaled interrupts (MSIs) region base address.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_msi_region_base(_:_:)
func HVGICConfigSetMsiRegionBase(config unsafe.Pointer, msi_region_base_address HVIPA) HVReturn {
	if _hVGICConfigSetMsiRegionBaseSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICConfigSetMsiRegionBaseSymbol, uintptr(config), uintptr(msi_region_base_address))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVGICConfigSetRedistributorBaseSymbol uintptr
var _hVGICConfigSetRedistributorBaseErr error

// HVGICConfigSetRedistributorBase sets the generic interrupt controller (GIC) redistributor region base address.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_config_set_redistributor_base(_:_:)
func HVGICConfigSetRedistributorBase(config unsafe.Pointer, redistributor_base_address HVIPA) HVReturn {
	if _hVGICConfigSetRedistributorBaseSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICConfigSetRedistributorBaseSymbol, uintptr(config), uintptr(redistributor_base_address))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVGICCreateSymbol uintptr
var _hVGICCreateErr error

// HVGICCreate creates a generic interrupt controller (GIC) v3 device for a VM configuration.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_create(_:)
func HVGICCreate(gic_config unsafe.Pointer) HVReturn {
	if _hVGICCreateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICCreateSymbol, uintptr(gic_config))
	runtime.KeepAlive(gic_config)
	return HVReturn(_r1)
}

var _hVGICGetDistributorBaseAlignmentSymbol uintptr
var _hVGICGetDistributorBaseAlignmentErr error

// HVGICGetDistributorBaseAlignment gets the alignment for the base address of the generic interrupt controller (GIC) distributor region, in bytes.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_distributor_base_alignment(_:)
func HVGICGetDistributorBaseAlignment(distributor_base_alignment *uintptr) HVReturn {
	if _hVGICGetDistributorBaseAlignmentSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetDistributorBaseAlignmentSymbol, uintptr(unsafe.Pointer(distributor_base_alignment)))
	runtime.KeepAlive(distributor_base_alignment)
	return HVReturn(_r1)
}

var _hVGICGetDistributorRegSymbol uintptr
var _hVGICGetDistributorRegErr error

// HVGICGetDistributorReg reads a generic interrupt controller (GIC) distributor register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_distributor_reg(_:_:)
func HVGICGetDistributorReg(reg HVGICDistributorReg, value *uint64) HVReturn {
	if _hVGICGetDistributorRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICGetDistributorRegSymbol, uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVGICGetDistributorSizeSymbol uintptr
var _hVGICGetDistributorSizeErr error

// HVGICGetDistributorSize gets the size of the generic interrupt controller (GIC) distributor region, in bytes.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_distributor_size(_:)
func HVGICGetDistributorSize(distributor_size *uintptr) HVReturn {
	if _hVGICGetDistributorSizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetDistributorSizeSymbol, uintptr(unsafe.Pointer(distributor_size)))
	runtime.KeepAlive(distributor_size)
	return HVReturn(_r1)
}

var _hVGICGetIccRegSymbol uintptr
var _hVGICGetIccRegErr error

// HVGICGetIccReg reads a generic interrupt controller’s ICC CPU system register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_icc_reg(_:_:_:)
func HVGICGetIccReg(vcpu HVVCPU, reg HVGICIccReg, value *uint64) HVReturn {
	if _hVGICGetIccRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICGetIccRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVGICGetIchRegSymbol uintptr
var _hVGICGetIchRegErr error

// HVGICGetIchReg reads a generic interrupt controller’s (GIC) ICH virtualization control system register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_ich_reg(_:_:_:)
func HVGICGetIchReg(vcpu HVVCPU, reg HVGICIchReg, value *uint64) HVReturn {
	if _hVGICGetIchRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICGetIchRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVGICGetIcvRegSymbol uintptr
var _hVGICGetIcvRegErr error

// HVGICGetIcvReg writes a generic interrupt controller’s (GIC) ICV system register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_icv_reg(_:_:_:)
func HVGICGetIcvReg(vcpu HVVCPU, reg HVGICIcvReg, value *uint64) HVReturn {
	if _hVGICGetIcvRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICGetIcvRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVGICGetIntidSymbol uintptr
var _hVGICGetIntidErr error

// HVGICGetIntid gets the interrupt ID for reserved interrupts.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_intid(_:_:)
func HVGICGetIntid(interrupt HVGICIntid, intid *uint32) HVReturn {
	if _hVGICGetIntidSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICGetIntidSymbol, uintptr(interrupt), uintptr(unsafe.Pointer(intid)))
	runtime.KeepAlive(intid)
	return HVReturn(_r1)
}

var _hVGICGetMsiRegSymbol uintptr
var _hVGICGetMsiRegErr error

// HVGICGetMsiReg reads a generic interrupt controller (GIC) distributor message signaled interrupt (MSI) register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_msi_reg(_:_:)
func HVGICGetMsiReg(reg HVGICMsiReg, value *uint64) HVReturn {
	if _hVGICGetMsiRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICGetMsiRegSymbol, uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVGICGetMsiRegionBaseAlignmentSymbol uintptr
var _hVGICGetMsiRegionBaseAlignmentErr error

// HVGICGetMsiRegionBaseAlignment gets the alignment, in bytes, for the base address of the generic interrupt controller’s message signaled interrupts (MSI) region.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_msi_region_base_alignment(_:)
func HVGICGetMsiRegionBaseAlignment(msi_region_base_alignment *uintptr) HVReturn {
	if _hVGICGetMsiRegionBaseAlignmentSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetMsiRegionBaseAlignmentSymbol, uintptr(unsafe.Pointer(msi_region_base_alignment)))
	runtime.KeepAlive(msi_region_base_alignment)
	return HVReturn(_r1)
}

var _hVGICGetMsiRegionSizeSymbol uintptr
var _hVGICGetMsiRegionSizeErr error

// HVGICGetMsiRegionSize gets the size in bytes of the generic interrupt controller’s (GIC) message signaled interrupts (MSI) region.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_msi_region_size(_:)
func HVGICGetMsiRegionSize(msi_region_size *uintptr) HVReturn {
	if _hVGICGetMsiRegionSizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetMsiRegionSizeSymbol, uintptr(unsafe.Pointer(msi_region_size)))
	runtime.KeepAlive(msi_region_size)
	return HVReturn(_r1)
}

var _hVGICGetRedistributorBaseSymbol uintptr
var _hVGICGetRedistributorBaseErr error

// HVGICGetRedistributorBase gets the redistributor base guest physical address for the given vCPU.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_base(_:_:)
func HVGICGetRedistributorBase(vcpu HVVCPU, redistributor_base_address *HVIPA) HVReturn {
	if _hVGICGetRedistributorBaseSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICGetRedistributorBaseSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(redistributor_base_address)))
	runtime.KeepAlive(redistributor_base_address)
	return HVReturn(_r1)
}

var _hVGICGetRedistributorBaseAlignmentSymbol uintptr
var _hVGICGetRedistributorBaseAlignmentErr error

// HVGICGetRedistributorBaseAlignment gets the alignment for the base address of the generic interrupt controller (GIC) redistributor region, in bytes.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_base_alignment(_:)
func HVGICGetRedistributorBaseAlignment(redistributor_base_alignment *uintptr) HVReturn {
	if _hVGICGetRedistributorBaseAlignmentSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetRedistributorBaseAlignmentSymbol, uintptr(unsafe.Pointer(redistributor_base_alignment)))
	runtime.KeepAlive(redistributor_base_alignment)
	return HVReturn(_r1)
}

var _hVGICGetRedistributorRegSymbol uintptr
var _hVGICGetRedistributorRegErr error

// HVGICGetRedistributorReg read a generic interrupt controller (GIC) redistributor register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_reg(_:_:_:)
func HVGICGetRedistributorReg(vcpu HVVCPU, reg HVGICRedistributorReg, value *uint64) HVReturn {
	if _hVGICGetRedistributorRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICGetRedistributorRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVGICGetRedistributorRegionSizeSymbol uintptr
var _hVGICGetRedistributorRegionSizeErr error

// HVGICGetRedistributorRegionSize gets the total size in bytes of the generic interrupt controller (GIC) redistributor region.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_region_size(_:)
func HVGICGetRedistributorRegionSize(redistributor_region_size *uintptr) HVReturn {
	if _hVGICGetRedistributorRegionSizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetRedistributorRegionSizeSymbol, uintptr(unsafe.Pointer(redistributor_region_size)))
	runtime.KeepAlive(redistributor_region_size)
	return HVReturn(_r1)
}

var _hVGICGetRedistributorSizeSymbol uintptr
var _hVGICGetRedistributorSizeErr error

// HVGICGetRedistributorSize gets the size in bytes of a single generic interrupt controller (GIC) redistributor.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_redistributor_size(_:)
func HVGICGetRedistributorSize(redistributor_size *uintptr) HVReturn {
	if _hVGICGetRedistributorSizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVGICGetRedistributorSizeSymbol, uintptr(unsafe.Pointer(redistributor_size)))
	runtime.KeepAlive(redistributor_size)
	return HVReturn(_r1)
}

var _hVGICGetSpiInterruptRangeSymbol uintptr
var _hVGICGetSpiInterruptRangeErr error

// HVGICGetSpiInterruptRange gets the range of shared peripheral interrupts (SPIs) the generic interrupt controller supports.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_get_spi_interrupt_range(_:_:)
func HVGICGetSpiInterruptRange(spi_intid_base *uint32, spi_intid_count *uint32) HVReturn {
	if _hVGICGetSpiInterruptRangeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICGetSpiInterruptRangeSymbol, uintptr(unsafe.Pointer(spi_intid_base)), uintptr(unsafe.Pointer(spi_intid_count)))
	runtime.KeepAlive(spi_intid_base)
	runtime.KeepAlive(spi_intid_count)
	return HVReturn(_r1)
}

var _hVGICResetSymbol uintptr
var _hVGICResetErr error

// HVGICReset resets the generic interrupt controller (GIC) device.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_reset()
func HVGICReset() HVReturn {
	if _hVGICResetSymbol == 0 {
		return HVUnsupported
	}
	_r1, _, _ := purego.SyscallN(_hVGICResetSymbol)
	return HVReturn(_r1)
}

var _hVGICSendMsiSymbol uintptr
var _hVGICSendMsiErr error

// HVGICSendMsi sends a message signaled interrupt (MSI).
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_send_msi(_:_:)
func HVGICSendMsi(address HVIPA, intid uint32) HVReturn {
	if _hVGICSendMsiSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICSendMsiSymbol, uintptr(address), uintptr(intid))
	return HVReturn(_r1)
}

var _hVGICSetDistributorRegSymbol uintptr
var _hVGICSetDistributorRegErr error

// HVGICSetDistributorReg writes the provided value to a generic interrupt controller (GIC) distributor register you specify.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_distributor_reg(_:_:)
func HVGICSetDistributorReg(reg HVGICDistributorReg, value uint64) HVReturn {
	if _hVGICSetDistributorRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICSetDistributorRegSymbol, uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVGICSetIccRegSymbol uintptr
var _hVGICSetIccRegErr error

// HVGICSetIccReg writes to a generic interrupt controller (GIC) ICC cpu system register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_icc_reg(_:_:_:)
func HVGICSetIccReg(vcpu HVVCPU, reg HVGICIccReg, value uint64) HVReturn {
	if _hVGICSetIccRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICSetIccRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVGICSetIchRegSymbol uintptr
var _hVGICSetIchRegErr error

// HVGICSetIchReg writes to a generic interrupt controller (GIC) ICH virtualization control system register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_ich_reg(_:_:_:)
func HVGICSetIchReg(vcpu HVVCPU, reg HVGICIchReg, value uint64) HVReturn {
	if _hVGICSetIchRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICSetIchRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVGICSetIcvRegSymbol uintptr
var _hVGICSetIcvRegErr error

// HVGICSetIcvReg writes to a generic interrupt controller (GIC) ICV system register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_icv_reg(_:_:_:)
func HVGICSetIcvReg(vcpu HVVCPU, reg HVGICIcvReg, value uint64) HVReturn {
	if _hVGICSetIcvRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICSetIcvRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVGICSetMsiRegSymbol uintptr
var _hVGICSetMsiRegErr error

// HVGICSetMsiReg writes to a generic interrupt controller distributor message signaled interrupt (MSI) register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_msi_reg(_:_:)
func HVGICSetMsiReg(reg HVGICMsiReg, value uint64) HVReturn {
	if _hVGICSetMsiRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICSetMsiRegSymbol, uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVGICSetRedistributorRegSymbol uintptr
var _hVGICSetRedistributorRegErr error

// HVGICSetRedistributorReg writes to a GIC redistributor register.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_redistributor_reg(_:_:_:)
func HVGICSetRedistributorReg(vcpu HVVCPU, reg HVGICRedistributorReg, value uint64) HVReturn {
	if _hVGICSetRedistributorRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVGICSetRedistributorRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVGICSetSpiSymbol uintptr
var _hVGICSetSpiErr error

// HVGICSetSpi triggers a shared peripheral interrupt (SPI).
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_spi(_:_:)
func HVGICSetSpi(intid uint32, level bool) HVReturn {
	if _hVGICSetSpiSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICSetSpiSymbol, uintptr(intid), directSyscallBool(level))
	return HVReturn(_r1)
}

var _hVGICSetStateSymbol uintptr
var _hVGICSetStateErr error

// HVGICSetState sets the state of a generic interrupt controller (GIC) device.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_set_state(_:_:)
func HVGICSetState(gic_state_data unsafe.Pointer, gic_state_size uintptr) HVReturn {
	if _hVGICSetStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICSetStateSymbol, uintptr(gic_state_data), gic_state_size)
	runtime.KeepAlive(gic_state_data)
	return HVReturn(_r1)
}

var _hVGICStateCreateSymbol uintptr
var _hVGICStateCreateErr error

// HVGICStateCreate create a generic interrupt controller (GIC) state object.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_state_create()
func HVGICStateCreate() unsafe.Pointer {
	if _hVGICStateCreateSymbol == 0 {
		return nil
	}
	_r1, _, _ := purego.SyscallN(_hVGICStateCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1))
}

var _hVGICStateGetDataSymbol uintptr
var _hVGICStateGetDataErr error

// HVGICStateGetData gets the state data for generic interrupt controller (GIC).
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_state_get_data(_:_:)
func HVGICStateGetData(state unsafe.Pointer, gic_state_data unsafe.Pointer) HVReturn {
	if _hVGICStateGetDataSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICStateGetDataSymbol, uintptr(state), uintptr(gic_state_data))
	runtime.KeepAlive(state)
	runtime.KeepAlive(gic_state_data)
	return HVReturn(_r1)
}

var _hVGICStateGetSizeSymbol uintptr
var _hVGICStateGetSizeErr error

// HVGICStateGetSize gets the size of the buffer required for generic interrupt controller (GIC) state.
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_gic_state_get_size(_:_:)
func HVGICStateGetSize(state unsafe.Pointer, gic_state_size *uintptr) HVReturn {
	if _hVGICStateGetSizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVGICStateGetSizeSymbol, uintptr(state), uintptr(unsafe.Pointer(gic_state_size)))
	runtime.KeepAlive(state)
	runtime.KeepAlive(gic_state_size)
	return HVReturn(_r1)
}

var _hVSMEConfigGetMaxSvlBytesSymbol uintptr
var _hVSMEConfigGetMaxSvlBytesErr error

// HVSMEConfigGetMaxSvlBytes.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_sme_config_get_max_svl_bytes(_:)
func HVSMEConfigGetMaxSvlBytes(value *uintptr) HVReturn {
	if _hVSMEConfigGetMaxSvlBytesSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVSMEConfigGetMaxSvlBytesSymbol, uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUConfigCreateSymbol uintptr
var _hVVCPUConfigCreateErr error

// HVVCPUConfigCreate creates a vCPU configuration object.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_config_create()
func HVVCPUConfigCreate() unsafe.Pointer {
	if _hVVCPUConfigCreateSymbol == 0 {
		return nil
	}
	_r1, _, _ := purego.SyscallN(_hVVCPUConfigCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1))
}

var _hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol uintptr
var _hVVCPUConfigGetCcsidrEl1SysRegValuesErr error

// HVVCPUConfigGetCcsidrEl1SysRegValues returns the Cache Size ID Register (CCSIDR_EL1) values for the vCPU configuration and cache type you specify.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_config_get_ccsidr_el1_sys_reg_values(_:_:_:)
func HVVCPUConfigGetCcsidrEl1SysRegValues(config unsafe.Pointer, cache_type HVCacheType, values *uint64) HVReturn {
	if _hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUConfigGetCcsidrEl1SysRegValuesSymbol, uintptr(config), uintptr(cache_type), uintptr(unsafe.Pointer(values)))
	runtime.KeepAlive(config)
	runtime.KeepAlive(values)
	return HVReturn(_r1)
}

var _hVVCPUConfigGetFeatureRegSymbol uintptr
var _hVVCPUConfigGetFeatureRegErr error

// HVVCPUConfigGetFeatureReg gets the value of a feature register.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_config_get_feature_reg(_:_:_:)
func HVVCPUConfigGetFeatureReg(config unsafe.Pointer, feature_reg HVFeatureReg, value *uint64) HVReturn {
	if _hVVCPUConfigGetFeatureRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUConfigGetFeatureRegSymbol, uintptr(config), uintptr(feature_reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(config)
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUCreateSymbol uintptr
var _hVVCPUCreateErr error

// HVVCPUCreate creates a vCPU instance for the current thread.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_create(_:_:_:)
func HVVCPUCreate(vcpu *HVVCPU, exit **HVVCPUExit, config unsafe.Pointer) HVReturn {
	if _hVVCPUCreateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUCreateSymbol, uintptr(unsafe.Pointer(vcpu)), uintptr(unsafe.Pointer(exit)), uintptr(config))
	runtime.KeepAlive(vcpu)
	runtime.KeepAlive(exit)
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVVCPUDestroySymbol uintptr
var _hVVCPUDestroyErr error

// HVVCPUDestroy destroys the vCPU instance associated with the current thread.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_destroy(_:)
func HVVCPUDestroy(vcpu HVVCPU) HVReturn {
	if _hVVCPUDestroySymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVCPUDestroySymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUGetExecTimeSymbol uintptr
var _hVVCPUGetExecTimeErr error

// HVVCPUGetExecTime returns, by reference, the cumulative execution time of a vCPU, in nanoseconds.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_exec_time(_:_:)
func HVVCPUGetExecTime(vcpu HVVCPU, time *uint64) HVReturn {
	if _hVVCPUGetExecTimeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetExecTimeSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(time)))
	runtime.KeepAlive(time)
	return HVReturn(_r1)
}

var _hVVCPUGetPendingInterruptSymbol uintptr
var _hVVCPUGetPendingInterruptErr error

// HVVCPUGetPendingInterrupt gets pending interrupts for a vCPU.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_pending_interrupt(_:_:_:)
func HVVCPUGetPendingInterrupt(vcpu HVVCPU, type_ HVInterruptType, pending *bool) HVReturn {
	if _hVVCPUGetPendingInterruptSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUGetPendingInterruptSymbol, uintptr(vcpu), uintptr(type_), uintptr(unsafe.Pointer(pending)))
	runtime.KeepAlive(pending)
	return HVReturn(_r1)
}

var _hVVCPUGetRegSymbol uintptr
var _hVVCPUGetRegErr error

// HVVCPUGetReg gets the current value of a vCPU register.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_reg(_:_:_:)
func HVVCPUGetReg(vcpu HVVCPU, reg HVReg, value *uint64) HVReturn {
	if _hVVCPUGetRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUGetRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUGetSerrorSymbol uintptr
var _hVVCPUGetSerrorErr error

// HVVCPUGetSerror gets pending SError for a vCPU.
//
// Introduced in macOS 27.0.
func HVVCPUGetSerror(vcpu HVVCPU, pending *bool) HVReturn {
	if _hVVCPUGetSerrorSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetSerrorSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(pending)))
	runtime.KeepAlive(pending)
	return HVReturn(_r1)
}

var _hVVCPUGetSIMDFPRegSymbol uintptr
var _hVVCPUGetSIMDFPRegErr error

// HVVCPUGetSIMDFPReg gets the current value of a vCPU SIMD and FP register.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_simd_fp_reg(_:_:_:)
func HVVCPUGetSIMDFPReg(vcpu HVVCPU, reg HVSIMDFPReg, value *[16]byte) HVReturn {
	if _hVVCPUGetSIMDFPRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUGetSIMDFPRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUGetSMEPReg func(vcpu HVVCPU, reg HVSMEPReg, value *byte, length uintptr) HVReturn
var _hVVCPUGetSMEPRegErr error

// HVVCPUGetSMEPReg returns the value of a vCPU P predicate register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_p_reg(_:_:_:_:)
func HVVCPUGetSMEPReg(vcpu HVVCPU, reg HVSMEPReg, value []byte, length uintptr) HVReturn {
	if _hVVCPUGetSMEPReg == nil {
		return HVUnsupported
	}
	return _hVVCPUGetSMEPReg(vcpu, reg, unsafe.SliceData(value), length)
}

var _hVVCPUGetSMEStateSymbol uintptr
var _hVVCPUGetSMEStateErr error

// HVVCPUGetSMEState gets the current Scalable Matrix Extension (SME) state.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_state(_:_:)
func HVVCPUGetSMEState(vcpu HVVCPU, sme_state *HVVCPUSMEState) HVReturn {
	if _hVVCPUGetSMEStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetSMEStateSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(sme_state)))
	runtime.KeepAlive(sme_state)
	return HVReturn(_r1)
}

var _hVVCPUGetSMEZReg func(vcpu HVVCPU, reg HVSMEZReg, value *byte, length uintptr) HVReturn
var _hVVCPUGetSMEZRegErr error

// HVVCPUGetSMEZReg returns the value of a vCPU Z vector register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_z_reg(_:_:_:_:)
func HVVCPUGetSMEZReg(vcpu HVVCPU, reg HVSMEZReg, value []byte, length uintptr) HVReturn {
	if _hVVCPUGetSMEZReg == nil {
		return HVUnsupported
	}
	return _hVVCPUGetSMEZReg(vcpu, reg, unsafe.SliceData(value), length)
}

var _hVVCPUGetSMEZaReg func(vcpu HVVCPU, value *byte, length uintptr) HVReturn
var _hVVCPUGetSMEZaRegErr error

// HVVCPUGetSMEZaReg returns the value of the vCPU ZA matrix register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_za_reg(_:_:_:)
func HVVCPUGetSMEZaReg(vcpu HVVCPU, value []byte, length uintptr) HVReturn {
	if _hVVCPUGetSMEZaReg == nil {
		return HVUnsupported
	}
	return _hVVCPUGetSMEZaReg(vcpu, unsafe.SliceData(value), length)
}

var _hVVCPUGetSMEZt0RegSymbol uintptr
var _hVVCPUGetSMEZt0RegErr error

// HVVCPUGetSMEZt0Reg returns the current value of the vCPU ZT0 register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sme_zt0_reg(_:_:)
func HVVCPUGetSMEZt0Reg(vcpu HVVCPU, value *[64]byte) HVReturn {
	if _hVVCPUGetSMEZt0RegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetSMEZt0RegSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUGetSysRegSymbol uintptr
var _hVVCPUGetSysRegErr error

// HVVCPUGetSysReg gets the current value of a vCPU system register.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_sys_reg(_:_:_:)
func HVVCPUGetSysReg(vcpu HVVCPU, reg HVSysReg, value *uint64) HVReturn {
	if _hVVCPUGetSysRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUGetSysRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUGetTrapDebugExceptionsSymbol uintptr
var _hVVCPUGetTrapDebugExceptionsErr error

// HVVCPUGetTrapDebugExceptions gets whether debug exceptions exit the guest.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_trap_debug_exceptions(_:_:)
func HVVCPUGetTrapDebugExceptions(vcpu HVVCPU, value *bool) HVReturn {
	if _hVVCPUGetTrapDebugExceptionsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetTrapDebugExceptionsSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUGetTrapDebugRegAccessesSymbol uintptr
var _hVVCPUGetTrapDebugRegAccessesErr error

// HVVCPUGetTrapDebugRegAccesses gets whether debug-register accesses exit the guest.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_trap_debug_reg_accesses(_:_:)
func HVVCPUGetTrapDebugRegAccesses(vcpu HVVCPU, value *bool) HVReturn {
	if _hVVCPUGetTrapDebugRegAccessesSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetTrapDebugRegAccessesSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUGetVtimerMaskSymbol uintptr
var _hVVCPUGetVtimerMaskErr error

// HVVCPUGetVtimerMask gets the virtual timer mask.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_vtimer_mask(_:_:)
func HVVCPUGetVtimerMask(vcpu HVVCPU, vtimer_is_masked *bool) HVReturn {
	if _hVVCPUGetVtimerMaskSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetVtimerMaskSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(vtimer_is_masked)))
	runtime.KeepAlive(vtimer_is_masked)
	return HVReturn(_r1)
}

var _hVVCPUGetVtimerOffsetSymbol uintptr
var _hVVCPUGetVtimerOffsetErr error

// HVVCPUGetVtimerOffset returns the vTimer offset for the vCPU ID you specify.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_vtimer_offset(_:_:)
func HVVCPUGetVtimerOffset(vcpu HVVCPU, vtimer_offset *uint64) HVReturn {
	if _hVVCPUGetVtimerOffsetSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetVtimerOffsetSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(vtimer_offset)))
	runtime.KeepAlive(vtimer_offset)
	return HVReturn(_r1)
}

var _hVVCPUGetWaitForInterruptTimeSymbol uintptr
var _hVVCPUGetWaitForInterruptTimeErr error

// HVVCPUGetWaitForInterruptTime returns the cumulative wait time of a vCPU spent at WFI while waiting for interrupts.
//
// Introduced in macOS 27.0.
func HVVCPUGetWaitForInterruptTime(vcpu HVVCPU, time *uint64) HVReturn {
	if _hVVCPUGetWaitForInterruptTimeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUGetWaitForInterruptTimeSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(time)))
	runtime.KeepAlive(time)
	return HVReturn(_r1)
}

var _hVVCPUInvalidateTlbSymbol uintptr
var _hVVCPUInvalidateTlbErr error

// HVVCPUInvalidateTlb invalidates TLB entries for a vCPU.
//
// Introduced in macOS 27.0.
func HVVCPUInvalidateTlb(vcpu HVVCPU, op HVTlbiOp, param uint64) HVReturn {
	if _hVVCPUInvalidateTlbSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUInvalidateTlbSymbol, uintptr(vcpu), uintptr(op), uintptr(param))
	return HVReturn(_r1)
}

var _hVVCPURunSymbol uintptr
var _hVVCPURunErr error

// HVVCPURun starts the execution of a vCPU.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_run(_:)
func HVVCPURun(vcpu HVVCPU) HVReturn {
	if _hVVCPURunSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVCPURunSymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUSetPendingInterruptSymbol uintptr
var _hVVCPUSetPendingInterruptErr error

// HVVCPUSetPendingInterrupt sets pending interrupts for a vCPU.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_pending_interrupt(_:_:_:)
func HVVCPUSetPendingInterrupt(vcpu HVVCPU, type_ HVInterruptType, pending bool) HVReturn {
	if _hVVCPUSetPendingInterruptSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUSetPendingInterruptSymbol, uintptr(vcpu), uintptr(type_), directSyscallBool(pending))
	return HVReturn(_r1)
}

var _hVVCPUSetRegSymbol uintptr
var _hVVCPUSetRegErr error

// HVVCPUSetReg sets the value of a vCPU register.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_reg(_:_:_:)
func HVVCPUSetReg(vcpu HVVCPU, reg HVReg, value uint64) HVReturn {
	if _hVVCPUSetRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUSetRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVVCPUSetSerrorSymbol uintptr
var _hVVCPUSetSerrorErr error

// HVVCPUSetSerror sets pending SError for a vCPU.
//
// Introduced in macOS 27.0.
func HVVCPUSetSerror(vcpu HVVCPU, pending bool) HVReturn {
	if _hVVCPUSetSerrorSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetSerrorSymbol, uintptr(vcpu), directSyscallBool(pending))
	return HVReturn(_r1)
}

var _hVVCPUSetSMEPReg func(vcpu HVVCPU, reg HVSMEPReg, value *byte, length uintptr) HVReturn
var _hVVCPUSetSMEPRegErr error

// HVVCPUSetSMEPReg sets the value of a vCPU P predicate register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_p_reg(_:_:_:_:)
func HVVCPUSetSMEPReg(vcpu HVVCPU, reg HVSMEPReg, value []byte, length uintptr) HVReturn {
	if _hVVCPUSetSMEPReg == nil {
		return HVUnsupported
	}
	return _hVVCPUSetSMEPReg(vcpu, reg, unsafe.SliceData(value), length)
}

var _hVVCPUSetSMEStateSymbol uintptr
var _hVVCPUSetSMEStateErr error

// HVVCPUSetSMEState sets the SME state consisting of the streaming Scalable Vector Extension (SVE) mode and ZA storage enable.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_state(_:_:)
func HVVCPUSetSMEState(vcpu HVVCPU, sme_state *HVVCPUSMEState) HVReturn {
	if _hVVCPUSetSMEStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetSMEStateSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(sme_state)))
	runtime.KeepAlive(sme_state)
	return HVReturn(_r1)
}

var _hVVCPUSetSMEZReg func(vcpu HVVCPU, reg HVSMEZReg, value *byte, length uintptr) HVReturn
var _hVVCPUSetSMEZRegErr error

// HVVCPUSetSMEZReg sets the value of a vCPU Z vector register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_z_reg(_:_:_:_:)
func HVVCPUSetSMEZReg(vcpu HVVCPU, reg HVSMEZReg, value []byte, length uintptr) HVReturn {
	if _hVVCPUSetSMEZReg == nil {
		return HVUnsupported
	}
	return _hVVCPUSetSMEZReg(vcpu, reg, unsafe.SliceData(value), length)
}

var _hVVCPUSetSMEZaReg func(vcpu HVVCPU, value *byte, length uintptr) HVReturn
var _hVVCPUSetSMEZaRegErr error

// HVVCPUSetSMEZaReg sets the value of the vCPU ZA matrix register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_za_reg(_:_:_:)
func HVVCPUSetSMEZaReg(vcpu HVVCPU, value []byte, length uintptr) HVReturn {
	if _hVVCPUSetSMEZaReg == nil {
		return HVUnsupported
	}
	return _hVVCPUSetSMEZaReg(vcpu, unsafe.SliceData(value), length)
}

var _hVVCPUSetSMEZt0RegSymbol uintptr
var _hVVCPUSetSMEZt0RegErr error

// HVVCPUSetSMEZt0Reg sets the value of the vCPU ZT0 register in streaming Scalable Vector Extension (SVE) mode.
//
// Introduced in macOS 15.2.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sme_zt0_reg(_:_:)
func HVVCPUSetSMEZt0Reg(vcpu HVVCPU, value *[64]byte) HVReturn {
	if _hVVCPUSetSMEZt0RegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetSMEZt0RegSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(value)))
	runtime.KeepAlive(value)
	return HVReturn(_r1)
}

var _hVVCPUSetSysRegSymbol uintptr
var _hVVCPUSetSysRegErr error

// HVVCPUSetSysReg sets the value of a vCPU system register.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_sys_reg(_:_:_:)
func HVVCPUSetSysReg(vcpu HVVCPU, reg HVSysReg, value uint64) HVReturn {
	if _hVVCPUSetSysRegSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVCPUSetSysRegSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVVCPUSetTrapDebugExceptionsSymbol uintptr
var _hVVCPUSetTrapDebugExceptionsErr error

// HVVCPUSetTrapDebugExceptions sets whether debug exceptions exit the guest.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_trap_debug_exceptions(_:_:)
func HVVCPUSetTrapDebugExceptions(vcpu HVVCPU, value bool) HVReturn {
	if _hVVCPUSetTrapDebugExceptionsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetTrapDebugExceptionsSymbol, uintptr(vcpu), directSyscallBool(value))
	return HVReturn(_r1)
}

var _hVVCPUSetTrapDebugRegAccessesSymbol uintptr
var _hVVCPUSetTrapDebugRegAccessesErr error

// HVVCPUSetTrapDebugRegAccesses sets whether debug-register accesses exit the guest.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_trap_debug_reg_accesses(_:_:)
func HVVCPUSetTrapDebugRegAccesses(vcpu HVVCPU, value bool) HVReturn {
	if _hVVCPUSetTrapDebugRegAccessesSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetTrapDebugRegAccessesSymbol, uintptr(vcpu), directSyscallBool(value))
	return HVReturn(_r1)
}

var _hVVCPUSetVtimerMaskSymbol uintptr
var _hVVCPUSetVtimerMaskErr error

// HVVCPUSetVtimerMask sets or clears the virtual timer mask.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_vtimer_mask(_:_:)
func HVVCPUSetVtimerMask(vcpu HVVCPU, vtimer_is_masked bool) HVReturn {
	if _hVVCPUSetVtimerMaskSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetVtimerMaskSymbol, uintptr(vcpu), directSyscallBool(vtimer_is_masked))
	return HVReturn(_r1)
}

var _hVVCPUSetVtimerOffsetSymbol uintptr
var _hVVCPUSetVtimerOffsetErr error

// HVVCPUSetVtimerOffset sets the vTimer offset to a value that you provide.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_vtimer_offset(_:_:)
func HVVCPUSetVtimerOffset(vcpu HVVCPU, vtimer_offset uint64) HVReturn {
	if _hVVCPUSetVtimerOffsetSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVCPUSetVtimerOffsetSymbol, uintptr(vcpu), uintptr(vtimer_offset))
	return HVReturn(_r1)
}

var _hVVcpusExitSymbol uintptr
var _hVVcpusExitErr error

// HVVcpusExit forces an immediate exit of a set of vCPUs of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpus_exit(_:_:)
func HVVcpusExit(vcpus *HVVCPU, vcpu_count uint32) HVReturn {
	if _hVVcpusExitSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVcpusExitSymbol, uintptr(unsafe.Pointer(vcpus)), uintptr(vcpu_count))
	runtime.KeepAlive(vcpus)
	return HVReturn(_r1)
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
	_r1 := directSyscall3(_hVVmAllocateSymbol, uintptr(uvap), size, uintptr(flags))
	runtime.KeepAlive(uvap)
	return HVReturn(_r1)
}

var _hVVmConfigCreateSymbol uintptr
var _hVVmConfigCreateErr error

// HVVmConfigCreate creates a virtual machine configuration object.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_create()
func HVVmConfigCreate() unsafe.Pointer {
	if _hVVmConfigCreateSymbol == 0 {
		return nil
	}
	_r1, _, _ := purego.SyscallN(_hVVmConfigCreateSymbol)
	return *(*unsafe.Pointer)(unsafe.Pointer(&_r1))
}

var _hVVmConfigGetDefaultIPAGranuleSymbol uintptr
var _hVVmConfigGetDefaultIPAGranuleErr error

// HVVmConfigGetDefaultIPAGranule.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_default_ipa_granule(_:)
func HVVmConfigGetDefaultIPAGranule(granule *HVIPAGranule) HVReturn {
	if _hVVmConfigGetDefaultIPAGranuleSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVmConfigGetDefaultIPAGranuleSymbol, uintptr(unsafe.Pointer(granule)))
	runtime.KeepAlive(granule)
	return HVReturn(_r1)
}

var _hVVmConfigGetDefaultIPASizeSymbol uintptr
var _hVVmConfigGetDefaultIPASizeErr error

// HVVmConfigGetDefaultIPASize.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_default_ipa_size(_:)
func HVVmConfigGetDefaultIPASize(ipa_bit_length *uint32) HVReturn {
	if _hVVmConfigGetDefaultIPASizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVmConfigGetDefaultIPASizeSymbol, uintptr(unsafe.Pointer(ipa_bit_length)))
	runtime.KeepAlive(ipa_bit_length)
	return HVReturn(_r1)
}

var _hVVmConfigGetEl2EnabledSymbol uintptr
var _hVVmConfigGetEl2EnabledErr error

// HVVmConfigGetEl2Enabled return a status value that indicates whether the VM configuration enables support for Exception Level 2 (EL2).
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_el2_enabled(_:_:)
func HVVmConfigGetEl2Enabled(config unsafe.Pointer, el2_enabled *bool) HVReturn {
	if _hVVmConfigGetEl2EnabledSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmConfigGetEl2EnabledSymbol, uintptr(config), uintptr(unsafe.Pointer(el2_enabled)))
	runtime.KeepAlive(config)
	runtime.KeepAlive(el2_enabled)
	return HVReturn(_r1)
}

var _hVVmConfigGetEl2SupportedSymbol uintptr
var _hVVmConfigGetEl2SupportedErr error

// HVVmConfigGetEl2Supported returns a status value that indicates whether the current platform supports Exception Level 2 (EL2).
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_el2_supported(_:)
func HVVmConfigGetEl2Supported(el2_supported *bool) HVReturn {
	if _hVVmConfigGetEl2SupportedSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVmConfigGetEl2SupportedSymbol, uintptr(unsafe.Pointer(el2_supported)))
	runtime.KeepAlive(el2_supported)
	return HVReturn(_r1)
}

var _hVVmConfigGetIPAGranuleSymbol uintptr
var _hVVmConfigGetIPAGranuleErr error

// HVVmConfigGetIPAGranule.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_ipa_granule(_:_:)
func HVVmConfigGetIPAGranule(config unsafe.Pointer, granule *HVIPAGranule) HVReturn {
	if _hVVmConfigGetIPAGranuleSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmConfigGetIPAGranuleSymbol, uintptr(config), uintptr(unsafe.Pointer(granule)))
	runtime.KeepAlive(config)
	runtime.KeepAlive(granule)
	return HVReturn(_r1)
}

var _hVVmConfigGetIPASizeSymbol uintptr
var _hVVmConfigGetIPASizeErr error

// HVVmConfigGetIPASize.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_ipa_size(_:_:)
func HVVmConfigGetIPASize(config unsafe.Pointer, ipa_bit_length *uint32) HVReturn {
	if _hVVmConfigGetIPASizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmConfigGetIPASizeSymbol, uintptr(config), uintptr(unsafe.Pointer(ipa_bit_length)))
	runtime.KeepAlive(config)
	runtime.KeepAlive(ipa_bit_length)
	return HVReturn(_r1)
}

var _hVVmConfigGetMaxIPASizeSymbol uintptr
var _hVVmConfigGetMaxIPASizeErr error

// HVVmConfigGetMaxIPASize.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_get_max_ipa_size(_:)
func HVVmConfigGetMaxIPASize(ipa_bit_length *uint32) HVReturn {
	if _hVVmConfigGetMaxIPASizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVmConfigGetMaxIPASizeSymbol, uintptr(unsafe.Pointer(ipa_bit_length)))
	runtime.KeepAlive(ipa_bit_length)
	return HVReturn(_r1)
}

var _hVVmConfigSetEl2EnabledSymbol uintptr
var _hVVmConfigSetEl2EnabledErr error

// HVVmConfigSetEl2Enabled sets whether the specified VM configuration enables support for Exception Level 2 (EL2).
//
// Introduced in macOS 15.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_set_el2_enabled(_:_:)
func HVVmConfigSetEl2Enabled(config unsafe.Pointer, el2_enabled bool) HVReturn {
	if _hVVmConfigSetEl2EnabledSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmConfigSetEl2EnabledSymbol, uintptr(config), directSyscallBool(el2_enabled))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVVmConfigSetIPAGranuleSymbol uintptr
var _hVVmConfigSetIPAGranuleErr error

// HVVmConfigSetIPAGranule.
//
// Introduced in macOS 26.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_set_ipa_granule(_:_:)
func HVVmConfigSetIPAGranule(config unsafe.Pointer, granule HVIPAGranule) HVReturn {
	if _hVVmConfigSetIPAGranuleSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmConfigSetIPAGranuleSymbol, uintptr(config), uintptr(granule))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVVmConfigSetIPASizeSymbol uintptr
var _hVVmConfigSetIPASizeErr error

// HVVmConfigSetIPASize.
//
// Introduced in macOS 13.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_config_set_ipa_size(_:_:)
func HVVmConfigSetIPASize(config unsafe.Pointer, ipa_bit_length uint32) HVReturn {
	if _hVVmConfigSetIPASizeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmConfigSetIPASizeSymbol, uintptr(config), uintptr(ipa_bit_length))
	runtime.KeepAlive(config)
	return HVReturn(_r1)
}

var _hVVmCreateSymbol uintptr
var _hVVmCreateErr error

// HVVmCreate creates a VM instance for the current process.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_create(_:)
func HVVmCreate(config unsafe.Pointer) HVReturn {
	if _hVVmCreateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVmCreateSymbol, uintptr(config))
	runtime.KeepAlive(config)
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
	_r1 := directSyscall2(_hVVmDeallocateSymbol, uintptr(uva), size)
	runtime.KeepAlive(uva)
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
	_r1, _, _ := purego.SyscallN(_hVVmDestroySymbol)
	return HVReturn(_r1)
}

var _hVVmGetMaxVCPUCountSymbol uintptr
var _hVVmGetMaxVCPUCountErr error

// HVVmGetMaxVCPUCount returns the maximum number of vCPUs that the hypervisor supports.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_get_max_vcpu_count(_:)
func HVVmGetMaxVCPUCount(max_vcpu_count *uint32) HVReturn {
	if _hVVmGetMaxVCPUCountSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall1(_hVVmGetMaxVCPUCountSymbol, uintptr(unsafe.Pointer(max_vcpu_count)))
	runtime.KeepAlive(max_vcpu_count)
	return HVReturn(_r1)
}

var _hVVmMapSymbol uintptr
var _hVVmMapErr error

// HVVmMap maps a region in the virtual address space of the current process into the guest physical address space of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_map(_:_:_:_:)
func HVVmMap(addr unsafe.Pointer, ipa HVIPA, size uintptr, flags HVMemoryFlags) HVReturn {
	if _hVVmMapSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall4(_hVVmMapSymbol, uintptr(addr), uintptr(ipa), size, uintptr(flags))
	runtime.KeepAlive(addr)
	return HVReturn(_r1)
}

var _hVVmProtectSymbol uintptr
var _hVVmProtectErr error

// HVVmProtect modifies the permissions of a region in the guest physical address space of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_protect(_:_:_:)
func HVVmProtect(ipa HVIPA, size uintptr, flags HVMemoryFlags) HVReturn {
	if _hVVmProtectSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall3(_hVVmProtectSymbol, uintptr(ipa), size, uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmUnmapSymbol uintptr
var _hVVmUnmapErr error

// HVVmUnmap unmaps a region in the guest physical address space of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_unmap(_:_:)
func HVVmUnmap(ipa HVIPA, size uintptr) HVReturn {
	if _hVVmUnmapSymbol == 0 {
		return HVUnsupported
	}
	_r1 := directSyscall2(_hVVmUnmapSymbol, uintptr(ipa), size)
	return HVReturn(_r1)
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
	registerSymbol(&_hVVCPUGetSerrorSymbol, &_hVVCPUGetSerrorErr, frameworkHandle, "hv_vcpu_get_serror", "27.0")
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
	registerSymbol(&_hVVCPUGetWaitForInterruptTimeSymbol, &_hVVCPUGetWaitForInterruptTimeErr, frameworkHandle, "hv_vcpu_get_wait_for_interrupt_time", "27.0")
	registerSymbol(&_hVVCPUInvalidateTlbSymbol, &_hVVCPUInvalidateTlbErr, frameworkHandle, "hv_vcpu_invalidate_tlb", "27.0")
	registerSymbol(&_hVVCPURunSymbol, &_hVVCPURunErr, frameworkHandle, "hv_vcpu_run", "11.0")
	registerSymbol(&_hVVCPUSetPendingInterruptSymbol, &_hVVCPUSetPendingInterruptErr, frameworkHandle, "hv_vcpu_set_pending_interrupt", "11.0")
	registerSymbol(&_hVVCPUSetRegSymbol, &_hVVCPUSetRegErr, frameworkHandle, "hv_vcpu_set_reg", "11.0")
	registerSymbol(&_hVVCPUSetSerrorSymbol, &_hVVCPUSetSerrorErr, frameworkHandle, "hv_vcpu_set_serror", "27.0")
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
