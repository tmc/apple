//go:build darwin

package objc

import (
	"reflect"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
)

// objcSuper2 matches struct objc_super from <objc/message.h>.
type objcSuper2 struct {
	receiver   ID
	superClass Class
}

const maxRegAllocStructSize = 16

var (
	sendSuper2Once             sync.Once
	objcMsgSendSuper2Addr      uintptr
	objcMsgSendSuper2StretAddr uintptr
)

func initSendSuper2() {
	sendSuper2Once.Do(func() {
		lib, err := purego.Dlopen("/usr/lib/libobjc.A.dylib", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
		if err != nil {
			panic("objc: failed to open libobjc.A.dylib: " + err.Error())
		}
		addr, err := purego.Dlsym(lib, "objc_msgSendSuper2")
		if err != nil || addr == 0 {
			panic("objc: failed to resolve objc_msgSendSuper2")
		}
		objcMsgSendSuper2Addr = addr
		if runtime.GOARCH == "amd64" {
			if stret, err := purego.Dlsym(lib, "objc_msgSendSuper2_stret"); err == nil && stret != 0 {
				objcMsgSendSuper2StretAddr = stret
			}
		}
	})
}

// SendSuper2 sends sel to the superclass of class for receiver id.
//
// Unlike [SendSuper], which derives the starting class from id's dynamic class
// (object_getClass(id)), SendSuper2 takes the class that defines the running
// method. This matches Objective-C's [super ...] semantics and avoids infinite
// recursion when id has been isa-swizzled (for example by KVO to
// NSKVONotifying_<Class>) or subclassed.
func SendSuper2[T any](id ID, class Class, sel SEL, args ...any) T {
	initSendSuper2()
	super := &objcSuper2{
		receiver:   id,
		superClass: class,
	}
	var fn func(super *objcSuper2, sel SEL, args ...any) T
	var zero T
	if runtime.GOARCH == "amd64" &&
		objcMsgSendSuper2StretAddr != 0 &&
		reflect.ValueOf(zero).Kind() == reflect.Struct &&
		reflect.ValueOf(zero).Type().Size() > maxRegAllocStructSize {
		purego.RegisterFunc(&fn, objcMsgSendSuper2StretAddr)
	} else {
		purego.RegisterFunc(&fn, objcMsgSendSuper2Addr)
	}
	return fn(super, sel, args...)
}
