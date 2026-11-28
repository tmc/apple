// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4CommandEncoderSPI protocol.
type MTL4CommandEncoderSPI interface {
	objectivec.IObject

	// CommandBatchIdOffset protocol.
	CommandBatchIdOffset() uint32

	// CommandBatchIdRangeMinMax protocol.
	CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool

	// EndEncodingAndRetrieveProgramAddressTable protocol.
	EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject

	// FilterCounterRangeWithFirstBatchLastBatchFilterIndex protocol.
	FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32)
}

// MTL4CommandEncoderSPIObject wraps an existing Objective-C object that conforms to the MTL4CommandEncoderSPI protocol.
type MTL4CommandEncoderSPIObject struct {
	objectivec.Object
}

func (o MTL4CommandEncoderSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CommandEncoderSPIObjectFromID constructs a [MTL4CommandEncoderSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CommandEncoderSPIObjectFromID(id objc.ID) MTL4CommandEncoderSPIObject {
	return MTL4CommandEncoderSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4CommandEncoderSPIObject) CommandBatchIdOffset() uint32 {
	rv := objc.SendIfResponds[uint32](o.ID, objc.Sel("commandBatchIdOffset"))
	return rv
}
func (o MTL4CommandEncoderSPIObject) CommandBatchIdRangeMinMax(min *uint32, max *uint32) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("commandBatchIdRangeMin:max:"), unsafe.Pointer(min), unsafe.Pointer(max))
	return rv
}
func (o MTL4CommandEncoderSPIObject) EndEncodingAndRetrieveProgramAddressTable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("endEncodingAndRetrieveProgramAddressTable"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CommandEncoderSPIObject) FilterCounterRangeWithFirstBatchLastBatchFilterIndex(batch uint32, batch2 uint32, index uint32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("filterCounterRangeWithFirstBatch:lastBatch:filterIndex:"), batch, batch2, index)
}
