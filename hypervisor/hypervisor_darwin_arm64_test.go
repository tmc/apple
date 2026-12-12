//go:build darwin && arm64

package hypervisor_test

import (
	"encoding/binary"
	"errors"
	"os"
	"runtime"
	"strings"
	"testing"
	"unsafe"

	"github.com/tmc/apple/hypervisor"
	"github.com/tmc/apple/x/appletest"
)

func TestMain(m *testing.M) {
	appletest.RunWithEntitlements(m, appletest.Hypervisor)
}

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
	ret := hypervisor.HVVCPUConfigGetCcsidrEl1SysRegValues(cfg, hypervisor.HVCacheTypeData, &values)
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

func TestSmokeVMExecution(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// Exercise VM config queries and OSRelease.
	vmCfg := hypervisor.HVVmConfigCreate()
	if vmCfg == nil {
		t.Fatal("HVVmConfigCreate() returned nil")
	}
	var maxIPA, defaultIPA uint32
	if ret := hypervisor.HVVmConfigGetMaxIPASize(&maxIPA); ret != hypervisor.HVSuccess {
		hypervisor.OSRelease(vmCfg)
		t.Fatalf("HVVmConfigGetMaxIPASize() = %v, want HVSuccess", ret)
	}
	if ret := hypervisor.HVVmConfigGetDefaultIPASize(&defaultIPA); ret != hypervisor.HVSuccess {
		hypervisor.OSRelease(vmCfg)
		t.Fatalf("HVVmConfigGetDefaultIPASize() = %v, want HVSuccess", ret)
	}
	if defaultIPA == 0 || defaultIPA > maxIPA {
		hypervisor.OSRelease(vmCfg)
		t.Fatalf("unexpected IPA sizes: default=%d max=%d", defaultIPA, maxIPA)
	}
	hypervisor.OSRelease(vmCfg)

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

	// Guest code:
	//   ADD X0, X1, X2  (0x8b020020)
	//   HVC #0          (0xd4000002)
	mem := unsafe.Slice((*byte)(uva), pageSize)
	binary.LittleEndian.PutUint32(mem[0:4], 0x8b020020)
	binary.LittleEndian.PutUint32(mem[4:8], 0xd4000002)

	const guestIPA hypervisor.HVIPA = 0x10000
	if ret := hypervisor.HVVmMap(uva, guestIPA, pageSize, hypervisor.HVMemoryRead|hypervisor.HVMemoryExec); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVmMap() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVmUnmap(guestIPA, pageSize); ret != hypervisor.HVSuccess {
			t.Errorf("HVVmUnmap() = %v, want HVSuccess", ret)
		}
	}()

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

	const (
		cpsrEL1hDAIF = 0x3c5 // EL1h with D, A, I, F masked
		wantX1       = 0x1000
		wantX2       = 0x234
		wantX0       = wantX1 + wantX2
		wantX3       = 0xdeadbeefcafebabe
	)
	for _, r := range []struct {
		reg hypervisor.HVReg
		val uint64
	}{
		{hypervisor.HVRegPC, guestIPA},
		{hypervisor.HVRegCpsr, cpsrEL1hDAIF},
		{hypervisor.HVRegX1, wantX1},
		{hypervisor.HVRegX2, wantX2},
		{hypervisor.HVRegX3, wantX3},
	} {
		if ret := hypervisor.HVVCPUSetReg(vcpu, r.reg, r.val); ret != hypervisor.HVSuccess {
			t.Fatalf("HVVCPUSetReg(%v) = %v, want HVSuccess", r.reg, ret)
		}
	}

	if ret := hypervisor.HVVCPURun(vcpu); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPURun() = %v, want HVSuccess", ret)
	}
	if exit == nil {
		t.Fatal("exit pointer is nil after HVVCPURun")
	}
	if exit.Reason != hypervisor.HVExitReasonException {
		t.Fatalf("exit.Reason = %v, want HVExitReasonException", exit.Reason)
	}
	const ecHVC64 = 0x16
	if ec := (exit.Exception.Syndrome >> 26) & 0x3f; ec != ecHVC64 {
		t.Fatalf("ESR EC = 0x%x (syndrome=0x%x), want 0x%x (HVC64)", ec, exit.Exception.Syndrome, ecHVC64)
	}

	for _, want := range []struct {
		reg hypervisor.HVReg
		val uint64
	}{
		{hypervisor.HVRegX0, wantX0},
		{hypervisor.HVRegX1, wantX1},
		{hypervisor.HVRegX2, wantX2},
		{hypervisor.HVRegX3, wantX3},
		{hypervisor.HVRegPC, guestIPA + 8},
	} {
		var got uint64
		if ret := hypervisor.HVVCPUGetReg(vcpu, want.reg, &got); ret != hypervisor.HVSuccess {
			t.Fatalf("HVVCPUGetReg(%v) = %v, want HVSuccess", want.reg, ret)
		}
		if got != want.val {
			t.Errorf("%v = 0x%x, want 0x%x", want.reg, got, want.val)
		}
	}

	var execTime uint64
	if ret := hypervisor.HVVCPUGetExecTime(vcpu, &execTime); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUGetExecTime() = %v, want HVSuccess", ret)
	}
}

