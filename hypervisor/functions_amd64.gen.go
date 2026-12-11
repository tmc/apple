//go:build darwin && amd64

// Code generated from Apple documentation for Hypervisor. DO NOT EDIT.

package hypervisor

import (
	"unsafe"

	"github.com/tmc/apple/internal/appleffi"
)

var _hVCapabilityFuncSymbol uintptr
var _hVCapabilityFuncErr error

// HVCapabilityFunc gets the value of capabilities of the system.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_capability(_:_:)
func HVCapabilityFunc(capability uint64, value *uint64) HVReturn {
	if _hVCapabilityFuncSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVCapabilityFuncSymbol, uintptr(capability), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVTscClockSymbol uintptr
var _hVTscClockErr error

// HVTscClock returns the value of an abstract clock.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_tsc_clock()
func HVTscClock() uint64 {
	if _hVTscClockSymbol == 0 {
		panic(symbolCallError("hv_tsc_clock", "11.0", _hVTscClockErr))
	}
	_r1 := appleffi.Call0(_hVTscClockSymbol)
	return uint64(_r1)
}

var _hVVCPUAPICCtrlSymbol uintptr
var _hVVCPUAPICCtrlErr error

// HVVCPUAPICCtrl.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_ctrl(_:_:)
func HVVCPUAPICCtrl(vcpu uint64, ctrls HVAPICCtrl) HVReturn {
	if _hVVCPUAPICCtrlSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUAPICCtrlSymbol, uintptr(vcpu), uintptr(ctrls))
	return HVReturn(_r1)
}

var _hVVCPUAPICGetStateSymbol uintptr
var _hVVCPUAPICGetStateErr error

// HVVCPUAPICGetState.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_get_state(_:_:)
func HVVCPUAPICGetState(vcpu uint64, state *HVAPICStateExt) HVReturn {
	if _hVVCPUAPICGetStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUAPICGetStateSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(state)))
	return HVReturn(_r1)
}

var _hVVCPUAPICLscEnterImm32Symbol uintptr
var _hVVCPUAPICLscEnterImm32Err error

// HVVCPUAPICLscEnterImm32.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_lsc_enter_imm32(_:_:_:_:_:_:_:)
func HVVCPUAPICLscEnterImm32(vcpu uint64, rip uint64, ilen uint32, cs uint16, imm32 uint32, uva *uint64, count uint32) HVReturn {
	if _hVVCPUAPICLscEnterImm32Symbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call7(_hVVCPUAPICLscEnterImm32Symbol, uintptr(vcpu), uintptr(rip), uintptr(ilen), uintptr(cs), uintptr(imm32), uintptr(unsafe.Pointer(uva)), uintptr(count))
	return HVReturn(_r1)
}

var _hVVCPUAPICLscEnterR32Symbol uintptr
var _hVVCPUAPICLscEnterR32Err error

// HVVCPUAPICLscEnterR32.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_lsc_enter_r32(_:_:_:_:_:_:_:_:)
func HVVCPUAPICLscEnterR32(vcpu uint64, is_load bool, rip uint64, ilen uint32, cs uint16, reg HVX86Reg, uva *uint64, count uint32) HVReturn {
	if _hVVCPUAPICLscEnterR32Symbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call8(_hVVCPUAPICLscEnterR32Symbol, uintptr(vcpu), ffiBoolToUintptr(is_load), uintptr(rip), uintptr(ilen), uintptr(cs), uintptr(reg), uintptr(unsafe.Pointer(uva)), uintptr(count))
	return HVReturn(_r1)
}

var _hVVCPUAPICLscInvalidateSymbol uintptr
var _hVVCPUAPICLscInvalidateErr error

// HVVCPUAPICLscInvalidate.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_lsc_invalidate(_:)
func HVVCPUAPICLscInvalidate(vcpu uint64) HVReturn {
	if _hVVCPUAPICLscInvalidateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVCPUAPICLscInvalidateSymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUAPICPutStateSymbol uintptr
var _hVVCPUAPICPutStateErr error

// HVVCPUAPICPutState.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_put_state(_:_:)
func HVVCPUAPICPutState(vcpu uint64, state *HVAPICStateExt) HVReturn {
	if _hVVCPUAPICPutStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUAPICPutStateSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(state)))
	return HVReturn(_r1)
}

var _hVVCPUAPICReadSymbol uintptr
var _hVVCPUAPICReadErr error

// HVVCPUAPICRead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_read(_:_:_:)
func HVVCPUAPICRead(vcpu uint64, offset uint32, data *uint32) HVReturn {
	if _hVVCPUAPICReadSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUAPICReadSymbol, uintptr(vcpu), uintptr(offset), uintptr(unsafe.Pointer(data)))
	return HVReturn(_r1)
}

var _hVVCPUAPICTriggerLvtSymbol uintptr
var _hVVCPUAPICTriggerLvtErr error

// HVVCPUAPICTriggerLvt.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_trigger_lvt(_:_:)
func HVVCPUAPICTriggerLvt(vcpu uint64, flavor HVAPICLvtFlavor) HVReturn {
	if _hVVCPUAPICTriggerLvtSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUAPICTriggerLvtSymbol, uintptr(vcpu), uintptr(flavor))
	return HVReturn(_r1)
}

var _hVVCPUAPICWriteSymbol uintptr
var _hVVCPUAPICWriteErr error

// HVVCPUAPICWrite.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_apic_write(_:_:_:_:)
func HVVCPUAPICWrite(vcpu uint64, offset uint32, data uint32, no_side_effect *bool) HVReturn {
	if _hVVCPUAPICWriteSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call4(_hVVCPUAPICWriteSymbol, uintptr(vcpu), uintptr(offset), uintptr(data), uintptr(unsafe.Pointer(no_side_effect)))
	return HVReturn(_r1)
}

var _hVVCPUCreateSymbol uintptr
var _hVVCPUCreateErr error

// HVVCPUCreate creates a vCPU instance for the current thread.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_create(_:_:_:)
func HVVCPUCreate(vcpu *uint64, exit HVVCPUOptions) HVReturn {
	if _hVVCPUCreateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUCreateSymbol, uintptr(unsafe.Pointer(vcpu)), uintptr(exit))
	return HVReturn(_r1)
}

var _hVVCPUDestroySymbol uintptr
var _hVVCPUDestroyErr error

