// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLTensor protocol.
type MTLTensor interface {
	objectivec.IObject

	// Buffer protocol.
	Buffer() objectivec.IObject

	// BufferOffset protocol.
	BufferOffset() uint64

	// DataType protocol.
	DataType() int64

	// Dimensions protocol.
	Dimensions() objectivec.IObject

	// GetBytesStridesFromSliceOriginSliceDimensions protocol.
	GetBytesStridesFromSliceOriginSliceDimensions(bytes unsafe.Pointer, strides objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject)

	// GpuResourceID protocol.
	GpuResourceID() metal.MTLResourceID

	// ReplaceSliceOriginSliceDimensionsWithBytesStrides protocol.
	ReplaceSliceOriginSliceDimensionsWithBytesStrides(origin objectivec.IObject, dimensions objectivec.IObject, bytes unsafe.Pointer, strides objectivec.IObject)

	// Strides protocol.
	Strides() objectivec.IObject

	// Usage protocol.
	Usage() uint64
}

// MTLTensorObject wraps an existing Objective-C object that conforms to the MTLTensor protocol.
type MTLTensorObject struct {
	objectivec.Object
}

func (o MTLTensorObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLTensorObjectFromID constructs a [MTLTensorObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLTensorObjectFromID(id objc.ID) MTLTensorObject {
	return MTLTensorObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLTensorObject) Buffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("buffer"))
	return objectivec.Object{ID: rv}
}
func (o MTLTensorObject) BufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("bufferOffset"))
	return rv
}
func (o MTLTensorObject) DataType() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("dataType"))
	return rv
}
func (o MTLTensorObject) Dimensions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("dimensions"))
	return objectivec.Object{ID: rv}
}
func (o MTLTensorObject) GetBytesStridesFromSliceOriginSliceDimensions(bytes unsafe.Pointer, strides objectivec.IObject, origin objectivec.IObject, dimensions objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getBytes:strides:fromSliceOrigin:sliceDimensions:"), bytes, strides, origin, dimensions)
}
func (o MTLTensorObject) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("gpuResourceID"))
	return rv
}
func (o MTLTensorObject) ReplaceSliceOriginSliceDimensionsWithBytesStrides(origin objectivec.IObject, dimensions objectivec.IObject, bytes unsafe.Pointer, strides objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("replaceSliceOrigin:sliceDimensions:withBytes:strides:"), origin, dimensions, bytes, strides)
}
func (o MTLTensorObject) Strides() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("strides"))
	return objectivec.Object{ID: rv}
}
func (o MTLTensorObject) Usage() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("usage"))
	return rv
}
