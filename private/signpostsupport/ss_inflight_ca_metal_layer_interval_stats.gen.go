// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSInflightCAMetalLayerIntervalStats] class.
var (
	_SSInflightCAMetalLayerIntervalStatsClass     SSInflightCAMetalLayerIntervalStatsClass
	_SSInflightCAMetalLayerIntervalStatsClassOnce sync.Once
)

func getSSInflightCAMetalLayerIntervalStatsClass() SSInflightCAMetalLayerIntervalStatsClass {
	_SSInflightCAMetalLayerIntervalStatsClassOnce.Do(func() {
		_SSInflightCAMetalLayerIntervalStatsClass = SSInflightCAMetalLayerIntervalStatsClass{class: objc.GetClass("SSInflightCAMetalLayerIntervalStats")}
	})
	return _SSInflightCAMetalLayerIntervalStatsClass
}

// GetSSInflightCAMetalLayerIntervalStatsClass returns the class object for SSInflightCAMetalLayerIntervalStats.
func GetSSInflightCAMetalLayerIntervalStatsClass() SSInflightCAMetalLayerIntervalStatsClass {
	return getSSInflightCAMetalLayerIntervalStatsClass()
}

type SSInflightCAMetalLayerIntervalStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSInflightCAMetalLayerIntervalStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSInflightCAMetalLayerIntervalStatsClass) Alloc() SSInflightCAMetalLayerIntervalStats {
	rv := objc.SendIfResponds[SSInflightCAMetalLayerIntervalStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSInflightCAMetalLayerIntervalStats._checkCollisionExistingLabel]
//   - [SSInflightCAMetalLayerIntervalStats._checkSkippedFramesAggregation]
//   - [SSInflightCAMetalLayerIntervalStats._checkAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors]
//   - [SSInflightCAMetalLayerIntervalStats._checkFrameStatsAggregationExistingLabelAccumulatedErrors]
//   - [SSInflightCAMetalLayerIntervalStats._checkLatenessAggregationExistingGroupNameLabel]
//   - [SSInflightCAMetalLayerIntervalStats._checkPresentedFramesAggregation]
//   - [SSInflightCAMetalLayerIntervalStats._ingestLateClientPresentAggregation]
//   - [SSInflightCAMetalLayerIntervalStats._ingestLatePresentOnGlassAggregation]
//   - [SSInflightCAMetalLayerIntervalStats._ingestPresentedFramesAggregation]
//   - [SSInflightCAMetalLayerIntervalStats._ingestSkippedFramesAggregation]
//   - [SSInflightCAMetalLayerIntervalStats._missingGroupErrorLabel]
//   - [SSInflightCAMetalLayerIntervalStats._missingGroupMeasuredValueErrorGroupNameLabel]
//   - [SSInflightCAMetalLayerIntervalStats.IngestAggregationIsFinalizedOut]
//   - [SSInflightCAMetalLayerIntervalStats.InitWithAggregationParentSessionTimebaseRatioErrorOut]
//   - [SSInflightCAMetalLayerIntervalStats.ParentSession]
//   - [SSInflightCAMetalLayerIntervalStats.IntervalBeginMCT]
//   - [SSInflightCAMetalLayerIntervalStats.IntervalEndMCT]
//   - [SSInflightCAMetalLayerIntervalStats.TimebaseRatio]
//   - [SSInflightCAMetalLayerIntervalStats.IntervalBeginDate]
//   - [SSInflightCAMetalLayerIntervalStats.IntervalEndDate]
//   - [SSInflightCAMetalLayerIntervalStats.PresentedFrameStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.SetPresentedFrameStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.SkippedFrameStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.SetSkippedFrameStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.LateClientPresentStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.SetLateClientPresentStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.LatePresentOnGlassStatsAggregation]
//   - [SSInflightCAMetalLayerIntervalStats.SetLatePresentOnGlassStatsAggregation]
type SSInflightCAMetalLayerIntervalStats struct {
	objectivec.Object
}

// SSInflightCAMetalLayerIntervalStatsFromID constructs a [SSInflightCAMetalLayerIntervalStats] from an objc.ID.
func SSInflightCAMetalLayerIntervalStatsFromID(id objc.ID) SSInflightCAMetalLayerIntervalStats {
	return SSInflightCAMetalLayerIntervalStats{objectivec.Object{ID: id}}
}

// Ensure SSInflightCAMetalLayerIntervalStats implements ISSInflightCAMetalLayerIntervalStats.
var _ ISSInflightCAMetalLayerIntervalStats = SSInflightCAMetalLayerIntervalStats{}

// An interface definition for the [SSInflightCAMetalLayerIntervalStats] class.
//
// # Methods
//
//   - [ISSInflightCAMetalLayerIntervalStats._checkCollisionExistingLabel]
//   - [ISSInflightCAMetalLayerIntervalStats._checkSkippedFramesAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats._checkAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors]
//   - [ISSInflightCAMetalLayerIntervalStats._checkFrameStatsAggregationExistingLabelAccumulatedErrors]
//   - [ISSInflightCAMetalLayerIntervalStats._checkLatenessAggregationExistingGroupNameLabel]
//   - [ISSInflightCAMetalLayerIntervalStats._checkPresentedFramesAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats._ingestLateClientPresentAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats._ingestLatePresentOnGlassAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats._ingestPresentedFramesAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats._ingestSkippedFramesAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats._missingGroupErrorLabel]
//   - [ISSInflightCAMetalLayerIntervalStats._missingGroupMeasuredValueErrorGroupNameLabel]
//   - [ISSInflightCAMetalLayerIntervalStats.IngestAggregationIsFinalizedOut]
//   - [ISSInflightCAMetalLayerIntervalStats.InitWithAggregationParentSessionTimebaseRatioErrorOut]
//   - [ISSInflightCAMetalLayerIntervalStats.ParentSession]
//   - [ISSInflightCAMetalLayerIntervalStats.IntervalBeginMCT]
//   - [ISSInflightCAMetalLayerIntervalStats.IntervalEndMCT]
//   - [ISSInflightCAMetalLayerIntervalStats.TimebaseRatio]
//   - [ISSInflightCAMetalLayerIntervalStats.IntervalBeginDate]
//   - [ISSInflightCAMetalLayerIntervalStats.IntervalEndDate]
//   - [ISSInflightCAMetalLayerIntervalStats.PresentedFrameStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.SetPresentedFrameStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.SkippedFrameStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.SetSkippedFrameStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.LateClientPresentStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.SetLateClientPresentStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.LatePresentOnGlassStatsAggregation]
//   - [ISSInflightCAMetalLayerIntervalStats.SetLatePresentOnGlassStatsAggregation]
type ISSInflightCAMetalLayerIntervalStats interface {
	objectivec.IObject

	// Topic: Methods

	_checkCollisionExistingLabel(collision objectivec.IObject, existing objectivec.IObject, label objectivec.IObject) objectivec.IObject
	_checkSkippedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject
	_checkAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors(aggregation objectivec.IObject, name objectivec.IObject, values objectivec.IObject, label objectivec.IObject, errors objectivec.IObject)
	_checkFrameStatsAggregationExistingLabelAccumulatedErrors(aggregation objectivec.IObject, existing objectivec.IObject, label objectivec.IObject, errors objectivec.IObject)
	_checkLatenessAggregationExistingGroupNameLabel(aggregation objectivec.IObject, existing objectivec.IObject, name objectivec.IObject, label objectivec.IObject) objectivec.IObject
	_checkPresentedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject
	_ingestLateClientPresentAggregation(aggregation objectivec.IObject) objectivec.IObject
	_ingestLatePresentOnGlassAggregation(aggregation objectivec.IObject) objectivec.IObject
	_ingestPresentedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject
	_ingestSkippedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject
	_missingGroupErrorLabel(error_ objectivec.IObject, label objectivec.IObject) objectivec.IObject
	_missingGroupMeasuredValueErrorGroupNameLabel(error_ objectivec.IObject, name objectivec.IObject, label objectivec.IObject) objectivec.IObject
	IngestAggregationIsFinalizedOut(aggregation objectivec.IObject, out *bool) objectivec.IObject
	InitWithAggregationParentSessionTimebaseRatioErrorOut(aggregation objectivec.IObject, session objectivec.IObject, ratio float64, out []objectivec.IObject) SSInflightCAMetalLayerIntervalStats
	ParentSession() ISSCAMetalLayerSession
	IntervalBeginMCT() uint64
	IntervalEndMCT() uint64
	TimebaseRatio() float64
	IntervalBeginDate() foundation.NSDate
	IntervalEndDate() foundation.NSDate
	PresentedFrameStatsAggregation() ISignpostAggregation
	SetPresentedFrameStatsAggregation(value ISignpostAggregation)
	SkippedFrameStatsAggregation() ISignpostAggregation
	SetSkippedFrameStatsAggregation(value ISignpostAggregation)
	LateClientPresentStatsAggregation() ISignpostAggregation
	SetLateClientPresentStatsAggregation(value ISignpostAggregation)
	LatePresentOnGlassStatsAggregation() ISignpostAggregation
	SetLatePresentOnGlassStatsAggregation(value ISignpostAggregation)
}

// Init initializes the instance.
func (s SSInflightCAMetalLayerIntervalStats) Init() SSInflightCAMetalLayerIntervalStats {
	rv := objc.SendIfResponds[SSInflightCAMetalLayerIntervalStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSInflightCAMetalLayerIntervalStats) Autorelease() SSInflightCAMetalLayerIntervalStats {
	rv := objc.SendIfResponds[SSInflightCAMetalLayerIntervalStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSInflightCAMetalLayerIntervalStats creates a new SSInflightCAMetalLayerIntervalStats instance.
func NewSSInflightCAMetalLayerIntervalStats() SSInflightCAMetalLayerIntervalStats {
	class := getSSInflightCAMetalLayerIntervalStatsClass()
	rv := objc.SendIfResponds[SSInflightCAMetalLayerIntervalStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSInflightCAMetalLayerIntervalStatsWithAggregationParentSessionTimebaseRatioErrorOut(aggregation objectivec.IObject, session objectivec.IObject, ratio float64, out []objectivec.IObject) SSInflightCAMetalLayerIntervalStats {
	instance := getSSInflightCAMetalLayerIntervalStatsClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAggregation:parentSession:timebaseRatio:errorOut:"), aggregation, session, ratio, objectivec.IObjectSliceToNSArray(out))
	return SSInflightCAMetalLayerIntervalStatsFromID(rv)
}

func (s SSInflightCAMetalLayerIntervalStats) _checkCollisionExistingLabel(collision objectivec.IObject, existing objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkCollision:existing:label:"), collision, existing, label)
	return objectivec.Object{ID: rv}
}

// CheckCollisionExistingLabel is an exported wrapper for the private method _checkCollisionExistingLabel.
func (s SSInflightCAMetalLayerIntervalStats) CheckCollisionExistingLabel(collision objectivec.IObject, existing objectivec.IObject, label objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkCollision:existing:label:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkCollision:existing:label:"}
		return nil, err
	}
	return s._checkCollisionExistingLabel(collision, existing, label), nil
}

// CanCheckCollisionExistingLabel reports whether the receiver responds to the private selector _checkCollision:existing:label:.
func (s SSInflightCAMetalLayerIntervalStats) CanCheckCollisionExistingLabel() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkCollision:existing:label:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _checkSkippedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkSkippedFramesAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}

// CheckSkippedFramesAggregation is an exported wrapper for the private method _checkSkippedFramesAggregation.
func (s SSInflightCAMetalLayerIntervalStats) CheckSkippedFramesAggregation(aggregation objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkSkippedFramesAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkSkippedFramesAggregation:"}
		return nil, err
	}
	return s._checkSkippedFramesAggregation(aggregation), nil
}

// CanCheckSkippedFramesAggregation reports whether the receiver responds to the private selector _checkSkippedFramesAggregation:.
func (s SSInflightCAMetalLayerIntervalStats) CanCheckSkippedFramesAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkSkippedFramesAggregation:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _checkAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors(aggregation objectivec.IObject, name objectivec.IObject, values objectivec.IObject, label objectivec.IObject, errors objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkAggregation:forGroupName:withMeasuredValues:label:accumulatedErrors:"), aggregation, name, values, label, errors)
}

// CheckAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors is an exported wrapper for the private method _checkAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors.
func (s SSInflightCAMetalLayerIntervalStats) CheckAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors(aggregation objectivec.IObject, name objectivec.IObject, values objectivec.IObject, label objectivec.IObject, errors objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkAggregation:forGroupName:withMeasuredValues:label:accumulatedErrors:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkAggregation:forGroupName:withMeasuredValues:label:accumulatedErrors:"}
		return err
	}
	s._checkAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors(aggregation, name, values, label, errors)
	return nil
}

// CanCheckAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors reports whether the receiver responds to the private selector _checkAggregation:forGroupName:withMeasuredValues:label:accumulatedErrors:.
func (s SSInflightCAMetalLayerIntervalStats) CanCheckAggregationForGroupNameWithMeasuredValuesLabelAccumulatedErrors() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkAggregation:forGroupName:withMeasuredValues:label:accumulatedErrors:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _checkFrameStatsAggregationExistingLabelAccumulatedErrors(aggregation objectivec.IObject, existing objectivec.IObject, label objectivec.IObject, errors objectivec.IObject) {
	objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkFrameStatsAggregation:existing:label:accumulatedErrors:"), aggregation, existing, label, errors)
}

// CheckFrameStatsAggregationExistingLabelAccumulatedErrors is an exported wrapper for the private method _checkFrameStatsAggregationExistingLabelAccumulatedErrors.
func (s SSInflightCAMetalLayerIntervalStats) CheckFrameStatsAggregationExistingLabelAccumulatedErrors(aggregation objectivec.IObject, existing objectivec.IObject, label objectivec.IObject, errors objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkFrameStatsAggregation:existing:label:accumulatedErrors:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkFrameStatsAggregation:existing:label:accumulatedErrors:"}
		return err
	}
	s._checkFrameStatsAggregationExistingLabelAccumulatedErrors(aggregation, existing, label, errors)
	return nil
}

// CanCheckFrameStatsAggregationExistingLabelAccumulatedErrors reports whether the receiver responds to the private selector _checkFrameStatsAggregation:existing:label:accumulatedErrors:.
func (s SSInflightCAMetalLayerIntervalStats) CanCheckFrameStatsAggregationExistingLabelAccumulatedErrors() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkFrameStatsAggregation:existing:label:accumulatedErrors:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _checkLatenessAggregationExistingGroupNameLabel(aggregation objectivec.IObject, existing objectivec.IObject, name objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkLatenessAggregation:existing:groupName:label:"), aggregation, existing, name, label)
	return objectivec.Object{ID: rv}
}

// CheckLatenessAggregationExistingGroupNameLabel is an exported wrapper for the private method _checkLatenessAggregationExistingGroupNameLabel.
func (s SSInflightCAMetalLayerIntervalStats) CheckLatenessAggregationExistingGroupNameLabel(aggregation objectivec.IObject, existing objectivec.IObject, name objectivec.IObject, label objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkLatenessAggregation:existing:groupName:label:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkLatenessAggregation:existing:groupName:label:"}
		return nil, err
	}
	return s._checkLatenessAggregationExistingGroupNameLabel(aggregation, existing, name, label), nil
}

