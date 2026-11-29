//go:build darwin

// Command keychain demonstrates macOS Security framework keychain operations
// using the generated security and corefoundation bindings.
//
// It adds a password to the keychain, retrieves it, verifies the round-trip,
// and cleans up.
//
// Usage:
//
//	keychain
package main

import (
	"fmt"
	"os"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/security"
)

const kCFStringEncodingUTF8 = uint32(0x08000100)

// Keychain attribute constants loaded as raw CFTypeRef pointers.
// The generated security global vars resolve these to Go strings,
// but SecItemAdd/SecItemCopyMatching/SecItemDelete need the original
// CFStringRef pointers as dictionary keys.
var (
	kSecClass                unsafe.Pointer
	kSecClassGenericPassword unsafe.Pointer
	kSecAttrAccount          unsafe.Pointer
	kSecAttrService          unsafe.Pointer
	kSecValueData            unsafe.Pointer
	kSecReturnData           unsafe.Pointer
	kSecMatchLimit           unsafe.Pointer
	kSecMatchLimitOne        unsafe.Pointer
	kCFBooleanTrue           unsafe.Pointer
)

func init() {
	runtime.LockOSThread()

	secLib, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "keychain: load Security: %v\n", err)
		os.Exit(1)
	}
	cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		fmt.Fprintf(os.Stderr, "keychain: load CoreFoundation: %v\n", err)
		os.Exit(1)
	}

	loadSym := func(lib uintptr, name string) unsafe.Pointer {
		sym, err := purego.Dlsym(lib, name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "keychain: load %s: %v\n", name, err)
			os.Exit(1)
		}
		return *(*unsafe.Pointer)(cfPtr(sym))
	}

	kSecClass = loadSym(secLib, "kSecClass")
	kSecClassGenericPassword = loadSym(secLib, "kSecClassGenericPassword")
	kSecAttrAccount = loadSym(secLib, "kSecAttrAccount")
	kSecAttrService = loadSym(secLib, "kSecAttrService")
	kSecValueData = loadSym(secLib, "kSecValueData")
	kSecReturnData = loadSym(secLib, "kSecReturnData")
	kSecMatchLimit = loadSym(secLib, "kSecMatchLimit")
	kSecMatchLimitOne = loadSym(secLib, "kSecMatchLimitOne")
	kCFBooleanTrue = loadSym(cfLib, "kCFBooleanTrue")
}

func main() {
	service := "com.example.apple-go-keychain"
	account := "testuser"
	password := "MySecretPassword123!"

	serviceStr := corefoundation.CFStringCreateWithCString(0, service, kCFStringEncodingUTF8)
	accountStr := corefoundation.CFStringCreateWithCString(0, account, kCFStringEncodingUTF8)
	passwordData := cfDataFromBytes([]byte(password))
	defer cfRelease(uintptr(serviceStr))
	defer cfRelease(uintptr(accountStr))
	defer cfRelease(uintptr(passwordData))

	// Delete any existing item first.
	deleteQuery := cfDict(
		kSecClass, kSecClassGenericPassword,
		kSecAttrService, cfPtr(uintptr(serviceStr)),
		kSecAttrAccount, cfPtr(uintptr(accountStr)),
	)
	security.SecItemDelete(deleteQuery)
	cfRelease(uintptr(deleteQuery))

	// Add password to keychain.
	fmt.Printf("Adding password for %s/%s\n", service, account)
	addAttrs := cfDict(
		kSecClass, kSecClassGenericPassword,
		kSecAttrService, cfPtr(uintptr(serviceStr)),
		kSecAttrAccount, cfPtr(uintptr(accountStr)),
		kSecValueData, cfPtr(uintptr(passwordData)),
	)
	defer cfRelease(uintptr(addAttrs))

	status := security.SecItemAdd(addAttrs, nil)
	if status != 0 {
		fmt.Fprintf(os.Stderr, "SecItemAdd failed: OSStatus %d\n", status)
		os.Exit(1)
	}
	fmt.Println("  added")

	// Retrieve password from keychain.
	fmt.Println("Retrieving password")
	retrieveQuery := cfDict(
		kSecClass, kSecClassGenericPassword,
		kSecAttrService, cfPtr(uintptr(serviceStr)),
		kSecAttrAccount, cfPtr(uintptr(accountStr)),
		kSecReturnData, kCFBooleanTrue,
		kSecMatchLimit, kSecMatchLimitOne,
	)
	defer cfRelease(uintptr(retrieveQuery))

	var result corefoundation.CFTypeRef
	status = security.SecItemCopyMatching(retrieveQuery, &result)
	if status != 0 {
		fmt.Fprintf(os.Stderr, "SecItemCopyMatching failed: OSStatus %d\n", status)
		os.Exit(1)
	}
	defer corefoundation.CFRelease(result)

	retrieved := cfDataToBytes(corefoundation.CFDataRef(result))
	fmt.Printf("  retrieved: %s\n", retrieved)
	if string(retrieved) == password {
		fmt.Println("  round-trip OK")
	} else {
		fmt.Fprintf(os.Stderr, "  mismatch: got %q, want %q\n", retrieved, password)
		os.Exit(1)
	}

	// Clean up.
	fmt.Println("Deleting keychain item")
	cleanupQuery := cfDict(
		kSecClass, kSecClassGenericPassword,
		kSecAttrService, cfPtr(uintptr(serviceStr)),
		kSecAttrAccount, cfPtr(uintptr(accountStr)),
	)
	defer cfRelease(uintptr(cleanupQuery))

	status = security.SecItemDelete(cleanupQuery)
	if status != 0 {
		fmt.Fprintf(os.Stderr, "SecItemDelete failed: OSStatus %d\n", status)
		os.Exit(1)
	}
	fmt.Println("  deleted")
}

func cfPtr(u uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&u))
}

func cfRelease(ref uintptr) {
	if ref != 0 {
		corefoundation.CFRelease(corefoundation.CFTypeRef(cfPtr(ref)))
	}
}

// cfDict builds a CFDictionary from alternating key/value unsafe.Pointer pairs.
func cfDict(pairs ...unsafe.Pointer) corefoundation.CFDictionaryRef {
	n := len(pairs) / 2
	keys := make([]unsafe.Pointer, n)
	vals := make([]unsafe.Pointer, n)
	for i := 0; i < n; i++ {
		keys[i] = pairs[i*2]
		vals[i] = pairs[i*2+1]
	}
	cbs := corefoundation.KCFTypeDictionaryKeyCallBacks
	vcbs := corefoundation.KCFTypeDictionaryValueCallBacks
	return corefoundation.CFDictionaryCreate(0,
		unsafe.Pointer(&keys[0]),
		unsafe.Pointer(&vals[0]),
		n,
		&cbs,
		&vcbs,
	)
}

// cfDataFromBytes creates a CFData from a Go byte slice.
func cfDataFromBytes(b []byte) corefoundation.CFDataRef {
	if len(b) == 0 {
		return corefoundation.CFDataCreate(0, nil, 0)
	}
	return corefoundation.CFDataCreate(0, b, len(b))
}

// cfDataToBytes converts a CFData to a Go byte slice.
func cfDataToBytes(data corefoundation.CFDataRef) []byte {
	length := corefoundation.CFDataGetLength(data)
	if length == 0 {
		return nil
	}
	ptr := corefoundation.CFDataGetBytePtr(data)
	return unsafe.Slice(ptr, length)
}
