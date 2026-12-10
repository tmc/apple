//go:build darwin && arm64

package hypervisor_test

import (
	"encoding/binary"
	"os"
	"runtime"
	"testing"
	"unsafe"

	"github.com/tmc/apple/hypervisor"
)

var (
	benchSinkU64  uint64
	benchSinkSIMD [16]byte
)

func setupBenchVM(b *testing.B) func() {
	b.Helper()
	ret := hypervisor.HVVmCreate(nil)
	if ret == hypervisor.HVDenied {
		b.Skip("hypervisor entitlement (com.apple.security.hypervisor) not available; sign test binary with entitlement to run")
	}
	if ret != hypervisor.HVSuccess {
		b.Fatalf("HVVmCreate(nil) = %v, want HVSuccess", ret)
	}
	return func() {
		if derr := hypervisor.HVVmDestroy(); derr != hypervisor.HVSuccess {
			b.Errorf("HVVmDestroy() = %v, want HVSuccess", derr)
		}
	}
}

func setupBenchVCPU(b *testing.B) (hypervisor.HVVCPU, *hypervisor.HVVCPUExit, func()) {
	b.Helper()
	destroyVM := setupBenchVM(b)

	var vcpu hypervisor.HVVCPU
	var exit *hypervisor.HVVCPUExit
	if ret := hypervisor.HVVCPUCreate(&vcpu, &exit, nil); ret != hypervisor.HVSuccess {
		destroyVM()
		b.Fatalf("HVVCPUCreate() = %v, want HVSuccess", ret)
	}
	return vcpu, exit, func() {
		if ret := hypervisor.HVVCPUDestroy(vcpu); ret != hypervisor.HVSuccess {
			b.Errorf("HVVCPUDestroy() = %v, want HVSuccess", ret)
		}
		destroyVM()
	}
}

func BenchmarkHVVCPUGetReg(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	var val uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegX0, &val); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUGetReg(X0) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
	benchSinkU64 = val
}

func BenchmarkHVVCPUSetReg(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegX0, uint64(i)); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUSetReg(X0) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
}

func BenchmarkHVVCPUGetSysReg(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	var val uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUGetSysReg(vcpu, hypervisor.HVSysRegTpidrEl0, &val); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUGetSysReg(TPIDR_EL0) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
	benchSinkU64 = val
}

func BenchmarkHVVCPUSetSysReg(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUSetSysReg(vcpu, hypervisor.HVSysRegTpidrEl0, uint64(i)); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUSetSysReg(TPIDR_EL0) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
}

func BenchmarkHVVCPUGetSIMDFPReg(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	var val [16]byte
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUGetSIMDFPReg(vcpu, hypervisor.HVSIMDFPRegQ0, &val); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUGetSIMDFPReg(Q0) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
	benchSinkSIMD = val
}

func BenchmarkHVVCPUSetSIMDFPReg(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	val := [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUSetSIMDFPReg(vcpu, hypervisor.HVSIMDFPRegQ0, val); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUSetSIMDFPReg(Q0) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
}

func BenchmarkHVVCPUSetVtimerMask(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	vcpu, _, cleanup := setupBenchVCPU(b)
	defer cleanup()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUSetVtimerMask(vcpu, i&1 == 0); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUSetVtimerMask() = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
}

func BenchmarkGPRegs(b *testing.B) {
	b.Run("Save", func(b *testing.B) {
		b.ReportAllocs()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		vcpu, _, cleanup := setupBenchVCPU(b)
		defer cleanup()

		var regs [31]uint64
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for r := hypervisor.HVRegX0; r <= hypervisor.HVRegX30; r++ {
				if ret := hypervisor.HVVCPUGetReg(vcpu, r, &regs[r]); ret != hypervisor.HVSuccess {
					b.Fatalf("HVVCPUGetReg(%v) = %v, want HVSuccess", r, ret)
				}
			}
		}
		b.StopTimer()
		benchSinkU64 = regs[30]
	})

	b.Run("Load", func(b *testing.B) {
		b.ReportAllocs()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		vcpu, _, cleanup := setupBenchVCPU(b)
		defer cleanup()

		var regs [31]uint64
		for r := range regs {
			regs[r] = uint64(r) + 1
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			for r := hypervisor.HVRegX0; r <= hypervisor.HVRegX30; r++ {
				if ret := hypervisor.HVVCPUSetReg(vcpu, r, regs[r]); ret != hypervisor.HVSuccess {
					b.Fatalf("HVVCPUSetReg(%v) = %v, want HVSuccess", r, ret)
				}
			}
		}
		b.StopTimer()
	})
}