// CanCheckLatenessAggregationExistingGroupNameLabel reports whether the receiver responds to the private selector _checkLatenessAggregation:existing:groupName:label:.
func (s SSInflightCAMetalLayerIntervalStats) CanCheckLatenessAggregationExistingGroupNameLabel() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkLatenessAggregation:existing:groupName:label:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _checkPresentedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_checkPresentedFramesAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}

// CheckPresentedFramesAggregation is an exported wrapper for the private method _checkPresentedFramesAggregation.
func (s SSInflightCAMetalLayerIntervalStats) CheckPresentedFramesAggregation(aggregation objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_checkPresentedFramesAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_checkPresentedFramesAggregation:"}
		return nil, err
	}
	return s._checkPresentedFramesAggregation(aggregation), nil
}

// CanCheckPresentedFramesAggregation reports whether the receiver responds to the private selector _checkPresentedFramesAggregation:.
func (s SSInflightCAMetalLayerIntervalStats) CanCheckPresentedFramesAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_checkPresentedFramesAggregation:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _ingestLateClientPresentAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestLateClientPresentAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}

// IngestLateClientPresentAggregation is an exported wrapper for the private method _ingestLateClientPresentAggregation.
func (s SSInflightCAMetalLayerIntervalStats) IngestLateClientPresentAggregation(aggregation objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestLateClientPresentAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestLateClientPresentAggregation:"}
		return nil, err
	}
	return s._ingestLateClientPresentAggregation(aggregation), nil
}

