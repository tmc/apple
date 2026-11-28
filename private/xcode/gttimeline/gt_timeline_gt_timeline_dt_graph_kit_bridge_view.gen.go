// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDTGraphKitBridgeView] class.
var (
	_GTTimelineGTTimelineDTGraphKitBridgeViewClass     GTTimelineGTTimelineDTGraphKitBridgeViewClass
	_GTTimelineGTTimelineDTGraphKitBridgeViewClassOnce sync.Once
)

func getGTTimelineGTTimelineDTGraphKitBridgeViewClass() GTTimelineGTTimelineDTGraphKitBridgeViewClass {
	_GTTimelineGTTimelineDTGraphKitBridgeViewClassOnce.Do(func() {
		_GTTimelineGTTimelineDTGraphKitBridgeViewClass = GTTimelineGTTimelineDTGraphKitBridgeViewClass{class: objc.GetClass("GTTimeline.GTTimelineDTGraphKitBridgeView")}
	})
	return _GTTimelineGTTimelineDTGraphKitBridgeViewClass
}

// GetGTTimelineGTTimelineDTGraphKitBridgeViewClass returns the class object for GTTimeline.GTTimelineDTGraphKitBridgeView.
func GetGTTimelineGTTimelineDTGraphKitBridgeViewClass() GTTimelineGTTimelineDTGraphKitBridgeViewClass {
	return getGTTimelineGTTimelineDTGraphKitBridgeViewClass()
}

type GTTimelineGTTimelineDTGraphKitBridgeViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDTGraphKitBridgeViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDTGraphKitBridgeViewClass) Alloc() GTTimelineGTTimelineDTGraphKitBridgeView {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDTGraphKitBridgeView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.BackgroundColor]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetBackgroundColor]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.CollapseTrackOrSelectParent]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.CurrentColorSpace]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.Delegate]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetDelegate]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointToFitAllData]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointToFitAllData]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointWhenZoomingOut]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointWhenZoomingOut]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.DisplayMinDurationPerPointWhenZoomingIn]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetDisplayMinDurationPerPointWhenZoomingIn]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.Duration]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetDuration]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.ExpandTrack]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.InteractiveAreaUserDataAtCursor]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.IsViewFirstResponder]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.MakeViewFirstResponder]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.Name]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetName]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.NanosecondOffset]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetNanosecondOffset]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.NanosecondOffsetLastVisibleNanosecondOffset]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.NanosecondsPerPoint]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetNanosecondsPerPoint]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.PlaneBorderIsResizable]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetPlaneBorderIsResizable]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.PlaneHandleWidth]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetPlaneHandleWidth]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.ReplaceTracks]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.RevealTrack]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.RulerHeightOverride]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetRulerHeightOverride]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.ScrollTop]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetScrollTop]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SelectTrack]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SelectedTimeRangeWithBeginTimeDuration]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SelectedTrack]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetCurrentInspectionTime]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetMarkers]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetMinimap]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetRuler]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetSelectedTimeRangeWithBeginTimeDuration]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.TopRunnerBackgroundColor]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetTopRunnerBackgroundColor]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.WantsBackgroundRuler]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetWantsBackgroundRuler]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.WantsDurationBoundaryBorders]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetWantsDurationBoundaryBorders]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.WantsOutsideDocumentScrim]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetWantsOutsideDocumentScrim]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.WantsStickyLabels]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetWantsStickyLabels]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.WantsTrackAndRunnerBorders]
//   - [GTTimelineGTTimelineDTGraphKitBridgeView.SetWantsTrackAndRunnerBorders]
type GTTimelineGTTimelineDTGraphKitBridgeView struct {
	appkit.NSView
}

