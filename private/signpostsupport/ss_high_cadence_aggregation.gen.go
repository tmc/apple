// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSHighCadenceAggregation] class.
var (
	_SSHighCadenceAggregationClass     SSHighCadenceAggregationClass
	_SSHighCadenceAggregationClassOnce sync.Once
)

func getSSHighCadenceAggregationClass() SSHighCadenceAggregationClass {
	_SSHighCadenceAggregationClassOnce.Do(func() {
		_SSHighCadenceAggregationClass = SSHighCadenceAggregationClass{class: objc.GetClass("SSHighCadenceAggregation")}
	})
	return _SSHighCadenceAggregationClass
}

// GetSSHighCadenceAggregationClass returns the class object for SSHighCadenceAggregation.
func GetSSHighCadenceAggregationClass() SSHighCadenceAggregationClass {
	return getSSHighCadenceAggregationClass()
}

type SSHighCadenceAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSHighCadenceAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSHighCadenceAggregationClass) Alloc() SSHighCadenceAggregation {
	rv := objc.SendIfResponds[SSHighCadenceAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSHighCadenceAggregation._hasPstrData]
//   - [SSHighCadenceAggregation.Set_hasPstrData]
//   - [SSHighCadenceAggregation._mutableClusterEntries]
//   - [SSHighCadenceAggregation.Set_mutableClusterEntries]
//   - [SSHighCadenceAggregation._mutableSlices]
//   - [SSHighCadenceAggregation.Set_mutableSlices]
//   - [SSHighCadenceAggregation._pstrMilliJoulesAccumulated]
//   - [SSHighCadenceAggregation.Set_pstrMilliJoulesAccumulated]
//   - [SSHighCadenceAggregation._retainSlices]
//   - [SSHighCadenceAggregation.Set_retainSlices]
//   - [SSHighCadenceAggregation.AddHighCadenceMetrics]
//   - [SSHighCadenceAggregation.AveragePstrMilliWatts]
//   - [SSHighCadenceAggregation.ClusterEntries]
//   - [SSHighCadenceAggregation.Count]
//   - [SSHighCadenceAggregation.SetCount]
//   - [SSHighCadenceAggregation.DictionaryRepresentation]
//   - [SSHighCadenceAggregation.EcpuUtilControllerEngagedMilliSeconds]
//   - [SSHighCadenceAggregation.SetEcpuUtilControllerEngagedMilliSeconds]
//   - [SSHighCadenceAggregation.EcpuUtilControllerEngagedPercentage]
//   - [SSHighCadenceAggregation.JsonDescription]
//   - [SSHighCadenceAggregation.PackageStats]
//   - [SSHighCadenceAggregation.SetPackageStats]
//   - [SSHighCadenceAggregation.PstrMilliJoules]
//   - [SSHighCadenceAggregation.SampledTcmbCelsius]
//   - [SSHighCadenceAggregation.SetSampledTcmbCelsius]
//   - [SSHighCadenceAggregation.SampledXpptMilliWatts]
//   - [SSHighCadenceAggregation.SetSampledXpptMilliWatts]
//   - [SSHighCadenceAggregation.Slices]
//   - [SSHighCadenceAggregation.TotalDurationSeconds]
//   - [SSHighCadenceAggregation.SetTotalDurationSeconds]
//   - [SSHighCadenceAggregation.InitRetainingSlices]
//   - [SSHighCadenceAggregation.DebugDescription]
//   - [SSHighCadenceAggregation.Description]
//   - [SSHighCadenceAggregation.Hash]
//   - [SSHighCadenceAggregation.Superclass]
type SSHighCadenceAggregation struct {
	objectivec.Object
}

// SSHighCadenceAggregationFromID constructs a [SSHighCadenceAggregation] from an objc.ID.
func SSHighCadenceAggregationFromID(id objc.ID) SSHighCadenceAggregation {
	return SSHighCadenceAggregation{objectivec.Object{ID: id}}
}

// Ensure SSHighCadenceAggregation implements ISSHighCadenceAggregation.
var _ ISSHighCadenceAggregation = SSHighCadenceAggregation{}

// An interface definition for the [SSHighCadenceAggregation] class.
//
// # Methods
//
//   - [ISSHighCadenceAggregation._hasPstrData]
//   - [ISSHighCadenceAggregation.Set_hasPstrData]
//   - [ISSHighCadenceAggregation._mutableClusterEntries]
//   - [ISSHighCadenceAggregation.Set_mutableClusterEntries]
//   - [ISSHighCadenceAggregation._mutableSlices]
//   - [ISSHighCadenceAggregation.Set_mutableSlices]
//   - [ISSHighCadenceAggregation._pstrMilliJoulesAccumulated]
//   - [ISSHighCadenceAggregation.Set_pstrMilliJoulesAccumulated]
//   - [ISSHighCadenceAggregation._retainSlices]
//   - [ISSHighCadenceAggregation.Set_retainSlices]
//   - [ISSHighCadenceAggregation.AddHighCadenceMetrics]
//   - [ISSHighCadenceAggregation.AveragePstrMilliWatts]
//   - [ISSHighCadenceAggregation.ClusterEntries]
//   - [ISSHighCadenceAggregation.Count]
//   - [ISSHighCadenceAggregation.SetCount]
//   - [ISSHighCadenceAggregation.DictionaryRepresentation]
//   - [ISSHighCadenceAggregation.EcpuUtilControllerEngagedMilliSeconds]
//   - [ISSHighCadenceAggregation.SetEcpuUtilControllerEngagedMilliSeconds]
//   - [ISSHighCadenceAggregation.EcpuUtilControllerEngagedPercentage]
//   - [ISSHighCadenceAggregation.JsonDescription]
//   - [ISSHighCadenceAggregation.PackageStats]
//   - [ISSHighCadenceAggregation.SetPackageStats]
//   - [ISSHighCadenceAggregation.PstrMilliJoules]
//   - [ISSHighCadenceAggregation.SampledTcmbCelsius]
//   - [ISSHighCadenceAggregation.SetSampledTcmbCelsius]
//   - [ISSHighCadenceAggregation.SampledXpptMilliWatts]
//   - [ISSHighCadenceAggregation.SetSampledXpptMilliWatts]
//   - [ISSHighCadenceAggregation.Slices]
//   - [ISSHighCadenceAggregation.TotalDurationSeconds]
//   - [ISSHighCadenceAggregation.SetTotalDurationSeconds]
//   - [ISSHighCadenceAggregation.InitRetainingSlices]
//   - [ISSHighCadenceAggregation.DebugDescription]
//   - [ISSHighCadenceAggregation.Description]
//   - [ISSHighCadenceAggregation.Hash]
//   - [ISSHighCadenceAggregation.Superclass]
type ISSHighCadenceAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_hasPstrData() bool
	Set_hasPstrData(value bool)
	_mutableClusterEntries() foundation.INSArray
	Set_mutableClusterEntries(value foundation.INSArray)
	_mutableSlices() foundation.INSArray
	Set_mutableSlices(value foundation.INSArray)
	_pstrMilliJoulesAccumulated() float64
	Set_pstrMilliJoulesAccumulated(value float64)
	_retainSlices() bool
	Set_retainSlices(value bool)
	AddHighCadenceMetrics(metrics objectivec.IObject)
	AveragePstrMilliWatts() foundation.NSNumber
	ClusterEntries() foundation.INSArray
	Count() uint64
	SetCount(value uint64)
	DictionaryRepresentation() objectivec.IObject
	EcpuUtilControllerEngagedMilliSeconds() float64
	SetEcpuUtilControllerEngagedMilliSeconds(value float64)
	EcpuUtilControllerEngagedPercentage() float64
	JsonDescription(description uint64) objectivec.IObject
	PackageStats() ISSCLPCPackageStatsAggregation
	SetPackageStats(value ISSCLPCPackageStatsAggregation)
	PstrMilliJoules() foundation.NSNumber
	SampledTcmbCelsius() ISignpostSupportValueStats
	SetSampledTcmbCelsius(value ISignpostSupportValueStats)
	SampledXpptMilliWatts() ISignpostSupportValueStats
	SetSampledXpptMilliWatts(value ISignpostSupportValueStats)
	Slices() foundation.INSArray
	TotalDurationSeconds() float64
	SetTotalDurationSeconds(value float64)
	InitRetainingSlices(slices bool) SSHighCadenceAggregation
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSHighCadenceAggregation) Init() SSHighCadenceAggregation {
	rv := objc.SendIfResponds[SSHighCadenceAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSHighCadenceAggregation) Autorelease() SSHighCadenceAggregation {
	rv := objc.SendIfResponds[SSHighCadenceAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSHighCadenceAggregation creates a new SSHighCadenceAggregation instance.
func NewSSHighCadenceAggregation() SSHighCadenceAggregation {
	class := getSSHighCadenceAggregationClass()
	rv := objc.SendIfResponds[SSHighCadenceAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSHighCadenceAggregationRetainingSlices(slices bool) SSHighCadenceAggregation {
	instance := getSSHighCadenceAggregationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initRetainingSlices:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSHighCadenceAggregation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initRetainingSlices:"), slices)
	return SSHighCadenceAggregationFromID(rv)
}

func (s SSHighCadenceAggregation) AddHighCadenceMetrics(metrics objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addHighCadenceMetrics:"), metrics)
}
func (s SSHighCadenceAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSHighCadenceAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSHighCadenceAggregation) InitRetainingSlices(slices bool) SSHighCadenceAggregation {
	rv := objc.SendIfResponds[SSHighCadenceAggregation](s.ID, objc.Sel("initRetainingSlices:"), slices)
	return rv
}

func (s SSHighCadenceAggregation) _hasPstrData() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_hasPstrData"))
	return rv
}

// CanHasPstrData reports whether the receiver responds to the private selector _hasPstrData.
func (s SSHighCadenceAggregation) CanHasPstrData() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_hasPstrData"))
}

// HasPstrData is an exported wrapper for the private property _hasPstrData.
func (s SSHighCadenceAggregation) HasPstrData() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_hasPstrData")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_hasPstrData"}
	}
	return s._hasPstrData(), nil
}
func (s SSHighCadenceAggregation) Set_hasPstrData(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_hasPstrData:"), value)
}
func (s SSHighCadenceAggregation) _mutableClusterEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableClusterEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// CanMutableClusterEntries reports whether the receiver responds to the private selector _mutableClusterEntries.
func (s SSHighCadenceAggregation) CanMutableClusterEntries() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableClusterEntries"))
}