// CanIngestLateClientPresentAggregation reports whether the receiver responds to the private selector _ingestLateClientPresentAggregation:.
func (s SSInflightCAMetalLayerIntervalStats) CanIngestLateClientPresentAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestLateClientPresentAggregation:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _ingestLatePresentOnGlassAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestLatePresentOnGlassAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}

// IngestLatePresentOnGlassAggregation is an exported wrapper for the private method _ingestLatePresentOnGlassAggregation.
func (s SSInflightCAMetalLayerIntervalStats) IngestLatePresentOnGlassAggregation(aggregation objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestLatePresentOnGlassAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestLatePresentOnGlassAggregation:"}
		return nil, err
	}
	return s._ingestLatePresentOnGlassAggregation(aggregation), nil
}

// CanIngestLatePresentOnGlassAggregation reports whether the receiver responds to the private selector _ingestLatePresentOnGlassAggregation:.
func (s SSInflightCAMetalLayerIntervalStats) CanIngestLatePresentOnGlassAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestLatePresentOnGlassAggregation:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _ingestPresentedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestPresentedFramesAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}

// IngestPresentedFramesAggregation is an exported wrapper for the private method _ingestPresentedFramesAggregation.
func (s SSInflightCAMetalLayerIntervalStats) IngestPresentedFramesAggregation(aggregation objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestPresentedFramesAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestPresentedFramesAggregation:"}
		return nil, err
	}
	return s._ingestPresentedFramesAggregation(aggregation), nil
}

