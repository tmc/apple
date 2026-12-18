// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMHighCadenceBuffer] class.
var (
	_SSPSMHighCadenceBufferClass     SSPSMHighCadenceBufferClass
	_SSPSMHighCadenceBufferClassOnce sync.Once
)

func getSSPSMHighCadenceBufferClass() SSPSMHighCadenceBufferClass {
	_SSPSMHighCadenceBufferClassOnce.Do(func() {
		_SSPSMHighCadenceBufferClass = SSPSMHighCadenceBufferClass{class: objc.GetClass("SSPSMHighCadenceBuffer")}
	})
	return _SSPSMHighCadenceBufferClass
}

// GetSSPSMHighCadenceBufferClass returns the class object for SSPSMHighCadenceBuffer.
func GetSSPSMHighCadenceBufferClass() SSPSMHighCadenceBufferClass {
	return getSSPSMHighCadenceBufferClass()
}

type SSPSMHighCadenceBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMHighCadenceBufferClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMHighCadenceBufferClass) Alloc() SSPSMHighCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMHighCadenceBuffer](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMHighCadenceBuffer.VerifyUTF8Fields]
//   - [SSPSMHighCadenceBuffer.InitWithBufRefCppPointer]
//   - [SSPSMHighCadenceBuffer.InitWithBufRefRawPointer]
type SSPSMHighCadenceBuffer struct {
	objectivec.Object
}

// SSPSMHighCadenceBufferFromID constructs a [SSPSMHighCadenceBuffer] from an objc.ID.
func SSPSMHighCadenceBufferFromID(id objc.ID) SSPSMHighCadenceBuffer {
	return SSPSMHighCadenceBuffer{objectivec.Object{ID: id}}
}

// Ensure SSPSMHighCadenceBuffer implements ISSPSMHighCadenceBuffer.
var _ ISSPSMHighCadenceBuffer = SSPSMHighCadenceBuffer{}

// An interface definition for the [SSPSMHighCadenceBuffer] class.
//
// # Methods
//
//   - [ISSPSMHighCadenceBuffer.VerifyUTF8Fields]
//   - [ISSPSMHighCadenceBuffer.InitWithBufRefCppPointer]
//   - [ISSPSMHighCadenceBuffer.InitWithBufRefRawPointer]
type ISSPSMHighCadenceBuffer interface {
	objectivec.IObject

	// Topic: Methods

	VerifyUTF8Fields() bool
	InitWithBufRefCppPointer(ref objectivec.IObject, pointer *HighCadenceBuffer) SSPSMHighCadenceBuffer
	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMHighCadenceBuffer
}

// Init initializes the instance.
func (s SSPSMHighCadenceBuffer) Init() SSPSMHighCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMHighCadenceBuffer](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMHighCadenceBuffer) Autorelease() SSPSMHighCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMHighCadenceBuffer](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMHighCadenceBuffer creates a new SSPSMHighCadenceBuffer instance.
func NewSSPSMHighCadenceBuffer() SSPSMHighCadenceBuffer {
	class := getSSPSMHighCadenceBufferClass()
	rv := objc.SendIfResponds[SSPSMHighCadenceBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMHighCadenceBufferWithBufRefCppPointer(ref objectivec.IObject, pointer *HighCadenceBuffer) SSPSMHighCadenceBuffer {
	instance := getSSPSMHighCadenceBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:cppPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMHighCadenceBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:cppPointer:"), ref, unsafe.Pointer(pointer))
	return SSPSMHighCadenceBufferFromID(rv)
}

func NewSSPSMHighCadenceBufferWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMHighCadenceBuffer {
	instance := getSSPSMHighCadenceBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMHighCadenceBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMHighCadenceBufferFromID(rv)
}

func (s SSPSMHighCadenceBuffer) VerifyUTF8Fields() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("verifyUTF8Fields"))
	return rv
}
func (s SSPSMHighCadenceBuffer) InitWithBufRefCppPointer(ref objectivec.IObject, pointer *HighCadenceBuffer) SSPSMHighCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMHighCadenceBuffer](s.ID, objc.Sel("initWithBufRef:cppPointer:"), ref, unsafe.Pointer(pointer))
	return rv
}
func (s SSPSMHighCadenceBuffer) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMHighCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMHighCadenceBuffer](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
