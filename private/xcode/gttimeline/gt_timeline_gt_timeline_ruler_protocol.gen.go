// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTTimeline.GTTimelineRuler protocol.
type GTTimelineGTTimelineRuler interface {
	objectivec.IObject

	// PreferredHeightWithExtended protocol.
	PreferredHeightWithExtended(extended bool) int64

	// TopRunner protocol.
	TopRunner() objectivec.IObject

	// UnderlayRunner protocol.
	UnderlayRunner() objectivec.IObject
}

// GTTimelineGTTimelineRulerObject wraps an existing Objective-C object that conforms to the GTTimelineGTTimelineRuler protocol.
type GTTimelineGTTimelineRulerObject struct {
	objectivec.Object
}

func (o GTTimelineGTTimelineRulerObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTTimelineGTTimelineRulerObjectFromID constructs a [GTTimelineGTTimelineRulerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTTimelineGTTimelineRulerObjectFromID(id objc.ID) GTTimelineGTTimelineRulerObject {
	return GTTimelineGTTimelineRulerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTTimelineGTTimelineRulerObject) PreferredHeightWithExtended(extended bool) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("preferredHeightWithExtended:"), extended)
	return rv
}
func (o GTTimelineGTTimelineRulerObject) TopRunner() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("topRunner"))
	return objectivec.Object{ID: rv}
}
func (o GTTimelineGTTimelineRulerObject) UnderlayRunner() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("underlayRunner"))
	return objectivec.Object{ID: rv}
}
