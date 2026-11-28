// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLSamplerStateSPI protocol.
type MTLSamplerStateSPI interface {
	objectivec.IObject

	// GpuAddress protocol.
	GpuAddress() uint64

	// GpuHandle protocol.
	GpuHandle() uint64

	// PixelFormat protocol.
	PixelFormat() uint64

	// ResourceIndex protocol.
	ResourceIndex() uint64

	// UniqueIdentifier protocol.
	UniqueIdentifier() uint64
}

// MTLSamplerStateSPIObject wraps an existing Objective-C object that conforms to the MTLSamplerStateSPI protocol.
type MTLSamplerStateSPIObject struct {
	objectivec.Object
}

func (o MTLSamplerStateSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLSamplerStateSPIObjectFromID constructs a [MTLSamplerStateSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLSamplerStateSPIObjectFromID(id objc.ID) MTLSamplerStateSPIObject {
	return MTLSamplerStateSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLSamplerStateSPIObject) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuAddress"))
	return rv
}
func (o MTLSamplerStateSPIObject) GpuHandle() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuHandle"))
	return rv
}
func (o MTLSamplerStateSPIObject) PixelFormat() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("pixelFormat"))
	return rv
}
func (o MTLSamplerStateSPIObject) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceIndex"))
	return rv
}
func (o MTLSamplerStateSPIObject) UniqueIdentifier() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("uniqueIdentifier"))
	return rv
}
