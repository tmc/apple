// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSMediumCadenceAggregation] class.
var (
	_SSMediumCadenceAggregationClass     SSMediumCadenceAggregationClass
	_SSMediumCadenceAggregationClassOnce sync.Once
)

func getSSMediumCadenceAggregationClass() SSMediumCadenceAggregationClass {
	_SSMediumCadenceAggregationClassOnce.Do(func() {
		_SSMediumCadenceAggregationClass = SSMediumCadenceAggregationClass{class: objc.GetClass("SSMediumCadenceAggregation")}
	})
	return _SSMediumCadenceAggregationClass
}

// GetSSMediumCadenceAggregationClass returns the class object for SSMediumCadenceAggregation.
func GetSSMediumCadenceAggregationClass() SSMediumCadenceAggregationClass {
	return getSSMediumCadenceAggregationClass()
}

type SSMediumCadenceAggregationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSMediumCadenceAggregationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSMediumCadenceAggregationClass) Alloc() SSMediumCadenceAggregation {
	rv := objc.SendIfResponds[SSMediumCadenceAggregation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSMediumCadenceAggregation._mutableGpuPerfStates]
//   - [SSMediumCadenceAggregation.Set_mutableGpuPerfStates]
//   - [SSMediumCadenceAggregation._mutableGpuPowerControllerStates]
//   - [SSMediumCadenceAggregation.Set_mutableGpuPowerControllerStates]
//   - [SSMediumCadenceAggregation._mutableGpuSwPerfStates]
//   - [SSMediumCadenceAggregation.Set_mutableGpuSwPerfStates]
//   - [SSMediumCadenceAggregation._mutableSlices]
//   - [SSMediumCadenceAggregation.Set_mutableSlices]
//   - [SSMediumCadenceAggregation._retainSlices]
//   - [SSMediumCadenceAggregation.Set_retainSlices]
//   - [SSMediumCadenceAggregation.AddMediumCadenceMetrics]
//   - [SSMediumCadenceAggregation.Count]
//   - [SSMediumCadenceAggregation.SetCount]
//   - [SSMediumCadenceAggregation.DictionaryRepresentation]
//   - [SSMediumCadenceAggregation.GpuPerfStates]
//   - [SSMediumCadenceAggregation.GpuPowerControllerStates]
//   - [SSMediumCadenceAggregation.GpuSwPerfStates]
//   - [SSMediumCadenceAggregation.JsonDescription]
//   - [SSMediumCadenceAggregation.Slices]
//   - [SSMediumCadenceAggregation.TotalDurationSeconds]
//   - [SSMediumCadenceAggregation.SetTotalDurationSeconds]
//   - [SSMediumCadenceAggregation.VmStats]
//   - [SSMediumCadenceAggregation.SetVmStats]
//   - [SSMediumCadenceAggregation.InitRetainingSlices]
//   - [SSMediumCadenceAggregation.DebugDescription]
//   - [SSMediumCadenceAggregation.Description]
//   - [SSMediumCadenceAggregation.Hash]
//   - [SSMediumCadenceAggregation.Superclass]
type SSMediumCadenceAggregation struct {
	objectivec.Object
}

// SSMediumCadenceAggregationFromID constructs a [SSMediumCadenceAggregation] from an objc.ID.
func SSMediumCadenceAggregationFromID(id objc.ID) SSMediumCadenceAggregation {
	return SSMediumCadenceAggregation{objectivec.Object{ID: id}}
}

// Ensure SSMediumCadenceAggregation implements ISSMediumCadenceAggregation.
var _ ISSMediumCadenceAggregation = SSMediumCadenceAggregation{}

// An interface definition for the [SSMediumCadenceAggregation] class.
//
// # Methods
//
//   - [ISSMediumCadenceAggregation._mutableGpuPerfStates]
//   - [ISSMediumCadenceAggregation.Set_mutableGpuPerfStates]
//   - [ISSMediumCadenceAggregation._mutableGpuPowerControllerStates]
//   - [ISSMediumCadenceAggregation.Set_mutableGpuPowerControllerStates]
//   - [ISSMediumCadenceAggregation._mutableGpuSwPerfStates]
//   - [ISSMediumCadenceAggregation.Set_mutableGpuSwPerfStates]
//   - [ISSMediumCadenceAggregation._mutableSlices]
//   - [ISSMediumCadenceAggregation.Set_mutableSlices]
//   - [ISSMediumCadenceAggregation._retainSlices]
//   - [ISSMediumCadenceAggregation.Set_retainSlices]
//   - [ISSMediumCadenceAggregation.AddMediumCadenceMetrics]
//   - [ISSMediumCadenceAggregation.Count]
//   - [ISSMediumCadenceAggregation.SetCount]
//   - [ISSMediumCadenceAggregation.DictionaryRepresentation]
//   - [ISSMediumCadenceAggregation.GpuPerfStates]
//   - [ISSMediumCadenceAggregation.GpuPowerControllerStates]
//   - [ISSMediumCadenceAggregation.GpuSwPerfStates]
//   - [ISSMediumCadenceAggregation.JsonDescription]
//   - [ISSMediumCadenceAggregation.Slices]
//   - [ISSMediumCadenceAggregation.TotalDurationSeconds]
//   - [ISSMediumCadenceAggregation.SetTotalDurationSeconds]
//   - [ISSMediumCadenceAggregation.VmStats]
//   - [ISSMediumCadenceAggregation.SetVmStats]
//   - [ISSMediumCadenceAggregation.InitRetainingSlices]
//   - [ISSMediumCadenceAggregation.DebugDescription]
//   - [ISSMediumCadenceAggregation.Description]
//   - [ISSMediumCadenceAggregation.Hash]
//   - [ISSMediumCadenceAggregation.Superclass]
type ISSMediumCadenceAggregation interface {
	objectivec.IObject

	// Topic: Methods

	_mutableGpuPerfStates() foundation.INSDictionary
	Set_mutableGpuPerfStates(value foundation.INSDictionary)
	_mutableGpuPowerControllerStates() foundation.INSDictionary
	Set_mutableGpuPowerControllerStates(value foundation.INSDictionary)
	_mutableGpuSwPerfStates() foundation.INSDictionary
	Set_mutableGpuSwPerfStates(value foundation.INSDictionary)
	_mutableSlices() foundation.INSArray
	Set_mutableSlices(value foundation.INSArray)
	_retainSlices() bool
	Set_retainSlices(value bool)
	AddMediumCadenceMetrics(metrics objectivec.IObject)
	Count() uint64
	SetCount(value uint64)
	DictionaryRepresentation() objectivec.IObject
	GpuPerfStates() foundation.INSDictionary
	GpuPowerControllerStates() foundation.INSDictionary
	GpuSwPerfStates() foundation.INSDictionary
	JsonDescription(description uint64) objectivec.IObject
	Slices() foundation.INSArray
	TotalDurationSeconds() float64
	SetTotalDurationSeconds(value float64)
	VmStats() ISSVMStatsAggregation
	SetVmStats(value ISSVMStatsAggregation)
	InitRetainingSlices(slices bool) SSMediumCadenceAggregation
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (s SSMediumCadenceAggregation) Init() SSMediumCadenceAggregation {
	rv := objc.SendIfResponds[SSMediumCadenceAggregation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSMediumCadenceAggregation) Autorelease() SSMediumCadenceAggregation {
	rv := objc.SendIfResponds[SSMediumCadenceAggregation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSMediumCadenceAggregation creates a new SSMediumCadenceAggregation instance.
func NewSSMediumCadenceAggregation() SSMediumCadenceAggregation {
	class := getSSMediumCadenceAggregationClass()
	rv := objc.SendIfResponds[SSMediumCadenceAggregation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSMediumCadenceAggregationRetainingSlices(slices bool) SSMediumCadenceAggregation {
	instance := getSSMediumCadenceAggregationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initRetainingSlices:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSMediumCadenceAggregation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initRetainingSlices:"), slices)
	return SSMediumCadenceAggregationFromID(rv)
}

func (s SSMediumCadenceAggregation) AddMediumCadenceMetrics(metrics objectivec.IObject) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("addMediumCadenceMetrics:"), metrics)
}
func (s SSMediumCadenceAggregation) DictionaryRepresentation() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("dictionaryRepresentation"))
	return objectivec.Object{ID: rv}
}
func (s SSMediumCadenceAggregation) JsonDescription(description uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("jsonDescription:"), description)
	return objectivec.Object{ID: rv}
}
func (s SSMediumCadenceAggregation) InitRetainingSlices(slices bool) SSMediumCadenceAggregation {
	rv := objc.SendIfResponds[SSMediumCadenceAggregation](s.ID, objc.Sel("initRetainingSlices:"), slices)
	return rv
}

func (s SSMediumCadenceAggregation) _mutableGpuPerfStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableGpuPerfStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanMutableGpuPerfStates reports whether the receiver responds to the private selector _mutableGpuPerfStates.
func (s SSMediumCadenceAggregation) CanMutableGpuPerfStates() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableGpuPerfStates"))
}

// MutableGpuPerfStates is an exported wrapper for the private property _mutableGpuPerfStates.
func (s SSMediumCadenceAggregation) MutableGpuPerfStates() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableGpuPerfStates")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableGpuPerfStates"}
	}
	return s._mutableGpuPerfStates(), nil
}
func (s SSMediumCadenceAggregation) Set_mutableGpuPerfStates(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableGpuPerfStates:"), value)
}
func (s SSMediumCadenceAggregation) _mutableGpuPowerControllerStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableGpuPowerControllerStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanMutableGpuPowerControllerStates reports whether the receiver responds to the private selector _mutableGpuPowerControllerStates.
func (s SSMediumCadenceAggregation) CanMutableGpuPowerControllerStates() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableGpuPowerControllerStates"))
}

