// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SignpostCAProcessStallAggregation] class.
var (
	_SignpostCAProcessStallAggregationClass     SignpostCAProcessStallAggregationClass
	_SignpostCAProcessStallAggregationClassOnce sync.Once
)

func getSignpostCAProcessStallAggregationClass() SignpostCAProcessStallAggregationClass {
	_SignpostCAProcessStallAggregationClassOnce.Do(func() {
		_SignpostCAProcessStallAggregationClass = SignpostCAProcessStallAggregationClass{class: objc.GetClass("SignpostCAProcessStallAggregation")}
	})
	return _SignpostCAProcessStallAggregationClass
}

// GetSignpostCAProcessStallAggregationClass returns the class object for SignpostCAProcessStallAggregation.
func GetSignpostCAProcessStallAggregationClass() SignpostCAProcessStallAggregationClass {
	return getSignpostCAProcessStallAggregationClass()
}

type SignpostCAProcessStallAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SignpostCAProcessStallAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SignpostCAProcessStallAggregationClass) Alloc() SignpostCAProcessStallAggregation {
	rv := objc.SendIfResponds[SignpostCAProcessStallAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SignpostCAProcessStallAggregation._addDurationOfType]
//   - [SignpostCAProcessStallAggregation._addOtherProcessStallAggregation]
//   - [SignpostCAProcessStallAggregation._initAsSystemAggregation]
//   - [SignpostCAProcessStallAggregation._initWithProcessExecutablePathPid]
//   - [SignpostCAProcessStallAggregation._iterateTypeStatsWithBlock]
//   - [SignpostCAProcessStallAggregation._statsForTypeInitIfMissing]
//   - [SignpostCAProcessStallAggregation._totalStallDurationNs]
//   - [SignpostCAProcessStallAggregation.FirstFrameGlitchStats]
//   - [SignpostCAProcessStallAggregation.GlitchStats]
//   - [SignpostCAProcessStallAggregation.IsSystemAggregation]
//   - [SignpostCAProcessStallAggregation.LongCommitStats]
//   - [SignpostCAProcessStallAggregation.LongFrameLatencyStats]
//   - [SignpostCAProcessStallAggregation.LongFrameLifetimeStats]
//   - [SignpostCAProcessStallAggregation.LongHIDLatencyStats]
//   - [SignpostCAProcessStallAggregation.LongRenderForTimeStats]
//   - [SignpostCAProcessStallAggregation.LongResponsibleFrameLifetimeStats]
//   - [SignpostCAProcessStallAggregation.LongTransactionLifetimeStats]
//   - [SignpostCAProcessStallAggregation.Pids]
//   - [SignpostCAProcessStallAggregation.ProcessExecutablePath]
//   - [SignpostCAProcessStallAggregation.ProcessName]
//   - [SignpostCAProcessStallAggregation.ResponsibleFirstFrameGlitchStats]
//   - [SignpostCAProcessStallAggregation.ResponsibleGlitchStats]
//   - [SignpostCAProcessStallAggregation.ResponsibleNonFirstFrameNonSkipGlitchStats]
//   - [SignpostCAProcessStallAggregation.ResponsibleNonFirstFrameNonSkipPerceivedGlitchStats]
type SignpostCAProcessStallAggregation struct {
	objectivec.Object
}

// SignpostCAProcessStallAggregationFromID constructs a [SignpostCAProcessStallAggregation] from an objc.ID.
func SignpostCAProcessStallAggregationFromID(id objc.ID) SignpostCAProcessStallAggregation {
	return SignpostCAProcessStallAggregation{objectivec.Object{ID: id}}
}

// Ensure SignpostCAProcessStallAggregation implements ISignpostCAProcessStallAggregation.
var _ ISignpostCAProcessStallAggregation = SignpostCAProcessStallAggregation{}

// An interface definition for the [SignpostCAProcessStallAggregation] class.
//
// # Methods
//
//   - [ISignpostCAProcessStallAggregation._addDurationOfType]
//   - [ISignpostCAProcessStallAggregation._addOtherProcessStallAggregation]
//   - [ISignpostCAProcessStallAggregation._initAsSystemAggregation]
//   - [ISignpostCAProcessStallAggregation._initWithProcessExecutablePathPid]
//   - [ISignpostCAProcessStallAggregation._iterateTypeStatsWithBlock]
//   - [ISignpostCAProcessStallAggregation._statsForTypeInitIfMissing]
//   - [ISignpostCAProcessStallAggregation._totalStallDurationNs]
//   - [ISignpostCAProcessStallAggregation.FirstFrameGlitchStats]
//   - [ISignpostCAProcessStallAggregation.GlitchStats]
//   - [ISignpostCAProcessStallAggregation.IsSystemAggregation]
//   - [ISignpostCAProcessStallAggregation.LongCommitStats]
//   - [ISignpostCAProcessStallAggregation.LongFrameLatencyStats]
//   - [ISignpostCAProcessStallAggregation.LongFrameLifetimeStats]
//   - [ISignpostCAProcessStallAggregation.LongHIDLatencyStats]
//   - [ISignpostCAProcessStallAggregation.LongRenderForTimeStats]
//   - [ISignpostCAProcessStallAggregation.LongResponsibleFrameLifetimeStats]
//   - [ISignpostCAProcessStallAggregation.LongTransactionLifetimeStats]
//   - [ISignpostCAProcessStallAggregation.Pids]
//   - [ISignpostCAProcessStallAggregation.ProcessExecutablePath]
//   - [ISignpostCAProcessStallAggregation.ProcessName]
//   - [ISignpostCAProcessStallAggregation.ResponsibleFirstFrameGlitchStats]
//   - [ISignpostCAProcessStallAggregation.ResponsibleGlitchStats]
//   - [ISignpostCAProcessStallAggregation.ResponsibleNonFirstFrameNonSkipGlitchStats]
//   - [ISignpostCAProcessStallAggregation.ResponsibleNonFirstFrameNonSkipPerceivedGlitchStats]
type ISignpostCAProcessStallAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addDurationOfType(duration uint64, type_ byte)
	_addOtherProcessStallAggregation(aggregation objectivec.IObject)
	_initAsSystemAggregation() objectivec.IObject
	_initWithProcessExecutablePathPid(path objectivec.IObject, pid int32) objectivec.IObject
	_iterateTypeStatsWithBlock(block VoidHandler)
	_statsForTypeInitIfMissing(type_ byte, missing bool) objectivec.IObject
	_totalStallDurationNs() uint64
	FirstFrameGlitchStats() ISignpostCAIntervalAggregationStats
	GlitchStats() ISignpostCAIntervalAggregationStats
	IsSystemAggregation() bool
	LongCommitStats() ISignpostCAIntervalAggregationStats
	LongFrameLatencyStats() ISignpostCAIntervalAggregationStats
	LongFrameLifetimeStats() ISignpostCAIntervalAggregationStats
	LongHIDLatencyStats() ISignpostCAIntervalAggregationStats
	LongRenderForTimeStats() ISignpostCAIntervalAggregationStats
	LongResponsibleFrameLifetimeStats() ISignpostCAIntervalAggregationStats
	LongTransactionLifetimeStats() ISignpostCAIntervalAggregationStats
	Pids() foundation.INSSet
	ProcessExecutablePath() string
	ProcessName() string
	ResponsibleFirstFrameGlitchStats() ISignpostCAIntervalAggregationStats
	ResponsibleGlitchStats() ISignpostCAIntervalAggregationStats
	ResponsibleNonFirstFrameNonSkipGlitchStats() ISignpostCAIntervalAggregationStats
	ResponsibleNonFirstFrameNonSkipPerceivedGlitchStats() ISignpostCAIntervalAggregationStats
}

