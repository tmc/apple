// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDTGraphKitBridgeView] class.
var (
	_GTTimelineDTGraphKitBridgeViewClass     GTTimelineDTGraphKitBridgeViewClass
	_GTTimelineDTGraphKitBridgeViewClassOnce sync.Once
)

func getGTTimelineDTGraphKitBridgeViewClass() GTTimelineDTGraphKitBridgeViewClass {
	_GTTimelineDTGraphKitBridgeViewClassOnce.Do(func() {
		_GTTimelineDTGraphKitBridgeViewClass = GTTimelineDTGraphKitBridgeViewClass{class: objc.GetClass("_TtC10GTTimeline30GTTimelineDTGraphKitBridgeView")}
	})
	return _GTTimelineDTGraphKitBridgeViewClass
}

// GetGTTimelineDTGraphKitBridgeViewClass returns the class object for _TtC10GTTimeline30GTTimelineDTGraphKitBridgeView.
func GetGTTimelineDTGraphKitBridgeViewClass() GTTimelineDTGraphKitBridgeViewClass {
	return getGTTimelineDTGraphKitBridgeViewClass()
}

type GTTimelineDTGraphKitBridgeViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDTGraphKitBridgeViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDTGraphKitBridgeViewClass) Alloc() GTTimelineDTGraphKitBridgeView {
	rv := objc.SendIfResponds[GTTimelineDTGraphKitBridgeView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineDTGraphKitBridgeView.MakeViewFirstResponder]
//   - [GTTimelineDTGraphKitBridgeView.IsViewFirstResponder]
//   - [GTTimelineDTGraphKitBridgeView.SetMinimap]
//   - [GTTimelineDTGraphKitBridgeView.SetRuler]
//   - [GTTimelineDTGraphKitBridgeView.ReplaceTracks]
//   - [GTTimelineDTGraphKitBridgeView.ExpandTrack]
//   - [GTTimelineDTGraphKitBridgeView.CollapseTrackOrSelectParent]
//   - [GTTimelineDTGraphKitBridgeView.SelectedTrack]
//   - [GTTimelineDTGraphKitBridgeView.SelectTrack]
//   - [GTTimelineDTGraphKitBridgeView.SelectedTimeRangeWithBeginTimeDuration]
//   - [GTTimelineDTGraphKitBridgeView.SetSelectedTimeRangeWithBeginTimeDuration]
//   - [GTTimelineDTGraphKitBridgeView.SetCurrentInspectionTime]
//   - [GTTimelineDTGraphKitBridgeView.SetMarkers]
//   - [GTTimelineDTGraphKitBridgeView.ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [GTTimelineDTGraphKitBridgeView.SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [GTTimelineDTGraphKitBridgeView.NanosecondOffsetLastVisibleNanosecondOffset]
//   - [GTTimelineDTGraphKitBridgeView.RevealTrack]
//   - [GTTimelineDTGraphKitBridgeView.InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale]
//   - [GTTimelineDTGraphKitBridgeView.Delegate]
//   - [GTTimelineDTGraphKitBridgeView.SetDelegate]
//   - [GTTimelineDTGraphKitBridgeView.CurrentColorSpace]
//   - [GTTimelineDTGraphKitBridgeView.RulerHeightOverride]
//   - [GTTimelineDTGraphKitBridgeView.SetRulerHeightOverride]
//   - [GTTimelineDTGraphKitBridgeView.Name]
//   - [GTTimelineDTGraphKitBridgeView.SetName]
//   - [GTTimelineDTGraphKitBridgeView.PlaneBorderIsResizable]
//   - [GTTimelineDTGraphKitBridgeView.SetPlaneBorderIsResizable]
//   - [GTTimelineDTGraphKitBridgeView.WantsStickyLabels]
//   - [GTTimelineDTGraphKitBridgeView.SetWantsStickyLabels]
//   - [GTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointToFitAllData]
//   - [GTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointToFitAllData]
//   - [GTTimelineDTGraphKitBridgeView.WantsBackgroundRuler]
//   - [GTTimelineDTGraphKitBridgeView.SetWantsBackgroundRuler]
//   - [GTTimelineDTGraphKitBridgeView.DisplayMinDurationPerPointWhenZoomingIn]
//   - [GTTimelineDTGraphKitBridgeView.SetDisplayMinDurationPerPointWhenZoomingIn]
//   - [GTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointWhenZoomingOut]
//   - [GTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointWhenZoomingOut]
//   - [GTTimelineDTGraphKitBridgeView.WantsOutsideDocumentScrim]
//   - [GTTimelineDTGraphKitBridgeView.SetWantsOutsideDocumentScrim]
//   - [GTTimelineDTGraphKitBridgeView.WantsTrackAndRunnerBorders]
//   - [GTTimelineDTGraphKitBridgeView.SetWantsTrackAndRunnerBorders]
//   - [GTTimelineDTGraphKitBridgeView.WantsDurationBoundaryBorders]
//   - [GTTimelineDTGraphKitBridgeView.SetWantsDurationBoundaryBorders]
//   - [GTTimelineDTGraphKitBridgeView.BackgroundColor]
//   - [GTTimelineDTGraphKitBridgeView.SetBackgroundColor]
//   - [GTTimelineDTGraphKitBridgeView.TopRunnerBackgroundColor]
//   - [GTTimelineDTGraphKitBridgeView.SetTopRunnerBackgroundColor]
//   - [GTTimelineDTGraphKitBridgeView.Duration]
//   - [GTTimelineDTGraphKitBridgeView.SetDuration]
//   - [GTTimelineDTGraphKitBridgeView.NanosecondOffset]
//   - [GTTimelineDTGraphKitBridgeView.SetNanosecondOffset]
//   - [GTTimelineDTGraphKitBridgeView.NanosecondsPerPoint]
//   - [GTTimelineDTGraphKitBridgeView.SetNanosecondsPerPoint]
//   - [GTTimelineDTGraphKitBridgeView.ScrollTop]
//   - [GTTimelineDTGraphKitBridgeView.SetScrollTop]
//   - [GTTimelineDTGraphKitBridgeView.PlaneHandleWidth]
//   - [GTTimelineDTGraphKitBridgeView.SetPlaneHandleWidth]
//   - [GTTimelineDTGraphKitBridgeView.InteractiveAreaUserDataAtCursor]
type GTTimelineDTGraphKitBridgeView struct {
	appkit.NSView
}

// GTTimelineDTGraphKitBridgeViewFromID constructs a [GTTimelineDTGraphKitBridgeView] from an objc.ID.
func GTTimelineDTGraphKitBridgeViewFromID(id objc.ID) GTTimelineDTGraphKitBridgeView {
	return GTTimelineDTGraphKitBridgeView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GTTimelineDTGraphKitBridgeView implements IGTTimelineDTGraphKitBridgeView.
var _ IGTTimelineDTGraphKitBridgeView = GTTimelineDTGraphKitBridgeView{}

// An interface definition for the [GTTimelineDTGraphKitBridgeView] class.
//
// # Methods
//
//   - [IGTTimelineDTGraphKitBridgeView.MakeViewFirstResponder]
//   - [IGTTimelineDTGraphKitBridgeView.IsViewFirstResponder]
//   - [IGTTimelineDTGraphKitBridgeView.SetMinimap]
//   - [IGTTimelineDTGraphKitBridgeView.SetRuler]
//   - [IGTTimelineDTGraphKitBridgeView.ReplaceTracks]
//   - [IGTTimelineDTGraphKitBridgeView.ExpandTrack]
//   - [IGTTimelineDTGraphKitBridgeView.CollapseTrackOrSelectParent]
//   - [IGTTimelineDTGraphKitBridgeView.SelectedTrack]
//   - [IGTTimelineDTGraphKitBridgeView.SelectTrack]
//   - [IGTTimelineDTGraphKitBridgeView.SelectedTimeRangeWithBeginTimeDuration]
//   - [IGTTimelineDTGraphKitBridgeView.SetSelectedTimeRangeWithBeginTimeDuration]
//   - [IGTTimelineDTGraphKitBridgeView.SetCurrentInspectionTime]
//   - [IGTTimelineDTGraphKitBridgeView.SetMarkers]
//   - [IGTTimelineDTGraphKitBridgeView.ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [IGTTimelineDTGraphKitBridgeView.SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated]
//   - [IGTTimelineDTGraphKitBridgeView.NanosecondOffsetLastVisibleNanosecondOffset]
//   - [IGTTimelineDTGraphKitBridgeView.RevealTrack]
//   - [IGTTimelineDTGraphKitBridgeView.InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale]
//   - [IGTTimelineDTGraphKitBridgeView.Delegate]
//   - [IGTTimelineDTGraphKitBridgeView.SetDelegate]
//   - [IGTTimelineDTGraphKitBridgeView.CurrentColorSpace]
//   - [IGTTimelineDTGraphKitBridgeView.RulerHeightOverride]
//   - [IGTTimelineDTGraphKitBridgeView.SetRulerHeightOverride]
//   - [IGTTimelineDTGraphKitBridgeView.Name]
//   - [IGTTimelineDTGraphKitBridgeView.SetName]
//   - [IGTTimelineDTGraphKitBridgeView.PlaneBorderIsResizable]
//   - [IGTTimelineDTGraphKitBridgeView.SetPlaneBorderIsResizable]
//   - [IGTTimelineDTGraphKitBridgeView.WantsStickyLabels]
//   - [IGTTimelineDTGraphKitBridgeView.SetWantsStickyLabels]
//   - [IGTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointToFitAllData]
//   - [IGTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointToFitAllData]
//   - [IGTTimelineDTGraphKitBridgeView.WantsBackgroundRuler]
//   - [IGTTimelineDTGraphKitBridgeView.SetWantsBackgroundRuler]
//   - [IGTTimelineDTGraphKitBridgeView.DisplayMinDurationPerPointWhenZoomingIn]
//   - [IGTTimelineDTGraphKitBridgeView.SetDisplayMinDurationPerPointWhenZoomingIn]
//   - [IGTTimelineDTGraphKitBridgeView.DisplayMaxDurationPerPointWhenZoomingOut]
//   - [IGTTimelineDTGraphKitBridgeView.SetDisplayMaxDurationPerPointWhenZoomingOut]
//   - [IGTTimelineDTGraphKitBridgeView.WantsOutsideDocumentScrim]
//   - [IGTTimelineDTGraphKitBridgeView.SetWantsOutsideDocumentScrim]
//   - [IGTTimelineDTGraphKitBridgeView.WantsTrackAndRunnerBorders]
//   - [IGTTimelineDTGraphKitBridgeView.SetWantsTrackAndRunnerBorders]
//   - [IGTTimelineDTGraphKitBridgeView.WantsDurationBoundaryBorders]
//   - [IGTTimelineDTGraphKitBridgeView.SetWantsDurationBoundaryBorders]
//   - [IGTTimelineDTGraphKitBridgeView.BackgroundColor]
//   - [IGTTimelineDTGraphKitBridgeView.SetBackgroundColor]
//   - [IGTTimelineDTGraphKitBridgeView.TopRunnerBackgroundColor]
//   - [IGTTimelineDTGraphKitBridgeView.SetTopRunnerBackgroundColor]
//   - [IGTTimelineDTGraphKitBridgeView.Duration]
//   - [IGTTimelineDTGraphKitBridgeView.SetDuration]
//   - [IGTTimelineDTGraphKitBridgeView.NanosecondOffset]
//   - [IGTTimelineDTGraphKitBridgeView.SetNanosecondOffset]
//   - [IGTTimelineDTGraphKitBridgeView.NanosecondsPerPoint]
//   - [IGTTimelineDTGraphKitBridgeView.SetNanosecondsPerPoint]
//   - [IGTTimelineDTGraphKitBridgeView.ScrollTop]
//   - [IGTTimelineDTGraphKitBridgeView.SetScrollTop]
//   - [IGTTimelineDTGraphKitBridgeView.PlaneHandleWidth]
//   - [IGTTimelineDTGraphKitBridgeView.SetPlaneHandleWidth]
//   - [IGTTimelineDTGraphKitBridgeView.InteractiveAreaUserDataAtCursor]
type IGTTimelineDTGraphKitBridgeView interface {
	appkit.INSView

	// Topic: Methods

	MakeViewFirstResponder()
	IsViewFirstResponder() bool
	SetMinimap(minimap objectivec.IObject)
	SetRuler(ruler objectivec.IObject)
	ReplaceTracks(tracks objectivec.IObject)
	ExpandTrack(track objectivec.IObject)
	CollapseTrackOrSelectParent(parent objectivec.IObject)
	SelectedTrack() objectivec.IObject
	SelectTrack(track objectivec.IObject)
	SelectedTimeRangeWithBeginTimeDuration(time *uint64, duration *uint64)
	SetSelectedTimeRangeWithBeginTimeDuration(time uint64, duration uint64)
	SetCurrentInspectionTime(time uint64)
	SetMarkers(markers objectivec.IObject)
	ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool)
	SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool)
	NanosecondOffsetLastVisibleNanosecondOffset(offset *uint64, offset2 *uint64)
	RevealTrack(track objectivec.IObject)
	InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale(runner objectivec.IObject, time uint64, duration uint64, stale bool)
	Delegate() unsafe.Pointer
	SetDelegate(value unsafe.Pointer)
	CurrentColorSpace() *coregraphics.CGColorSpaceRef
	RulerHeightOverride() foundation.NSNumber
	SetRulerHeightOverride(value foundation.NSNumber)
	Name() string
	SetName(value string)
	PlaneBorderIsResizable() bool
	SetPlaneBorderIsResizable(value bool)
	WantsStickyLabels() bool
	SetWantsStickyLabels(value bool)
	DisplayMaxDurationPerPointToFitAllData() bool
	SetDisplayMaxDurationPerPointToFitAllData(value bool)
	WantsBackgroundRuler() bool
	SetWantsBackgroundRuler(value bool)
	DisplayMinDurationPerPointWhenZoomingIn() float64
	SetDisplayMinDurationPerPointWhenZoomingIn(value float64)
	DisplayMaxDurationPerPointWhenZoomingOut() float64
	SetDisplayMaxDurationPerPointWhenZoomingOut(value float64)
	WantsOutsideDocumentScrim() bool
	SetWantsOutsideDocumentScrim(value bool)
	WantsTrackAndRunnerBorders() bool
	SetWantsTrackAndRunnerBorders(value bool)
	WantsDurationBoundaryBorders() bool
	SetWantsDurationBoundaryBorders(value bool)
	BackgroundColor() appkit.NSColor
	SetBackgroundColor(value appkit.NSColor)
	TopRunnerBackgroundColor() appkit.NSColor
	SetTopRunnerBackgroundColor(value appkit.NSColor)
	Duration() uint64
	SetDuration(value uint64)
	NanosecondOffset() uint64
	SetNanosecondOffset(value uint64)
	NanosecondsPerPoint() uint64
	SetNanosecondsPerPoint(value uint64)
	ScrollTop() float64
	SetScrollTop(value float64)
	PlaneHandleWidth() float64
	SetPlaneHandleWidth(value float64)
	InteractiveAreaUserDataAtCursor() foundation.INSArray
}

