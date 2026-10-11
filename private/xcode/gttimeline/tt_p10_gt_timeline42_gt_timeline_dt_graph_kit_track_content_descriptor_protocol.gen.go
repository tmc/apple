// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_ protocol.
type TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_ interface {
	objectivec.IObject
}

// TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_Object wraps an existing Objective-C object that conforms to the TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_ protocol.
type TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_Object struct {
	objectivec.Object
}

func (o TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_Object) BaseObject() objectivec.Object {
	return o.Object
}

// TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_ObjectFromID constructs a [TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_Object] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_ObjectFromID(id objc.ID) TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_Object {
	return TtP10GTTimeline42GTTimelineDTGraphKitTrackContentDescriptor_Object{
		Object: objectivec.ObjectFromID(id),
	}
}
