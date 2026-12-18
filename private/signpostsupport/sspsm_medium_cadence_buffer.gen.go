// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSPSMMediumCadenceBuffer] class.
var (
	_SSPSMMediumCadenceBufferClass     SSPSMMediumCadenceBufferClass
	_SSPSMMediumCadenceBufferClassOnce sync.Once
)

func getSSPSMMediumCadenceBufferClass() SSPSMMediumCadenceBufferClass {
	_SSPSMMediumCadenceBufferClassOnce.Do(func() {
		_SSPSMMediumCadenceBufferClass = SSPSMMediumCadenceBufferClass{class: objc.GetClass("SSPSMMediumCadenceBuffer")}
	})
	return _SSPSMMediumCadenceBufferClass
}

// GetSSPSMMediumCadenceBufferClass returns the class object for SSPSMMediumCadenceBuffer.
func GetSSPSMMediumCadenceBufferClass() SSPSMMediumCadenceBufferClass {
	return getSSPSMMediumCadenceBufferClass()
}

type SSPSMMediumCadenceBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSPSMMediumCadenceBufferClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSPSMMediumCadenceBufferClass) Alloc() SSPSMMediumCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBuffer](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSPSMMediumCadenceBuffer.VerifyUTF8Fields]
//   - [SSPSMMediumCadenceBuffer.InitWithBufRefCppPointer]
//   - [SSPSMMediumCadenceBuffer.InitWithBufRefRawPointer]
type SSPSMMediumCadenceBuffer struct {
	objectivec.Object
}

// SSPSMMediumCadenceBufferFromID constructs a [SSPSMMediumCadenceBuffer] from an objc.ID.
func SSPSMMediumCadenceBufferFromID(id objc.ID) SSPSMMediumCadenceBuffer {
	return SSPSMMediumCadenceBuffer{objectivec.Object{ID: id}}
}

// Ensure SSPSMMediumCadenceBuffer implements ISSPSMMediumCadenceBuffer.
var _ ISSPSMMediumCadenceBuffer = SSPSMMediumCadenceBuffer{}

// An interface definition for the [SSPSMMediumCadenceBuffer] class.
//
// # Methods
//
//   - [ISSPSMMediumCadenceBuffer.VerifyUTF8Fields]
//   - [ISSPSMMediumCadenceBuffer.InitWithBufRefCppPointer]
//   - [ISSPSMMediumCadenceBuffer.InitWithBufRefRawPointer]
type ISSPSMMediumCadenceBuffer interface {
	objectivec.IObject

	// Topic: Methods

	VerifyUTF8Fields() bool
	InitWithBufRefCppPointer(ref objectivec.IObject, pointer *MediumCadenceBuffer) SSPSMMediumCadenceBuffer
	InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMMediumCadenceBuffer
}

// Init initializes the instance.
func (s SSPSMMediumCadenceBuffer) Init() SSPSMMediumCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBuffer](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSPSMMediumCadenceBuffer) Autorelease() SSPSMMediumCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBuffer](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSPSMMediumCadenceBuffer creates a new SSPSMMediumCadenceBuffer instance.
func NewSSPSMMediumCadenceBuffer() SSPSMMediumCadenceBuffer {
	class := getSSPSMMediumCadenceBufferClass()
	rv := objc.SendIfResponds[SSPSMMediumCadenceBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSPSMMediumCadenceBufferWithBufRefCppPointer(ref objectivec.IObject, pointer *MediumCadenceBuffer) SSPSMMediumCadenceBuffer {
	instance := getSSPSMMediumCadenceBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:cppPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMediumCadenceBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:cppPointer:"), ref, unsafe.Pointer(pointer))
	return SSPSMMediumCadenceBufferFromID(rv)
}

func NewSSPSMMediumCadenceBufferWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMMediumCadenceBuffer {
	instance := getSSPSMMediumCadenceBufferClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBufRef:rawPointer:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSPSMMediumCadenceBuffer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return SSPSMMediumCadenceBufferFromID(rv)
}

func (s SSPSMMediumCadenceBuffer) VerifyUTF8Fields() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("verifyUTF8Fields"))
	return rv
}
func (s SSPSMMediumCadenceBuffer) InitWithBufRefCppPointer(ref objectivec.IObject, pointer *MediumCadenceBuffer) SSPSMMediumCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBuffer](s.ID, objc.Sel("initWithBufRef:cppPointer:"), ref, unsafe.Pointer(pointer))
	return rv
}
func (s SSPSMMediumCadenceBuffer) InitWithBufRefRawPointer(ref objectivec.IObject, pointer unsafe.Pointer) SSPSMMediumCadenceBuffer {
	rv := objc.SendIfResponds[SSPSMMediumCadenceBuffer](s.ID, objc.Sel("initWithBufRef:rawPointer:"), ref, pointer)
	return rv
}