// Init initializes the instance.
func (s SignpostCAProcessStallAggregation) Init() SignpostCAProcessStallAggregation {
	rv := objc.SendIfResponds[SignpostCAProcessStallAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SignpostCAProcessStallAggregation) Autorelease() SignpostCAProcessStallAggregation {
	rv := objc.SendIfResponds[SignpostCAProcessStallAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSignpostCAProcessStallAggregation creates a new SignpostCAProcessStallAggregation instance.
func NewSignpostCAProcessStallAggregation() SignpostCAProcessStallAggregation {
	class := getSignpostCAProcessStallAggregationClass()
	rv := objc.SendIfResponds[SignpostCAProcessStallAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SignpostCAProcessStallAggregation) _addDurationOfType(duration uint64, type_ byte) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addDuration:ofType:"), duration, type_)
}

// AddDurationOfType is an exported wrapper for the private method _addDurationOfType.
func (s SignpostCAProcessStallAggregation) AddDurationOfType(duration uint64, type_ byte) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addDuration:ofType:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addDuration:ofType:"}
		return err
	}
	s._addDurationOfType(duration, type_)
	return nil
}

// CanAddDurationOfType reports whether the receiver responds to the private selector _addDuration:ofType:.
func (s SignpostCAProcessStallAggregation) CanAddDurationOfType() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addDuration:ofType:"))
}
func (s SignpostCAProcessStallAggregation) _addOtherProcessStallAggregation(aggregation objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addOtherProcessStallAggregation:"), aggregation)
}

