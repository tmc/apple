// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTTimeline.GTTimelineRunner protocol.
type GTTimelineGTTimelineRunner interface {
	objectivec.IObject

	// PreferredHeight protocol.
	PreferredHeight() int64

	// Tag protocol.
	Tag() objectivec.IObject
}

// GTTimelineGTTimelineRunnerObject wraps an existing Objective-C object that conforms to the GTTimelineGTTimelineRunner protocol.
type GTTimelineGTTimelineRunnerObject struct {
	objectivec.Object
}

func (o GTTimelineGTTimelineRunnerObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTTimelineGTTimelineRunnerObjectFromID constructs a [GTTimelineGTTimelineRunnerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTTimelineGTTimelineRunnerObjectFromID(id objc.ID) GTTimelineGTTimelineRunnerObject {
	return GTTimelineGTTimelineRunnerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTTimelineGTTimelineRunnerObject) PreferredHeight() int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("preferredHeight"))
	return rv
}
func (o GTTimelineGTTimelineRunnerObject) Tag() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("tag"))
	return objectivec.Object{ID: rv}
}
