// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCLPCPackageStats] class.
var (
	_SSCLPCPackageStatsClass     SSCLPCPackageStatsClass
	_SSCLPCPackageStatsClassOnce sync.Once
)

func getSSCLPCPackageStatsClass() SSCLPCPackageStatsClass {
	_SSCLPCPackageStatsClassOnce.Do(func() {
		_SSCLPCPackageStatsClass = SSCLPCPackageStatsClass{class: objc.GetClass("SSCLPCPackageStats")}
	})
	return _SSCLPCPackageStatsClass
}

// GetSSCLPCPackageStatsClass returns the class object for SSCLPCPackageStats.
func GetSSCLPCPackageStatsClass() SSCLPCPackageStatsClass {
	return getSSCLPCPackageStatsClass()
}

type SSCLPCPackageStatsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCLPCPackageStatsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCLPCPackageStatsClass) Alloc() SSCLPCPackageStats {
	rv := objc.SendIfResponds[SSCLPCPackageStats](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCLPCPackageStats._initWithFBParent]
//   - [SSCLPCPackageStats._parentMetrics]
//   - [SSCLPCPackageStats.AverageAneMilliWatts]
//   - [SSCLPCPackageStats.AverageCpuMilliWatts]
//   - [SSCLPCPackageStats.AverageCpuSplitPercentage]
//   - [SSCLPCPackageStats.AverageDcsMilliWatts]
//   - [SSCLPCPackageStats.AverageDramMilliWatts]
//   - [SSCLPCPackageStats.AverageGpuMilliWatts]
//   - [SSCLPCPackageStats.AveragePackageMilliWatts]
//   - [SSCLPCPackageStats.DeltaAneMilliJoules]
//   - [SSCLPCPackageStats.DeltaCpuMilliJoules]
//   - [SSCLPCPackageStats.DeltaDcsMilliJoules]
//   - [SSCLPCPackageStats.DeltaDramMilliJoules]
//   - [SSCLPCPackageStats.DeltaGpuMilliJoules]
//   - [SSCLPCPackageStats.DeltaPackageMilliJoules]
//   - [SSCLPCPackageStats.DictionaryRepresentation]
//   - [SSCLPCPackageStats.DurationMachContinuousTime]
//   - [SSCLPCPackageStats.DurationMs]
//   - [SSCLPCPackageStats.DurationNanoseconds]
//   - [SSCLPCPackageStats.DurationSeconds]
//   - [SSCLPCPackageStats.EndDate]
//   - [SSCLPCPackageStats.EndMachContinuousTime]
//   - [SSCLPCPackageStats.EndMs]
//   - [SSCLPCPackageStats.EndNanoseconds]
//   - [SSCLPCPackageStats.EndSeconds]
//   - [SSCLPCPackageStats.JsonDescription]
//   - [SSCLPCPackageStats.SampledPackageTarget100msMilliWatts]
//   - [SSCLPCPackageStats.SampledPackageTarget1sMilliWatts]
//   - [SSCLPCPackageStats.StartDate]
//   - [SSCLPCPackageStats.StartMachContinuousTime]
//   - [SSCLPCPackageStats.StartMs]
//   - [SSCLPCPackageStats.StartNanoseconds]
//   - [SSCLPCPackageStats.StartSeconds]
//   - [SSCLPCPackageStats.TimebaseRatio]
//   - [SSCLPCPackageStats.UnconstrainedMilliSeconds]
//   - [SSCLPCPackageStats.DebugDescription]
//   - [SSCLPCPackageStats.Description]
//   - [SSCLPCPackageStats.Hash]
//   - [SSCLPCPackageStats.Superclass]
type SSCLPCPackageStats struct {
	objectivec.Object
}

// SSCLPCPackageStatsFromID constructs a [SSCLPCPackageStats] from an objc.ID.
func SSCLPCPackageStatsFromID(id objc.ID) SSCLPCPackageStats {
	return SSCLPCPackageStats{objectivec.Object{ID: id}}
}

// Ensure SSCLPCPackageStats implements ISSCLPCPackageStats.
var _ ISSCLPCPackageStats = SSCLPCPackageStats{}

// An interface definition for the [SSCLPCPackageStats] class.
//
// # Methods
//
//   - [ISSCLPCPackageStats._initWithFBParent]
//   - [ISSCLPCPackageStats._parentMetrics]
//   - [ISSCLPCPackageStats.AverageAneMilliWatts]
//   - [ISSCLPCPackageStats.AverageCpuMilliWatts]
//   - [ISSCLPCPackageStats.AverageCpuSplitPercentage]
//   - [ISSCLPCPackageStats.AverageDcsMilliWatts]
//   - [ISSCLPCPackageStats.AverageDramMilliWatts]
//   - [ISSCLPCPackageStats.AverageGpuMilliWatts]
//   - [ISSCLPCPackageStats.AveragePackageMilliWatts]
//   - [ISSCLPCPackageStats.DeltaAneMilliJoules]
//   - [ISSCLPCPackageStats.DeltaCpuMilliJoules]
//   - [ISSCLPCPackageStats.DeltaDcsMilliJoules]
//   - [ISSCLPCPackageStats.DeltaDramMilliJoules]
//   - [ISSCLPCPackageStats.DeltaGpuMilliJoules]
//   - [ISSCLPCPackageStats.DeltaPackageMilliJoules]
//   - [ISSCLPCPackageStats.DictionaryRepresentation]
//   - [ISSCLPCPackageStats.DurationMachContinuousTime]
//   - [ISSCLPCPackageStats.DurationMs]
//   - [ISSCLPCPackageStats.DurationNanoseconds]
//   - [ISSCLPCPackageStats.DurationSeconds]
//   - [ISSCLPCPackageStats.EndDate]
//   - [ISSCLPCPackageStats.EndMachContinuousTime]
//   - [ISSCLPCPackageStats.EndMs]
//   - [ISSCLPCPackageStats.EndNanoseconds]
//   - [ISSCLPCPackageStats.EndSeconds]
//   - [ISSCLPCPackageStats.JsonDescription]
//   - [ISSCLPCPackageStats.SampledPackageTarget100msMilliWatts]
//   - [ISSCLPCPackageStats.SampledPackageTarget1sMilliWatts]
//   - [ISSCLPCPackageStats.StartDate]
//   - [ISSCLPCPackageStats.StartMachContinuousTime]
//   - [ISSCLPCPackageStats.StartMs]
//   - [ISSCLPCPackageStats.StartNanoseconds]
//   - [ISSCLPCPackageStats.StartSeconds]
//   - [ISSCLPCPackageStats.TimebaseRatio]
//   - [ISSCLPCPackageStats.UnconstrainedMilliSeconds]
//   - [ISSCLPCPackageStats.DebugDescription]
//   - [ISSCLPCPackageStats.Description]
//   - [ISSCLPCPackageStats.Hash]
//   - [ISSCLPCPackageStats.Superclass]
type ISSCLPCPackageStats interface {
	objectivec.IObject

	// Topic: Methods

	_initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject
	_parentMetrics() ISSPSMMetrics
	AverageAneMilliWatts() float64
	AverageCpuMilliWatts() float64
	AverageCpuSplitPercentage() foundation.NSNumber
	AverageDcsMilliWatts() float64
	AverageDramMilliWatts() float64
	AverageGpuMilliWatts() float64
	AveragePackageMilliWatts() float64
	DeltaAneMilliJoules() uint64
	DeltaCpuMilliJoules() uint64
	DeltaDcsMilliJoules() uint64
	DeltaDramMilliJoules() uint64
	DeltaGpuMilliJoules() uint64
	DeltaPackageMilliJoules() uint64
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
	JsonDescription(description uint64) objectivec.IObject
	SampledPackageTarget100msMilliWatts() uint64
	SampledPackageTarget1sMilliWatts() uint64
	StartDate() foundation.NSDate
	StartMachContinuousTime() uint64
	StartMs() float64
	StartNanoseconds() uint64
	StartSeconds() float64
	TimebaseRatio() float64
	UnconstrainedMilliSeconds() uint32
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCLPCPackageStats) Init() SSCLPCPackageStats {
	rv := objc.SendIfResponds[SSCLPCPackageStats](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCLPCPackageStats) Autorelease() SSCLPCPackageStats {
	rv := objc.SendIfResponds[SSCLPCPackageStats](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCLPCPackageStats creates a new SSCLPCPackageStats instance.
func NewSSCLPCPackageStats() SSCLPCPackageStats {
	class := getSSCLPCPackageStatsClass()
	rv := objc.SendIfResponds[SSCLPCPackageStats](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSCLPCPackageStats) _initWithFBParent(fb objectivec.IObject, parent objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_initWithFB:parent:"), fb, parent)
	return objectivec.Object{ID: rv}
}

// InitWithFBParent is an exported wrapper for the private method _initWithFBParent.
func (s SSCLPCPackageStats) InitWithFBParent(fb objectivec.IObject, parent objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithFB:parent:"}
		return nil, err
	}
	return s._initWithFBParent(fb, parent), nil
}

// CanInitWithFBParent reports whether the receiver responds to the private selector _initWithFB:parent:.
func (s SSCLPCPackageStats) CanInitWithFBParent() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_initWithFB:parent:"))
}
func (s SSCLPCPackageStats) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCLPCPackageStats) DurationMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationMachContinuousTime"))
	return rv
}
func (s SSCLPCPackageStats) DurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("durationMs"))
	return rv
}
func (s SSCLPCPackageStats) DurationNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("durationNanoseconds"))
	return rv
}
func (s SSCLPCPackageStats) DurationSeconds() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("durationSeconds"))
	return rv
}
func (s SSCLPCPackageStats) EndMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endMachContinuousTime"))
	return rv
}
func (s SSCLPCPackageStats) EndMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endMs"))
	return rv
}
func (s SSCLPCPackageStats) EndNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("endNanoseconds"))
	return rv
}
func (s SSCLPCPackageStats) EndSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("endSeconds"))
	return rv
}
func (s SSCLPCPackageStats) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSCLPCPackageStats) StartMachContinuousTime() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startMachContinuousTime"))
	return rv
}
func (s SSCLPCPackageStats) StartMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startMs"))
	return rv
}
func (s SSCLPCPackageStats) StartNanoseconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("startNanoseconds"))
	return rv
}
func (s SSCLPCPackageStats) StartSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("startSeconds"))
	return rv
}
func (s SSCLPCPackageStats) TimebaseRatio() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("timebaseRatio"))
	return rv
}

