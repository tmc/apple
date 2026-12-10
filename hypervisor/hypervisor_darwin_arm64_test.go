//go:build darwin && arm64

package hypervisor_test

import (
	"runtime"
	"testing"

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