// Init initializes the instance.
func (g GTTimelineDTGraphKitBridgeView) Init() GTTimelineDTGraphKitBridgeView {
	rv := objc.SendIfResponds[GTTimelineDTGraphKitBridgeView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDTGraphKitBridgeView) Autorelease() GTTimelineDTGraphKitBridgeView {
	rv := objc.SendIfResponds[GTTimelineDTGraphKitBridgeView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDTGraphKitBridgeView creates a new GTTimelineDTGraphKitBridgeView instance.
func NewGTTimelineDTGraphKitBridgeView() GTTimelineDTGraphKitBridgeView {
	class := getGTTimelineDTGraphKitBridgeViewClass()
	rv := objc.SendIfResponds[GTTimelineDTGraphKitBridgeView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline30GTTimelineDTGraphKitBridgeViewWithCoder(coder objectivec.IObject) GTTimelineDTGraphKitBridgeView {
	instance := getGTTimelineDTGraphKitBridgeViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTimelineDTGraphKitBridgeViewFromID(rv)
}

func NewTtC10GTTimeline30GTTimelineDTGraphKitBridgeViewWithFrame(frame unsafe.Pointer) GTTimelineDTGraphKitBridgeView {
	instance := getGTTimelineDTGraphKitBridgeViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GTTimelineDTGraphKitBridgeViewFromID(rv)
}

func (g GTTimelineDTGraphKitBridgeView) MakeViewFirstResponder() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("makeViewFirstResponder"))
}
func (g GTTimelineDTGraphKitBridgeView) IsViewFirstResponder() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("isViewFirstResponder"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetMinimap(minimap objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setMinimap:"), minimap)
}
func (g GTTimelineDTGraphKitBridgeView) SetRuler(ruler objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setRuler:"), ruler)
}
func (g GTTimelineDTGraphKitBridgeView) ReplaceTracks(tracks objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("replaceTracks:"), tracks)
}
func (g GTTimelineDTGraphKitBridgeView) ExpandTrack(track objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("expandTrack:"), track)
}
func (g GTTimelineDTGraphKitBridgeView) CollapseTrackOrSelectParent(parent objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("collapseTrackOrSelectParent:"), parent)
}
func (g GTTimelineDTGraphKitBridgeView) SelectedTrack() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selectedTrack"))
	return objectivec.Object{ID: rv}
}
func (g GTTimelineDTGraphKitBridgeView) SelectTrack(track objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selectTrack:"), track)
}
func (g GTTimelineDTGraphKitBridgeView) SelectedTimeRangeWithBeginTimeDuration(time *uint64, duration *uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("selectedTimeRangeWithBeginTime:duration:"), unsafe.Pointer(time), unsafe.Pointer(duration))
}
func (g GTTimelineDTGraphKitBridgeView) SetSelectedTimeRangeWithBeginTimeDuration(time uint64, duration uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setSelectedTimeRangeWithBeginTime:duration:"), time, duration)
}
func (g GTTimelineDTGraphKitBridgeView) SetCurrentInspectionTime(time uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setCurrentInspectionTime:"), time)
}
func (g GTTimelineDTGraphKitBridgeView) SetMarkers(markers objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setMarkers:"), markers)
}
func (g GTTimelineDTGraphKitBridgeView) ScrollIntoViewWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("scrollIntoViewWithBeginTime:duration:preferredSidePadding:wantsAnimated:"), time, duration, padding, animated)
}
func (g GTTimelineDTGraphKitBridgeView) SetVisibleTimeRangeWithBeginTimeDurationPreferredSidePaddingWantsAnimated(time uint64, duration uint64, padding int64, animated bool) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setVisibleTimeRangeWithBeginTime:duration:preferredSidePadding:wantsAnimated:"), time, duration, padding, animated)
}
func (g GTTimelineDTGraphKitBridgeView) NanosecondOffsetLastVisibleNanosecondOffset(offset *uint64, offset2 *uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("nanosecondOffset:lastVisibleNanosecondOffset:"), unsafe.Pointer(offset), unsafe.Pointer(offset2))
}
func (g GTTimelineDTGraphKitBridgeView) RevealTrack(track objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("revealTrack:"), track)
}
func (g GTTimelineDTGraphKitBridgeView) InvalidateMatchingSingleRunnerBeginTimeDurationAllowStale(runner objectivec.IObject, time uint64, duration uint64, stale bool) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("invalidateMatchingSingleRunner:beginTime:duration:allowStale:"), runner, time, duration, stale)
}

