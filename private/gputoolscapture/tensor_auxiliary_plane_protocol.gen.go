// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLTensorAuxiliaryPlane protocol.
type MTLTensorAuxiliaryPlane interface {
	objectivec.IObject

	// BlockFactors protocol.
	BlockFactors() objectivec.IObject

	// Buffer protocol.
	Buffer() objectivec.IObject

	// BufferOffset protocol.
	BufferOffset() uint64

	// DataType protocol.
	DataType() int64

	// PlaneType protocol.
	PlaneType() int64
}

// MTLTensorAuxiliaryPlaneObject wraps an existing Objective-C object that conforms to the MTLTensorAuxiliaryPlane protocol.
type MTLTensorAuxiliaryPlaneObject struct {
	objectivec.Object
}

func (o MTLTensorAuxiliaryPlaneObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLTensorAuxiliaryPlaneObjectFromID constructs a [MTLTensorAuxiliaryPlaneObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLTensorAuxiliaryPlaneObjectFromID(id objc.ID) MTLTensorAuxiliaryPlaneObject {
	return MTLTensorAuxiliaryPlaneObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLTensorAuxiliaryPlaneObject) BlockFactors() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("blockFactors"))
	return objectivec.Object{ID: rv}
}
func (o MTLTensorAuxiliaryPlaneObject) Buffer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("buffer"))
	return objectivec.Object{ID: rv}
}
func (o MTLTensorAuxiliaryPlaneObject) BufferOffset() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("bufferOffset"))
	return rv
}
func (o MTLTensorAuxiliaryPlaneObject) DataType() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("dataType"))
	return rv
}
func (o MTLTensorAuxiliaryPlaneObject) PlaneType() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("planeType"))
	return rv
}