func TestRegbankRoundTrip(t *testing.T) {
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

	var wantGP, gotGP [31]uint64
	for i := range wantGP {
		wantGP[i] = 0x1100_0000_0000_0000 | uint64(i+1)*0x0101_0101
	}
	if ret := hypervisor.LoadGPRegs(vcpu, &wantGP); ret != hypervisor.HVSuccess {
		t.Fatalf("LoadGPRegs() = %v, want HVSuccess", ret)
	}
	if ret := hypervisor.SaveGPRegs(vcpu, &gotGP); ret != hypervisor.HVSuccess {
		t.Fatalf("SaveGPRegs() = %v, want HVSuccess", ret)
	}
	if gotGP != wantGP {
		t.Fatalf("GP regbank mismatch:\n  got  = %x\n  want = %x", gotGP, wantGP)
	}

	var wantFP, gotFP hypervisor.FPState
	for q := range wantFP.Q {
		for b := range wantFP.Q[q] {
			wantFP.Q[q][b] = byte(q*19 + b + 3)
		}
	}
	wantFP.FPSR = 0x1f      // IOC|DZC|OFC|UFC|IXC
	wantFP.FPCR = 1 << 22   // RMode = RP (round towards +infinity)
	if ret := hypervisor.LoadFPRegs(vcpu, &wantFP); ret != hypervisor.HVSuccess {
		t.Fatalf("LoadFPRegs() = %v, want HVSuccess", ret)
	}
	if ret := hypervisor.SaveFPRegs(vcpu, &gotFP); ret != hypervisor.HVSuccess {
		t.Fatalf("SaveFPRegs() = %v, want HVSuccess", ret)
	}
	if gotFP.Q != wantFP.Q {
		t.Fatalf("FP Q regbank mismatch")
	}
	if gotFP.FPSR != wantFP.FPSR {
		t.Fatalf("FP FPSR = 0x%x, want 0x%x", gotFP.FPSR, wantFP.FPSR)
	}
	if gotFP.FPCR != wantFP.FPCR {
		t.Fatalf("FP FPCR = 0x%x, want 0x%x", gotFP.FPCR, wantFP.FPCR)
	}
}

func TestMacOS27Symbols(t *testing.T) {
	// Verify libclang-discovered macOS 27.0 feature/sys reg constants exist with SDK values.
	if hypervisor.HVFeatureRegIDAa64isar2El1 != 14 ||
		hypervisor.HVFeatureRegIDAa64pfr2El1 != 15 ||
		hypervisor.HVFeatureRegIDAa64mmfr3El1 != 16 ||
		hypervisor.HVFeatureRegIDAa64mmfr4El1 != 17 {
		t.Fatalf("unexpected macOS 27.0 HVFeatureReg values")
	}
	if hypervisor.HVSysRegIDAa64pfr2El1 != 0xc022 ||
		hypervisor.HVSysRegIDAa64isar2El1 != 0xc032 ||
		hypervisor.HVSysRegIDAa64mmfr3El1 != 0xc03b ||
		hypervisor.HVSysRegIDAa64mmfr4El1 != 0xc03c {
		t.Fatalf("unexpected macOS 27.0 HVSysReg values")
	}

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

	if !hypervisor.SymbolAvailable("hv_vcpu_get_serror") {
		t.Skipf("macOS 27.0 Hypervisor symbols unavailable on this host: %v", hypervisor.SymbolError("hv_vcpu_get_serror"))
	}

	var pending bool
	if ret := hypervisor.HVVCPUGetSerror(vcpu, &pending); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUGetSerror() = %v, want HVSuccess", ret)
	}
	if ret := hypervisor.HVVCPUSetSerror(vcpu, false); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUSetSerror(false) = %v, want HVSuccess", ret)
	}

	var wfiTime uint64
	if ret := hypervisor.HVVCPUGetWaitForInterruptTime(vcpu, &wfiTime); ret != hypervisor.HVSuccess && ret != hypervisor.HVUnsupported {
		t.Fatalf("HVVCPUGetWaitForInterruptTime() = %v, want HVSuccess|HVUnsupported", ret)
	}
	if ret := hypervisor.HVVCPUInvalidateTlb(vcpu, hypervisor.HVTlbiOpVmalle1is, 0); ret != hypervisor.HVSuccess && ret != hypervisor.HVUnsupported {
		t.Fatalf("HVVCPUInvalidateTlb(Vmalle1is) = %v, want HVSuccess|HVUnsupported", ret)
	}
}

