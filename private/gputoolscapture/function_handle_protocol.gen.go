// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLFunctionHandle protocol.
type MTLFunctionHandle interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// FunctionType protocol.
	FunctionType() uint64

	// GpuResourceID protocol.
	GpuResourceID() metal.MTLResourceID

	// Name protocol.
	Name() objectivec.IObject
}

// MTLFunctionHandleObject wraps an existing Objective-C object that conforms to the MTLFunctionHandle protocol.
type MTLFunctionHandleObject struct {
	objectivec.Object
}

func (o MTLFunctionHandleObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLFunctionHandleObjectFromID constructs a [MTLFunctionHandleObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLFunctionHandleObjectFromID(id objc.ID) MTLFunctionHandleObject {
	return MTLFunctionHandleObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLFunctionHandleObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLFunctionHandleObject) FunctionType() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("functionType"))
	return rv
}
func (o MTLFunctionHandleObject) GpuResourceID() metal.MTLResourceID {
	rv := objc.SendIfResponds[metal.MTLResourceID](o.ID, objc.Sel("gpuResourceID"))
	return rv
}
func (o MTLFunctionHandleObject) Name() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("name"))
	return objectivec.Object{ID: rv}
}
