//go:build darwin && arm64

package hvfkit

import (
	"encoding/binary"
	"errors"
	"os"
	"runtime"
	"testing"
	"unsafe"

	"github.com/tmc/apple/hypervisor"
	"github.com/tmc/apple/x/appletest"
)

func TestMain(m *testing.M) {
	appletest.RunWithEntitlements(m, appletest.Hypervisor)
}

func requireLiveVM(t *testing.T) *Config {
	t.Helper()
	cfg, err := NewConfig()
	if err != nil {
		if errors.Is(err, hypervisor.HVDenied) || errors.Is(err, hypervisor.HVUnsupported) {
			t.Skipf("Hypervisor.framework unavailable/entitlement missing: %v", err)
		}
		t.Fatalf("NewConfig() = %v", err)
	}
	if err := cfg.CreateVM(); err != nil {
		_ = cfg.Release()
		if errors.Is(err, hypervisor.HVDenied) || errors.Is(err, hypervisor.HVUnsupported) {
			t.Skipf("CreateVM unavailable/entitlement missing: %v", err)
		}
		t.Fatalf("CreateVM() = %v", err)
	}
	t.Cleanup(func() {
		if err := cfg.Close(); err != nil {
			t.Errorf("Config.Close() = %v", err)
		}
	})
	return cfg
}

