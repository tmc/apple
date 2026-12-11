//go:build darwin

package kernel_test

import (
	"testing"

	"github.com/tmc/apple/kernel"
)

func TestSignalSignatureAndSmoke(t *testing.T) {
	// Compile-time signature check: Signal/TrySignal return uintptr, not an invalid func type.
	var _ func(int32, func(int32)) (uintptr, error) = kernel.TrySignal
	var _ func(int32, func(int32)) uintptr = kernel.Signal

	if !kernel.SymbolAvailable("signal") {
		t.Fatalf("SymbolAvailable(signal) = false, err=%v", kernel.SymbolError("signal"))
	}
	// sig=0 is invalid per POSIX and returns SIG_ERR (-1) without modifying any handler.
	ret, err := kernel.TrySignal(0, func(int32) {})
	if err != nil {
		t.Fatalf("TrySignal(0): %v", err)
	}
	if ret != ^uintptr(0) {
		t.Fatalf("TrySignal(0) = %#x, want %#x (SIG_ERR)", ret, ^uintptr(0))
	}
}
