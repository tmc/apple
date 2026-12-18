// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSVMStatsDeltas] class.
var (
	_SSVMStatsDeltasClass     SSVMStatsDeltasClass
	_SSVMStatsDeltasClassOnce sync.Once
)

func getSSVMStatsDeltasClass() SSVMStatsDeltasClass {
	_SSVMStatsDeltasClassOnce.Do(func() {
		_SSVMStatsDeltasClass = SSVMStatsDeltasClass{class: objc.GetClass("SSVMStatsDeltas")}
	})
	return _SSVMStatsDeltasClass
}

// GetSSVMStatsDeltasClass returns the class object for SSVMStatsDeltas.
func GetSSVMStatsDeltasClass() SSVMStatsDeltasClass {
	return getSSVMStatsDeltasClass()
}

type SSVMStatsDeltasClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSVMStatsDeltasClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSVMStatsDeltasClass) Alloc() SSVMStatsDeltas {
	rv := objc.SendIfResponds[SSVMStatsDeltas](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSVMStatsDeltas._initWithCurrentPreviousParent]
//   - [SSVMStatsDeltas._parentMetrics]
//   - [SSVMStatsDeltas.ActiveExternalPageDelta]
//   - [SSVMStatsDeltas.ActiveExternalPageDeltaPerSecond]
//   - [SSVMStatsDeltas.ActiveInternalPageDelta]
//   - [SSVMStatsDeltas.ActiveInternalPageDeltaPerSecond]
//   - [SSVMStatsDeltas.ActivePageDelta]
//   - [SSVMStatsDeltas.ActivePageDeltaPerSecond]
//   - [SSVMStatsDeltas.CompressedInCorePageDelta]
//   - [SSVMStatsDeltas.CompressedInCorePageDeltaPerSecond]
//   - [SSVMStatsDeltas.CompressorPageDelta]
//   - [SSVMStatsDeltas.CompressorPageDeltaPerSecond]
//   - [SSVMStatsDeltas.DictionaryRepresentation]
//   - [SSVMStatsDeltas.DurationMachContinuousTime]
//   - [SSVMStatsDeltas.DurationMs]
//   - [SSVMStatsDeltas.DurationNanoseconds]
//   - [SSVMStatsDeltas.DurationSeconds]
//   - [SSVMStatsDeltas.EndDate]
//   - [SSVMStatsDeltas.EndMachContinuousTime]
//   - [SSVMStatsDeltas.EndMs]
//   - [SSVMStatsDeltas.EndNanoseconds]
//   - [SSVMStatsDeltas.EndSeconds]
//   - [SSVMStatsDeltas.ExecutableCountDelta]
//   - [SSVMStatsDeltas.ExecutableCountDeltaPerSecond]
//   - [SSVMStatsDeltas.ExternalPageDelta]
//   - [SSVMStatsDeltas.ExternalPageDeltaPerSecond]
//   - [SSVMStatsDeltas.FreePageDelta]
//   - [SSVMStatsDeltas.FreePageDeltaPerSecond]
//   - [SSVMStatsDeltas.InactiveExternalPageDelta]
//   - [SSVMStatsDeltas.InactiveExternalPageDeltaPerSecond]
//   - [SSVMStatsDeltas.InactiveInternalPageDelta]
//   - [SSVMStatsDeltas.InactiveInternalPageDeltaPerSecond]
//   - [SSVMStatsDeltas.InactivePageDelta]
//   - [SSVMStatsDeltas.InactivePageDeltaPerSecond]
//   - [SSVMStatsDeltas.InternalPageDelta]
//   - [SSVMStatsDeltas.InternalPageDeltaPerSecond]
//   - [SSVMStatsDeltas.JsonDescription]
//   - [SSVMStatsDeltas.PurgeablePageableDelta]
//   - [SSVMStatsDeltas.PurgeablePageableDeltaPerSecond]
//   - [SSVMStatsDeltas.PurgeableWiredDelta]
//   - [SSVMStatsDeltas.PurgeableWiredDeltaPerSecond]
//   - [SSVMStatsDeltas.RealtimePageDelta]
//   - [SSVMStatsDeltas.RealtimePageDeltaPerSecond]
//   - [SSVMStatsDeltas.SharedRegionPageDelta]
//   - [SSVMStatsDeltas.SharedRegionPageDeltaPerSecond]
//   - [SSVMStatsDeltas.SpeculativePageDelta]
//   - [SSVMStatsDeltas.SpeculativePageDeltaPerSecond]
//   - [SSVMStatsDeltas.StartDate]
//   - [SSVMStatsDeltas.StartMachContinuousTime]
//   - [SSVMStatsDeltas.StartMs]
//   - [SSVMStatsDeltas.StartNanoseconds]
//   - [SSVMStatsDeltas.StartSeconds]
//   - [SSVMStatsDeltas.SwapPageDelta]
//   - [SSVMStatsDeltas.SwapPageDeltaPerSecond]
//   - [SSVMStatsDeltas.SwappedPageDelta]
//   - [SSVMStatsDeltas.SwappedPageDeltaPerSecond]
//   - [SSVMStatsDeltas.TimebaseRatio]
//   - [SSVMStatsDeltas.UncompressedInCompressorPageDelta]
//   - [SSVMStatsDeltas.UncompressedInCompressorPageDeltaPerSecond]
//   - [SSVMStatsDeltas.WirePageDelta]
//   - [SSVMStatsDeltas.WirePageDeltaPerSecond]
//   - [SSVMStatsDeltas.DebugDescription]
//   - [SSVMStatsDeltas.Description]
//   - [SSVMStatsDeltas.Hash]
//   - [SSVMStatsDeltas.Superclass]
type SSVMStatsDeltas struct {
	objectivec.Object
}

// SSVMStatsDeltasFromID constructs a [SSVMStatsDeltas] from an objc.ID.
func SSVMStatsDeltasFromID(id objc.ID) SSVMStatsDeltas {
	return SSVMStatsDeltas{objectivec.Object{ID: id}}
}

// Ensure SSVMStatsDeltas implements ISSVMStatsDeltas.
var _ ISSVMStatsDeltas = SSVMStatsDeltas{}

// An interface definition for the [SSVMStatsDeltas] class.
//
// # Methods
//
//   - [ISSVMStatsDeltas._initWithCurrentPreviousParent]
//   - [ISSVMStatsDeltas._parentMetrics]
//   - [ISSVMStatsDeltas.ActiveExternalPageDelta]
//   - [ISSVMStatsDeltas.ActiveExternalPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.ActiveInternalPageDelta]
//   - [ISSVMStatsDeltas.ActiveInternalPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.ActivePageDelta]
//   - [ISSVMStatsDeltas.ActivePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.CompressedInCorePageDelta]
//   - [ISSVMStatsDeltas.CompressedInCorePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.CompressorPageDelta]
//   - [ISSVMStatsDeltas.CompressorPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.DictionaryRepresentation]
//   - [ISSVMStatsDeltas.DurationMachContinuousTime]
//   - [ISSVMStatsDeltas.DurationMs]
//   - [ISSVMStatsDeltas.DurationNanoseconds]
//   - [ISSVMStatsDeltas.DurationSeconds]
//   - [ISSVMStatsDeltas.EndDate]
//   - [ISSVMStatsDeltas.EndMachContinuousTime]
//   - [ISSVMStatsDeltas.EndMs]
//   - [ISSVMStatsDeltas.EndNanoseconds]
//   - [ISSVMStatsDeltas.EndSeconds]
//   - [ISSVMStatsDeltas.ExecutableCountDelta]
//   - [ISSVMStatsDeltas.ExecutableCountDeltaPerSecond]
//   - [ISSVMStatsDeltas.ExternalPageDelta]
//   - [ISSVMStatsDeltas.ExternalPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.FreePageDelta]
//   - [ISSVMStatsDeltas.FreePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.InactiveExternalPageDelta]
//   - [ISSVMStatsDeltas.InactiveExternalPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.InactiveInternalPageDelta]
//   - [ISSVMStatsDeltas.InactiveInternalPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.InactivePageDelta]
//   - [ISSVMStatsDeltas.InactivePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.InternalPageDelta]
//   - [ISSVMStatsDeltas.InternalPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.JsonDescription]
//   - [ISSVMStatsDeltas.PurgeablePageableDelta]
//   - [ISSVMStatsDeltas.PurgeablePageableDeltaPerSecond]
//   - [ISSVMStatsDeltas.PurgeableWiredDelta]
//   - [ISSVMStatsDeltas.PurgeableWiredDeltaPerSecond]
//   - [ISSVMStatsDeltas.RealtimePageDelta]
//   - [ISSVMStatsDeltas.RealtimePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.SharedRegionPageDelta]
//   - [ISSVMStatsDeltas.SharedRegionPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.SpeculativePageDelta]
//   - [ISSVMStatsDeltas.SpeculativePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.StartDate]
//   - [ISSVMStatsDeltas.StartMachContinuousTime]
//   - [ISSVMStatsDeltas.StartMs]
//   - [ISSVMStatsDeltas.StartNanoseconds]
//   - [ISSVMStatsDeltas.StartSeconds]
//   - [ISSVMStatsDeltas.SwapPageDelta]
//   - [ISSVMStatsDeltas.SwapPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.SwappedPageDelta]
//   - [ISSVMStatsDeltas.SwappedPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.TimebaseRatio]
//   - [ISSVMStatsDeltas.UncompressedInCompressorPageDelta]
//   - [ISSVMStatsDeltas.UncompressedInCompressorPageDeltaPerSecond]
//   - [ISSVMStatsDeltas.WirePageDelta]
//   - [ISSVMStatsDeltas.WirePageDeltaPerSecond]
//   - [ISSVMStatsDeltas.DebugDescription]
//   - [ISSVMStatsDeltas.Description]
//   - [ISSVMStatsDeltas.Hash]
//   - [ISSVMStatsDeltas.Superclass]
type ISSVMStatsDeltas interface {
	objectivec.IObject

	// Topic: Methods

	_initWithCurrentPreviousParent(current objectivec.IObject, previous objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	_parentMetrics() ISSPSMMetrics
	ActiveExternalPageDelta() int64
	ActiveExternalPageDeltaPerSecond() float64
	ActiveInternalPageDelta() int64
	ActiveInternalPageDeltaPerSecond() float64
	ActivePageDelta() int64
	ActivePageDeltaPerSecond() float64
	CompressedInCorePageDelta() int64
	CompressedInCorePageDeltaPerSecond() float64
	CompressorPageDelta() int64
	CompressorPageDeltaPerSecond() float64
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
	ExecutableCountDelta() int64
	ExecutableCountDeltaPerSecond() float64
	ExternalPageDelta() int64
	ExternalPageDeltaPerSecond() float64
	FreePageDelta() int64
	FreePageDeltaPerSecond() float64
	InactiveExternalPageDelta() int64
	InactiveExternalPageDeltaPerSecond() float64
	InactiveInternalPageDelta() int64
	InactiveInternalPageDeltaPerSecond() float64
	InactivePageDelta() int64
	InactivePageDeltaPerSecond() float64
	InternalPageDelta() int64
	InternalPageDeltaPerSecond() float64
	JsonDescription(description uint64) objectivec.IObject
	PurgeablePageableDelta() int64
	PurgeablePageableDeltaPerSecond() float64
	PurgeableWiredDelta() int64
	PurgeableWiredDeltaPerSecond() float64
	RealtimePageDelta() int64
	RealtimePageDeltaPerSecond() float64
	SharedRegionPageDelta() int64
	SharedRegionPageDeltaPerSecond() float64
	SpeculativePageDelta() int64
	SpeculativePageDeltaPerSecond() float64
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	SwapPageDelta() int64
	SwapPageDeltaPerSecond() float64
	SwappedPageDelta() int64
	SwappedPageDeltaPerSecond() float64
	TimebaseRatio() float64
	UncompressedInCompressorPageDelta() int64
	UncompressedInCompressorPageDeltaPerSecond() float64
	WirePageDelta() int64
	WirePageDeltaPerSecond() float64
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSVMStatsDeltas) Init() SSVMStatsDeltas {
	rv := objc.SendIfResponds[SSVMStatsDeltas](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSVMStatsDeltas) Autorelease() SSVMStatsDeltas {
	rv := objc.SendIfResponds[SSVMStatsDeltas](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSVMStatsDeltas creates a new SSVMStatsDeltas instance.
func NewSSVMStatsDeltas() SSVMStatsDeltas {
	class := getSSVMStatsDeltasClass()
	rv := objc.SendIfResponds[SSVMStatsDeltas](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSVMStatsDeltas) _initWithCurrentPreviousParent(current objectivec.IObject, previous objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithCurrent:previous:parent:"), current, previous, parent)
	return objectivec.Object{ID: rv}
}

// InitWithCurrentPreviousParent is an exported wrapper for the private method _initWithCurrentPreviousParent.
func (s SSVMStatsDeltas) InitWithCurrentPreviousParent(current objectivec.IObject, previous objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithCurrent:previous:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithCurrent:previous:parent:"}
		return nil, err
	}
	return s._initWithCurrentPreviousParent(current, previous, parent), nil
}

// CanInitWithCurrentPreviousParent reports whether the receiver responds to the private selector _initWithCurrent:previous:parent:.
func (s SSVMStatsDeltas) CanInitWithCurrentPreviousParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithCurrent:previous:parent:"))
}
func (s SSVMStatsDeltas) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSVMStatsDeltas) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSVMStatsDeltas) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSVMStatsDeltas) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSVMStatsDeltas) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSVMStatsDeltas) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSVMStatsDeltas) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSVMStatsDeltas) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSVMStatsDeltas) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSVMStatsDeltas) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSVMStatsDeltas) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSVMStatsDeltas) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSVMStatsDeltas) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSVMStatsDeltas) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSVMStatsDeltas) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}

