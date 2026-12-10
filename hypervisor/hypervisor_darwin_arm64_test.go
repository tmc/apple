//go:build darwin && arm64

package hypervisor_test

import (
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/apple/hypervisor"
)

func requireHypervisorVM(t *testing.T) {
	t.Helper()
	ret := hypervisor.HVVmCreate(nil)
	if ret == hypervisor.HVDenied {
		t.Skip("hypervisor entitlement (com.apple.security.hypervisor) not available; sign test binary with entitlement to run")
	}
	if ret != hypervisor.HVSuccess {
		t.Fatalf("HVVmCreate(nil) = %v, want HVSuccess", ret)
	}
	t.Cleanup(func() {
		if derr := hypervisor.HVVmDestroy(); derr != hypervisor.HVSuccess {
			t.Errorf("HVVmDestroy() = %v, want HVSuccess", derr)
		}
	})
}

func TestHVVCPUSIMDFPRegRoundTrip(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	requireHypervisorVM(t)

	var vcpu hypervisor.HVVCPU
	var exit *hypervisor.HVVCPUExit
	if ret := hypervisor.HVVCPUCreate(&vcpu, &exit, nil); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUCreate() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVCPUDestroy(vcpu); ret != hypervisor.HVSuccess {
			t.Errorf("HVVCPUDestroy() = %v, want HVSuccess", ret)
		}
	}()

	for q := uint32(0); q < 32; q++ {
		reg := hypervisor.HVSIMDFPReg(uint32(hypervisor.HVSIMDFPRegQ0) + q)
		var want [16]byte
		for i := range want {
			want[i] = byte(q*17 + uint32(i) + 1)
		}
		if ret := hypervisor.HVVCPUSetSIMDFPReg(vcpu, reg, want); ret != hypervisor.HVSuccess {
			t.Fatalf("HVVCPUSetSIMDFPReg(Q%d) = %v, want HVSuccess", q, ret)
		}
		var got [16]byte
		if ret := hypervisor.HVVCPUGetSIMDFPReg(vcpu, reg, &got); ret != hypervisor.HVSuccess {
			t.Fatalf("HVVCPUGetSIMDFPReg(Q%d) = %v, want HVSuccess", q, ret)
		}
		if got != want {
			t.Fatalf("Q%d mismatch:\n  got  = %x\n  want = %x", q, got, want)
		}
	}
}

func TestHVVCPUConfigGetCCSIDR(t *testing.T) {
	cfg := hypervisor.HVVCPUConfigCreate()
	if cfg == nil {
		t.Fatal("HVVCPUConfigCreate() returned nil")
	}
	defer hypervisor.OSRelease(cfg)

	var values [8]uint64
	ret := hypervisor.HVVCPUConfigGetCcsidrEl1SysRegValues(cfg, hypervisor.HVCacheTypeData, &values[0])
	if ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUConfigGetCcsidrEl1SysRegValues(Data) = %v, want HVSuccess", ret)
	}
	nonZero := false
	for _, v := range values {
		if v != 0 {
			nonZero = true
			break
		}
	}
	if !nonZero {
		t.Fatalf("HVVCPUConfigGetCcsidrEl1SysRegValues(Data) wrote all zeroes: %v", values)
	}
}

func TestMemoryAndAllocateFlagsTypes(t *testing.T) {
	// Compile-time verification: constants have the named flag types and require no casts.
	var memFlags hypervisor.HVMemoryFlags = hypervisor.HVMemoryRead | hypervisor.HVMemoryWrite | hypervisor.HVMemoryExec
	var allocFlags hypervisor.HVAllocateFlags = hypervisor.HVAllocateDefault
	if unsafe.Sizeof(memFlags) != 8 {
		t.Fatalf("sizeof(HVMemoryFlags) = %d, want 8", unsafe.Sizeof(memFlags))
	}
	if unsafe.Sizeof(allocFlags) != 8 {
		t.Fatalf("sizeof(HVAllocateFlags) = %d, want 8", unsafe.Sizeof(allocFlags))
	}

	requireHypervisorVM(t)

	pageSize := uintptr(os.Getpagesize())
	var uva unsafe.Pointer
	if ret := hypervisor.HVVmAllocate(unsafe.Pointer(&uva), pageSize, hypervisor.HVAllocateDefault); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVmAllocate() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVmDeallocate(uva, pageSize); ret != hypervisor.HVSuccess {
			t.Errorf("HVVmDeallocate() = %v, want HVSuccess", ret)
		}
	}()

	const ipa hypervisor.HVIPA = 0x10000
	if ret := hypervisor.HVVmMap(uva, ipa, pageSize, hypervisor.HVMemoryRead|hypervisor.HVMemoryWrite); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVmMap() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVmUnmap(ipa, pageSize); ret != hypervisor.HVSuccess {
			t.Errorf("HVVmUnmap() = %v, want HVSuccess", ret)
		}
	}()

	if ret := hypervisor.HVVmProtect(ipa, pageSize, hypervisor.HVMemoryRead|hypervisor.HVMemoryExec); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVmProtect() = %v, want HVSuccess", ret)
	}
}