// AddOtherProcessStallAggregation is an exported wrapper for the private method _addOtherProcessStallAggregation.
func (s SignpostCAProcessStallAggregation) AddOtherProcessStallAggregation(aggregation objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addOtherProcessStallAggregation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addOtherProcessStallAggregation:"}
		return err
	}
	s._addOtherProcessStallAggregation(aggregation)
	return nil
}

// CanAddOtherProcessStallAggregation reports whether the receiver responds to the private selector _addOtherProcessStallAggregation:.
func (s SignpostCAProcessStallAggregation) CanAddOtherProcessStallAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addOtherProcessStallAggregation:"))
}
func (s SignpostCAProcessStallAggregation) _initAsSystemAggregation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initAsSystemAggregation"))
	return objectivec.Object{ID: rv}
}

// InitAsSystemAggregation is an exported wrapper for the private method _initAsSystemAggregation.
func (s SignpostCAProcessStallAggregation) InitAsSystemAggregation() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initAsSystemAggregation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initAsSystemAggregation"}
		return nil, err
	}
	return s._initAsSystemAggregation(), nil
}

// CanInitAsSystemAggregation reports whether the receiver responds to the private selector _initAsSystemAggregation.
func (s SignpostCAProcessStallAggregation) CanInitAsSystemAggregation() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initAsSystemAggregation"))
}
func (s SignpostCAProcessStallAggregation) _initWithProcessExecutablePathPid(path objectivec.IObject, pid int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithProcessExecutablePath:pid:"), path, pid)
	return objectivec.Object{ID: rv}
}

// InitWithProcessExecutablePathPid is an exported wrapper for the private method _initWithProcessExecutablePathPid.
func (s SignpostCAProcessStallAggregation) InitWithProcessExecutablePathPid(path objectivec.IObject, pid int32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithProcessExecutablePath:pid:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithProcessExecutablePath:pid:"}
		return nil, err
	}
	return s._initWithProcessExecutablePathPid(path, pid), nil
}

// CanInitWithProcessExecutablePathPid reports whether the receiver responds to the private selector _initWithProcessExecutablePath:pid:.
func (s SignpostCAProcessStallAggregation) CanInitWithProcessExecutablePathPid() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithProcessExecutablePath:pid:"))
}
func (s SignpostCAProcessStallAggregation) _iterateTypeStatsWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_iterateTypeStatsWithBlock:"), _block0)
}