func TestHotPathZeroAllocs(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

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

	// Guest code: HVC #0 (0xd4000002).
	mem := unsafe.Slice((*byte)(uva), pageSize)
	binary.LittleEndian.PutUint32(mem[0:4], 0xd4000002)

	const guestIPA hypervisor.HVIPA = 0x10000
	if ret := hypervisor.HVVmMap(uva, guestIPA, pageSize, hypervisor.HVMemoryRead|hypervisor.HVMemoryExec); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVmMap() = %v, want HVSuccess", ret)
	}
	defer func() {
		if ret := hypervisor.HVVmUnmap(guestIPA, pageSize); ret != hypervisor.HVSuccess {
			t.Errorf("HVVmUnmap() = %v, want HVSuccess", ret)
		}
	}()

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

	if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegCpsr, 0x3c5); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUSetReg(CPSR) = %v, want HVSuccess", ret)
	}

	var val uint64
	var gp [31]uint64
	var fp hypervisor.FPState
	var q0 [16]byte

	// Warm up sync.Pools before measuring.
	_ = hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegX0, &val)
	_ = hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegX0, 1)
	_ = hypervisor.HVVCPUSetSIMDFPReg(vcpu, hypervisor.HVSIMDFPRegQ0, q0)
	_ = hypervisor.SaveGPRegs(vcpu, &gp)
	_ = hypervisor.LoadGPRegs(vcpu, &gp)
	_ = hypervisor.SaveFPRegs(vcpu, &fp)
	_ = hypervisor.LoadFPRegs(vcpu, &fp)
	_ = hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegPC, guestIPA)
	_ = hypervisor.HVVCPURun(vcpu)

	checks := []struct {
		name string
		fn   func()
	}{
		{"HVVCPUGetReg", func() {
			if ret := hypervisor.HVVCPUGetReg(vcpu, hypervisor.HVRegX0, &val); ret != hypervisor.HVSuccess {
				t.Fatalf("HVVCPUGetReg = %v", ret)
			}
		}},
		{"HVVCPUSetReg", func() {
			if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegX0, 42); ret != hypervisor.HVSuccess {
				t.Fatalf("HVVCPUSetReg = %v", ret)
			}
		}},
		{"HVVCPUSetSIMDFPReg", func() {
			if ret := hypervisor.HVVCPUSetSIMDFPReg(vcpu, hypervisor.HVSIMDFPRegQ0, q0); ret != hypervisor.HVSuccess {
				t.Fatalf("HVVCPUSetSIMDFPReg = %v", ret)
			}
		}},
		{"SaveGPRegs", func() {
			if ret := hypervisor.SaveGPRegs(vcpu, &gp); ret != hypervisor.HVSuccess {
				t.Fatalf("SaveGPRegs = %v", ret)
			}
		}},
		{"LoadGPRegs", func() {
			if ret := hypervisor.LoadGPRegs(vcpu, &gp); ret != hypervisor.HVSuccess {
				t.Fatalf("LoadGPRegs = %v", ret)
			}
		}},
		{"SaveFPRegs", func() {
			if ret := hypervisor.SaveFPRegs(vcpu, &fp); ret != hypervisor.HVSuccess {
				t.Fatalf("SaveFPRegs = %v", ret)
			}
		}},
		{"LoadFPRegs", func() {
			if ret := hypervisor.LoadFPRegs(vcpu, &fp); ret != hypervisor.HVSuccess {
				t.Fatalf("LoadFPRegs = %v", ret)
			}
		}},
		{"HVVCPURun", func() {
			if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegPC, guestIPA); ret != hypervisor.HVSuccess {
				t.Fatalf("HVVCPUSetReg(PC) = %v", ret)
			}
			if ret := hypervisor.HVVCPURun(vcpu); ret != hypervisor.HVSuccess {
				t.Fatalf("HVVCPURun = %v", ret)
			}
		}},
		{"GetReg", func() {
			got, ret := hypervisor.GetReg(vcpu, hypervisor.HVRegX16)
			if ret != hypervisor.HVSuccess || got != 0x1122334455667788 {
				t.Fatalf("GetReg(X16) = (%#x, %v), want (0x1122334455667788, HVSuccess)", got, ret)
			}
		}},
		{"GetSysReg", func() {
			got, ret := hypervisor.GetSysReg(vcpu, hypervisor.HVSysRegTpidrEl0)
			if ret != hypervisor.HVSuccess || got != 0x8877665544332211 {
				t.Fatalf("GetSysReg(TPIDR_EL0) = (%#x, %v), want (0x8877665544332211, HVSuccess)", got, ret)
			}
		}},
	}
	if ret := hypervisor.HVVCPUSetReg(vcpu, hypervisor.HVRegX16, 0x1122334455667788); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUSetReg(X16) = %v", ret)
	}
	if ret := hypervisor.HVVCPUSetSysReg(vcpu, hypervisor.HVSysRegTpidrEl0, 0x8877665544332211); ret != hypervisor.HVSuccess {
		t.Fatalf("HVVCPUSetSysReg(TPIDR_EL0) = %v", ret)
	}
	for _, tc := range checks {
		allocs := testing.AllocsPerRun(50, tc.fn)
		if allocs != 0 {
			t.Errorf("%s: AllocsPerRun = %.1f, want 0", tc.name, allocs)
		}
	}
}
