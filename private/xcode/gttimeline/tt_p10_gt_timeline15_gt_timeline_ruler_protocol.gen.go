// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _TtP10GTTimeline15GTTimelineRuler_ protocol.
type TtP10GTTimeline15GTTimelineRuler_ interface {
	objectivec.IObject

	// PreferredHeightWithExtended protocol.
	PreferredHeightWithExtended(extended bool) int64
}

// TtP10GTTimeline15GTTimelineRuler_Object wraps an existing Objective-C object that conforms to the TtP10GTTimeline15GTTimelineRuler_ protocol.
type TtP10GTTimeline15GTTimelineRuler_Object struct {
	objectivec.Object
}

func (o TtP10GTTimeline15GTTimelineRuler_Object) BaseObject() objectivec.Object {
	return o.Object
}

// TtP10GTTimeline15GTTimelineRuler_ObjectFromID constructs a [TtP10GTTimeline15GTTimelineRuler_Object] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TtP10GTTimeline15GTTimelineRuler_ObjectFromID(id objc.ID) TtP10GTTimeline15GTTimelineRuler_Object {
	return TtP10GTTimeline15GTTimelineRuler_Object{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o TtP10GTTimeline15GTTimelineRuler_Object) PreferredHeightWithExtended(extended bool) int64 {
	rv := objc.SendIfResponds[int64](o.ID, objc.Sel("preferredHeightWithExtended:"), extended)
	return rv
}
