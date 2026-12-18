// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSVMStats] class.
var (
	_SSVMStatsClass     SSVMStatsClass
	_SSVMStatsClassOnce sync.Once
)

func getSSVMStatsClass() SSVMStatsClass {
	_SSVMStatsClassOnce.Do(func() {
		_SSVMStatsClass = SSVMStatsClass{class: objc.GetClass("SSVMStats")}
	})
	return _SSVMStatsClass
}

// GetSSVMStatsClass returns the class object for SSVMStats.
func GetSSVMStatsClass() SSVMStatsClass {
	return getSSVMStatsClass()
}

type SSVMStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSVMStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSVMStatsClass) Alloc() SSVMStats {
	rv := objc.SendIfResponds[SSVMStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSVMStats._computeDeltasFromPreviousSnapshot]
//   - [SSVMStats._initWithFBParent]
//   - [SSVMStats._parentMetrics]
//   - [SSVMStats.ActiveExternalPageCount]
//   - [SSVMStats.ActiveInternalPageCount]
//   - [SSVMStats.ActivePageCount]
//   - [SSVMStats.CompressedInCorePageCount]
//   - [SSVMStats.CompressorPageCount]
//   - [SSVMStats.Deltas]
//   - [SSVMStats.DictionaryRepresentation]
//   - [SSVMStats.DurationMachContinuousTime]
//   - [SSVMStats.DurationMs]
//   - [SSVMStats.DurationNanoseconds]
//   - [SSVMStats.DurationSeconds]
//   - [SSVMStats.EndDate]
//   - [SSVMStats.EndMachContinuousTime]
//   - [SSVMStats.EndMs]
//   - [SSVMStats.EndNanoseconds]
//   - [SSVMStats.EndSeconds]
//   - [SSVMStats.ExecutableCount]
//   - [SSVMStats.ExternalPageCount]
//   - [SSVMStats.FreePageCount]
//   - [SSVMStats.InactiveExternalPageCount]
//   - [SSVMStats.InactiveInternalPageCount]
//   - [SSVMStats.InactivePageCount]
//   - [SSVMStats.InternalPageCount]
//   - [SSVMStats.JsonDescription]
//   - [SSVMStats.PageinsIntervalDelta]
//   - [SSVMStats.PageinsPerSecond]
//   - [SSVMStats.PurgeablePageableCount]
//   - [SSVMStats.PurgeableWiredCount]
//   - [SSVMStats.RealtimePageCount]
//   - [SSVMStats.SharedRegionPageCount]
//   - [SSVMStats.SpeculativePageCount]
//   - [SSVMStats.StartDate]
//   - [SSVMStats.StartMachContinuousTime]
//   - [SSVMStats.StartMs]
//   - [SSVMStats.StartNanoseconds]
//   - [SSVMStats.StartSeconds]
//   - [SSVMStats.SwapPageCount]
//   - [SSVMStats.SwappedPageCount]
//   - [SSVMStats.TimebaseRatio]
//   - [SSVMStats.UncompressedPageCountInCompressor]
//   - [SSVMStats.WirePageCount]
//   - [SSVMStats.DebugDescription]
//   - [SSVMStats.Description]
//   - [SSVMStats.Hash]
//   - [SSVMStats.Superclass]
type SSVMStats struct {
	objectivec.Object
}

// SSVMStatsFromID constructs a [SSVMStats] from an objc.ID.
func SSVMStatsFromID(id objc.ID) SSVMStats {
	return SSVMStats{objectivec.Object{ID: id}}
}

// Ensure SSVMStats implements ISSVMStats.
var _ ISSVMStats = SSVMStats{}

// An interface definition for the [SSVMStats] class.
//
// # Methods
//
//   - [ISSVMStats._computeDeltasFromPreviousSnapshot]
//   - [ISSVMStats._initWithFBParent]
//   - [ISSVMStats._parentMetrics]
//   - [ISSVMStats.ActiveExternalPageCount]
//   - [ISSVMStats.ActiveInternalPageCount]
//   - [ISSVMStats.ActivePageCount]
//   - [ISSVMStats.CompressedInCorePageCount]
//   - [ISSVMStats.CompressorPageCount]
//   - [ISSVMStats.Deltas]
//   - [ISSVMStats.DictionaryRepresentation]
//   - [ISSVMStats.DurationMachContinuousTime]
//   - [ISSVMStats.DurationMs]
//   - [ISSVMStats.DurationNanoseconds]
//   - [ISSVMStats.DurationSeconds]
//   - [ISSVMStats.EndDate]
//   - [ISSVMStats.EndMachContinuousTime]
//   - [ISSVMStats.EndMs]
//   - [ISSVMStats.EndNanoseconds]
//   - [ISSVMStats.EndSeconds]
//   - [ISSVMStats.ExecutableCount]
//   - [ISSVMStats.ExternalPageCount]
//   - [ISSVMStats.FreePageCount]
//   - [ISSVMStats.InactiveExternalPageCount]
//   - [ISSVMStats.InactiveInternalPageCount]
//   - [ISSVMStats.InactivePageCount]
//   - [ISSVMStats.InternalPageCount]
//   - [ISSVMStats.JsonDescription]
//   - [ISSVMStats.PageinsIntervalDelta]
//   - [ISSVMStats.PageinsPerSecond]
//   - [ISSVMStats.PurgeablePageableCount]
//   - [ISSVMStats.PurgeableWiredCount]
//   - [ISSVMStats.RealtimePageCount]
//   - [ISSVMStats.SharedRegionPageCount]
//   - [ISSVMStats.SpeculativePageCount]
//   - [ISSVMStats.StartDate]
//   - [ISSVMStats.StartMachContinuousTime]
//   - [ISSVMStats.StartMs]
//   - [ISSVMStats.StartNanoseconds]
//   - [ISSVMStats.StartSeconds]
//   - [ISSVMStats.SwapPageCount]
//   - [ISSVMStats.SwappedPageCount]
//   - [ISSVMStats.TimebaseRatio]
//   - [ISSVMStats.UncompressedPageCountInCompressor]
//   - [ISSVMStats.WirePageCount]
//   - [ISSVMStats.DebugDescription]
//   - [ISSVMStats.Description]
//   - [ISSVMStats.Hash]
//   - [ISSVMStats.Superclass]
type ISSVMStats interface {
	objectivec.IObject

	// Topic: Methods

	_computeDeltasFromPreviousSnapshot(snapshot objectivec.IObject)
	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	_parentMetrics() ISSPSMMetrics
	ActiveExternalPageCount() uint32
	ActiveInternalPageCount() uint32
	ActivePageCount() uint32
	CompressedInCorePageCount() uint32
	CompressorPageCount() uint32
	Deltas() ISSVMStatsDeltas
	DictionaryRepresentation() objectivec.IObject
	DurationMachContinuousTime() uint64
	DurationMs() float64
	DurationNanoseconds() uint64
	DurationSeconds() float32
	EndDate() foundation.NSDate
	EndMachContinuousTime() uint64
	EndMs() float64
	EndNanoseconds() uint64
	EndSeconds() float64
	ExecutableCount() uint32
	ExternalPageCount() uint32
	FreePageCount() uint32
	InactiveExternalPageCount() uint32
	InactiveInternalPageCount() uint32
	InactivePageCount() uint32
	InternalPageCount() uint32
	JsonDescription(description uint64) objectivec.IObject
	PageinsIntervalDelta() uint32
	PageinsPerSecond() float64
	PurgeablePageableCount() uint32
	PurgeableWiredCount() uint32
	RealtimePageCount() uint32
	SharedRegionPageCount() uint32
	SpeculativePageCount() uint32
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	SwapPageCount() uint32
	SwappedPageCount() uint32
	TimebaseRatio() float64
	UncompressedPageCountInCompressor() uint32
	WirePageCount() uint32
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSVMStats) Init() SSVMStats {
	rv := objc.SendIfResponds[SSVMStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSVMStats) Autorelease() SSVMStats {
	rv := objc.SendIfResponds[SSVMStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSVMStats creates a new SSVMStats instance.
func NewSSVMStats() SSVMStats {
	class := getSSVMStatsClass()
	rv := objc.SendIfResponds[SSVMStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSVMStats) _computeDeltasFromPreviousSnapshot(snapshot objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_computeDeltasFromPreviousSnapshot:"), snapshot)
}

// ComputeDeltasFromPreviousSnapshot is an exported wrapper for the private method _computeDeltasFromPreviousSnapshot.
func (s SSVMStats) ComputeDeltasFromPreviousSnapshot(snapshot objectivec.IObject) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_computeDeltasFromPreviousSnapshot:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_computeDeltasFromPreviousSnapshot:"}
		return err
	}
	s._computeDeltasFromPreviousSnapshot(snapshot)
	return nil
}

// CanComputeDeltasFromPreviousSnapshot reports whether the receiver responds to the private selector _computeDeltasFromPreviousSnapshot:.
func (s SSVMStats) CanComputeDeltasFromPreviousSnapshot() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_computeDeltasFromPreviousSnapshot:"))
}
func (s SSVMStats) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSVMStats) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSVMStats) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}
func (s SSVMStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSVMStats) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSVMStats) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSVMStats) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSVMStats) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSVMStats) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSVMStats) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSVMStats) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSVMStats) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSVMStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSVMStats) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSVMStats) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSVMStats) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSVMStats) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSVMStats) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}