// HVVCPUDestroy destroys the vCPU instance associated with the current thread.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_destroy(_:)
func HVVCPUDestroy(vcpu uint64) HVReturn {
	if _hVVCPUDestroySymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVCPUDestroySymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUEnableManagedMsrSymbol uintptr
var _hVVCPUEnableManagedMsrErr error

// HVVCPUEnableManagedMsr enables the guest access of a managed Model-Specific Register (MSR).
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_enable_managed_msr(_:_:_:)
func HVVCPUEnableManagedMsr(vcpu uint64, msr uint32, enable bool) HVReturn {
	if _hVVCPUEnableManagedMsrSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUEnableManagedMsrSymbol, uintptr(vcpu), uintptr(msr), ffiBoolToUintptr(enable))
	return HVReturn(_r1)
}

var _hVVCPUEnableNativeMsrSymbol uintptr
var _hVVCPUEnableNativeMsrErr error

// HVVCPUEnableNativeMsr enables or disables a Model-Specific Register (MSR) that the VM uses natively.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_enable_native_msr(_:_:_:)
func HVVCPUEnableNativeMsr(vcpu uint64, msr uint32, enable bool) HVReturn {
	if _hVVCPUEnableNativeMsrSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUEnableNativeMsrSymbol, uintptr(vcpu), uintptr(msr), ffiBoolToUintptr(enable))
	return HVReturn(_r1)
}

var _hVVCPUExitAPICAccessReadSymbol uintptr
var _hVVCPUExitAPICAccessReadErr error

// HVVCPUExitAPICAccessRead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_exit_apic_access_read(_:_:)
func HVVCPUExitAPICAccessRead(vcpu uint64, value *uint32) HVReturn {
	if _hVVCPUExitAPICAccessReadSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUExitAPICAccessReadSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVCPUExitInfoSymbol uintptr
var _hVVCPUExitInfoErr error

// HVVCPUExitInfo.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_exit_info(_:_:)
func HVVCPUExitInfo(vcpu uint64, code *HVVmExitinfo) HVReturn {
	if _hVVCPUExitInfoSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUExitInfoSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(code)))
	return HVReturn(_r1)
}

var _hVVCPUExitInitApSymbol uintptr
var _hVVCPUExitInitApErr error

// HVVCPUExitInitAp.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_exit_init_ap(_:_:_:)
func HVVCPUExitInitAp(vcpu uint64, is_actv *bool, count uint32) HVReturn {
	if _hVVCPUExitInitApSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUExitInitApSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(is_actv)), uintptr(count))
	return HVReturn(_r1)
}

var _hVVCPUExitInjectExcpSymbol uintptr
var _hVVCPUExitInjectExcpErr error

// HVVCPUExitInjectExcp.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_exit_inject_excp(_:_:_:_:_:)
func HVVCPUExitInjectExcp(vcpu uint64, vec *uint8, valid *bool, code *uint32, restart *bool) HVReturn {
	if _hVVCPUExitInjectExcpSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call5(_hVVCPUExitInjectExcpSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(vec)), uintptr(unsafe.Pointer(valid)), uintptr(unsafe.Pointer(code)), uintptr(unsafe.Pointer(restart)))
	return HVReturn(_r1)
}

var _hVVCPUExitIoapicEoiSymbol uintptr
var _hVVCPUExitIoapicEoiErr error

// HVVCPUExitIoapicEoi.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_exit_ioapic_eoi(_:_:)
func HVVCPUExitIoapicEoi(vcpu uint64, vec *uint8) HVReturn {
	if _hVVCPUExitIoapicEoiSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUExitIoapicEoiSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(vec)))
	return HVReturn(_r1)
}

var _hVVCPUExitStartupApSymbol uintptr
var _hVVCPUExitStartupApErr error

// HVVCPUExitStartupAp.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_exit_startup_ap(_:_:_:_:)
func HVVCPUExitStartupAp(vcpu uint64, is_actv *bool, count uint32, ap_rip *uint64) HVReturn {
	if _hVVCPUExitStartupApSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call4(_hVVCPUExitStartupApSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(is_actv)), uintptr(count), uintptr(unsafe.Pointer(ap_rip)))
	return HVReturn(_r1)
}

var _hVVCPUFlushSymbol uintptr
var _hVVCPUFlushErr error

// HVVCPUFlush flushes the cached state of a vCPU.
//
// Introduced in macOS 10.10.
//
// Deprecated: Deprecated since macOS 11.0. This API has no effect and always returns HV_UNSUPPORTED
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_flush(_:)
func HVVCPUFlush(vcpu uint64) HVReturn {
	if _hVVCPUFlushSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVCPUFlushSymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUGetExecTimeSymbol uintptr
var _hVVCPUGetExecTimeErr error

// HVVCPUGetExecTime returns, by reference, the cumulative execution time of a vCPU, in nanoseconds.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_exec_time(_:_:)
func HVVCPUGetExecTime(vcpu uint64, time *uint64) HVReturn {
	if _hVVCPUGetExecTimeSymbol == 0 {
		return HVUnsupported
	}
	if time == nil {
		_r1 := appleffi.Call2(_hVVCPUGetExecTimeSymbol, uintptr(vcpu), 0)
		return HVReturn(_r1)
	}
	_r1, _out := appleffi.CallOut2(_hVVCPUGetExecTimeSymbol, uintptr(vcpu))
	if _r1 == 0 || _out != 0 {
		*time = uint64(_out)
	}
	return HVReturn(_r1)
}

var _hVVCPUGetIdleTimeSymbol uintptr
var _hVVCPUGetIdleTimeErr error

// HVVCPUGetIdleTime.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_get_idle_time(_:_:)
func HVVCPUGetIdleTime(vcpu uint64, time *uint64) HVReturn {
	if _hVVCPUGetIdleTimeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUGetIdleTimeSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(time)))
	return HVReturn(_r1)
}

var _hVVCPUInjectExtintSymbol uintptr
var _hVVCPUInjectExtintErr error

// HVVCPUInjectExtint.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_inject_extint(_:)
func HVVCPUInjectExtint(vcpu uint64) HVReturn {
	if _hVVCPUInjectExtintSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVCPUInjectExtintSymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUInterruptSymbol uintptr
var _hVVCPUInterruptErr error

// HVVCPUInterrupt forces the vCPU instances you provide to immediately exit the VM.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_interrupt(_:_:)
func HVVCPUInterrupt(vcpus *uint64, vcpu_count uint32) HVReturn {
	if _hVVCPUInterruptSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUInterruptSymbol, uintptr(unsafe.Pointer(vcpus)), uintptr(vcpu_count))
	return HVReturn(_r1)
}

var _hVVCPUInvalidateTlbSymbol uintptr
var _hVVCPUInvalidateTlbErr error