// MutableGpuPowerControllerStates is an exported wrapper for the private property _mutableGpuPowerControllerStates.
func (s SSMediumCadenceAggregation) MutableGpuPowerControllerStates() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableGpuPowerControllerStates")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableGpuPowerControllerStates"}
	}
	return s._mutableGpuPowerControllerStates(), nil
}
func (s SSMediumCadenceAggregation) Set_mutableGpuPowerControllerStates(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableGpuPowerControllerStates:"), value)
}
func (s SSMediumCadenceAggregation) _mutableGpuSwPerfStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableGpuSwPerfStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// CanMutableGpuSwPerfStates reports whether the receiver responds to the private selector _mutableGpuSwPerfStates.
func (s SSMediumCadenceAggregation) CanMutableGpuSwPerfStates() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableGpuSwPerfStates"))
}

// MutableGpuSwPerfStates is an exported wrapper for the private property _mutableGpuSwPerfStates.
func (s SSMediumCadenceAggregation) MutableGpuSwPerfStates() (foundation.INSDictionary, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableGpuSwPerfStates")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableGpuSwPerfStates"}
	}
	return s._mutableGpuSwPerfStates(), nil
}
func (s SSMediumCadenceAggregation) Set_mutableGpuSwPerfStates(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableGpuSwPerfStates:"), value)
}
func (s SSMediumCadenceAggregation) _mutableSlices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("_mutableSlices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// CanMutableSlices reports whether the receiver responds to the private selector _mutableSlices.
func (s SSMediumCadenceAggregation) CanMutableSlices() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_mutableSlices"))
}

