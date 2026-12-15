//go:build darwin

package objc

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

var (
	protoOnce sync.Once

	fnObjcAllocateProtocol          func(name string) *Protocol
	fnObjcRegisterProtocol          func(proto *Protocol)
	fnProtocolAddMethodDescription  func(proto *Protocol, name SEL, types string, isRequired, isInstance bool)
	fnProtocolGetMethodTypeEncoding func(proto *Protocol, name SEL, isRequired, isInstance bool) *byte
)

func initProtocolRuntime() {
	protoOnce.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			return
		}
		bind := func(fn any, name string) {
			if addr, err := purego.Dlsym(lib, name); err == nil && addr != 0 {
				purego.RegisterFunc(fn, addr)
			}
		}
		bind(&fnObjcAllocateProtocol, "objc_allocateProtocol")
		bind(&fnObjcRegisterProtocol, "objc_registerProtocol")
		bind(&fnProtocolAddMethodDescription, "protocol_addMethodDescription")
		bind(&fnProtocolGetMethodTypeEncoding, "_protocol_getMethodTypeEncoding")
	})
}

// AllocateProtocol allocates a new Objective-C protocol with the given name via
// objc_allocateProtocol. Returns nil if a protocol with that name already exists.
// Call [RegisterProtocol] after adding method descriptions.
func AllocateProtocol(name string) *Protocol {
	initProtocolRuntime()
	if fnObjcAllocateProtocol == nil {
		return nil
	}
	return fnObjcAllocateProtocol(name)
}

// RegisterProtocol registers a newly allocated protocol with the Objective-C
// runtime via objc_registerProtocol.
func RegisterProtocol(proto *Protocol) {
	initProtocolRuntime()
	if fnObjcRegisterProtocol == nil || proto == nil {
		return
	}
	fnObjcRegisterProtocol(proto)
}

// ProtocolAddMethodDescription adds a method description to an unregistered
// protocol via protocol_addMethodDescription.
func ProtocolAddMethodDescription(proto *Protocol, name SEL, types string, isRequired, isInstance bool) {
	initProtocolRuntime()
	if fnProtocolAddMethodDescription == nil || proto == nil {
		return
	}
	fnProtocolAddMethodDescription(proto, name, types, isRequired, isInstance)
}

// ProtocolGetMethodTypeEncoding returns the extended Objective-C method type
// encoding for name on proto via _protocol_getMethodTypeEncoding, or "" if
// unavailable.
func ProtocolGetMethodTypeEncoding(proto *Protocol, name SEL, isRequired, isInstance bool) string {
	initProtocolRuntime()
	if fnProtocolGetMethodTypeEncoding == nil || proto == nil {
		return ""
	}
	cstr := fnProtocolGetMethodTypeEncoding(proto, name, isRequired, isInstance)
	if cstr == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(cstr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(cstr, n))
}
