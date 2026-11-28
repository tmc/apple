// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4BinaryFunctionSPI protocol.
type MTL4BinaryFunctionSPI interface {
	objectivec.IObject

	// DebugInstrumentationData protocol.
	DebugInstrumentationData() objectivec.IObject

	// Reflection protocol.
	Reflection() objectivec.IObject

	// Relocations protocol.
	Relocations() objectivec.IObject

	// SetRelocations protocol.
	SetRelocations(relocations objectivec.IObject)
}

// MTL4BinaryFunctionSPIObject wraps an existing Objective-C object that conforms to the MTL4BinaryFunctionSPI protocol.
type MTL4BinaryFunctionSPIObject struct {
	objectivec.Object
}

func (o MTL4BinaryFunctionSPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4BinaryFunctionSPIObjectFromID constructs a [MTL4BinaryFunctionSPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4BinaryFunctionSPIObjectFromID(id objc.ID) MTL4BinaryFunctionSPIObject {
	return MTL4BinaryFunctionSPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4BinaryFunctionSPIObject) DebugInstrumentationData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("debugInstrumentationData"))
	return objectivec.Object{ID: rv}
}
func (o MTL4BinaryFunctionSPIObject) Reflection() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("reflection"))
	return objectivec.Object{ID: rv}
}
func (o MTL4BinaryFunctionSPIObject) Relocations() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("relocations"))
	return objectivec.Object{ID: rv}
}
func (o MTL4BinaryFunctionSPIObject) SetRelocations(relocations objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setRelocations:"), relocations)
}