// CanIngestPresentedFramesAggregation reports whether the receiver responds to the private selector _ingestPresentedFramesAggregation:.
func (s SSInflightCAMetalLayerIntervalStats) CanIngestPresentedFramesAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestPresentedFramesAggregation:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _ingestSkippedFramesAggregation(aggregation objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_ingestSkippedFramesAggregation:"), aggregation)
	return objectivec.Object{ID: rv}
}

// IngestSkippedFramesAggregation is an exported wrapper for the private method _ingestSkippedFramesAggregation.
func (s SSInflightCAMetalLayerIntervalStats) IngestSkippedFramesAggregation(aggregation objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_ingestSkippedFramesAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_ingestSkippedFramesAggregation:"}
		return nil, err
	}
	return s._ingestSkippedFramesAggregation(aggregation), nil
}

// CanIngestSkippedFramesAggregation reports whether the receiver responds to the private selector _ingestSkippedFramesAggregation:.
func (s SSInflightCAMetalLayerIntervalStats) CanIngestSkippedFramesAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_ingestSkippedFramesAggregation:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _missingGroupErrorLabel(error_ objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_missingGroupError:label:"), error_, label)
	return objectivec.Object{ID: rv}
}

// MissingGroupErrorLabel is an exported wrapper for the private method _missingGroupErrorLabel.
func (s SSInflightCAMetalLayerIntervalStats) MissingGroupErrorLabel(error_ objectivec.IObject, label objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_missingGroupError:label:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_missingGroupError:label:"}
		return nil, err
	}
	return s._missingGroupErrorLabel(error_, label), nil
}