func (s SSVMStatsDeltas) _parentMetrics() ISSPSMMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parentMetrics"))
	return SSPSMMetricsFromID(objc.ID(rv))
}

// CanParentMetrics reports whether the receiver responds to the private selector _parentMetrics.
func (s SSVMStatsDeltas) CanParentMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics"))
}

// ParentMetrics is an exported wrapper for the private property _parentMetrics.
func (s SSVMStatsDeltas) ParentMetrics() (ISSPSMMetrics, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_parentMetrics"}
	}
	return s._parentMetrics(), nil
}
func (s SSVMStatsDeltas) ActiveExternalPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("activeExternalPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) ActiveExternalPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("activeExternalPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) ActiveInternalPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("activeInternalPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) ActiveInternalPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("activeInternalPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) ActivePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("activePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) ActivePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("activePageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) CompressedInCorePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("compressedInCorePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) CompressedInCorePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("compressedInCorePageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) CompressorPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("compressorPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) CompressorPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("compressorPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSVMStatsDeltas) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSVMStatsDeltas) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSVMStatsDeltas) ExecutableCountDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("executableCountDelta"))
	return rv
}
func (s SSVMStatsDeltas) ExecutableCountDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("executableCountDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) ExternalPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("externalPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) ExternalPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("externalPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) FreePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("freePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) FreePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("freePageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSVMStatsDeltas) InactiveExternalPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("inactiveExternalPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) InactiveExternalPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("inactiveExternalPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) InactiveInternalPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("inactiveInternalPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) InactiveInternalPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("inactiveInternalPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) InactivePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("inactivePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) InactivePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("inactivePageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) InternalPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("internalPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) InternalPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("internalPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) PurgeablePageableDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("purgeablePageableDelta"))
	return rv
}
func (s SSVMStatsDeltas) PurgeablePageableDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("purgeablePageableDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) PurgeableWiredDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("purgeableWiredDelta"))
	return rv
}
func (s SSVMStatsDeltas) PurgeableWiredDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("purgeableWiredDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) RealtimePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("realtimePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) RealtimePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("realtimePageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) SharedRegionPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("sharedRegionPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) SharedRegionPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("sharedRegionPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) SpeculativePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("speculativePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) SpeculativePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("speculativePageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSVMStatsDeltas) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSVMStatsDeltas) SwapPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("swapPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) SwapPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("swapPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) SwappedPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("swappedPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) SwappedPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("swappedPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) UncompressedInCompressorPageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("uncompressedInCompressorPageDelta"))
	return rv
}
func (s SSVMStatsDeltas) UncompressedInCompressorPageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("uncompressedInCompressorPageDeltaPerSecond"))
	return rv
}
func (s SSVMStatsDeltas) WirePageDelta() int64 {
	rv := objc.SendIfResponds[int64](s.ID, objc.Sel("wirePageDelta"))
	return rv
}
func (s SSVMStatsDeltas) WirePageDeltaPerSecond() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("wirePageDeltaPerSecond"))
	return rv
}