func (s SSCLPCPackageStats) _parentMetrics() ISSPSMMetrics {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_parentMetrics"))
	return SSPSMMetricsFromID(objc.ID(rv))
}

// CanParentMetrics reports whether the receiver responds to the private selector _parentMetrics.
func (s SSCLPCPackageStats) CanParentMetrics() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics"))
}

// ParentMetrics is an exported wrapper for the private property _parentMetrics.
func (s SSCLPCPackageStats) ParentMetrics() (ISSPSMMetrics, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_parentMetrics")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_parentMetrics"}
	}
	return s._parentMetrics(), nil
}
func (s SSCLPCPackageStats) AverageAneMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageAneMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) AverageCpuMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageCpuMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) AverageCpuSplitPercentage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averageCpuSplitPercentage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCLPCPackageStats) AverageDcsMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDcsMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) AverageDramMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDramMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) AverageGpuMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageGpuMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) AveragePackageMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averagePackageMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCLPCPackageStats) DeltaAneMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("deltaAneMilliJoules"))
	return rv
}
func (s SSCLPCPackageStats) DeltaCpuMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("deltaCpuMilliJoules"))
	return rv
}
func (s SSCLPCPackageStats) DeltaDcsMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("deltaDcsMilliJoules"))
	return rv
}
func (s SSCLPCPackageStats) DeltaDramMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("deltaDramMilliJoules"))
	return rv
}
func (s SSCLPCPackageStats) DeltaGpuMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("deltaGpuMilliJoules"))
	return rv
}
func (s SSCLPCPackageStats) DeltaPackageMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("deltaPackageMilliJoules"))
	return rv
}
func (s SSCLPCPackageStats) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCLPCPackageStats) EndDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("endDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCLPCPackageStats) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCLPCPackageStats) SampledPackageTarget100msMilliWatts() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("sampledPackageTarget100msMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) SampledPackageTarget1sMilliWatts() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("sampledPackageTarget1sMilliWatts"))
	return rv
}
func (s SSCLPCPackageStats) StartDate() foundation.NSDate {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("startDate"))
	return foundation.NSDateFromID(objc.ID(rv))
}
func (s SSCLPCPackageStats) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCLPCPackageStats) UnconstrainedMilliSeconds() uint32 {
	rv := objc.SendIfResponds[uint32](s.ID, objc.Sel("unconstrainedMilliSeconds"))
	return rv
}
