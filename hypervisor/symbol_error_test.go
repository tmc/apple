//go:build darwin && arm64

package hypervisor

import (
	"errors"
	"strings"
	"testing"
)

func assertPanicsWithError(t *testing.T, fn func(), wantSubstr string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Fatalf("expected panic containing %q, got no panic", wantSubstr)
		}
		err, ok := r.(error)
		if !ok {
			t.Fatalf("expected panic value to implement error, got %T (%v)", r, r)
		}
		if !strings.Contains(err.Error(), wantSubstr) {
			t.Fatalf("panic error = %q, want substring %q", err.Error(), wantSubstr)
		}
	}()
	fn()
}

func TestMissingSymbolTryAndPanicParity(t *testing.T) {
	t.Run("generated_hv_vm_create", func(t *testing.T) {
		origSym := _hVVmCreateSymbol
		origErr := _hVVmCreateErr
		t.Cleanup(func() {
			_hVVmCreateSymbol = origSym
			_hVVmCreateErr = origErr
		})
		_hVVmCreateSymbol = 0
		_hVVmCreateErr = nil

		_, err := TryHVVmCreate(nil)
		if err == nil {
			t.Fatal("TryHVVmCreate() error = nil, want unavailableSymbolError")
		}
		var symErr *unavailableSymbolError
		if !errors.As(err, &symErr) {
			t.Fatalf("TryHVVmCreate() error type = %T, want *unavailableSymbolError", err)
		}
		if symErr.symbol != "hv_vm_create" || symErr.introduced != "11.0" {
			t.Fatalf("unavailableSymbolError = %+v, want symbol=hv_vm_create introduced=11.0", symErr)
		}

		assertPanicsWithError(t, func() {
			HVVmCreate(nil)
		}, "hv_vm_create")
	})

	t.Run("handwritten_hv_vcpu_set_simd_fp_reg", func(t *testing.T) {
		origSym := _hVVCPUSetSIMDFPRegSym
		origErr := _hVVCPUSetSIMDFPRegErr
		t.Cleanup(func() {
			_hVVCPUSetSIMDFPRegSym = origSym
			_hVVCPUSetSIMDFPRegErr = origErr
		})
		_hVVCPUSetSIMDFPRegSym = 0
		_hVVCPUSetSIMDFPRegErr = nil

		var zero [16]byte
		_, err := TryHVVCPUSetSIMDFPReg(0, HVSIMDFPRegQ0, zero)
		if err == nil {
			t.Fatal("TryHVVCPUSetSIMDFPReg() error = nil, want unavailableSymbolError")
		}
		var symErr *unavailableSymbolError
		if !errors.As(err, &symErr) {
			t.Fatalf("TryHVVCPUSetSIMDFPReg() error type = %T, want *unavailableSymbolError", err)
		}
		if symErr.symbol != "hv_vcpu_set_simd_fp_reg" || symErr.introduced != "11.0" {
			t.Fatalf("unavailableSymbolError = %+v, want symbol=hv_vcpu_set_simd_fp_reg introduced=11.0", symErr)
		}

		assertPanicsWithError(t, func() {
			HVVCPUSetSIMDFPReg(0, HVSIMDFPRegQ0, zero)
		}, "hv_vcpu_set_simd_fp_reg")
	})
}