// GTTimelineGTTimelineDTGraphKitBridgeViewFromID constructs a [GTTimelineGTTimelineDTGraphKitBridgeView] from an objc.ID.
func GTTimelineGTTimelineDTGraphKitBridgeViewFromID(id objc.ID) GTTimelineGTTimelineDTGraphKitBridgeView {
	return GTTimelineGTTimelineDTGraphKitBridgeView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GTTimelineGTTimelineDTGraphKitBridgeView implements IGTTimelineGTTimelineDTGraphKitBridgeView.
var _ IGTTimelineGTTimelineDTGraphKitBridgeView = GTTimelineGTTimelineDTGraphKitBridgeView{}

// An interface definition for the [GTTimelineGTTimelineDTGraphKitBridgeView] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.BackgroundColor]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetBackgroundColor]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.CollapseTrackOrSelectParent]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.CurrentColorSpace]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.Delegate]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetDelegate]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointToFitAllData]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointToFitAllData]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointWhenZoomingOut]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointWhenZoomingOut]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.DisplayMinDurationPerPointWhenZoomingIn]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetDisplayMinDurationPerPointWhenZoomingIn]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.Duration]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetDuration]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.ExpandTrack]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.InteractiveAreaUserDataAtCursor]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.IsViewFirstResponder]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.MakeViewFirstResponder]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.Name]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetName]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.NanosecondOffset]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetNanosecondOffset]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.NanosecondOffsetLastVisibleNanosecondOffset]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.NanosecondsPerPoint]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetNanosecondsPerPoint]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.PlaneBorderIsResizable]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetPlaneBorderIsResizable]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.PlaneHandleWidth]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetPlaneHandleWidth]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.ReplaceTracks]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.RevealTrack]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.RulerHeightOverride]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetRulerHeightOverride]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.ScrollTop]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetScrollTop]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SelectTrack]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SelectedTimeRangeWithBeginTimeDuration]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SelectedTrack]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetCurrentInspectionTime]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetMarkers]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetMinimap]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetRuler]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetSelectedTimeRangeWithBeginTimeDuration]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.TopRunnerBackgroundColor]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetTopRunnerBackgroundColor]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.WantsBackgroundRuler]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetWantsBackgroundRuler]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.WantsDurationBoundaryBorders]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetWantsDurationBoundaryBorders]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.WantsOutsideDocumentScrim]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetWantsOutsideDocumentScrim]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.WantsStickyLabels]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetWantsStickyLabels]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.WantsTrackAndRunnerBorders]
//   - [IGTTimelineGTTimelineDTGraphKitBridgeView.SetWantsTrackAndRunnerBorders]
type IGTTimelineGTTimelineDTGraphKitBridgeView interface {
	appkit.INSView

	// Topic: Methods

	BackgroundColor() appkit.NSColor
	SetBackgroundColor(value appkit.NSColor)
	CollapseTrackOrSelectParent(parent objectivec.IObject)
	CurrentColorSpace() coregraphics.CGColorSpaceRef
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	DisplayMaxDurationPerPointToFitAllData() bool
	SetDisplayMaxDurationPerPointToFitAllData(value bool)
	DisplayMaxDurationPerPointWhenZoomingOut() float64
	SetDisplayMaxDurationPerPointWhenZoomingOut(value float64)
	DisplayMinDurationPerPointWhenZoomingIn() float64
	SetDisplayMinDurationPerPointWhenZoomingIn(value float64)
	Duration() uint64
	SetDuration(value uint64)
	ExpandTrack(track objectivec.IObject)
	InteractiveAreaUserDataAtCursor() foundation.INSArray
	InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale(runner objectivec.IObject, time uint64, duration uint64, stale bool)
	IsViewFirstResponder() bool
	MakeViewFirstResponder()
	Name() string
	SetName(value string)
	NanosecondOffset() uint64
	SetNanosecondOffset(value uint64)
	NanosecondOffsetLastVisibleNanosecondOffset(offset *uint64, offset2 *uint64)
	NanosecondsPerPoint() uint64
	SetNanosecondsPerPoint(value uint64)
	PlaneBorderIsResizable() bool
	SetPlaneBorderIsResizable(value bool)
	PlaneHandleWidth() float64
	SetPlaneHandleWidth(value float64)
	ReplaceTracks(tracks objectivec.IObject)
	RevealTrack(track objectivec.IObject)
	RulerHeightOverride() foundation.NSNumber
	SetRulerHeightOverride(value foundation.NSNumber)
	ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool)
	ScrollTop() float64
	SetScrollTop(value float64)
	SelectTrack(track objectivec.IObject)
	SelectedTimeRangeWithBeginTimeDuration(time *uint64, duration *uint64)
	SelectedTrack() objectivec.IObject
	SetCurrentInspectionTime(time uint64)
	SetMarkers(markers objectivec.IObject)
	SetMinimap(minimap objectivec.IObject)
	SetRuler(ruler objectivec.IObject)
	SetSelectedTimeRangeWithBeginTimeDuration(time uint64, duration uint64)
	SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool)
	TopRunnerBackgroundColor() appkit.NSColor
	SetTopRunnerBackgroundColor(value appkit.NSColor)
	WantsBackgroundRuler() bool
	SetWantsBackgroundRuler(value bool)
	WantsDurationBoundaryBorders() bool
	SetWantsDurationBoundaryBorders(value bool)
	WantsOutsideDocumentScrim() bool
	SetWantsOutsideDocumentScrim(value bool)
	WantsStickyLabels() bool
	SetWantsStickyLabels(value bool)
	WantsTrackAndRunnerBorders() bool
	SetWantsTrackAndRunnerBorders(value bool)
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDTGraphKitBridgeView) Init() GTTimelineGTTimelineDTGraphKitBridgeView {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDTGraphKitBridgeView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDTGraphKitBridgeView) Autorelease() GTTimelineGTTimelineDTGraphKitBridgeView {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDTGraphKitBridgeView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDTGraphKitBridgeView creates a new GTTimelineGTTimelineDTGraphKitBridgeView instance.
func NewGTTimelineGTTimelineDTGraphKitBridgeView() GTTimelineGTTimelineDTGraphKitBridgeView {
	class := getGTTimelineGTTimelineDTGraphKitBridgeViewClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDTGraphKitBridgeView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineDTGraphKitBridgeViewWithCoder(coder objectivec.IObject) GTTimelineGTTimelineDTGraphKitBridgeView {
	instance := getGTTimelineGTTimelineDTGraphKitBridgeViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTimelineGTTimelineDTGraphKitBridgeViewFromID(rv)
}

func NewGTTimelineGTTimelineDTGraphKitBridgeViewWithFrame(frame corefoundation.CGRect) GTTimelineGTTimelineDTGraphKitBridgeView {
	instance := getGTTimelineGTTimelineDTGraphKitBridgeViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GTTimelineGTTimelineDTGraphKitBridgeViewFromID(rv)
}

func (g GTTimelineGTTimelineDTGraphKitBridgeView) CollapseTrackOrSelectParent(parent objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("collapseTrackOrSelectParent:"), parent)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) ExpandTrack(track objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("expandTrack:"), track)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale(runner objectivec.IObject, time uint64, duration uint64, stale bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("invalidateMatchingSingleRunner:beginTime:duration:allowStale:"), runner, time, duration, stale)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) IsViewFirstResponder() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isViewFirstResponder"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) MakeViewFirstResponder() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("makeViewFirstResponder"))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) NanosecondOffsetLastVisibleNanosecondOffset(offset *uint64, offset2 *uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("nanosecondOffset:lastVisibleNanosecondOffset:"), unsafe.Pointer(offset), unsafe.Pointer(offset2))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) ReplaceTracks(tracks objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("replaceTracks:"), tracks)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) RevealTrack(track objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("revealTrack:"), track)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("scrollIntoViewWithBeginTime:duration:preferredSidePadding:wantsAnimated:"), time, duration, padding, animated)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SelectTrack(track objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("selectTrack:"), track)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SelectedTimeRangeWithBeginTimeDuration(time *uint64, duration *uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("selectedTimeRangeWithBeginTime:duration:"), unsafe.Pointer(time), unsafe.Pointer(duration))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SelectedTrack() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selectedTrack"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetCurrentInspectionTime(time uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCurrentInspectionTime:"), time)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetMarkers(markers objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMarkers:"), markers)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetMinimap(minimap objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMinimap:"), minimap)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetRuler(ruler objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRuler:"), ruler)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetSelectedTimeRangeWithBeginTimeDuration(time uint64, duration uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSelectedTimeRangeWithBeginTime:duration:"), time, duration)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setVisibleTimeRangeWithBeginTime:duration:preferredSidePadding:wantsAnimated:"), time, duration, padding, animated)
}