func TestOSReleaseLoop(t *testing.T) {
	// nil must be a safe no-op.
	if err := hypervisor.TryOSRelease(nil); err != nil {
		t.Fatalf("TryOSRelease(nil) = %v, want nil", err)
	}
	hypervisor.OSRelease(nil)

	const iterations = 1000
	for range iterations {
		vmCfg := hypervisor.HVVmConfigCreate()
		if vmCfg == nil {
			t.Fatal("HVVmConfigCreate() returned nil")
		}
		hypervisor.OSRelease(vmCfg)

		vcpuCfg := hypervisor.HVVCPUConfigCreate()
		if vcpuCfg == nil {
			t.Fatal("HVVCPUConfigCreate() returned nil")
		}
		hypervisor.OSRelease(vcpuCfg)

		gicCfg := hypervisor.HVGICConfigCreate()
		if gicCfg == nil {
			t.Fatal("HVGICConfigCreate() returned nil")
		}
		hypervisor.OSRelease(gicCfg)
	}
}

func TestHVReturnErrors(t *testing.T) {
	if err := hypervisor.HVSuccess.Err(); err != nil {
		t.Fatalf("HVSuccess.Err() = %v, want nil", err)
	}

	cases := []struct {
		code       hypervisor.HVReturn
		wantSubstr string
	}{
		{hypervisor.HVError, "HVError"},
		{hypervisor.HVBusy, "HVBusy"},
		{hypervisor.HVBadArgument, "HVBadArgument"},
		{hypervisor.HVIllegalGuestState, "HVIllegalGuestState"},
		{hypervisor.HVNoResources, "HVNoResources"},
		{hypervisor.HVNoDevice, "HVNoDevice"},
		{hypervisor.HVDenied, "HVDenied"},
		{hypervisor.HVUnsupported, "HVUnsupported"},
	}
	for _, tc := range cases {
		err := tc.code.Err()
		if err == nil {
			t.Errorf("%v.Err() = nil, want non-nil", tc.code)
			continue
		}
		if !errors.Is(err, tc.code) {
			t.Errorf("errors.Is(%v, %v) = false, want true", err, tc.code)
		}
		if !strings.Contains(err.Error(), tc.wantSubstr) {
			t.Errorf("Error() = %q, want substring %q", err.Error(), tc.wantSubstr)
		}
	}
	if hypervisor.HVExists != hypervisor.HVReturn(-85377016) {
		t.Fatalf("HVExists = %d, want -85377016", hypervisor.HVExists)
	}
}

func TestStructLayouts(t *testing.T) {
	// Verified against arm64 Hypervisor.framework SDK headers with clang.
	var exc hypervisor.HVVCPUExitException
	if got := unsafe.Sizeof(exc); got != 24 {
		t.Errorf("sizeof(HVVCPUExitException) = %d, want 24", got)
	}
	if got := unsafe.Alignof(exc); got != 8 {
		t.Errorf("alignof(HVVCPUExitException) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(exc.Syndrome); got != 0 {
		t.Errorf("offsetof(HVVCPUExitException.Syndrome) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(exc.Virtual_address); got != 8 {
		t.Errorf("offsetof(HVVCPUExitException.Virtual_address) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(exc.Physical_address); got != 16 {
		t.Errorf("offsetof(HVVCPUExitException.Physical_address) = %d, want 16", got)
	}

	var exit hypervisor.HVVCPUExit
	if got := unsafe.Sizeof(exit); got != 32 {
		t.Errorf("sizeof(HVVCPUExit) = %d, want 32", got)
	}
	if got := unsafe.Alignof(exit); got != 8 {
		t.Errorf("alignof(HVVCPUExit) = %d, want 8", got)
	}
	if got := unsafe.Offsetof(exit.Reason); got != 0 {
		t.Errorf("offsetof(HVVCPUExit.Reason) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(exit.Exception); got != 8 {
		t.Errorf("offsetof(HVVCPUExit.Exception) = %d, want 8", got)
	}

	var sme hypervisor.HVVCPUSMEState
	if got := unsafe.Sizeof(sme); got != 2 {
		t.Errorf("sizeof(HVVCPUSMEState) = %d, want 2", got)
	}
	if got := unsafe.Offsetof(sme.Streaming_sve_mode_enabled); got != 0 {
		t.Errorf("offsetof(HVVCPUSMEState.Streaming_sve_mode_enabled) = %d, want 0", got)
	}
	if got := unsafe.Offsetof(sme.Za_storage_enabled); got != 1 {
		t.Errorf("offsetof(HVVCPUSMEState.Za_storage_enabled) = %d, want 1", got)
	}

	var simd hypervisor.HVSIMDFPUchar16
	if got := unsafe.Sizeof(simd); got != 16 {
		t.Errorf("sizeof(HVSIMDFPUchar16) = %d, want 16", got)
	}
	var zt0 hypervisor.HVSMEZt0Uchar64
	if got := unsafe.Sizeof(zt0); got != 64 {
		t.Errorf("sizeof(HVSMEZt0Uchar64) = %d, want 64", got)
	}
}