func TestLiveVMLifecycleAndZeroAllocs(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	requireLiveVM(t)

	pageSize := uintptr(os.Getpagesize())
	uva, err := AllocateMemory(pageSize, uint64(hypervisor.HVAllocateDefault))
	if err != nil {
		t.Fatalf("AllocateMemory() = %v", err)
	}
	defer func() {
		if err := DeallocateMemory(uva, pageSize); err != nil {
			t.Errorf("DeallocateMemory() = %v", err)
		}
	}()

	// Guest code: HVC #0 (0xd4000002).
	mem := unsafe.Slice((*byte)(uva), pageSize)
	binary.LittleEndian.PutUint32(mem[0:4], 0xd4000002)

	const guestIPA uint64 = 0x10000
	if err := MapMemory(uva, guestIPA, pageSize, uint64(hypervisor.HVMemoryRead|hypervisor.HVMemoryExec)); err != nil {
		t.Fatalf("MapMemory() = %v", err)
	}
	defer func() {
		if err := UnmapMemory(guestIPA, pageSize); err != nil {
			t.Errorf("UnmapMemory() = %v", err)
		}
	}()

	vcpu, err := CreateVCPU(nil)
	if err != nil {
		t.Fatalf("CreateVCPU() = %v", err)
	}
	defer func() {
		if err := DestroyVCPU(vcpu.ID); err != nil {
			t.Errorf("DestroyVCPU() = %v", err)
		}
	}()

	if err := SetReg(vcpu.ID, hypervisor.HVRegCpsr, 0x3c5); err != nil {
		t.Fatalf("SetReg(CPSR) = %v", err)
	}

	// Verify GetReg / SetReg, GetSysReg / SetSysReg, and SIMD/FP round-trips.
	if err := SetReg(vcpu.ID, hypervisor.HVRegX16, 0x1122334455667788); err != nil {
		t.Fatalf("SetReg(X16) = %v", err)
	}
	if got, err := GetReg(vcpu.ID, hypervisor.HVRegX16); err != nil || got != 0x1122334455667788 {
		t.Fatalf("GetReg(X16) = (%#x, %v), want (0x1122334455667788, nil)", got, err)
	}

	if err := SetSysReg(vcpu.ID, hypervisor.HVSysRegTpidrEl0, 0x8877665544332211); err != nil {
		t.Fatalf("SetSysReg(TPIDR_EL0) = %v", err)
	}
	if got, err := GetSysReg(vcpu.ID, hypervisor.HVSysRegTpidrEl0); err != nil || got != 0x8877665544332211 {
		t.Fatalf("GetSysReg(TPIDR_EL0) = (%#x, %v), want (0x8877665544332211, nil)", got, err)
	}

	wantQ0 := [16]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	if err := SetSIMDFPReg(vcpu.ID, hypervisor.HVSIMDFPRegQ0, wantQ0); err != nil {
		t.Fatalf("SetSIMDFPReg(Q0) = %v", err)
	}
	if gotQ0, err := GetSIMDFPReg(vcpu.ID, hypervisor.HVSIMDFPRegQ0); err != nil || gotQ0 != wantQ0 {
		t.Fatalf("GetSIMDFPReg(Q0) = (%x, %v), want (%x, nil)", gotQ0, err, wantQ0)
	}

	// Verify batched GP & FP regbank helpers.
	var gp [31]uint64
	if err := SaveGPRegs(vcpu.ID, &gp); err != nil {
		t.Fatalf("SaveGPRegs() = %v", err)
	}
	if gp[16] != 0x1122334455667788 {
		t.Fatalf("SaveGPRegs X16 = %#x, want 0x1122334455667788", gp[16])
	}
	var fp hypervisor.FPState
	if err := SaveFPRegs(vcpu.ID, &fp); err != nil {
		t.Fatalf("SaveFPRegs() = %v", err)
	}
	if fp.Q[0] != wantQ0 {
		t.Fatalf("SaveFPRegs Q0 = %x, want %x", fp.Q[0], wantQ0)
	}

	// Execute HVC #0 via RunVCPU.
	if err := SetReg(vcpu.ID, hypervisor.HVRegPC, guestIPA); err != nil {
		t.Fatalf("SetReg(PC) = %v", err)
	}
	if err := RunVCPU(vcpu.ID); err != nil {
		t.Fatalf("RunVCPU() = %v", err)
	}
	if vcpu.Exit.Reason != hypervisor.HVExitReasonException {
		t.Fatalf("exit reason = %v, want HVExitReasonException", vcpu.Exit.Reason)
	}

	// Assert 0 allocs/op on all hot-path hvfkit wrappers.
	checks := []struct {
		name string
		fn   func()
	}{
		{"GetReg", func() {
			if _, err := GetReg(vcpu.ID, hypervisor.HVRegX16); err != nil {
				t.Fatalf("GetReg = %v", err)
			}
		}},
		{"SetReg", func() {
			if err := SetReg(vcpu.ID, hypervisor.HVRegX0, 42); err != nil {
				t.Fatalf("SetReg = %v", err)
			}
		}},
		{"GetSysReg", func() {
			if _, err := GetSysReg(vcpu.ID, hypervisor.HVSysRegTpidrEl0); err != nil {
				t.Fatalf("GetSysReg = %v", err)
			}
		}},
		{"SaveGPRegs", func() {
			if err := SaveGPRegs(vcpu.ID, &gp); err != nil {
				t.Fatalf("SaveGPRegs = %v", err)
			}
		}},
		{"LoadGPRegs", func() {
			if err := LoadGPRegs(vcpu.ID, &gp); err != nil {
				t.Fatalf("LoadGPRegs = %v", err)
			}
		}},
		{"SaveFPRegs", func() {
			if err := SaveFPRegs(vcpu.ID, &fp); err != nil {
				t.Fatalf("SaveFPRegs = %v", err)
			}
		}},
		{"LoadFPRegs", func() {
			if err := LoadFPRegs(vcpu.ID, &fp); err != nil {
				t.Fatalf("LoadFPRegs = %v", err)
			}
		}},
		{"RunVCPU", func() {
			if err := SetReg(vcpu.ID, hypervisor.HVRegPC, guestIPA); err != nil {
				t.Fatalf("SetReg(PC) = %v", err)
			}
			if err := RunVCPU(vcpu.ID); err != nil {
				t.Fatalf("RunVCPU = %v", err)
			}
		}},
	}
	for _, tc := range checks {
		allocs := testing.AllocsPerRun(50, tc.fn)
		if allocs != 0 {
			t.Errorf("%s: AllocsPerRun = %.1f, want 0", tc.name, allocs)
		}
	}
}