// MutableClusterEntries is an exported wrapper for the private property _mutableClusterEntries.
func (s SSHighCadenceAggregation) MutableClusterEntries() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableClusterEntries")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableClusterEntries"}
	}
	return s._mutableClusterEntries(), nil
}
func (s SSHighCadenceAggregation) Set_mutableClusterEntries(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableClusterEntries:"), value)
}
func (s SSHighCadenceAggregation) _mutableSlices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableSlices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// CanMutableSlices reports whether the receiver responds to the private selector _mutableSlices.
func (s SSHighCadenceAggregation) CanMutableSlices() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableSlices"))
}

// MutableSlices is an exported wrapper for the private property _mutableSlices.
func (s SSHighCadenceAggregation) MutableSlices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableSlices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableSlices"}
	}
	return s._mutableSlices(), nil
}
func (s SSHighCadenceAggregation) Set_mutableSlices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableSlices:"), value)
}
func (s SSHighCadenceAggregation) _pstrMilliJoulesAccumulated() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("_pstrMilliJoulesAccumulated"))
	return rv
}

// CanPstrMilliJoulesAccumulated reports whether the receiver responds to the private selector _pstrMilliJoulesAccumulated.
func (s SSHighCadenceAggregation) CanPstrMilliJoulesAccumulated() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_pstrMilliJoulesAccumulated"))
}

