//go:build darwin

package carbon_test

import (
	"testing"
	"unsafe"

	"github.com/tmc/apple/carbon"
	"github.com/tmc/apple/corefoundation"
)

func cfRelease(u uintptr) {
	if u != 0 {
		corefoundation.CFRelease(corefoundation.CFTypeRef(*(*unsafe.Pointer)(unsafe.Pointer(&u))))
	}
}

func TestCarbonReadOnlyQueries(t *testing.T) {
	target, err := carbon.GetApplicationEventTarget()
	if err != nil {
		t.Fatalf("GetApplicationEventTarget: %v", err)
	}
	if target == 0 {
		t.Error("GetApplicationEventTarget returned 0")
	}

	if carbon.KTISPropertyUnicodeKeyLayoutData == 0 {
		t.Fatal("KTISPropertyUnicodeKeyLayoutData is 0")
	}

	src, err := carbon.TISCopyCurrentASCIICapableKeyboardLayoutInputSource()
	if err != nil {
		t.Fatalf("TISCopyCurrentASCIICapableKeyboardLayoutInputSource: %v", err)
	}
	if src == 0 {
		t.Fatal("TISCopyCurrentASCIICapableKeyboardLayoutInputSource returned 0")
	}
	defer cfRelease(uintptr(src))

	prop, err := carbon.TISGetInputSourceProperty(src, carbon.KTISPropertyUnicodeKeyLayoutData)
	if err != nil {
		t.Fatalf("TISGetInputSourceProperty: %v", err)
	}
	if prop == nil {
		t.Error("TISGetInputSourceProperty(UnicodeKeyLayoutData) returned nil")
	}

	kbdType, err := carbon.LMGetKbdType()
	if err != nil {
		t.Fatalf("LMGetKbdType: %v", err)
	}
	t.Logf("LMGetKbdType = %d", kbdType)

	arr, status, err := carbon.CopySymbolicHotKeys()
	if err != nil {
		t.Fatalf("CopySymbolicHotKeys: %v", err)
	}
	if status != 0 {
		t.Errorf("CopySymbolicHotKeys status = %d", status)
	}
	if arr != 0 {
		defer cfRelease(uintptr(arr))
		t.Logf("CopySymbolicHotKeys count = %d", corefoundation.CFArrayGetCount(arr))
	}

	if enabled, err := carbon.IsSecureEventInputEnabled(); err != nil {
		t.Fatalf("IsSecureEventInputEnabled: %v", err)
	} else {
		t.Logf("IsSecureEventInputEnabled = %v", enabled)
	}
}