// HVVCPUInvalidateTlb invalidates the translation look-aside buffer (TLB) of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_invalidate_tlb(_:)
func HVVCPUInvalidateTlb(vcpu uint64) HVReturn {
	if _hVVCPUInvalidateTlbSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVCPUInvalidateTlbSymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPUReadFpstateSymbol uintptr
var _hVVCPUReadFpstateErr error

// HVVCPUReadFpstate returns, by reference, the current architectural x86 floating point and SIMD state of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_read_fpstate(_:_:_:)
func HVVCPUReadFpstate(vcpu uint64, buffer unsafe.Pointer, size uintptr) HVReturn {
	if _hVVCPUReadFpstateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUReadFpstateSymbol, uintptr(vcpu), uintptr(buffer), size)
	return HVReturn(_r1)
}

var _hVVCPUReadMsrSymbol uintptr
var _hVVCPUReadMsrErr error

// HVVCPUReadMsr returns, by reference, the current value of a Model-Specific Register (MSR) of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_read_msr(_:_:_:)
func HVVCPUReadMsr(vcpu uint64, msr uint32, value *uint64) HVReturn {
	if _hVVCPUReadMsrSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUReadMsrSymbol, uintptr(vcpu), uintptr(msr), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVCPUReadRegisterSymbol uintptr
var _hVVCPUReadRegisterErr error

// HVVCPUReadRegister returns, by reference, the current value of an architectural x86 register of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_read_register(_:_:_:)
func HVVCPUReadRegister(vcpu uint64, reg HVX86Reg, value *uint64) HVReturn {
	if _hVVCPUReadRegisterSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUReadRegisterSymbol, uintptr(vcpu), uintptr(reg), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVCPURunSymbol uintptr
var _hVVCPURunErr error

// HVVCPURun starts the execution of a vCPU.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_run(_:)
func HVVCPURun(vcpu uint64) HVReturn {
	if _hVVCPURunSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVCPURunSymbol, uintptr(vcpu))
	return HVReturn(_r1)
}

var _hVVCPURunUntilSymbol uintptr
var _hVVCPURunUntilErr error

// HVVCPURunUntil executes a vCPU until it reaches the deadline defined in absolute time units you provide.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_run_until(_:_:)
func HVVCPURunUntil(vcpu uint64, deadline uint64) HVReturn {
	if _hVVCPURunUntilSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPURunUntilSymbol, uintptr(vcpu), uintptr(deadline))
	return HVReturn(_r1)
}

var _hVVCPUSetMsrAccessSymbol uintptr
var _hVVCPUSetMsrAccessErr error

// HVVCPUSetMsrAccess controls the guest access of a managed Model-Specific Register (MSR).
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_msr_access(_:_:_:)
func HVVCPUSetMsrAccess(vcpu uint64, msr uint32, flags uint32) HVReturn {
	if _hVVCPUSetMsrAccessSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUSetMsrAccessSymbol, uintptr(vcpu), uintptr(msr), uintptr(flags))
	return HVReturn(_r1)
}

var _hVVCPUSetSpaceSymbol uintptr
var _hVVCPUSetSpaceErr error

// HVVCPUSetSpace associates the vCPU instance with an allocated address space.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_space(_:_:)
func HVVCPUSetSpace(vcpu uint64, asid uint32) HVReturn {
	if _hVVCPUSetSpaceSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUSetSpaceSymbol, uintptr(vcpu), uintptr(asid))
	return HVReturn(_r1)
}

var _hVVCPUSetTscRelativeSymbol uintptr
var _hVVCPUSetTscRelativeErr error

// HVVCPUSetTscRelative sets the offset of the guest timestamp-counter (TSC) relative to the Hypervisor’s TSC clock.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_set_tsc_relative(_:_:)
func HVVCPUSetTscRelative(vcpu uint64, offset int64) HVReturn {
	if _hVVCPUSetTscRelativeSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUSetTscRelativeSymbol, uintptr(vcpu), uintptr(offset))
	return HVReturn(_r1)
}

var _hVVCPUVmxStatusSymbol uintptr
var _hVVCPUVmxStatusErr error

// HVVCPUVmxStatus.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_vmx_status(_:_:)
func HVVCPUVmxStatus(vcpu uint64, status *uint32) HVReturn {
	if _hVVCPUVmxStatusSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVCPUVmxStatusSymbol, uintptr(vcpu), uintptr(unsafe.Pointer(status)))
	return HVReturn(_r1)
}

var _hVVCPUWriteFpstateSymbol uintptr
var _hVVCPUWriteFpstateErr error

// HVVCPUWriteFpstate sets the architectural x86 floating point and SIMD state of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_write_fpstate(_:_:_:)
func HVVCPUWriteFpstate(vcpu uint64, buffer unsafe.Pointer, size uintptr) HVReturn {
	if _hVVCPUWriteFpstateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUWriteFpstateSymbol, uintptr(vcpu), uintptr(buffer), size)
	return HVReturn(_r1)
}

var _hVVCPUWriteMsrSymbol uintptr
var _hVVCPUWriteMsrErr error

// HVVCPUWriteMsr sets the value of a Model-Specific Register (MSR) of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_write_msr(_:_:_:)
func HVVCPUWriteMsr(vcpu uint64, msr uint32, value uint64) HVReturn {
	if _hVVCPUWriteMsrSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUWriteMsrSymbol, uintptr(vcpu), uintptr(msr), uintptr(value))
	return HVReturn(_r1)
}

var _hVVCPUWriteRegisterSymbol uintptr
var _hVVCPUWriteRegisterErr error

// HVVCPUWriteRegister sets the value of an architectural x86 register of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vcpu_write_register(_:_:_:)
func HVVCPUWriteRegister(vcpu uint64, reg HVX86Reg, value uint64) HVReturn {
	if _hVVCPUWriteRegisterSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVCPUWriteRegisterSymbol, uintptr(vcpu), uintptr(reg), uintptr(value))
	return HVReturn(_r1)
}

var _hVVmAddPioNotifierSymbol uintptr
var _hVVmAddPioNotifierErr error