func (_GTTimelineDTGraphKitBridgeViewClass GTTimelineDTGraphKitBridgeViewClass) SynchronizeTimelineViews(views objectivec.IObject) {
	objc.SendIfResponds[objc.ID](objc.ID(_GTTimelineDTGraphKitBridgeViewClass.class), objc.Sel("synchronizeTimelineViews:"), views)
}

func (g GTTimelineDTGraphKitBridgeView) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("delegate"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetDelegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDelegate:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) CurrentColorSpace() *coregraphics.CGColorSpaceRef {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("currentColorSpace"))
	return (*coregraphics.CGColorSpaceRef)(rv)
}
func (g GTTimelineDTGraphKitBridgeView) RulerHeightOverride() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("rulerHeightOverride"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (g GTTimelineDTGraphKitBridgeView) SetRulerHeightOverride(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRulerHeightOverride:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) Name() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTimelineDTGraphKitBridgeView) SetName(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setName:"), objc.String(value))
}
func (g GTTimelineDTGraphKitBridgeView) PlaneBorderIsResizable() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("planeBorderIsResizable"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetPlaneBorderIsResizable(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlaneBorderIsResizable:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) WantsStickyLabels() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsStickyLabels"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetWantsStickyLabels(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsStickyLabels:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) DisplayMaxDurationPerPointToFitAllData() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("displayMaxDurationPerPointToFitAllData"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetDisplayMaxDurationPerPointToFitAllData(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisplayMaxDurationPerPointToFitAllData:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) WantsBackgroundRuler() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsBackgroundRuler"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetWantsBackgroundRuler(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsBackgroundRuler:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) DisplayMinDurationPerPointWhenZoomingIn() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("displayMinDurationPerPointWhenZoomingIn"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetDisplayMinDurationPerPointWhenZoomingIn(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisplayMinDurationPerPointWhenZoomingIn:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) DisplayMaxDurationPerPointWhenZoomingOut() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("displayMaxDurationPerPointWhenZoomingOut"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetDisplayMaxDurationPerPointWhenZoomingOut(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDisplayMaxDurationPerPointWhenZoomingOut:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) WantsOutsideDocumentScrim() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsOutsideDocumentScrim"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetWantsOutsideDocumentScrim(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsOutsideDocumentScrim:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) WantsTrackAndRunnerBorders() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsTrackAndRunnerBorders"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetWantsTrackAndRunnerBorders(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsTrackAndRunnerBorders:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) WantsDurationBoundaryBorders() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsDurationBoundaryBorders"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetWantsDurationBoundaryBorders(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setWantsDurationBoundaryBorders:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) BackgroundColor() appkit.NSColor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("backgroundColor"))
	return appkit.NSColorFromID(objc.ID(rv))
}
func (g GTTimelineDTGraphKitBridgeView) SetBackgroundColor(value appkit.NSColor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setBackgroundColor:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) TopRunnerBackgroundColor() appkit.NSColor {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("topRunnerBackgroundColor"))
	return appkit.NSColorFromID(objc.ID(rv))
}
func (g GTTimelineDTGraphKitBridgeView) SetTopRunnerBackgroundColor(value appkit.NSColor) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTopRunnerBackgroundColor:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) Duration() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("duration"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetDuration(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setDuration:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) NanosecondOffset() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("nanosecondOffset"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetNanosecondOffset(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNanosecondOffset:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) NanosecondsPerPoint() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("nanosecondsPerPoint"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetNanosecondsPerPoint(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setNanosecondsPerPoint:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) ScrollTop() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("scrollTop"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetScrollTop(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setScrollTop:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) PlaneHandleWidth() float64 {
	rv := objc.SendIfResponds[float64](g.ID, objc.Sel("planeHandleWidth"))
	return rv
}
func (g GTTimelineDTGraphKitBridgeView) SetPlaneHandleWidth(value float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPlaneHandleWidth:"), value)
}
func (g GTTimelineDTGraphKitBridgeView) InteractiveAreaUserDataAtCursor() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("interactiveAreaUserDataAtCursor"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
