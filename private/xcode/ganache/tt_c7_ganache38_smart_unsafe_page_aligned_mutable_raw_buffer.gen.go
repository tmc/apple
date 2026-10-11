// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SmartUnsafePageAlignedMutableRawBuffer] class.
var (
	_SmartUnsafePageAlignedMutableRawBufferClass     SmartUnsafePageAlignedMutableRawBufferClass
	_SmartUnsafePageAlignedMutableRawBufferClassOnce sync.Once
)

func getSmartUnsafePageAlignedMutableRawBufferClass() SmartUnsafePageAlignedMutableRawBufferClass {
	_SmartUnsafePageAlignedMutableRawBufferClassOnce.Do(func() {
		_SmartUnsafePageAlignedMutableRawBufferClass = SmartUnsafePageAlignedMutableRawBufferClass{class: objc.GetClass("_TtC7Ganache38SmartUnsafePageAlignedMutableRawBuffer")}
	})
	return _SmartUnsafePageAlignedMutableRawBufferClass
}

// GetSmartUnsafePageAlignedMutableRawBufferClass returns the class object for _TtC7Ganache38SmartUnsafePageAlignedMutableRawBuffer.
func GetSmartUnsafePageAlignedMutableRawBufferClass() SmartUnsafePageAlignedMutableRawBufferClass {
	return getSmartUnsafePageAlignedMutableRawBufferClass()
}

type SmartUnsafePageAlignedMutableRawBufferClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SmartUnsafePageAlignedMutableRawBufferClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SmartUnsafePageAlignedMutableRawBufferClass) Alloc() SmartUnsafePageAlignedMutableRawBuffer {
	rv := objc.SendIfResponds[SmartUnsafePageAlignedMutableRawBuffer](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

type SmartUnsafePageAlignedMutableRawBuffer struct {
	objectivec.Object
}

// SmartUnsafePageAlignedMutableRawBufferFromID constructs a [SmartUnsafePageAlignedMutableRawBuffer] from an objc.ID.
func SmartUnsafePageAlignedMutableRawBufferFromID(id objc.ID) SmartUnsafePageAlignedMutableRawBuffer {
	return SmartUnsafePageAlignedMutableRawBuffer{objectivec.Object{ID: id}}
}

// NOTE: SmartUnsafePageAlignedMutableRawBuffer struct embeds objectivec.Object (parent type unavailable) but
// ISmartUnsafePageAlignedMutableRawBuffer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [SmartUnsafePageAlignedMutableRawBuffer] class.
type ISmartUnsafePageAlignedMutableRawBuffer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (s SmartUnsafePageAlignedMutableRawBuffer) Init() SmartUnsafePageAlignedMutableRawBuffer {
	rv := objc.SendIfResponds[SmartUnsafePageAlignedMutableRawBuffer](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SmartUnsafePageAlignedMutableRawBuffer) Autorelease() SmartUnsafePageAlignedMutableRawBuffer {
	rv := objc.SendIfResponds[SmartUnsafePageAlignedMutableRawBuffer](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSmartUnsafePageAlignedMutableRawBuffer creates a new SmartUnsafePageAlignedMutableRawBuffer instance.
func NewSmartUnsafePageAlignedMutableRawBuffer() SmartUnsafePageAlignedMutableRawBuffer {
	class := getSmartUnsafePageAlignedMutableRawBufferClass()
	rv := objc.SendIfResponds[SmartUnsafePageAlignedMutableRawBuffer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
