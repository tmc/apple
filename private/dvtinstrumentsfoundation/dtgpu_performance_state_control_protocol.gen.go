// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTGPUPerformanceStateControl protocol.
type DTGPUPerformanceStateControl interface {
	objectivec.IObject

	// CurrentState protocol.
	CurrentState() objectivec.IObject

	// Disable protocol.
	Disable() objectivec.IObject

	// Enable protocol.
	Enable(enable uint64) bool
}

// DTGPUPerformanceStateControlObject wraps an existing Objective-C object that conforms to the DTGPUPerformanceStateControl protocol.
type DTGPUPerformanceStateControlObject struct {
	objectivec.Object
}

func (o DTGPUPerformanceStateControlObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTGPUPerformanceStateControlObjectFromID constructs a [DTGPUPerformanceStateControlObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTGPUPerformanceStateControlObjectFromID(id objc.ID) DTGPUPerformanceStateControlObject {
	return DTGPUPerformanceStateControlObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTGPUPerformanceStateControlObject) CurrentState() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("currentState"))
	return objectivec.Object{ID: rv}
}
func (o DTGPUPerformanceStateControlObject) Disable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("disable"))
	return objectivec.Object{ID: rv}
}
func (o DTGPUPerformanceStateControlObject) Enable(enable uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("enable:"), enable)
	return rv
}
