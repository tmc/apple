//go:build darwin

package objc

import "testing"

func TestAllocateAndRegisterProtocol(t *testing.T) {
	const name = "TmcAppleTestRuntimeProtocol"
	p := AllocateProtocol(name)
	if p == nil {
		t.Fatal("AllocateProtocol returned nil")
	}
	sel := Sel("pingWithReply:")
	ProtocolAddMethodDescription(p, sel, "v@:@?", true, true)
	RegisterProtocol(p)

	got := GetProtocol(name)
	if got == nil {
		t.Fatalf("GetProtocol(%q) returned nil after RegisterProtocol", name)
	}
	// Extended type encoding on a runtime-allocated protocol is empty (only
	// Clang-emitted protocols carry extended encodings), whereas a system
	// protocol like NSObject should work without crashing.
	_ = ProtocolGetMethodTypeEncoding(got, sel, true, true)
	_ = ProtocolGetMethodTypeEncoding(GetProtocol("NSObject"), Sel("description"), true, true)
}