// CanMissingGroupErrorLabel reports whether the receiver responds to the private selector _missingGroupError:label:.
func (s SSInflightCAMetalLayerIntervalStats) CanMissingGroupErrorLabel() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_missingGroupError:label:"))
}
func (s SSInflightCAMetalLayerIntervalStats) _missingGroupMeasuredValueErrorGroupNameLabel(error_ objectivec.IObject, name objectivec.IObject, label objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_missingGroupMeasuredValueError:groupName:label:"), error_, name, label)
	return objectivec.Object{ID: rv}
}

// MissingGroupMeasuredValueErrorGroupNameLabel is an exported wrapper for the private method _missingGroupMeasuredValueErrorGroupNameLabel.
func (s SSInflightCAMetalLayerIntervalStats) MissingGroupMeasuredValueErrorGroupNameLabel(error_ objectivec.IObject, name objectivec.IObject, label objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_missingGroupMeasuredValueError:groupName:label:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_missingGroupMeasuredValueError:groupName:label:"}
		return nil, err
	}
	return s._missingGroupMeasuredValueErrorGroupNameLabel(error_, name, label), nil
}

// CanMissingGroupMeasuredValueErrorGroupNameLabel reports whether the receiver responds to the private selector _missingGroupMeasuredValueError:groupName:label:.
func (s SSInflightCAMetalLayerIntervalStats) CanMissingGroupMeasuredValueErrorGroupNameLabel() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_missingGroupMeasuredValueError:groupName:label:"))
}
func (s SSInflightCAMetalLayerIntervalStats) IngestAggregationIsFinalizedOut(aggregation objectivec.IObject, out *bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("ingestAggregation:isFinalizedOut:"), aggregation, out)
	return objectivec.Object{ID: rv}
}
func (s SSInflightCAMetalLayerIntervalStats) InitWithAggregationParentSessionTimebaseRatioErrorOut(aggregation objectivec.IObject, session objectivec.IObject, ratio float64, out []objectivec.IObject) SSInflightCAMetalLayerIntervalStats {
	rv := objc.SendIfResponds[SSInflightCAMetalLayerIntervalStats](s.ID, objc.Sel("initWithAggregation:parentSession:timebaseRatio:errorOut:"), aggregation, session, ratio, objectivec.IObjectSliceToNSArray(out))
	return rv
}

