//go:build darwin && arm64

package hypervisor

import "testing"

func TestMissingSymbolReturnsHVUnsupported(t *testing.T) {
	t.Run("generated_hv_vm_create", func(t *testing.T) {
		if !SymbolAvailable("hv_vm_create") {
			t.Fatal("SymbolAvailable(\"hv_vm_create\") = false, want true")
		}
		if err := SymbolError("hv_vm_create"); err != nil {
			t.Fatalf("SymbolError(\"hv_vm_create\") = %v, want nil", err)
		}

		origSym := _hVVmCreateSymbol
		origErr := _hVVmCreateErr
		t.Cleanup(func() {
			_hVVmCreateSymbol = origSym
			_hVVmCreateErr = origErr
		})
		_hVVmCreateSymbol = 0
		_hVVmCreateErr = nil

		if ret := HVVmCreate(nil); ret != HVUnsupported {
			t.Fatalf("HVVmCreate(nil) with missing symbol = %v, want HVUnsupported", ret)
		}
	})

	t.Run("generated_hv_vcpu_set_simd_fp_reg", func(t *testing.T) {
		origSym := _hVVCPUSetSIMDFPRegSymbol
		origErr := _hVVCPUSetSIMDFPRegErr
		t.Cleanup(func() {
			_hVVCPUSetSIMDFPRegSymbol = origSym
			_hVVCPUSetSIMDFPRegErr = origErr
		})
		_hVVCPUSetSIMDFPRegSymbol = 0
		_hVVCPUSetSIMDFPRegErr = nil

		var zero [16]byte
		if ret := HVVCPUSetSIMDFPReg(0, HVSIMDFPRegQ0, zero); ret != HVUnsupported {
			t.Fatalf("HVVCPUSetSIMDFPReg() with missing symbol = %v, want HVUnsupported", ret)
		}
	})

	t.Run("unknown_symbol", func(t *testing.T) {
		if SymbolAvailable("hv_nonexistent_symbol_xyz") {
			t.Fatal("SymbolAvailable(unknown) = true, want false")
		}
		if err := SymbolError("hv_nonexistent_symbol_xyz"); err == nil {
			t.Fatal("SymbolError(unknown) = nil, want error")
		}
	})
}
