// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSCLPCPackageStatsAggregation] class.
var (
	_SSCLPCPackageStatsAggregationClass     SSCLPCPackageStatsAggregationClass
	_SSCLPCPackageStatsAggregationClassOnce sync.Once
)

func getSSCLPCPackageStatsAggregationClass() SSCLPCPackageStatsAggregationClass {
	_SSCLPCPackageStatsAggregationClassOnce.Do(func() {
		_SSCLPCPackageStatsAggregationClass = SSCLPCPackageStatsAggregationClass{class: objc.GetClass("SSCLPCPackageStatsAggregation")}
	})
	return _SSCLPCPackageStatsAggregationClass
}

// GetSSCLPCPackageStatsAggregationClass returns the class object for SSCLPCPackageStatsAggregation.
func GetSSCLPCPackageStatsAggregationClass() SSCLPCPackageStatsAggregationClass {
	return getSSCLPCPackageStatsAggregationClass()
}

type SSCLPCPackageStatsAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSCLPCPackageStatsAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSCLPCPackageStatsAggregationClass) Alloc() SSCLPCPackageStatsAggregation {
	rv := objc.SendIfResponds[SSCLPCPackageStatsAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSCLPCPackageStatsAggregation._addPackageStatsDurationMs]
//   - [SSCLPCPackageStatsAggregation._cpuSplitWeightedSum]
//   - [SSCLPCPackageStatsAggregation.Set_cpuSplitWeightedSum]
//   - [SSCLPCPackageStatsAggregation._init]
//   - [SSCLPCPackageStatsAggregation._totalDurationMs]
//   - [SSCLPCPackageStatsAggregation.Set_totalDurationMs]
//   - [SSCLPCPackageStatsAggregation.AneMilliJoules]
//   - [SSCLPCPackageStatsAggregation.SetAneMilliJoules]
//   - [SSCLPCPackageStatsAggregation.AverageAneMilliWatts]
//   - [SSCLPCPackageStatsAggregation.AverageCpuMilliWatts]
//   - [SSCLPCPackageStatsAggregation.AverageCpuSplitPercentage]
//   - [SSCLPCPackageStatsAggregation.AverageDcsMilliWatts]
//   - [SSCLPCPackageStatsAggregation.AverageDramMilliWatts]
//   - [SSCLPCPackageStatsAggregation.AverageGpuMilliWatts]
//   - [SSCLPCPackageStatsAggregation.AveragePackageMilliWatts]
//   - [SSCLPCPackageStatsAggregation.ConstrainedMilliSeconds]
//   - [SSCLPCPackageStatsAggregation.SetConstrainedMilliSeconds]
//   - [SSCLPCPackageStatsAggregation.ConstrainedPercentage]
//   - [SSCLPCPackageStatsAggregation.CpuMilliJoules]
//   - [SSCLPCPackageStatsAggregation.SetCpuMilliJoules]
//   - [SSCLPCPackageStatsAggregation.DcsMilliJoules]
//   - [SSCLPCPackageStatsAggregation.SetDcsMilliJoules]
//   - [SSCLPCPackageStatsAggregation.DictionaryRepresentation]
//   - [SSCLPCPackageStatsAggregation.DramMilliJoules]
//   - [SSCLPCPackageStatsAggregation.SetDramMilliJoules]
//   - [SSCLPCPackageStatsAggregation.GpuMilliJoules]
//   - [SSCLPCPackageStatsAggregation.SetGpuMilliJoules]
//   - [SSCLPCPackageStatsAggregation.JsonDescription]
//   - [SSCLPCPackageStatsAggregation.PackageMilliJoules]
//   - [SSCLPCPackageStatsAggregation.SetPackageMilliJoules]
//   - [SSCLPCPackageStatsAggregation.UnconstrainedMilliSeconds]
//   - [SSCLPCPackageStatsAggregation.SetUnconstrainedMilliSeconds]
//   - [SSCLPCPackageStatsAggregation.UnconstrainedPercentage]
//   - [SSCLPCPackageStatsAggregation.DebugDescription]
//   - [SSCLPCPackageStatsAggregation.Description]
//   - [SSCLPCPackageStatsAggregation.Hash]
//   - [SSCLPCPackageStatsAggregation.Superclass]
type SSCLPCPackageStatsAggregation struct {
	objectivec.Object
}

// SSCLPCPackageStatsAggregationFromID constructs a [SSCLPCPackageStatsAggregation] from an objc.ID.
func SSCLPCPackageStatsAggregationFromID(id objc.ID) SSCLPCPackageStatsAggregation {
	return SSCLPCPackageStatsAggregation{objectivec.Object{ID: id}}
}

// Ensure SSCLPCPackageStatsAggregation implements ISSCLPCPackageStatsAggregation.
var _ ISSCLPCPackageStatsAggregation = SSCLPCPackageStatsAggregation{}

// An interface definition for the [SSCLPCPackageStatsAggregation] class.
//
// # Methods
//
//   - [ISSCLPCPackageStatsAggregation._addPackageStatsDurationMs]
//   - [ISSCLPCPackageStatsAggregation._cpuSplitWeightedSum]
//   - [ISSCLPCPackageStatsAggregation.Set_cpuSplitWeightedSum]
//   - [ISSCLPCPackageStatsAggregation._init]
//   - [ISSCLPCPackageStatsAggregation._totalDurationMs]
//   - [ISSCLPCPackageStatsAggregation.Set_totalDurationMs]
//   - [ISSCLPCPackageStatsAggregation.AneMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.SetAneMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.AverageAneMilliWatts]
//   - [ISSCLPCPackageStatsAggregation.AverageCpuMilliWatts]
//   - [ISSCLPCPackageStatsAggregation.AverageCpuSplitPercentage]
//   - [ISSCLPCPackageStatsAggregation.AverageDcsMilliWatts]
//   - [ISSCLPCPackageStatsAggregation.AverageDramMilliWatts]
//   - [ISSCLPCPackageStatsAggregation.AverageGpuMilliWatts]
//   - [ISSCLPCPackageStatsAggregation.AveragePackageMilliWatts]
//   - [ISSCLPCPackageStatsAggregation.ConstrainedMilliSeconds]
//   - [ISSCLPCPackageStatsAggregation.SetConstrainedMilliSeconds]
//   - [ISSCLPCPackageStatsAggregation.ConstrainedPercentage]
//   - [ISSCLPCPackageStatsAggregation.CpuMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.SetCpuMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.DcsMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.SetDcsMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.DictionaryRepresentation]
//   - [ISSCLPCPackageStatsAggregation.DramMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.SetDramMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.GpuMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.SetGpuMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.JsonDescription]
//   - [ISSCLPCPackageStatsAggregation.PackageMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.SetPackageMilliJoules]
//   - [ISSCLPCPackageStatsAggregation.UnconstrainedMilliSeconds]
//   - [ISSCLPCPackageStatsAggregation.SetUnconstrainedMilliSeconds]
//   - [ISSCLPCPackageStatsAggregation.UnconstrainedPercentage]
//   - [ISSCLPCPackageStatsAggregation.DebugDescription]
//   - [ISSCLPCPackageStatsAggregation.Description]
//   - [ISSCLPCPackageStatsAggregation.Hash]
//   - [ISSCLPCPackageStatsAggregation.Superclass]
type ISSCLPCPackageStatsAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_addPackageStatsDurationMs(stats objectivec.IObject, ms float64)
	_cpuSplitWeightedSum() float64
	Set_cpuSplitWeightedSum(value float64)
	_init() objectivec.IObject
	_totalDurationMs() float64
	Set_totalDurationMs(value float64)
	AneMilliJoules() uint64
	SetAneMilliJoules(value uint64)
	AverageAneMilliWatts() float64
	AverageCpuMilliWatts() float64
	AverageCpuSplitPercentage() foundation.NSNumber
	AverageDcsMilliWatts() float64
	AverageDramMilliWatts() float64
	AverageGpuMilliWatts() float64
	AveragePackageMilliWatts() float64
	ConstrainedMilliSeconds() float64
	SetConstrainedMilliSeconds(value float64)
	ConstrainedPercentage() float64
	CpuMilliJoules() uint64
	SetCpuMilliJoules(value uint64)
	DcsMilliJoules() uint64
	SetDcsMilliJoules(value uint64)
	DictionaryRepresentation() objectivec.IObject
	DramMilliJoules() uint64
	SetDramMilliJoules(value uint64)
	GpuMilliJoules() uint64
	SetGpuMilliJoules(value uint64)
	JsonDescription(description uint64) objectivec.IObject
	PackageMilliJoules() uint64
	SetPackageMilliJoules(value uint64)
	UnconstrainedMilliSeconds() uint64
	SetUnconstrainedMilliSeconds(value uint64)
	UnconstrainedPercentage() float64
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSCLPCPackageStatsAggregation) Init() SSCLPCPackageStatsAggregation {
	rv := objc.SendIfResponds[SSCLPCPackageStatsAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSCLPCPackageStatsAggregation) Autorelease() SSCLPCPackageStatsAggregation {
	rv := objc.SendIfResponds[SSCLPCPackageStatsAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSCLPCPackageStatsAggregation creates a new SSCLPCPackageStatsAggregation instance.
func NewSSCLPCPackageStatsAggregation() SSCLPCPackageStatsAggregation {
	class := getSSCLPCPackageStatsAggregationClass()
	rv := objc.SendIfResponds[SSCLPCPackageStatsAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (s SSCLPCPackageStatsAggregation) _addPackageStatsDurationMs(stats objectivec.IObject, ms float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("_addPackageStats:durationMs:"), stats, ms)
}

// AddPackageStatsDurationMs is an exported wrapper for the private method _addPackageStatsDurationMs.
func (s SSCLPCPackageStatsAggregation) AddPackageStatsDurationMs(stats objectivec.IObject, ms float64) error {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_addPackageStats:durationMs:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addPackageStats:durationMs:"}
		return err
	}
	s._addPackageStatsDurationMs(stats, ms)
	return nil
}

// CanAddPackageStatsDurationMs reports whether the receiver responds to the private selector _addPackageStats:durationMs:.
func (s SSCLPCPackageStatsAggregation) CanAddPackageStatsDurationMs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_addPackageStats:durationMs:"))
}
func (s SSCLPCPackageStatsAggregation) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (s SSCLPCPackageStatsAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSCLPCPackageStatsAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}

func (s SSCLPCPackageStatsAggregation) _cpuSplitWeightedSum() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_cpuSplitWeightedSum"))
	return rv
}

// CanCpuSplitWeightedSum reports whether the receiver responds to the private selector _cpuSplitWeightedSum.
func (s SSCLPCPackageStatsAggregation) CanCpuSplitWeightedSum() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_cpuSplitWeightedSum"))
}