func (_SSInflightCAMetalLayerIntervalStatsClass SSInflightCAMetalLayerIntervalStatsClass) IsInterestingAggregationSubsystemCategoryName(subsystem objectivec.IObject, category objectivec.IObject, name objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_SSInflightCAMetalLayerIntervalStatsClass.class), objc.Sel("isInterestingAggregationSubsystem:category:name:"), subsystem, category, name)
	return rv
}

func (s SSInflightCAMetalLayerIntervalStats) ParentSession() ISSCAMetalLayerSession {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("parentSession"))
	return SSCAMetalLayerSessionFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) IntervalBeginMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("intervalBeginMCT"))
	return rv
}
func (s SSInflightCAMetalLayerIntervalStats) IntervalEndMCT() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("intervalEndMCT"))
	return rv
}
func (s SSInflightCAMetalLayerIntervalStats) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}
func (s SSInflightCAMetalLayerIntervalStats) IntervalBeginDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("intervalBeginDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) IntervalEndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("intervalEndDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) PresentedFrameStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("presentedFrameStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) SetPresentedFrameStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPresentedFrameStatsAggregation:"), value)
}
func (s SSInflightCAMetalLayerIntervalStats) SkippedFrameStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("skippedFrameStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) SetSkippedFrameStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSkippedFrameStatsAggregation:"), value)
}
func (s SSInflightCAMetalLayerIntervalStats) LateClientPresentStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("lateClientPresentStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) SetLateClientPresentStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLateClientPresentStatsAggregation:"), value)
}
func (s SSInflightCAMetalLayerIntervalStats) LatePresentOnGlassStatsAggregation() ISignpostAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("latePresentOnGlassStatsAggregation"))
	return SignpostAggregationFromID(objc.ID(rv))
}
func (s SSInflightCAMetalLayerIntervalStats) SetLatePresentOnGlassStatsAggregation(value ISignpostAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setLatePresentOnGlassStatsAggregation:"), value)
}
