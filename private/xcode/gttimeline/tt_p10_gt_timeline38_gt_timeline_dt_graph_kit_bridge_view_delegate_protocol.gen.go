// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// _TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_ protocol.
type TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_ interface {
	objectivec.IObject

	// TimelineViewDidChangeHeightForTrackHeight protocol.
	TimelineViewDidChangeHeightForTrackHeight(view objectivec.IObject, track objectivec.IObject, height int64)

	// TimelineViewDidExpandTrack protocol.
	TimelineViewDidExpandTrack(view objectivec.IObject, track objectivec.IObject)

	// TimelineViewDidCollapseTrack protocol.
	TimelineViewDidCollapseTrack(view objectivec.IObject, track objectivec.IObject)

	// TimelineViewRequestsTimeRangeSelectionBeginDurationEventTime protocol.
	TimelineViewRequestsTimeRangeSelectionBeginDurationEventTime(view objectivec.IObject, begin uint64, duration uint64, time uint64)

	// TimelineViewDidEndTimeRangeSelection protocol.
	TimelineViewDidEndTimeRangeSelection(selection objectivec.IObject)

	// TimelineViewRequestsCurrentInspectionTime protocol.
	TimelineViewRequestsCurrentInspectionTime(view objectivec.IObject, time uint64)

	// TimelineViewTimeRangeDidChangeForMarkerTagBeginTimeEndTime protocol.
	TimelineViewTimeRangeDidChangeForMarkerTagBeginTimeEndTime(view objectivec.IObject, marker objectivec.IObject, tag objectivec.IObject, time uint64, time2 uint64)

	// TimelineViewPopoverForMarkerTag protocol.
	TimelineViewPopoverForMarkerTag(view objectivec.IObject, marker objectivec.IObject, tag objectivec.IObject) objectivec.IObject

	// TimelineViewRequestsNanosecondOffsetLastVisibleNanosecondOffset protocol.
	TimelineViewRequestsNanosecondOffsetLastVisibleNanosecondOffset(view objectivec.IObject, offset uint64, offset2 uint64)

	// TimelineViewRequestsNanosecondsPerPoint protocol.
	TimelineViewRequestsNanosecondsPerPoint(view objectivec.IObject, point uint64)

	// TimelineViewDidChangeScrollTop protocol.
	TimelineViewDidChangeScrollTop(view objectivec.IObject, top float64)

	// TimelineViewDidChangeSidebarWidth protocol.
	TimelineViewDidChangeSidebarWidth(view objectivec.IObject, width float64)

	// TimelineViewUnhandledClickAtTimeButtonClickCountTrackRunnersAndBands protocol.
	TimelineViewUnhandledClickAtTimeButtonClickCountTrackRunnersAndBands(view objectivec.IObject, time uint64, button int64, count int64, track objectivec.IObject, bands objectivec.IObject)

	// TimelineViewRulerMenuAtTime protocol.
	TimelineViewRulerMenuAtTime(view objectivec.IObject, time uint64) objectivec.IObject

	// TimelineViewCenterTracksMenuAtTimeTrackRunnersAndBands protocol.
	TimelineViewCenterTracksMenuAtTimeTrackRunnersAndBands(view objectivec.IObject, time uint64, track objectivec.IObject, bands objectivec.IObject) objectivec.IObject

	// TimelineViewLeftSidebarMenuForTrack protocol.
	TimelineViewLeftSidebarMenuForTrack(view objectivec.IObject, track objectivec.IObject) objectivec.IObject

	// TimelineViewAccessoryClickedOnTrack protocol.
	TimelineViewAccessoryClickedOnTrack(view objectivec.IObject, track objectivec.IObject)

	// TimelineViewBadgeGlyphClickedOnTrackRect protocol.
	TimelineViewBadgeGlyphClickedOnTrackRect(view objectivec.IObject, track objectivec.IObject, rect unsafe.Pointer)
}

// TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object wraps an existing Objective-C object that conforms to the TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_ protocol.
type TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object struct {
	objectivec.Object
}

func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) BaseObject() objectivec.Object {
	return o.Object
}

// TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_ObjectFromID constructs a [TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_ObjectFromID(id objc.ID) TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object {
	return TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewDidChangeHeightForTrackHeight(view objectivec.IObject, track objectivec.IObject, height int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:didChangeHeightForTrack:height:"), view, track, height)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewDidExpandTrack(view objectivec.IObject, track objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:didExpandTrack:"), view, track)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewDidCollapseTrack(view objectivec.IObject, track objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:didCollapseTrack:"), view, track)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewRequestsTimeRangeSelectionBeginDurationEventTime(view objectivec.IObject, begin uint64, duration uint64, time uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:requestsTimeRangeSelectionBegin:duration:eventTime:"), view, begin, duration, time)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewDidEndTimeRangeSelection(selection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineViewDidEndTimeRangeSelection:"), selection)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewRequestsCurrentInspectionTime(view objectivec.IObject, time uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:requestsCurrentInspectionTime:"), view, time)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewTimeRangeDidChangeForMarkerTagBeginTimeEndTime(view objectivec.IObject, marker objectivec.IObject, tag objectivec.IObject, time uint64, time2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:timeRangeDidChangeForMarker:tag:beginTime:endTime:"), view, marker, tag, time, time2)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewPopoverForMarkerTag(view objectivec.IObject, marker objectivec.IObject, tag objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("timelineView:popoverForMarker:tag:"), view, marker, tag)
	return objectivec.Object{ID: rv}
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewRequestsNanosecondOffsetLastVisibleNanosecondOffset(view objectivec.IObject, offset uint64, offset2 uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:requestsNanosecondOffset:lastVisibleNanosecondOffset:"), view, offset, offset2)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewRequestsNanosecondsPerPoint(view objectivec.IObject, point uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:requestsNanosecondsPerPoint:"), view, point)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewDidChangeScrollTop(view objectivec.IObject, top float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:didChangeScrollTop:"), view, top)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewDidChangeSidebarWidth(view objectivec.IObject, width float64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:didChangeSidebarWidth:"), view, width)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewUnhandledClickAtTimeButtonClickCountTrackRunnersAndBands(view objectivec.IObject, time uint64, button int64, count int64, track objectivec.IObject, bands objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:unhandledClickAtTime:button:clickCount:track:runnersAndBands:"), view, time, button, count, track, bands)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewRulerMenuAtTime(view objectivec.IObject, time uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("timelineView:rulerMenuAtTime:"), view, time)
	return objectivec.Object{ID: rv}
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewCenterTracksMenuAtTimeTrackRunnersAndBands(view objectivec.IObject, time uint64, track objectivec.IObject, bands objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("timelineView:centerTracksMenuAtTime:track:runnersAndBands:"), view, time, track, bands)
	return objectivec.Object{ID: rv}
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewLeftSidebarMenuForTrack(view objectivec.IObject, track objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("timelineView:leftSidebarMenuForTrack:"), view, track)
	return objectivec.Object{ID: rv}
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewAccessoryClickedOnTrack(view objectivec.IObject, track objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:accessoryClickedOnTrack:"), view, track)
}
func (o TtP10GTTimeline38GTTimelineDTGraphKitBridgeViewDelegate_Object) TimelineViewBadgeGlyphClickedOnTrackRect(view objectivec.IObject, track objectivec.IObject, rect unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("timelineView:badgeGlyphClickedOnTrack:rect:"), view, track, rect)
}
