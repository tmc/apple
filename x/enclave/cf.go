//go:build darwin

package enclave

import (
	"fmt"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/tmc/apple/corefoundation"
)

// cfSyms holds raw CFTypeRef symbol handles loaded from Security.framework.
// The generated security package resolves kSecAttr* globals to Go strings,
// whereas SecKey* APIs require the underlying CFStringRef handles in
// CFDictionary parameters.
type cfSyms struct {
	kSecAttrKeyType                              uintptr
	kSecAttrKeyTypeECSECPrimeRandom              uintptr
	kSecAttrKeySizeInBits                        uintptr
	kSecAttrKeyClass                             uintptr
	kSecAttrKeyClassPublic                       uintptr
	kSecAttrTokenID                              uintptr
	kSecAttrTokenIDSecureEnclave                 uintptr
	kSecAttrIsPermanent                          uintptr
	kSecAttrAccessControl                        uintptr
	kSecAttrApplicationTag                       uintptr
	kSecPrivateKeyAttrs                          uintptr
	kSecAttrAccessibleWhenUnlockedThisDeviceOnly uintptr

	cfRelease func(uintptr)
}

var (
	symsOnce sync.Once
	syms     cfSyms
	symsErr  error
)

// cfPtr converts a foreign CoreFoundation handle stored in a uintptr into a
// CFTypeRef without triggering go vet's unsafeptr check. The handle points to
// foreign memory managed by CoreFoundation, never Go heap memory.
func cfPtr(p uintptr) corefoundation.CFTypeRef {
	return *(*corefoundation.CFTypeRef)(unsafe.Pointer(&p))
}

func loadSyms() (*cfSyms, error) {
	symsOnce.Do(func() {
		secLib, err := purego.Dlopen("/System/Library/Frameworks/Security.framework/Security", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			symsErr = fmt.Errorf("enclave: dlopen Security.framework: %w", err)
			return
		}
		cfLib, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			symsErr = fmt.Errorf("enclave: dlopen CoreFoundation.framework: %w", err)
			return
		}
		purego.RegisterLibFunc(&syms.cfRelease, cfLib, "CFRelease")

		load := func(name string) (uintptr, error) {
			sym, err := purego.Dlsym(secLib, name)
			if err != nil {
				return 0, fmt.Errorf("enclave: dlsym %s: %w", name, err)
			}
			val := *(*uintptr)(cfPtr(sym))
			if val == 0 {
				return 0, fmt.Errorf("enclave: symbol %s is nil", name)
			}
			return val, nil
		}

		targets := []struct {
			name string
			dst  *uintptr
		}{
			{"kSecAttrKeyType", &syms.kSecAttrKeyType},
			{"kSecAttrKeyTypeECSECPrimeRandom", &syms.kSecAttrKeyTypeECSECPrimeRandom},
			{"kSecAttrKeySizeInBits", &syms.kSecAttrKeySizeInBits},
			{"kSecAttrKeyClass", &syms.kSecAttrKeyClass},
			{"kSecAttrKeyClassPublic", &syms.kSecAttrKeyClassPublic},
			{"kSecAttrTokenID", &syms.kSecAttrTokenID},
			{"kSecAttrTokenIDSecureEnclave", &syms.kSecAttrTokenIDSecureEnclave},
			{"kSecAttrIsPermanent", &syms.kSecAttrIsPermanent},
			{"kSecAttrAccessControl", &syms.kSecAttrAccessControl},
			{"kSecAttrApplicationTag", &syms.kSecAttrApplicationTag},
			{"kSecPrivateKeyAttrs", &syms.kSecPrivateKeyAttrs},
			{"kSecAttrAccessibleWhenUnlockedThisDeviceOnly", &syms.kSecAttrAccessibleWhenUnlockedThisDeviceOnly},
		}
		for _, t := range targets {
			p, err := load(t.name)
			if err != nil {
				symsErr = err
				return
			}
			*t.dst = p
		}
	})
	if symsErr != nil {
		return nil, symsErr
	}
	return &syms, nil
}

// cfDict builds an immutable CFDictionary from alternating key/value handles.
func cfDict(pairs ...uintptr) corefoundation.CFDictionaryRef {
	n := len(pairs) / 2
	keys := make([]uintptr, n)
	vals := make([]uintptr, n)
	for i := range n {
		keys[i] = pairs[i*2]
		vals[i] = pairs[i*2+1]
	}
	cbs := corefoundation.KCFTypeDictionaryKeyCallBacks
	vcbs := corefoundation.KCFTypeDictionaryValueCallBacks
	var kptr, vptr unsafe.Pointer
	if n > 0 {
		kptr = unsafe.Pointer(&keys[0])
		vptr = unsafe.Pointer(&vals[0])
	}
	return corefoundation.CFDictionaryCreate(0, kptr, vptr, corefoundation.CFIndex(n), &cbs, &vcbs)
}

func cfNumberInt32(v int32) corefoundation.CFNumberRef {
	return corefoundation.CFNumberCreate(0, corefoundation.KCFNumberSInt32Type, unsafe.Pointer(&v))
}

func cfDataFromBytes(b []byte) corefoundation.CFDataRef {
	if len(b) == 0 {
		return corefoundation.CFDataCreate(0, nil, 0)
	}
	return corefoundation.CFDataCreate(0, b, corefoundation.CFIndex(len(b)))
}

func cfDataToBytes(data corefoundation.CFDataRef) []byte {
	if data == 0 {
		return nil
	}
	length := int(corefoundation.CFDataGetLength(data))
	if length <= 0 {
		return nil
	}
	ptr := corefoundation.CFDataGetBytePtr(data)
	out := make([]byte, length)
	copy(out, unsafe.Slice(ptr, length))
	return out
}

func cfStringToGo(s corefoundation.CFStringRef) string {
	if s == 0 {
		return ""
	}
	n := corefoundation.CFStringGetLength(s)
	if n <= 0 {
		return ""
	}
	maxSize := corefoundation.CFStringGetMaximumSizeForEncoding(n, corefoundation.CFStringEncoding(corefoundation.KCFStringEncodingUTF8)) + 1
	buf := make([]byte, maxSize)
	if !corefoundation.CFStringGetCString(s, &buf[0], maxSize, corefoundation.CFStringEncoding(corefoundation.KCFStringEncodingUTF8)) {
		return ""
	}
	for i, b := range buf {
		if b == 0 {
			return string(buf[:i])
		}
	}
	return string(buf)
}

func cfErrorInfo(cfErr corefoundation.CFErrorRef) (code int, desc string) {
	if cfErr == 0 {
		return 0, ""
	}
	code = int(corefoundation.CFErrorGetCode(cfErr))
	if d := corefoundation.CFErrorCopyDescription(cfErr); d != 0 {
		desc = cfStringToGo(d)
		cfRelease(uintptr(d))
	}
	return code, desc
}

func cfRelease(ref uintptr) {
	if ref != 0 && syms.cfRelease != nil {
		syms.cfRelease(ref)
	}
}
