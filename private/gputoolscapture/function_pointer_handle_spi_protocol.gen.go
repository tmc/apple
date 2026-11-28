// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFunctionPointerHandleSPI protocol.
type MTLFunctionPointerHandleSPI interface {
	objectivec.IObject

	// GpuAddress protocol.
	GpuAddress() uint64

	// ResourceIndex protocol.
	ResourceIndex() uint64
}

// MTLFunctionPointerHandleSPIObject wraps an existing Objective-C object that conforms to the MTLFunctionPointerHandleSPI protocol.
type MTLFunctionPointerHandleSPIObject struct {
	objectivec.Object
}

func (o MTLFunctionPointerHandleSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFunctionPointerHandleSPIObjectFromID constructs a [MTLFunctionPointerHandleSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFunctionPointerHandleSPIObjectFromID(id objc.ID) MTLFunctionPointerHandleSPIObject {
	return MTLFunctionPointerHandleSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFunctionPointerHandleSPIObject) GpuAddress() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("gpuAddress"))
	return rv
}
func (o MTLFunctionPointerHandleSPIObject) ResourceIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("resourceIndex"))
	return rv
}
