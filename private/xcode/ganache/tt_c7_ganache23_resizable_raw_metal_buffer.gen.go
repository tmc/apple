// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [ResizableRawMetalBuffer] class.
var (
	_ResizableRawMetalBufferClass     ResizableRawMetalBufferClass
	_ResizableRawMetalBufferClassOnce sync.Once
)

func getResizableRawMetalBufferClass() ResizableRawMetalBufferClass {
	_ResizableRawMetalBufferClassOnce.Do(func() {
		_ResizableRawMetalBufferClass = ResizableRawMetalBufferClass{class: objc.GetClass("_TtC7Ganache23ResizableRawMetalBuffer")}
	})
	return _ResizableRawMetalBufferClass
}

// GetResizableRawMetalBufferClass returns the class object for _TtC7Ganache23ResizableRawMetalBuffer.
func GetResizableRawMetalBufferClass() ResizableRawMetalBufferClass {
	return getResizableRawMetalBufferClass()
}

type ResizableRawMetalBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc ResizableRawMetalBufferClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc ResizableRawMetalBufferClass) Alloc() ResizableRawMetalBuffer {
	rv := objc.SendIfResponds[ResizableRawMetalBuffer](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type ResizableRawMetalBuffer struct {
	objectivec.Object
}

// ResizableRawMetalBufferFromID constructs a [ResizableRawMetalBuffer] from an objc.ID.
func ResizableRawMetalBufferFromID(id objc.ID) ResizableRawMetalBuffer {
	return ResizableRawMetalBuffer{objectivec.Object{ID: id}}
}

// NOTE: ResizableRawMetalBuffer struct embeds objectivec.Object (parent type unavailable) but
// IResizableRawMetalBuffer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [ResizableRawMetalBuffer] class.
type IResizableRawMetalBuffer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r ResizableRawMetalBuffer) Init() ResizableRawMetalBuffer {
	rv := objc.SendIfResponds[ResizableRawMetalBuffer](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r ResizableRawMetalBuffer) Autorelease() ResizableRawMetalBuffer {
	rv := objc.SendIfResponds[ResizableRawMetalBuffer](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewResizableRawMetalBuffer creates a new ResizableRawMetalBuffer instance.
func NewResizableRawMetalBuffer() ResizableRawMetalBuffer {
	class := getResizableRawMetalBufferClass()
	rv := objc.SendIfResponds[ResizableRawMetalBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