// HVVmAddPioNotifier generate a notification when the Hypervisor issues a matching guest port I/O.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_add_pio_notifier(_:_:_:_:_:)
func HVVmAddPioNotifier(addr uint16, size uintptr, value uint32, mach_port uint32, flags uint32) HVReturn {
	if _hVVmAddPioNotifierSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call5(_hVVmAddPioNotifierSymbol, uintptr(addr), size, uintptr(value), uintptr(mach_port), uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmAtpicAssertIrqSymbol uintptr
var _hVVmAtpicAssertIrqErr error

// HVVmAtpicAssertIrq.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_atpic_assert_irq(_:)
func HVVmAtpicAssertIrq(irq int32) HVReturn {
	if _hVVmAtpicAssertIrqSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmAtpicAssertIrqSymbol, uintptr(irq))
	return HVReturn(_r1)
}

var _hVVmAtpicDeassertIrqSymbol uintptr
var _hVVmAtpicDeassertIrqErr error

// HVVmAtpicDeassertIrq.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_atpic_deassert_irq(_:)
func HVVmAtpicDeassertIrq(irq int32) HVReturn {
	if _hVVmAtpicDeassertIrqSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmAtpicDeassertIrqSymbol, uintptr(irq))
	return HVReturn(_r1)
}

var _hVVmAtpicGetStateSymbol uintptr
var _hVVmAtpicGetStateErr error

// HVVmAtpicGetState.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_atpic_get_state(_:_:)
func HVVmAtpicGetState(state *HVAtpicStateExt, is_primary bool) HVReturn {
	if _hVVmAtpicGetStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmAtpicGetStateSymbol, uintptr(unsafe.Pointer(state)), ffiBoolToUintptr(is_primary))
	return HVReturn(_r1)
}

var _hVVmAtpicPortReadSymbol uintptr
var _hVVmAtpicPortReadErr error

// HVVmAtpicPortRead.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_atpic_port_read(_:_:)
func HVVmAtpicPortRead(port int32, valuep *uint8) HVReturn {
	if _hVVmAtpicPortReadSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmAtpicPortReadSymbol, uintptr(port), uintptr(unsafe.Pointer(valuep)))
	return HVReturn(_r1)
}

var _hVVmAtpicPortWriteSymbol uintptr
var _hVVmAtpicPortWriteErr error

// HVVmAtpicPortWrite.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_atpic_port_write(_:_:)
func HVVmAtpicPortWrite(port int32, value uint8) HVReturn {
	if _hVVmAtpicPortWriteSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmAtpicPortWriteSymbol, uintptr(port), uintptr(value))
	return HVReturn(_r1)
}

var _hVVmAtpicPutStateSymbol uintptr
var _hVVmAtpicPutStateErr error

// HVVmAtpicPutState.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_atpic_put_state(_:_:)
func HVVmAtpicPutState(state *HVAtpicStateExt, is_primary bool) HVReturn {
	if _hVVmAtpicPutStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmAtpicPutStateSymbol, uintptr(unsafe.Pointer(state)), ffiBoolToUintptr(is_primary))
	return HVReturn(_r1)
}

var _hVVmCreateSymbol uintptr
var _hVVmCreateErr error

// HVVmCreate creates a VM instance for the current process.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_create(_:)
func HVVmCreate(config HVVmOptions) HVReturn {
	if _hVVmCreateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmCreateSymbol, uintptr(config))
	return HVReturn(_r1)
}

var _hVVmIoapicAssertIrqSymbol uintptr
var _hVVmIoapicAssertIrqErr error

// HVVmIoapicAssertIrq.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_assert_irq(_:)
func HVVmIoapicAssertIrq(intin int32) HVReturn {
	if _hVVmIoapicAssertIrqSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmIoapicAssertIrqSymbol, uintptr(intin))
	return HVReturn(_r1)
}

var _hVVmIoapicDeassertIrqSymbol uintptr
var _hVVmIoapicDeassertIrqErr error

// HVVmIoapicDeassertIrq.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_deassert_irq(_:)
func HVVmIoapicDeassertIrq(intin int32) HVReturn {
	if _hVVmIoapicDeassertIrqSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmIoapicDeassertIrqSymbol, uintptr(intin))
	return HVReturn(_r1)
}

var _hVVmIoapicGetStateSymbol uintptr
var _hVVmIoapicGetStateErr error

// HVVmIoapicGetState.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_get_state(_:)
func HVVmIoapicGetState(state *HVIoapicStateExt) HVReturn {
	if _hVVmIoapicGetStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmIoapicGetStateSymbol, uintptr(unsafe.Pointer(state)))
	return HVReturn(_r1)
}

var _hVVmIoapicPulseIrqSymbol uintptr
var _hVVmIoapicPulseIrqErr error

// HVVmIoapicPulseIrq.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_pulse_irq(_:)
func HVVmIoapicPulseIrq(intin int32) HVReturn {
	if _hVVmIoapicPulseIrqSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmIoapicPulseIrqSymbol, uintptr(intin))
	return HVReturn(_r1)
}

var _hVVmIoapicPutStateSymbol uintptr
var _hVVmIoapicPutStateErr error

// HVVmIoapicPutState.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_put_state(_:)
func HVVmIoapicPutState(state *HVIoapicStateExt) HVReturn {
	if _hVVmIoapicPutStateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmIoapicPutStateSymbol, uintptr(unsafe.Pointer(state)))
	return HVReturn(_r1)
}

var _hVVmIoapicReadSymbol uintptr
var _hVVmIoapicReadErr error

// HVVmIoapicRead.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_read(_:_:)
func HVVmIoapicRead(gpa uint64, datap *uint32) HVReturn {
	if _hVVmIoapicReadSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmIoapicReadSymbol, uintptr(gpa), uintptr(unsafe.Pointer(datap)))
	return HVReturn(_r1)
}

var _hVVmIoapicWriteSymbol uintptr
var _hVVmIoapicWriteErr error

// HVVmIoapicWrite.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_ioapic_write(_:_:)
func HVVmIoapicWrite(gpa uint64, data uint32) HVReturn {
	if _hVVmIoapicWriteSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmIoapicWriteSymbol, uintptr(gpa), uintptr(data))
	return HVReturn(_r1)
}

var _hVVmLapicMsiSymbol uintptr
var _hVVmLapicMsiErr error

// HVVmLapicMsi.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_lapic_msi(_:_:)
func HVVmLapicMsi(addr uint64, data uint64) HVReturn {
	if _hVVmLapicMsiSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmLapicMsiSymbol, uintptr(addr), uintptr(data))
	return HVReturn(_r1)
}

var _hVVmLapicSetIntrSymbol uintptr
var _hVVmLapicSetIntrErr error

// HVVmLapicSetIntr.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_lapic_set_intr(_:_:_:)
func HVVmLapicSetIntr(vcpu uint64, vector uint8, trig HVAPICIntrTrigger) HVReturn {
	if _hVVmLapicSetIntrSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmLapicSetIntrSymbol, uintptr(vcpu), uintptr(vector), uintptr(trig))
	return HVReturn(_r1)
}