func BenchmarkFPRegs(b *testing.B) {
	b.Run("Save", func(b *testing.B) {
		b.ReportAllocs()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		vcpu, _, cleanup := setupBenchVCPU(b)
		defer cleanup()

		var fpcr, fpsr uint64
		var qregs [32][16]byte
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if ret := hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegFpcr, &fpcr); ret != hypervisor.HVSuccess {
				b.Fatalf("HVVCPUGetReg(FPCR) = %v, want HVSuccess", ret)
			}
			if ret := hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegFpsr, &fpsr); ret != hypervisor.HVSuccess {
				b.Fatalf("HVVCPUGetReg(FPSR) = %v, want HVSuccess", ret)
			}
			for q := hypervisor.HVSIMDFPRegQ0; q <= hypervisor.HVSIMDFPRegQ31; q++ {
				if ret := hypervisor.HVVCPUGetSIMDFPReg(vcpu, q, &qregs[q]); ret != hypervisor.HVSuccess {
					b.Fatalf("HVVCPUGetSIMDFPReg(%v) = %v, want HVSuccess", q, ret)
				}
			}
		}
		b.StopTimer()
		benchSinkU64 = fpcr ^ fpsr
		benchSinkSIMD = qregs[31]
	})

	b.Run("Load", func(b *testing.B) {
		b.ReportAllocs()
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		vcpu, _, cleanup := setupBenchVCPU(b)
		defer cleanup()

		var fpcr, fpsr uint64
		if ret := hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegFpcr, &fpcr); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUGetReg(FPCR) = %v, want HVSuccess", ret)
		}
		if ret := hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegFpsr, &fpsr); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUGetReg(FPSR) = %v, want HVSuccess", ret)
		}
		var qregs [32][16]byte
		for q := range qregs {
			qregs[q][0] = byte(q + 1)
		}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegFpcr, fpcr); ret != hypervisor.HVSuccess {
				b.Fatalf("HVVCPUSetReg(FPCR) = %v, want HVSuccess", ret)
			}
			if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegFpsr, fpsr); ret != hypervisor.HVSuccess {
				b.Fatalf("HVVCPUSetReg(FPSR) = %v, want HVSuccess", ret)
			}
			for q := hypervisor.HVSIMDFPRegQ0; q <= hypervisor.HVSIMDFPRegQ31; q++ {
				if ret := hypervisor.HVVCPUSetSIMDFPReg(vcpu, q, qregs[q]); ret != hypervisor.HVSuccess {
					b.Fatalf("HVVCPUSetSIMDFPReg(%v) = %v, want HVSuccess", q, ret)
				}
			}
		}
		b.StopTimer()
	})
}

func BenchmarkVCPURun(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	destroyVM := setupBenchVM(b)
	defer destroyVM()

	pageSize := uintptr(os.Getpagesize())
	var uva unsafe.Pointer
	if ret := hypervisor.HVVmAllocate(unsafe.Pointer(&uva), pageSize, hypervisor.HVAllocateDefault); ret != hypervisor.HVSuccess {
		b.Fatalf("HVVmAllocate() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVmDeallocate(uva, pageSize); ret != hypervisor.HVSuccess {
			b.Errorf("HVVmDeallocate() = %v, want HVSuccess", ret)
		}
	}()

	// Guest code: HVC #0 (0xd4000002).
	mem := unsafe.Slice((*byte)(uva), pageSize)
	binary.LittleEndian.PutUint32(mem[0:4], 0xd4000002)

	const (
		guestIPA     hypervisor.HVIPA = 0x10000
		cpsrEL1hDAIF uint64           = 0x3c5 // EL1h with D, A, I, F masked
	)
	if ret := hypervisor.HVVmMap(uva, guestIPA, pageSize, hypervisor.HVMemoryRead|hypervisor.HVMemoryExec); ret != hypervisor.HVSuccess {
		b.Fatalf("HVVmMap() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVmUnmap(guestIPA, pageSize); ret != hypervisor.HVSuccess {
			b.Errorf("HVVmUnmap() = %v, want HVSuccess", ret)
		}
	}()

	var vcpu hypervisor.HVVCPU
	var exit *hypervisor.HVVCPUExit
	if ret := hypervisor.HVVCPUCreate(&vcpu, &exit, nil); ret != hypervisor.HVSuccess {
		b.Fatalf("HVVCPUCreate() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVCPUDestroy(vcpu); ret != hypervisor.HVSuccess {
			b.Errorf("HVVCPUDestroy() = %v, want HVSuccess", ret)
		}
	}()

	if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegCpsr, cpsrEL1hDAIF); ret != hypervisor.HVSuccess {
		b.Fatalf("HVVCPUSetReg(CPSR) = %v, want HVSuccess", ret)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegPC, guestIPA); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUSetReg(PC) = %v, want HVSuccess", ret)
		}
		if ret := hypervisor.HVVCPURun(vcpu); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPURun() = %v, want HVSuccess", ret)
		}
		if exit.Reason != hypervisor.HVExitReasonException {
			b.Fatalf("exit.Reason = %v, want HVExitReasonException", exit.Reason)
		}
	}
	b.StopTimer()
}

func BenchmarkVCPUConfigGetCCSIDR(b *testing.B) {
	b.ReportAllocs()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	cfg := hypervisor.HVVCPUConfigCreate()
	if cfg == nil {
		b.Fatal("HVVCPUConfigCreate() returned nil")
	}
	defer hypervisor.OSRelease(cfg)

	var values [8]uint64
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if ret := hypervisor.HVVCPUConfigGetCcsidrEl1SysRegValues(cfg, hypervisor.HVCacheTypeData, &values[0]); ret != hypervisor.HVSuccess {
			b.Fatalf("HVVCPUConfigGetCcsidrEl1SysRegValues(Data) = %v, want HVSuccess", ret)
		}
	}
	b.StopTimer()
	benchSinkU64 = values[0]
}