// CpuSplitWeightedSum is an exported wrapper for the private property _cpuSplitWeightedSum.
func (s SSCLPCPackageStatsAggregation) CpuSplitWeightedSum() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_cpuSplitWeightedSum")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_cpuSplitWeightedSum"}
	}
	return s._cpuSplitWeightedSum(), nil
}
func (s SSCLPCPackageStatsAggregation) Set_cpuSplitWeightedSum(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_cpuSplitWeightedSum:"), value)
}
func (s SSCLPCPackageStatsAggregation) _totalDurationMs() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_totalDurationMs"))
	return rv
}

// CanTotalDurationMs reports whether the receiver responds to the private selector _totalDurationMs.
func (s SSCLPCPackageStatsAggregation) CanTotalDurationMs() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationMs"))
}

// TotalDurationMs is an exported wrapper for the private property _totalDurationMs.
func (s SSCLPCPackageStatsAggregation) TotalDurationMs() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_totalDurationMs")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_totalDurationMs"}
	}
	return s._totalDurationMs(), nil
}
func (s SSCLPCPackageStatsAggregation) Set_totalDurationMs(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_totalDurationMs:"), value)
}
func (s SSCLPCPackageStatsAggregation) AneMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("aneMilliJoules"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetAneMilliJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setAneMilliJoules:"), value)
}
func (s SSCLPCPackageStatsAggregation) AverageAneMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageAneMilliWatts"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) AverageCpuMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageCpuMilliWatts"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) AverageCpuSplitPercentage() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averageCpuSplitPercentage"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSCLPCPackageStatsAggregation) AverageDcsMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDcsMilliWatts"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) AverageDramMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageDramMilliWatts"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) AverageGpuMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averageGpuMilliWatts"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) AveragePackageMilliWatts() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("averagePackageMilliWatts"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) ConstrainedMilliSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("constrainedMilliSeconds"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetConstrainedMilliSeconds(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setConstrainedMilliSeconds:"), value)
}
func (s SSCLPCPackageStatsAggregation) ConstrainedPercentage() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("constrainedPercentage"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) CpuMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("cpuMilliJoules"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetCpuMilliJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCpuMilliJoules:"), value)
}
func (s SSCLPCPackageStatsAggregation) DcsMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("dcsMilliJoules"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetDcsMilliJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDcsMilliJoules:"), value)
}
func (s SSCLPCPackageStatsAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCLPCPackageStatsAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSCLPCPackageStatsAggregation) DramMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("dramMilliJoules"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetDramMilliJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setDramMilliJoules:"), value)
}
func (s SSCLPCPackageStatsAggregation) GpuMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("gpuMilliJoules"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetGpuMilliJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setGpuMilliJoules:"), value)
}
func (s SSCLPCPackageStatsAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) PackageMilliJoules() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("packageMilliJoules"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetPackageMilliJoules(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPackageMilliJoules:"), value)
}
func (s SSCLPCPackageStatsAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) UnconstrainedMilliSeconds() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("unconstrainedMilliSeconds"))
	return rv
}
func (s SSCLPCPackageStatsAggregation) SetUnconstrainedMilliSeconds(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setUnconstrainedMilliSeconds:"), value)
}
func (s SSCLPCPackageStatsAggregation) UnconstrainedPercentage() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("unconstrainedPercentage"))
	return rv
}
