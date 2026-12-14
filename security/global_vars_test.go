//go:build darwin

package security

import (
	"testing"
	"unsafe"

	"github.com/tmc/apple/corefoundation"
)

// cfRefPtr converts a borrowed CoreFoundation object handle (uintptr) to
// unsafe.Pointer for C FFI calls without tripping go vet's unsafeptr check.
func cfRefPtr(r corefoundation.CFStringRef) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&r))
}

func cfDictPtr(d corefoundation.CFDictionaryRef) corefoundation.CFTypeRef {
	return *(*corefoundation.CFTypeRef)(unsafe.Pointer(&d))
}

func TestBorrowedCFStringRefGlobals(t *testing.T) {
	if KSecClassRef == 0 {
		t.Fatal("KSecClassRef is 0; expected borrowed CFStringRef")
	}
	if KSecClassGenericPasswordRef == 0 {
		t.Fatal("KSecClassGenericPasswordRef is 0; expected borrowed CFStringRef")
	}
	if KSecAttrServiceRef == 0 {
		t.Fatal("KSecAttrServiceRef is 0; expected borrowed CFStringRef")
	}
	if KSecAttrAccountRef == 0 {
		t.Fatal("KSecAttrAccountRef is 0; expected borrowed CFStringRef")
	}
	if KSecClass == "" || KSecClassGenericPassword == "" {
		t.Fatalf("expected non-empty Go string copies: KSecClass=%q KSecClassGenericPassword=%q", KSecClass, KSecClassGenericPassword)
	}

	keys := [1]corefoundation.CFStringRef{KSecClassRef}
	vals := [1]corefoundation.CFStringRef{KSecClassGenericPasswordRef}

	keyCB := corefoundation.KCFTypeDictionaryKeyCallBacks
	valCB := corefoundation.KCFTypeDictionaryValueCallBacks

	dict := corefoundation.CFDictionaryCreate(
		corefoundation.KCFAllocatorDefault,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		1,
		&keyCB,
		&valCB,
	)
	if dict == 0 {
		t.Fatal("CFDictionaryCreate returned 0")
	}

	got := corefoundation.CFDictionaryGetValue(dict, cfRefPtr(KSecClassRef))
	if got == nil {
		corefoundation.CFRelease(cfDictPtr(dict))
		t.Fatal("CFDictionaryGetValue(KSecClassRef) returned nil")
	}
	if !corefoundation.CFEqual(corefoundation.CFTypeRef(got), corefoundation.CFTypeRef(cfRefPtr(KSecClassGenericPasswordRef))) {
		corefoundation.CFRelease(cfDictPtr(dict))
		t.Fatal("retrieved value is not CFEqual to KSecClassGenericPasswordRef")
	}

	// Release the dictionary; borrowed framework globals must remain valid and equal.
	corefoundation.CFRelease(cfDictPtr(dict))

	if !corefoundation.CFEqual(corefoundation.CFTypeRef(cfRefPtr(KSecClassRef)), corefoundation.CFTypeRef(cfRefPtr(KSecClassRef))) {
		t.Fatal("KSecClassRef invalid after CFDictionary release")
	}
	if !corefoundation.CFEqual(corefoundation.CFTypeRef(cfRefPtr(KSecClassGenericPasswordRef)), corefoundation.CFTypeRef(cfRefPtr(KSecClassGenericPasswordRef))) {
		t.Fatal("KSecClassGenericPasswordRef invalid after CFDictionary release")
	}
}
