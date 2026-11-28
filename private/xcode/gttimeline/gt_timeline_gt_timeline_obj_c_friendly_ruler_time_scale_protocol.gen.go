// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTTimeline.GTTimelineObjCFriendlyRulerTimeScale protocol.
type GTTimelineGTTimelineObjCFriendlyRulerTimeScale interface {
	objectivec.IObject
}

// GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObject wraps an existing Objective-C object that conforms to the GTTimelineGTTimelineObjCFriendlyRulerTimeScale protocol.
type GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObject struct {
	objectivec.Object
}

func (o GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObjectFromID constructs a [GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObjectFromID(id objc.ID) GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObject {
	return GTTimelineGTTimelineObjCFriendlyRulerTimeScaleObject{
		Object: objectivec.ObjectFromID(id),
	}
}