// PstrMilliJoulesAccumulated is an exported wrapper for the private property _pstrMilliJoulesAccumulated.
func (s SSHighCadenceAggregation) PstrMilliJoulesAccumulated() (float64, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_pstrMilliJoulesAccumulated")) {
		return 0.0, &objc.UnrecognizedSelectorError{Selector: "_pstrMilliJoulesAccumulated"}
	}
	return s._pstrMilliJoulesAccumulated(), nil
}
func (s SSHighCadenceAggregation) Set_pstrMilliJoulesAccumulated(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_pstrMilliJoulesAccumulated:"), value)
}
func (s SSHighCadenceAggregation) _retainSlices() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_retainSlices"))
	return rv
}

// CanRetainSlices reports whether the receiver responds to the private selector _retainSlices.
func (s SSHighCadenceAggregation) CanRetainSlices() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_retainSlices"))
}

// RetainSlices is an exported wrapper for the private property _retainSlices.
func (s SSHighCadenceAggregation) RetainSlices() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_retainSlices")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_retainSlices"}
	}
	return s._retainSlices(), nil
}
func (s SSHighCadenceAggregation) Set_retainSlices(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_retainSlices:"), value)
}
func (s SSHighCadenceAggregation) AveragePstrMilliWatts() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("averagePstrMilliWatts"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) ClusterEntries() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("clusterEntries"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SSHighCadenceAggregation) SetCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCount:"), value)
}
func (s SSHighCadenceAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSHighCadenceAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSHighCadenceAggregation) EcpuUtilControllerEngagedMilliSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("ecpuUtilControllerEngagedMilliSeconds"))
	return rv
}
func (s SSHighCadenceAggregation) SetEcpuUtilControllerEngagedMilliSeconds(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setEcpuUtilControllerEngagedMilliSeconds:"), value)
}
func (s SSHighCadenceAggregation) EcpuUtilControllerEngagedPercentage() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("ecpuUtilControllerEngagedPercentage"))
	return rv
}
func (s SSHighCadenceAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSHighCadenceAggregation) PackageStats() ISSCLPCPackageStatsAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("packageStats"))
	return SSCLPCPackageStatsAggregationFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) SetPackageStats(value ISSCLPCPackageStatsAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setPackageStats:"), value)
}
func (s SSHighCadenceAggregation) PstrMilliJoules() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("pstrMilliJoules"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) SampledTcmbCelsius() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sampledTcmbCelsius"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) SetSampledTcmbCelsius(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSampledTcmbCelsius:"), value)
}
func (s SSHighCadenceAggregation) SampledXpptMilliWatts() ISignpostSupportValueStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("sampledXpptMilliWatts"))
	return SignpostSupportValueStatsFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) SetSampledXpptMilliWatts(value ISignpostSupportValueStats) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setSampledXpptMilliWatts:"), value)
}
func (s SSHighCadenceAggregation) Slices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("slices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSHighCadenceAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSHighCadenceAggregation) TotalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationSeconds"))
	return rv
}
func (s SSHighCadenceAggregation) SetTotalDurationSeconds(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTotalDurationSeconds:"), value)
}