func (_GTTimelineGTTimelineDTGraphKitBridgeViewClass GTTimelineGTTimelineDTGraphKitBridgeViewClass) SynchronizeTimelineViews(views objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_GTTimelineGTTimelineDTGraphKitBridgeViewClass.class), objc.Sel("synchronizeTimelineViews:"), views)
}

func (g GTTimelineGTTimelineDTGraphKitBridgeView) BackgroundColor() appkit.NSColor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("backgroundColor"))
	return appkit.NSColorFromID(objc.ID(rv))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetBackgroundColor(value appkit.NSColor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBackgroundColor:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) CurrentColorSpace() coregraphics.CGColorSpaceRef {
	rv := objc.SendIfResponds[coregraphics.CGColorSpaceRef](g.ID, objc.Sel("currentColorSpace"))
	return coregraphics.CGColorSpaceRef(rv)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("delegate"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegate:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) DisplayMaxDurationPerPointToFitAllData() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("displayMaxDurationPerPointToFitAllData"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetDisplayMaxDurationPerPointToFitAllData(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisplayMaxDurationPerPointToFitAllData:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) DisplayMaxDurationPerPointWhenZoomingOut() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("displayMaxDurationPerPointWhenZoomingOut"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetDisplayMaxDurationPerPointWhenZoomingOut(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisplayMaxDurationPerPointWhenZoomingOut:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) DisplayMinDurationPerPointWhenZoomingIn() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("displayMinDurationPerPointWhenZoomingIn"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetDisplayMinDurationPerPointWhenZoomingIn(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisplayMinDurationPerPointWhenZoomingIn:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) Duration() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("duration"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetDuration(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDuration:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) InteractiveAreaUserDataAtCursor() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("interactiveAreaUserDataAtCursor"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) NanosecondOffset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("nanosecondOffset"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetNanosecondOffset(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNanosecondOffset:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) NanosecondsPerPoint() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("nanosecondsPerPoint"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetNanosecondsPerPoint(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNanosecondsPerPoint:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) PlaneBorderIsResizable() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("planeBorderIsResizable"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetPlaneBorderIsResizable(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlaneBorderIsResizable:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) PlaneHandleWidth() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("planeHandleWidth"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetPlaneHandleWidth(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlaneHandleWidth:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) RulerHeightOverride() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("rulerHeightOverride"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetRulerHeightOverride(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRulerHeightOverride:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) ScrollTop() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("scrollTop"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetScrollTop(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setScrollTop:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) TopRunnerBackgroundColor() appkit.NSColor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("topRunnerBackgroundColor"))
	return appkit.NSColorFromID(objc.ID(rv))
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetTopRunnerBackgroundColor(value appkit.NSColor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTopRunnerBackgroundColor:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) WantsBackgroundRuler() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsBackgroundRuler"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetWantsBackgroundRuler(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsBackgroundRuler:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) WantsDurationBoundaryBorders() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsDurationBoundaryBorders"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetWantsDurationBoundaryBorders(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsDurationBoundaryBorders:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) WantsOutsideDocumentScrim() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsOutsideDocumentScrim"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetWantsOutsideDocumentScrim(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsOutsideDocumentScrim:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) WantsStickyLabels() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsStickyLabels"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetWantsStickyLabels(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsStickyLabels:"), value)
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) WantsTrackAndRunnerBorders() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsTrackAndRunnerBorders"))
	return rv
}
func (g GTTimelineGTTimelineDTGraphKitBridgeView) SetWantsTrackAndRunnerBorders(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsTrackAndRunnerBorders:"), value)
}