var _hVVmMapSymbol uintptr
var _hVVmMapErr error

// HVVmMap maps a region in the virtual address space of the current process into the guest physical address space of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_map(_:_:_:_:)
func HVVmMap(addr unsafe.Pointer, ipa uint64, size uintptr, flags HVMemoryFlags) HVReturn {
	if _hVVmMapSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call4(_hVVmMapSymbol, uintptr(addr), uintptr(ipa), size, uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmMapSpaceSymbol uintptr
var _hVVmMapSpaceErr error

// HVVmMapSpace maps a region in the virtual address space of the current task into a guest physical address space of the VM.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_map_space(_:_:_:_:_:)
func HVVmMapSpace(asid uint32, uva unsafe.Pointer, gpa uint64, size uintptr, flags HVMemoryFlags) HVReturn {
	if _hVVmMapSpaceSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call5(_hVVmMapSpaceSymbol, uintptr(asid), uintptr(uva), uintptr(gpa), size, uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmProtectSymbol uintptr
var _hVVmProtectErr error

// HVVmProtect modifies the permissions of a region in the guest physical address space of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_protect(_:_:_:)
func HVVmProtect(ipa uint64, size uintptr, flags HVMemoryFlags) HVReturn {
	if _hVVmProtectSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmProtectSymbol, uintptr(ipa), size, uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmProtectSpaceSymbol uintptr
var _hVVmProtectSpaceErr error

// HVVmProtectSpace modifies the permissions of a region in a guest physical address space of the VM.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_protect_space(_:_:_:_:)
func HVVmProtectSpace(asid uint32, gpa uint64, size uintptr, flags HVMemoryFlags) HVReturn {
	if _hVVmProtectSpaceSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call4(_hVVmProtectSpaceSymbol, uintptr(asid), uintptr(gpa), size, uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmRemovePioNotifierSymbol uintptr
var _hVVmRemovePioNotifierErr error

// HVVmRemovePioNotifier removes an existing I/O notifier that matches the specifications you provide.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_remove_pio_notifier(_:_:_:_:_:)
func HVVmRemovePioNotifier(addr uint16, size uintptr, value uint32, mach_port uint32, flags uint32) HVReturn {
	if _hVVmRemovePioNotifierSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call5(_hVVmRemovePioNotifierSymbol, uintptr(addr), size, uintptr(value), uintptr(mach_port), uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmSendIoapicIntrSymbol uintptr
var _hVVmSendIoapicIntrErr error

// HVVmSendIoapicIntr.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_send_ioapic_intr(_:)
func HVVmSendIoapicIntr(data uint64) HVReturn {
	if _hVVmSendIoapicIntrSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmSendIoapicIntrSymbol, uintptr(data))
	return HVReturn(_r1)
}

var _hVVmSetAPICBusFreqSymbol uintptr
var _hVVmSetAPICBusFreqErr error

// HVVmSetAPICBusFreq.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_set_apic_bus_freq(_:)
func HVVmSetAPICBusFreq(freq uint64) HVReturn {
	if _hVVmSetAPICBusFreqSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmSetAPICBusFreqSymbol, uintptr(freq))
	return HVReturn(_r1)
}

var _hVVmSpaceCreateSymbol uintptr
var _hVVmSpaceCreateErr error

// HVVmSpaceCreate creates an additional guest address space for the current task.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_space_create(_:)
func HVVmSpaceCreate(asid *uint32) HVReturn {
	if _hVVmSpaceCreateSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmSpaceCreateSymbol, uintptr(unsafe.Pointer(asid)))
	return HVReturn(_r1)
}

var _hVVmSpaceDestroySymbol uintptr
var _hVVmSpaceDestroyErr error

// HVVmSpaceDestroy destroys the address space instance associated with the current task.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_space_destroy(_:)
func HVVmSpaceDestroy(asid uint32) HVReturn {
	if _hVVmSpaceDestroySymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmSpaceDestroySymbol, uintptr(asid))
	return HVReturn(_r1)
}

var _hVVmSyncTscSymbol uintptr
var _hVVmSyncTscErr error

// HVVmSyncTsc synchronizes guest timestamp counters (TSC) across all vCPUs.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_sync_tsc(_:)
func HVVmSyncTsc(tsc uint64) HVReturn {
	if _hVVmSyncTscSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call1(_hVVmSyncTscSymbol, uintptr(tsc))
	return HVReturn(_r1)
}

var _hVVmUnmapSymbol uintptr
var _hVVmUnmapErr error

// HVVmUnmap unmaps a region in the guest physical address space of the VM.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_unmap(_:_:)
func HVVmUnmap(ipa uint64, size uintptr) HVReturn {
	if _hVVmUnmapSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmUnmapSymbol, uintptr(ipa), size)
	return HVReturn(_r1)
}

var _hVVmUnmapSpaceSymbol uintptr
var _hVVmUnmapSpaceErr error

// HVVmUnmapSpace umaps a region in a guest physical address space of the VM.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vm_unmap_space(_:_:_:)
func HVVmUnmapSpace(asid uint32, gpa uint64, size uintptr) HVReturn {
	if _hVVmUnmapSpaceSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmUnmapSpaceSymbol, uintptr(asid), uintptr(gpa), size)
	return HVReturn(_r1)
}

var _hVVmxGetMsrInfoSymbol uintptr
var _hVVmxGetMsrInfoErr error

// HVVmxGetMsrInfo returns information about guest MSR configuration.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_get_msr_info(_:_:)
func HVVmxGetMsrInfo(field unsafe.Pointer, value *uint64) HVReturn {
	if _hVVmxGetMsrInfoSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmxGetMsrInfoSymbol, uintptr(field), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVmxReadCapabilitySymbol uintptr
var _hVVmxReadCapabilityErr error

// HVVmxReadCapability returns, by reference, the VMX virtualization capabilities of the host processor.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_read_capability(_:_:)
func HVVmxReadCapability(field HVVmxCapability, value *uint64) HVReturn {
	if _hVVmxReadCapabilitySymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmxReadCapabilitySymbol, uintptr(field), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVmxVCPUGetCapWriteVmcsSymbol uintptr
var _hVVmxVCPUGetCapWriteVmcsErr error

// HVVmxVCPUGetCapWriteVmcs returns the allowed_0 and allowed_1 masks for a VMCS field of a vCPU.
//
// Introduced in macOS 11.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_get_cap_write_vmcs(_:_:_:_:)
func HVVmxVCPUGetCapWriteVmcs(vcpu uint64, field uint32, allowed_0 *uint64, allowed_1 *uint64) HVReturn {
	if _hVVmxVCPUGetCapWriteVmcsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call4(_hVVmxVCPUGetCapWriteVmcsSymbol, uintptr(vcpu), uintptr(field), uintptr(unsafe.Pointer(allowed_0)), uintptr(unsafe.Pointer(allowed_1)))
	return HVReturn(_r1)
}

var _hVVmxVCPUReadShadowVmcsSymbol uintptr
var _hVVmxVCPUReadShadowVmcsErr error

// HVVmxVCPUReadShadowVmcs returns the current value of a shadow VMCS field of a vCPU.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_read_shadow_vmcs(_:_:_:)
func HVVmxVCPUReadShadowVmcs(vcpu uint64, field uint32, value *uint64) HVReturn {
	if _hVVmxVCPUReadShadowVmcsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmxVCPUReadShadowVmcsSymbol, uintptr(vcpu), uintptr(field), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVmxVCPUReadVmcsSymbol uintptr
var _hVVmxVCPUReadVmcsErr error

// HVVmxVCPUReadVmcs returns, by reference, the current value of a virtual machine control structure (VMCS) field of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_read_vmcs(_:_:_:)
func HVVmxVCPUReadVmcs(vcpu uint64, field uint32, value *uint64) HVReturn {
	if _hVVmxVCPUReadVmcsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmxVCPUReadVmcsSymbol, uintptr(vcpu), uintptr(field), uintptr(unsafe.Pointer(value)))
	return HVReturn(_r1)
}

var _hVVmxVCPUSetAPICAddressSymbol uintptr
var _hVVmxVCPUSetAPICAddressErr error

// HVVmxVCPUSetAPICAddress sets the address of the guest Advanced Programmable Interrupt Controller (APIC) for a vCPU in the guest physical address space of the VM.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_set_apic_address(_:_:)
func HVVmxVCPUSetAPICAddress(vcpu uint64, gpa uint64) HVReturn {
	if _hVVmxVCPUSetAPICAddressSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call2(_hVVmxVCPUSetAPICAddressSymbol, uintptr(vcpu), uintptr(gpa))
	return HVReturn(_r1)
}

var _hVVmxVCPUSetAPICAddressSpaceSymbol uintptr
var _hVVmxVCPUSetAPICAddressSpaceErr error

// HVVmxVCPUSetAPICAddressSpace.
//
// Introduced in macOS 12.0.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_set_apic_address_space(_:_:_:)
func HVVmxVCPUSetAPICAddressSpace(vcpu uint64, asid uint32, gpa uint64) HVReturn {
	if _hVVmxVCPUSetAPICAddressSpaceSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmxVCPUSetAPICAddressSpaceSymbol, uintptr(vcpu), uintptr(asid), uintptr(gpa))
	return HVReturn(_r1)
}

var _hVVmxVCPUSetShadowAccessSymbol uintptr
var _hVVmxVCPUSetShadowAccessErr error

// HVVmxVCPUSetShadowAccess set the access permissions of a shadow VMCS field of a vCPU.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_set_shadow_access(_:_:_:)
func HVVmxVCPUSetShadowAccess(vcpu uint64, field uint32, flags uint64) HVReturn {
	if _hVVmxVCPUSetShadowAccessSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmxVCPUSetShadowAccessSymbol, uintptr(vcpu), uintptr(field), uintptr(flags))
	return HVReturn(_r1)
}

var _hVVmxVCPUWriteShadowVmcsSymbol uintptr
var _hVVmxVCPUWriteShadowVmcsErr error

// HVVmxVCPUWriteShadowVmcs set the value of a shadow VMCS field of a vCPU.
//
// Introduced in macOS 10.15.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_write_shadow_vmcs(_:_:_:)
func HVVmxVCPUWriteShadowVmcs(vcpu uint64, field uint32, value uint64) HVReturn {
	if _hVVmxVCPUWriteShadowVmcsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmxVCPUWriteShadowVmcsSymbol, uintptr(vcpu), uintptr(field), uintptr(value))
	return HVReturn(_r1)
}

var _hVVmxVCPUWriteVmcsSymbol uintptr
var _hVVmxVCPUWriteVmcsErr error

// HVVmxVCPUWriteVmcs sets the value of a virtual machine control structure (VMCS) field of a vCPU.
//
// Introduced in macOS 10.10.
//
// See: https://developer.apple.com/documentation/Hypervisor/hv_vmx_vcpu_write_vmcs(_:_:_:)
func HVVmxVCPUWriteVmcs(vcpu uint64, field uint32, value uint64) HVReturn {
	if _hVVmxVCPUWriteVmcsSymbol == 0 {
		return HVUnsupported
	}
	_r1 := appleffi.Call3(_hVVmxVCPUWriteVmcsSymbol, uintptr(vcpu), uintptr(field), uintptr(value))
	return HVReturn(_r1)
}

func init() {
	if frameworkHandle == 0 {
		return
	}
	registerSymbol(&_hVCapabilityFuncSymbol, &_hVCapabilityFuncErr, frameworkHandle, "hv_capability", "10.15")
	registerSymbol(&_hVTscClockSymbol, &_hVTscClockErr, frameworkHandle, "hv_tsc_clock", "11.0")
	registerSymbol(&_hVVCPUAPICCtrlSymbol, &_hVVCPUAPICCtrlErr, frameworkHandle, "hv_vcpu_apic_ctrl", "12.0")
	registerSymbol(&_hVVCPUAPICGetStateSymbol, &_hVVCPUAPICGetStateErr, frameworkHandle, "hv_vcpu_apic_get_state", "12.0")
	registerSymbol(&_hVVCPUAPICLscEnterImm32Symbol, &_hVVCPUAPICLscEnterImm32Err, frameworkHandle, "hv_vcpu_apic_lsc_enter_imm32", "12.0")
	registerSymbol(&_hVVCPUAPICLscEnterR32Symbol, &_hVVCPUAPICLscEnterR32Err, frameworkHandle, "hv_vcpu_apic_lsc_enter_r32", "12.0")
	registerSymbol(&_hVVCPUAPICLscInvalidateSymbol, &_hVVCPUAPICLscInvalidateErr, frameworkHandle, "hv_vcpu_apic_lsc_invalidate", "12.0")
	registerSymbol(&_hVVCPUAPICPutStateSymbol, &_hVVCPUAPICPutStateErr, frameworkHandle, "hv_vcpu_apic_put_state", "12.0")
	registerSymbol(&_hVVCPUAPICReadSymbol, &_hVVCPUAPICReadErr, frameworkHandle, "hv_vcpu_apic_read", "12.0")
	registerSymbol(&_hVVCPUAPICTriggerLvtSymbol, &_hVVCPUAPICTriggerLvtErr, frameworkHandle, "hv_vcpu_apic_trigger_lvt", "12.0")
	registerSymbol(&_hVVCPUAPICWriteSymbol, &_hVVCPUAPICWriteErr, frameworkHandle, "hv_vcpu_apic_write", "12.0")
	registerSymbol(&_hVVCPUCreateSymbol, &_hVVCPUCreateErr, frameworkHandle, "hv_vcpu_create", "11.0")
	registerSymbol(&_hVVCPUDestroySymbol, &_hVVCPUDestroyErr, frameworkHandle, "hv_vcpu_destroy", "11.0")
	registerSymbol(&_hVVCPUEnableManagedMsrSymbol, &_hVVCPUEnableManagedMsrErr, frameworkHandle, "hv_vcpu_enable_managed_msr", "11.0")
	registerSymbol(&_hVVCPUEnableNativeMsrSymbol, &_hVVCPUEnableNativeMsrErr, frameworkHandle, "hv_vcpu_enable_native_msr", "10.10")
	registerSymbol(&_hVVCPUExitAPICAccessReadSymbol, &_hVVCPUExitAPICAccessReadErr, frameworkHandle, "hv_vcpu_exit_apic_access_read", "12.0")
	registerSymbol(&_hVVCPUExitInfoSymbol, &_hVVCPUExitInfoErr, frameworkHandle, "hv_vcpu_exit_info", "12.0")
	registerSymbol(&_hVVCPUExitInitApSymbol, &_hVVCPUExitInitApErr, frameworkHandle, "hv_vcpu_exit_init_ap", "12.0")
	registerSymbol(&_hVVCPUExitInjectExcpSymbol, &_hVVCPUExitInjectExcpErr, frameworkHandle, "hv_vcpu_exit_inject_excp", "12.0")
	registerSymbol(&_hVVCPUExitIoapicEoiSymbol, &_hVVCPUExitIoapicEoiErr, frameworkHandle, "hv_vcpu_exit_ioapic_eoi", "12.0")
	registerSymbol(&_hVVCPUExitStartupApSymbol, &_hVVCPUExitStartupApErr, frameworkHandle, "hv_vcpu_exit_startup_ap", "12.0")
	registerSymbol(&_hVVCPUFlushSymbol, &_hVVCPUFlushErr, frameworkHandle, "hv_vcpu_flush", "10.10")
	registerSymbol(&_hVVCPUGetExecTimeSymbol, &_hVVCPUGetExecTimeErr, frameworkHandle, "hv_vcpu_get_exec_time", "11.0")
	registerSymbol(&_hVVCPUGetIdleTimeSymbol, &_hVVCPUGetIdleTimeErr, frameworkHandle, "hv_vcpu_get_idle_time", "12.0")
	registerSymbol(&_hVVCPUInjectExtintSymbol, &_hVVCPUInjectExtintErr, frameworkHandle, "hv_vcpu_inject_extint", "12.0")
	registerSymbol(&_hVVCPUInterruptSymbol, &_hVVCPUInterruptErr, frameworkHandle, "hv_vcpu_interrupt", "10.10")
	registerSymbol(&_hVVCPUInvalidateTlbSymbol, &_hVVCPUInvalidateTlbErr, frameworkHandle, "hv_vcpu_invalidate_tlb", "10.10")
	registerSymbol(&_hVVCPUReadFpstateSymbol, &_hVVCPUReadFpstateErr, frameworkHandle, "hv_vcpu_read_fpstate", "10.10")
	registerSymbol(&_hVVCPUReadMsrSymbol, &_hVVCPUReadMsrErr, frameworkHandle, "hv_vcpu_read_msr", "10.10")
	registerSymbol(&_hVVCPUReadRegisterSymbol, &_hVVCPUReadRegisterErr, frameworkHandle, "hv_vcpu_read_register", "10.10")
	registerSymbol(&_hVVCPURunSymbol, &_hVVCPURunErr, frameworkHandle, "hv_vcpu_run", "11.0")
	registerSymbol(&_hVVCPURunUntilSymbol, &_hVVCPURunUntilErr, frameworkHandle, "hv_vcpu_run_until", "10.15")
	registerSymbol(&_hVVCPUSetMsrAccessSymbol, &_hVVCPUSetMsrAccessErr, frameworkHandle, "hv_vcpu_set_msr_access", "11.0")
	registerSymbol(&_hVVCPUSetSpaceSymbol, &_hVVCPUSetSpaceErr, frameworkHandle, "hv_vcpu_set_space", "10.15")
	registerSymbol(&_hVVCPUSetTscRelativeSymbol, &_hVVCPUSetTscRelativeErr, frameworkHandle, "hv_vcpu_set_tsc_relative", "11.0")
	registerSymbol(&_hVVCPUVmxStatusSymbol, &_hVVCPUVmxStatusErr, frameworkHandle, "hv_vcpu_vmx_status", "12.0")
	registerSymbol(&_hVVCPUWriteFpstateSymbol, &_hVVCPUWriteFpstateErr, frameworkHandle, "hv_vcpu_write_fpstate", "10.10")
	registerSymbol(&_hVVCPUWriteMsrSymbol, &_hVVCPUWriteMsrErr, frameworkHandle, "hv_vcpu_write_msr", "10.10")
	registerSymbol(&_hVVCPUWriteRegisterSymbol, &_hVVCPUWriteRegisterErr, frameworkHandle, "hv_vcpu_write_register", "10.10")
	registerSymbol(&_hVVmAddPioNotifierSymbol, &_hVVmAddPioNotifierErr, frameworkHandle, "hv_vm_add_pio_notifier", "11.0")
	registerSymbol(&_hVVmAtpicAssertIrqSymbol, &_hVVmAtpicAssertIrqErr, frameworkHandle, "hv_vm_atpic_assert_irq", "12.0")
	registerSymbol(&_hVVmAtpicDeassertIrqSymbol, &_hVVmAtpicDeassertIrqErr, frameworkHandle, "hv_vm_atpic_deassert_irq", "12.0")
	registerSymbol(&_hVVmAtpicGetStateSymbol, &_hVVmAtpicGetStateErr, frameworkHandle, "hv_vm_atpic_get_state", "12.0")
	registerSymbol(&_hVVmAtpicPortReadSymbol, &_hVVmAtpicPortReadErr, frameworkHandle, "hv_vm_atpic_port_read", "")
	registerSymbol(&_hVVmAtpicPortWriteSymbol, &_hVVmAtpicPortWriteErr, frameworkHandle, "hv_vm_atpic_port_write", "")
	registerSymbol(&_hVVmAtpicPutStateSymbol, &_hVVmAtpicPutStateErr, frameworkHandle, "hv_vm_atpic_put_state", "12.0")
	registerSymbol(&_hVVmCreateSymbol, &_hVVmCreateErr, frameworkHandle, "hv_vm_create", "11.0")
	registerSymbol(&_hVVmIoapicAssertIrqSymbol, &_hVVmIoapicAssertIrqErr, frameworkHandle, "hv_vm_ioapic_assert_irq", "12.0")
	registerSymbol(&_hVVmIoapicDeassertIrqSymbol, &_hVVmIoapicDeassertIrqErr, frameworkHandle, "hv_vm_ioapic_deassert_irq", "12.0")
	registerSymbol(&_hVVmIoapicGetStateSymbol, &_hVVmIoapicGetStateErr, frameworkHandle, "hv_vm_ioapic_get_state", "12.0")
	registerSymbol(&_hVVmIoapicPulseIrqSymbol, &_hVVmIoapicPulseIrqErr, frameworkHandle, "hv_vm_ioapic_pulse_irq", "12.0")
	registerSymbol(&_hVVmIoapicPutStateSymbol, &_hVVmIoapicPutStateErr, frameworkHandle, "hv_vm_ioapic_put_state", "12.0")
	registerSymbol(&_hVVmIoapicReadSymbol, &_hVVmIoapicReadErr, frameworkHandle, "hv_vm_ioapic_read", "12.0")
	registerSymbol(&_hVVmIoapicWriteSymbol, &_hVVmIoapicWriteErr, frameworkHandle, "hv_vm_ioapic_write", "12.0")
	registerSymbol(&_hVVmLapicMsiSymbol, &_hVVmLapicMsiErr, frameworkHandle, "hv_vm_lapic_msi", "12.0")
	registerSymbol(&_hVVmLapicSetIntrSymbol, &_hVVmLapicSetIntrErr, frameworkHandle, "hv_vm_lapic_set_intr", "12.0")
	registerSymbol(&_hVVmMapSymbol, &_hVVmMapErr, frameworkHandle, "hv_vm_map", "11.0")
	registerSymbol(&_hVVmMapSpaceSymbol, &_hVVmMapSpaceErr, frameworkHandle, "hv_vm_map_space", "10.15")
	registerSymbol(&_hVVmProtectSymbol, &_hVVmProtectErr, frameworkHandle, "hv_vm_protect", "11.0")
	registerSymbol(&_hVVmProtectSpaceSymbol, &_hVVmProtectSpaceErr, frameworkHandle, "hv_vm_protect_space", "10.15")
	registerSymbol(&_hVVmRemovePioNotifierSymbol, &_hVVmRemovePioNotifierErr, frameworkHandle, "hv_vm_remove_pio_notifier", "11.0")
	registerSymbol(&_hVVmSendIoapicIntrSymbol, &_hVVmSendIoapicIntrErr, frameworkHandle, "hv_vm_send_ioapic_intr", "12.0")
	registerSymbol(&_hVVmSetAPICBusFreqSymbol, &_hVVmSetAPICBusFreqErr, frameworkHandle, "hv_vm_set_apic_bus_freq", "12.0")
	registerSymbol(&_hVVmSpaceCreateSymbol, &_hVVmSpaceCreateErr, frameworkHandle, "hv_vm_space_create", "10.15")
	registerSymbol(&_hVVmSpaceDestroySymbol, &_hVVmSpaceDestroyErr, frameworkHandle, "hv_vm_space_destroy", "10.15")
	registerSymbol(&_hVVmSyncTscSymbol, &_hVVmSyncTscErr, frameworkHandle, "hv_vm_sync_tsc", "10.10")
	registerSymbol(&_hVVmUnmapSymbol, &_hVVmUnmapErr, frameworkHandle, "hv_vm_unmap", "11.0")
	registerSymbol(&_hVVmUnmapSpaceSymbol, &_hVVmUnmapSpaceErr, frameworkHandle, "hv_vm_unmap_space", "10.15")
	registerSymbol(&_hVVmxGetMsrInfoSymbol, &_hVVmxGetMsrInfoErr, frameworkHandle, "hv_vmx_get_msr_info", "11.0")
	registerSymbol(&_hVVmxReadCapabilitySymbol, &_hVVmxReadCapabilityErr, frameworkHandle, "hv_vmx_read_capability", "10.10")
	registerSymbol(&_hVVmxVCPUGetCapWriteVmcsSymbol, &_hVVmxVCPUGetCapWriteVmcsErr, frameworkHandle, "hv_vmx_vcpu_get_cap_write_vmcs", "11.0")
	registerSymbol(&_hVVmxVCPUReadShadowVmcsSymbol, &_hVVmxVCPUReadShadowVmcsErr, frameworkHandle, "hv_vmx_vcpu_read_shadow_vmcs", "10.15")
	registerSymbol(&_hVVmxVCPUReadVmcsSymbol, &_hVVmxVCPUReadVmcsErr, frameworkHandle, "hv_vmx_vcpu_read_vmcs", "10.10")
	registerSymbol(&_hVVmxVCPUSetAPICAddressSymbol, &_hVVmxVCPUSetAPICAddressErr, frameworkHandle, "hv_vmx_vcpu_set_apic_address", "10.10")
	registerSymbol(&_hVVmxVCPUSetAPICAddressSpaceSymbol, &_hVVmxVCPUSetAPICAddressSpaceErr, frameworkHandle, "hv_vmx_vcpu_set_apic_address_space", "12.0")
	registerSymbol(&_hVVmxVCPUSetShadowAccessSymbol, &_hVVmxVCPUSetShadowAccessErr, frameworkHandle, "hv_vmx_vcpu_set_shadow_access", "10.15")
	registerSymbol(&_hVVmxVCPUWriteShadowVmcsSymbol, &_hVVmxVCPUWriteShadowVmcsErr, frameworkHandle, "hv_vmx_vcpu_write_shadow_vmcs", "10.15")
	registerSymbol(&_hVVmxVCPUWriteVmcsSymbol, &_hVVmxVCPUWriteVmcsErr, frameworkHandle, "hv_vmx_vcpu_write_vmcs", "10.10")
}
