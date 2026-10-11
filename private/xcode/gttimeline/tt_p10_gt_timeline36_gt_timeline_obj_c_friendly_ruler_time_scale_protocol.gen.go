// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_ protocol.
type TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_ interface {
	objectivec.IObject
}

// TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_Object wraps an existing Objective-C object that conforms to the TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_ protocol.
type TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_Object struct {
	objectivec.Object
}

func (o TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_Object) BaseObject() objectivec.Object {
	return o.Object
}

// TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_ObjectFromID constructs a [TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_Object] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_ObjectFromID(id objc.ID) TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_Object {
	return TtP10GTTimeline36GTTimelineObjCFriendlyRulerTimeScale_Object{
		Object: objectivec.ObjectFromID(id),
	}
}
