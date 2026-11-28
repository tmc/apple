// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTVMBuffer protocol.
type GTVMBuffer interface {
	objectivec.IObject

	// Bytes protocol.
	Bytes() unsafe.Pointer

	// Length protocol.
	Length() uint64

	// MutableBytes protocol.
	MutableBytes() unsafe.Pointer

	// SubdataWithRange protocol.
	SubdataWithRange(range_ foundation.NSRange) objectivec.IObject
}

// GTVMBufferObject wraps an existing Objective-C object that conforms to the GTVMBuffer protocol.
type GTVMBufferObject struct {
	objectivec.Object
}

func (o GTVMBufferObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTVMBufferObjectFromID constructs a [GTVMBufferObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTVMBufferObjectFromID(id objc.ID) GTVMBufferObject {
	return GTVMBufferObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTVMBufferObject) Bytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("bytes"))
	return rv
}
func (o GTVMBufferObject) Length() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("length"))
	return rv
}
func (o GTVMBufferObject) MutableBytes() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("mutableBytes"))
	return rv
}
func (o GTVMBufferObject) SubdataWithRange(range_ foundation.NSRange) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("subdataWithRange:"), range_)
	return objectivec.Object{ID: rv}
}