// MutableSlices is an exported wrapper for the private property _mutableSlices.
func (s SSMediumCadenceAggregation) MutableSlices() (foundation.INSArray, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_mutableSlices")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_mutableSlices"}
	}
	return s._mutableSlices(), nil
}
func (s SSMediumCadenceAggregation) Set_mutableSlices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_mutableSlices:"), value)
}
func (s SSMediumCadenceAggregation) _retainSlices() bool {
	rv := objc.SendIfResponds[bool](s.ID, objc.Sel("_retainSlices"))
	return rv
}

// CanRetainSlices reports whether the receiver responds to the private selector _retainSlices.
func (s SSMediumCadenceAggregation) CanRetainSlices() bool {
	return objc.RespondsToSelector(s.ID, objc.Sel("_retainSlices"))
}

// RetainSlices is an exported wrapper for the private property _retainSlices.
func (s SSMediumCadenceAggregation) RetainSlices() (bool, error) {
	if !objc.RespondsToSelector(s.ID, objc.Sel("_retainSlices")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_retainSlices"}
	}
	return s._retainSlices(), nil
}
func (s SSMediumCadenceAggregation) Set_retainSlices(value bool) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("set_retainSlices:"), value)
}
func (s SSMediumCadenceAggregation) Count() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("count"))
	return rv
}
func (s SSMediumCadenceAggregation) SetCount(value uint64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setCount:"), value)
}
func (s SSMediumCadenceAggregation) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSMediumCadenceAggregation) Description() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (s SSMediumCadenceAggregation) GpuPerfStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuPerfStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSMediumCadenceAggregation) GpuPowerControllerStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuPowerControllerStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSMediumCadenceAggregation) GpuSwPerfStates() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuSwPerfStates"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (s SSMediumCadenceAggregation) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("hash"))
	return rv
}
func (s SSMediumCadenceAggregation) Slices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("slices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSMediumCadenceAggregation) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](s.ID, objc.Sel("superclass"))
	return rv
}
func (s SSMediumCadenceAggregation) TotalDurationSeconds() float64 {
	rv := objc.SendIfResponds[float64](s.ID, objc.Sel("totalDurationSeconds"))
	return rv
}
func (s SSMediumCadenceAggregation) SetTotalDurationSeconds(value float64) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setTotalDurationSeconds:"), value)
}
func (s SSMediumCadenceAggregation) VmStats() ISSVMStatsAggregation {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("vmStats"))
	return SSVMStatsAggregationFromID(objc.ID(rv))
}
func (s SSMediumCadenceAggregation) SetVmStats(value ISSVMStatsAggregation) {
	objc.SendIfResponds[struct{}](s.ID, objc.Sel("setVmStats:"), value)
}
