// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostIntervalBuilderSource protocol.
type SignpostIntervalBuilderSource interface {
	objectivec.IObject

	// IntervalReconstructionProcessingBlock protocol.
	IntervalReconstructionProcessingBlock() unsafe.Pointer

	// ProcessIntervalIsAnimation protocol.
	ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool

	// ProcessSynthesizedIntervalSplitEvent protocol.
	ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject)
}

// SignpostIntervalBuilderSourceObject wraps an existing Objective-C object that conforms to the SignpostIntervalBuilderSource protocol.
type SignpostIntervalBuilderSourceObject struct {
	objectivec.Object
}

func (o SignpostIntervalBuilderSourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostIntervalBuilderSourceObjectFromID constructs a [SignpostIntervalBuilderSourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostIntervalBuilderSourceObjectFromID(id objc.ID) SignpostIntervalBuilderSourceObject {
	return SignpostIntervalBuilderSourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostIntervalBuilderSourceObject) IntervalReconstructionProcessingBlock() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](o.ID, objc.Sel("intervalReconstructionProcessingBlock"))
	return rv
}
func (o SignpostIntervalBuilderSourceObject) ProcessIntervalIsAnimation(interval objectivec.IObject, animation bool) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("processInterval:isAnimation:"), interval, animation)
	return rv
}
func (o SignpostIntervalBuilderSourceObject) ProcessSynthesizedIntervalSplitEvent(event objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("processSynthesizedIntervalSplitEvent:"), event)
}
