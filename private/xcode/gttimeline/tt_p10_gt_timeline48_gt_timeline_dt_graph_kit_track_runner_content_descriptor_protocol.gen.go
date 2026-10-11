// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_ protocol.
type TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_ interface {
	objectivec.IObject
}

// TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_Object wraps an existing Objective-C object that conforms to the TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_ protocol.
type TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_Object struct {
	objectivec.Object
}

func (o TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_Object) BaseObject() objectivec.Object {
	return o.Object
}

// TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_ObjectFromID constructs a [TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_Object] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_ObjectFromID(id objc.ID) TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_Object {
	return TtP10GTTimeline48GTTimelineDTGraphKitTrackRunnerContentDescriptor_Object{
		Object: objectivec.ObjectFromID(id),
	}
}