func (s SSVMStats) _parentMetrics() ISSPSMMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parentMetrics"))
	return SSPSMMetricsFromID(objc.ID(rv))
}

// CanParentMetrics reports whether the receiver responds to the private selector _parentMetrics.
func (s SSVMStats) CanParentMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics"))
}

// ParentMetrics is an exported wrapper for the private property _parentMetrics.
func (s SSVMStats) ParentMetrics() (ISSPSMMetrics, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_parentMetrics"}
	}
	return s._parentMetrics(), nil
}
func (s SSVMStats) ActiveExternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("activeExternalPageCount"))
	return rv
}
func (s SSVMStats) ActiveInternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("activeInternalPageCount"))
	return rv
}
func (s SSVMStats) ActivePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("activePageCount"))
	return rv
}
func (s SSVMStats) CompressedInCorePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("compressedInCorePageCount"))
	return rv
}
func (s SSVMStats) CompressorPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("compressorPageCount"))
	return rv
}
func (s SSVMStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSVMStats) Deltas() ISSVMStatsDeltas {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("deltas"))
	return SSVMStatsDeltasFromID(objc.ID(rv))
}
func (s SSVMStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSVMStats) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSVMStats) ExecutableCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("executableCount"))
	return rv
}
func (s SSVMStats) ExternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("externalPageCount"))
	return rv
}
func (s SSVMStats) FreePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("freePageCount"))
	return rv
}
func (s SSVMStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSVMStats) InactiveExternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("inactiveExternalPageCount"))
	return rv
}
func (s SSVMStats) InactiveInternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("inactiveInternalPageCount"))
	return rv
}
func (s SSVMStats) InactivePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("inactivePageCount"))
	return rv
}
func (s SSVMStats) InternalPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("internalPageCount"))
	return rv
}
func (s SSVMStats) PageinsIntervalDelta() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("pageinsIntervalDelta"))
	return rv
}
func (s SSVMStats) PageinsPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("pageinsPerSecond"))
	return rv
}
func (s SSVMStats) PurgeablePageableCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("purgeablePageableCount"))
	return rv
}
func (s SSVMStats) PurgeableWiredCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("purgeableWiredCount"))
	return rv
}
func (s SSVMStats) RealtimePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("realtimePageCount"))
	return rv
}
func (s SSVMStats) SharedRegionPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("sharedRegionPageCount"))
	return rv
}
func (s SSVMStats) SpeculativePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("speculativePageCount"))
	return rv
}
func (s SSVMStats) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSVMStats) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSVMStats) SwapPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swapPageCount"))
	return rv
}
func (s SSVMStats) SwappedPageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("swappedPageCount"))
	return rv
}
func (s SSVMStats) UncompressedPageCountInCompressor() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("uncompressedPageCountInCompressor"))
	return rv
}
func (s SSVMStats) WirePageCount() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("wirePageCount"))
	return rv
}
