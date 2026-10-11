// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _TtP10GTTimeline30GTTimelineSimplifiedDataSource_ protocol.
type TtP10GTTimeline30GTTimelineSimplifiedDataSource_ interface {
	objectivec.IObject

	// QueryWithBeginTimeEndTimeLodRequestBufferToken protocol.
	QueryWithBeginTimeEndTimeLodRequestBufferToken(time uint64, time2 uint64, lod int64, token unsafe.Pointer) objectivec.IObject

	// LabelForBandBeginTimeEndTime protocol.
	LabelForBandBeginTimeEndTime(_for objectivec.IObject, band int64, time uint64, time2 uint64) objectivec.IObject
}

// TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object wraps an existing Objective-C object that conforms to the TtP10GTTimeline30GTTimelineSimplifiedDataSource_ protocol.
type TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object struct {
	objectivec.Object
}

func (o TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object) BaseObject() objectivec.Object {
	return o.Object
}

// TtP10GTTimeline30GTTimelineSimplifiedDataSource_ObjectFromID constructs a [TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TtP10GTTimeline30GTTimelineSimplifiedDataSource_ObjectFromID(id objc.ID) TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object {
	return TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object) QueryWithBeginTimeEndTimeLodRequestBufferToken(time uint64, time2 uint64, lod int64, token unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("queryWithBeginTime:endTime:lod:requestBufferToken:"), time, time2, lod, token)
	return objectivec.Object{ID: rv}
}
func (o TtP10GTTimeline30GTTimelineSimplifiedDataSource_Object) LabelForBandBeginTimeEndTime(_for objectivec.IObject, band int64, time uint64, time2 uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("labelFor:band:beginTime:endTime:"), _for, band, time, time2)
	return objectivec.Object{ID: rv}
}