// IterateTypeStatsWithBlock is an exported wrapper for the private method _iterateTypeStatsWithBlock.
func (s SignpostCAProcessStallAggregation) IterateTypeStatsWithBlock(block VoidHandler) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_iterateTypeStatsWithBlock:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_iterateTypeStatsWithBlock:"}
		return err
	}
	s._iterateTypeStatsWithBlock(block)
	return nil
}

// CanIterateTypeStatsWithBlock reports whether the receiver responds to the private selector _iterateTypeStatsWithBlock:.
func (s SignpostCAProcessStallAggregation) CanIterateTypeStatsWithBlock() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_iterateTypeStatsWithBlock:"))
}
func (s SignpostCAProcessStallAggregation) _statsForTypeInitIfMissing(type_ byte, missing bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_statsForType:initIfMissing:"), type_, missing)
	return objectivec.Object{ID: rv}
}

// StatsForTypeInitIfMissing is an exported wrapper for the private method _statsForTypeInitIfMissing.
func (s SignpostCAProcessStallAggregation) StatsForTypeInitIfMissing(type_ byte, missing bool) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_statsForType:initIfMissing:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_statsForType:initIfMissing:"}
		return nil, err
	}
	return s._statsForTypeInitIfMissing(type_, missing), nil
}

// CanStatsForTypeInitIfMissing reports whether the receiver responds to the private selector _statsForType:initIfMissing:.
func (s SignpostCAProcessStallAggregation) CanStatsForTypeInitIfMissing() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_statsForType:initIfMissing:"))
}
func (s SignpostCAProcessStallAggregation) _totalStallDurationNs() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("_totalStallDurationNs"))
	return rv
}

// TotalStallDurationNs is an exported wrapper for the private method _totalStallDurationNs.
func (s SignpostCAProcessStallAggregation) TotalStallDurationNs() (uint64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalStallDurationNs")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_totalStallDurationNs"}
		return 0, err
	}
	return s._totalStallDurationNs(), nil
}

// CanTotalStallDurationNs reports whether the receiver responds to the private selector _totalStallDurationNs.
func (s SignpostCAProcessStallAggregation) CanTotalStallDurationNs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalStallDurationNs"))
}

func (s SignpostCAProcessStallAggregation) FirstFrameGlitchStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("firstFrameGlitchStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) GlitchStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("glitchStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) IsSystemAggregation() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("isSystemAggregation"))
	return rv
}
func (s SignpostCAProcessStallAggregation) LongCommitStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longCommitStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) LongFrameLatencyStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLatencyStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) LongFrameLifetimeStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longFrameLifetimeStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) LongHIDLatencyStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longHIDLatencyStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) LongRenderForTimeStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longRenderForTimeStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) LongResponsibleFrameLifetimeStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longResponsibleFrameLifetimeStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) LongTransactionLifetimeStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("longTransactionLifetimeStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) Pids() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pids"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) ProcessExecutablePath() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processExecutablePath"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostCAProcessStallAggregation) ProcessName() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("processName"))
	return foundation.NSStringFromID(rv).String()
}
func (s SignpostCAProcessStallAggregation) ResponsibleFirstFrameGlitchStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("responsibleFirstFrameGlitchStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) ResponsibleGlitchStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("responsibleGlitchStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) ResponsibleNonFirstFrameNonSkipGlitchStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("responsibleNonFirstFrameNonSkipGlitchStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}
func (s SignpostCAProcessStallAggregation) ResponsibleNonFirstFrameNonSkipPerceivedGlitchStats() ISignpostCAIntervalAggregationStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("responsibleNonFirstFrameNonSkipPerceivedGlitchStats"))
	return SignpostCAIntervalAggregationStatsFromID(objc.ID(rv))
}

// _iterateTypeStatsWithBlockSync is a synchronous wrapper around [SignpostCAProcessStallAggregation._iterateTypeStatsWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (s SignpostCAProcessStallAggregation) _iterateTypeStatsWithBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	s._iterateTypeStatsWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
