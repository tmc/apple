// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtioQueueElement] class.
var (
	_VZVirtioQueueElementClass     VZVirtioQueueElementClass
	_VZVirtioQueueElementClassOnce sync.Once
)

func getVZVirtioQueueElementClass() VZVirtioQueueElementClass {
	_VZVirtioQueueElementClassOnce.Do(func() {
		_VZVirtioQueueElementClass = VZVirtioQueueElementClass{class: objc.GetClass("_VZVirtioQueueElement")}
	})
	return _VZVirtioQueueElementClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtioQueueElementClass returns the class object for _VZVirtioQueueElement.
func GetVZVirtioQueueElementClass() VZVirtioQueueElementClass {
	return getVZVirtioQueueElementClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtioQueueElementClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtioQueueElementClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtioQueueElementClass) Alloc() VZVirtioQueueElement {
	rv := objc.SendIfResponds[VZVirtioQueueElement](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZVirtioQueueElement.PeekIntoReadBuffersError]
//   - [VZVirtioQueueElement.ReadBuffers]
//   - [VZVirtioQueueElement.ReadBuffersAvailableByteCount]
//   - [VZVirtioQueueElement.ReadBuffersByteCount]
//   - [VZVirtioQueueElement.ReadBytesError]
//   - [VZVirtioQueueElement.ReadBytesIntoLengthError]
//   - [VZVirtioQueueElement.ReturnToQueue]
//   - [VZVirtioQueueElement.WriteError]
//   - [VZVirtioQueueElement.WriteBuffersAvailableByteCount]
//   - [VZVirtioQueueElement.WriteBuffersByteCount]
//   - [VZVirtioQueueElement.WriteDataLengthError]
//   - [VZVirtioQueueElement.WrittenByteCount]
type VZVirtioQueueElement struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtioQueueElementFromID constructs a [VZVirtioQueueElement] from an objc.ID.
func VZVirtioQueueElementFromID(id objc.ID) VZVirtioQueueElement {
	return VZVirtioQueueElement{objectivec.Object{ID: id}}
}

// Ensure VZVirtioQueueElement implements IVZVirtioQueueElement.
var _ IVZVirtioQueueElement = VZVirtioQueueElement{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtioQueueElement] class.
//
// # Methods
//
//   - [IVZVirtioQueueElement.PeekIntoReadBuffersError]
//   - [IVZVirtioQueueElement.ReadBuffers]
//   - [IVZVirtioQueueElement.ReadBuffersAvailableByteCount]
//   - [IVZVirtioQueueElement.ReadBuffersByteCount]
//   - [IVZVirtioQueueElement.ReadBytesError]
//   - [IVZVirtioQueueElement.ReadBytesIntoLengthError]
//   - [IVZVirtioQueueElement.ReturnToQueue]
//   - [IVZVirtioQueueElement.WriteError]
//   - [IVZVirtioQueueElement.WriteBuffersAvailableByteCount]
//   - [IVZVirtioQueueElement.WriteBuffersByteCount]
//   - [IVZVirtioQueueElement.WriteDataLengthError]
//   - [IVZVirtioQueueElement.WrittenByteCount]
type IVZVirtioQueueElement interface {
	objectivec.IObject

	// Topic: Methods

	PeekIntoReadBuffersError(buffers uint64) (objectivec.IObject, error)
	ReadBuffers() objectivec.IObject
	ReadBuffersAvailableByteCount() uint64
	ReadBuffersByteCount() uint64
	ReadBytesError(bytes uint64) (objectivec.IObject, error)
	ReadBytesIntoLengthError(into unsafe.Pointer, length uint64) (bool, error)
	ReturnToQueue()
	WriteError(write objectivec.IObject) (bool, error)
	WriteBuffersAvailableByteCount() uint64
	WriteBuffersByteCount() uint64
	WriteDataLengthError(data unsafe.Pointer, length uint64) (bool, error)
	WrittenByteCount() uint64
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtioQueueElement) Init() VZVirtioQueueElement {
	rv := objc.SendIfResponds[VZVirtioQueueElement](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtioQueueElement) Autorelease() VZVirtioQueueElement {
	rv := objc.SendIfResponds[VZVirtioQueueElement](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtioQueueElement creates a new VZVirtioQueueElement instance.
func NewVZVirtioQueueElement() VZVirtioQueueElement {
	class := getVZVirtioQueueElementClass()
	rv := objc.SendIfResponds[VZVirtioQueueElement](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) PeekIntoReadBuffersError(buffers uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("peekIntoReadBuffers:error:"), buffers, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) ReadBuffers() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("readBuffers"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) ReadBytesError(bytes uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("readBytes:error:"), bytes, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) ReadBytesIntoLengthError(into unsafe.Pointer, length uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("readBytesInto:length:error:"), into, length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("readBytesInto:length:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) ReturnToQueue() {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("returnToQueue"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) WriteError(write objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("write:error:"), write, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("write:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) WriteDataLengthError(data unsafe.Pointer, length uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("writeData:length:error:"), data, length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("writeData:length:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) ReadBuffersAvailableByteCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("readBuffersAvailableByteCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) ReadBuffersByteCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("readBuffersByteCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) WriteBuffersAvailableByteCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("writeBuffersAvailableByteCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) WriteBuffersByteCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("writeBuffersByteCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtioQueueElement) WrittenByteCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("writtenByteCount"))
	return rv
}
