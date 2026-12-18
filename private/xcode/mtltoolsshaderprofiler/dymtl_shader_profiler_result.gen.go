// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLShaderProfilerResult] class.
var (
	_DYMTLShaderProfilerResultClass     DYMTLShaderProfilerResultClass
	_DYMTLShaderProfilerResultClassOnce sync.Once
)

func getDYMTLShaderProfilerResultClass() DYMTLShaderProfilerResultClass {
	_DYMTLShaderProfilerResultClassOnce.Do(func() {
		_DYMTLShaderProfilerResultClass = DYMTLShaderProfilerResultClass{class: objc.GetClass("DYMTLShaderProfilerResult")}
	})
	return _DYMTLShaderProfilerResultClass
}

// GetDYMTLShaderProfilerResultClass returns the class object for DYMTLShaderProfilerResult.
func GetDYMTLShaderProfilerResultClass() DYMTLShaderProfilerResultClass {
	return getDYMTLShaderProfilerResultClass()
}

type DYMTLShaderProfilerResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLShaderProfilerResultClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLShaderProfilerResultClass) Alloc() DYMTLShaderProfilerResult {
	rv := objc.SendIfResponds[DYMTLShaderProfilerResult](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLShaderProfilerResult._addPerLineCostTo]
//   - [DYMTLShaderProfilerResult._dividePerLineCostBy]
//   - [DYMTLShaderProfilerResult.BlitEncoderTimeInfo]
//   - [DYMTLShaderProfilerResult.SetBlitEncoderTimeInfo]
//   - [DYMTLShaderProfilerResult.CalculateRealTimeInfoWithGPUTime]
//   - [DYMTLShaderProfilerResult.EncoderCount]
//   - [DYMTLShaderProfilerResult.SetEncoderCount]
//   - [DYMTLShaderProfilerResult.EncoderTilerParamBufBytesUsedArray]
//   - [DYMTLShaderProfilerResult.SetEncoderTilerParamBufBytesUsedArray]
//   - [DYMTLShaderProfilerResult.ExportDerivedCounterDataAtPathRenameWhenConflict]
//   - [DYMTLShaderProfilerResult.HasCost]
//   - [DYMTLShaderProfilerResult.SetHasCost]
//   - [DYMTLShaderProfilerResult.ParameterBufferMaxSize]
//   - [DYMTLShaderProfilerResult.SetParameterBufferMaxSize]
//   - [DYMTLShaderProfilerResult.ParameterBufferMaxSizeEverMemless]
//   - [DYMTLShaderProfilerResult.SetParameterBufferMaxSizeEverMemless]
//   - [DYMTLShaderProfilerResult.ParameterBufferMaxSizeNeverMemless]
//   - [DYMTLShaderProfilerResult.SetParameterBufferMaxSizeNeverMemless]
//   - [DYMTLShaderProfilerResult.ParameterBufferPercentFullDict]
//   - [DYMTLShaderProfilerResult.SetParameterBufferPercentFullDict]
//   - [DYMTLShaderProfilerResult.PerLineInfoForFunctionFilePathWithLibraryIdSetAtFunctionIndex]
//   - [DYMTLShaderProfilerResult.PerRingPerFrameLimiterData]
//   - [DYMTLShaderProfilerResult.SetPerRingPerFrameLimiterData]
//   - [DYMTLShaderProfilerResult.ShaderProfilingFrameTimes]
//   - [DYMTLShaderProfilerResult.SetShaderProfilingFrameTimes]
//   - [DYMTLShaderProfilerResult.ShaderProfilingTime]
//   - [DYMTLShaderProfilerResult.SetShaderProfilingTime]
//   - [DYMTLShaderProfilerResult.SoftwareCounterInfo]
//   - [DYMTLShaderProfilerResult.SetSoftwareCounterInfo]
type DYMTLShaderProfilerResult struct {
	objectivec.Object
}

// DYMTLShaderProfilerResultFromID constructs a [DYMTLShaderProfilerResult] from an objc.ID.
func DYMTLShaderProfilerResultFromID(id objc.ID) DYMTLShaderProfilerResult {
	return DYMTLShaderProfilerResult{objectivec.Object{ID: id}}
}

// NOTE: DYMTLShaderProfilerResult embeds objectivec.Object because the parent type is
// unavailable, but IDYMTLShaderProfilerResult embeds IDYShaderProfilerResult, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DYMTLShaderProfilerResult] class.
//
// # Methods
//
//   - [IDYMTLShaderProfilerResult._addPerLineCostTo]
//   - [IDYMTLShaderProfilerResult._dividePerLineCostBy]
//   - [IDYMTLShaderProfilerResult.BlitEncoderTimeInfo]
//   - [IDYMTLShaderProfilerResult.SetBlitEncoderTimeInfo]
//   - [IDYMTLShaderProfilerResult.CalculateRealTimeInfoWithGPUTime]
//   - [IDYMTLShaderProfilerResult.EncoderCount]
//   - [IDYMTLShaderProfilerResult.SetEncoderCount]
//   - [IDYMTLShaderProfilerResult.EncoderTilerParamBufBytesUsedArray]
//   - [IDYMTLShaderProfilerResult.SetEncoderTilerParamBufBytesUsedArray]
//   - [IDYMTLShaderProfilerResult.ExportDerivedCounterDataAtPathRenameWhenConflict]
//   - [IDYMTLShaderProfilerResult.HasCost]
//   - [IDYMTLShaderProfilerResult.SetHasCost]
//   - [IDYMTLShaderProfilerResult.ParameterBufferMaxSize]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferMaxSize]
//   - [IDYMTLShaderProfilerResult.ParameterBufferMaxSizeEverMemless]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferMaxSizeEverMemless]
//   - [IDYMTLShaderProfilerResult.ParameterBufferMaxSizeNeverMemless]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferMaxSizeNeverMemless]
//   - [IDYMTLShaderProfilerResult.ParameterBufferPercentFullDict]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferPercentFullDict]
//   - [IDYMTLShaderProfilerResult.PerLineInfoForFunctionFilePathWithLibraryIdSetAtFunctionIndex]
//   - [IDYMTLShaderProfilerResult.PerRingPerFrameLimiterData]
//   - [IDYMTLShaderProfilerResult.SetPerRingPerFrameLimiterData]
//   - [IDYMTLShaderProfilerResult.ShaderProfilingFrameTimes]
//   - [IDYMTLShaderProfilerResult.SetShaderProfilingFrameTimes]
//   - [IDYMTLShaderProfilerResult.ShaderProfilingTime]
//   - [IDYMTLShaderProfilerResult.SetShaderProfilingTime]
//   - [IDYMTLShaderProfilerResult.SoftwareCounterInfo]
//   - [IDYMTLShaderProfilerResult.SetSoftwareCounterInfo]
type IDYMTLShaderProfilerResult interface {
	IDYShaderProfilerResult

	// Topic: Methods

	_addPerLineCostTo(cost objectivec.IObject, to objectivec.IObject)
	_dividePerLineCostBy(cost objectivec.IObject, by float64)
	BlitEncoderTimeInfo() foundation.INSDictionary
	SetBlitEncoderTimeInfo(value foundation.INSDictionary)
	CalculateRealTimeInfoWithGPUTime(gPUTime float64)
	EncoderCount() uint32
	SetEncoderCount(value uint32)
	EncoderTilerParamBufBytesUsedArray() foundation.INSArray
	SetEncoderTilerParamBufBytesUsedArray(value foundation.INSArray)
	ExportDerivedCounterDataAtPathRenameWhenConflict(path objectivec.IObject, conflict bool) objectivec.IObject
	HasCost() bool
	SetHasCost(value bool)
	ParameterBufferMaxSize() foundation.NSNumber
	SetParameterBufferMaxSize(value foundation.NSNumber)
	ParameterBufferMaxSizeEverMemless() foundation.NSNumber
	SetParameterBufferMaxSizeEverMemless(value foundation.NSNumber)
	ParameterBufferMaxSizeNeverMemless() foundation.NSNumber
	SetParameterBufferMaxSizeNeverMemless(value foundation.NSNumber)
	ParameterBufferPercentFullDict() foundation.INSDictionary
	SetParameterBufferPercentFullDict(value foundation.INSDictionary)
	PerLineInfoForFunctionFilePathWithLibraryIdSetAtFunctionIndex(path objectivec.IObject, set unsafe.Pointer, index uint32) objectivec.IObject
	PerRingPerFrameLimiterData() foundation.INSDictionary
	SetPerRingPerFrameLimiterData(value foundation.INSDictionary)
	ShaderProfilingFrameTimes() foundation.INSArray
	SetShaderProfilingFrameTimes(value foundation.INSArray)
	ShaderProfilingTime() float64
	SetShaderProfilingTime(value float64)
	SoftwareCounterInfo() foundation.INSDictionary
	SetSoftwareCounterInfo(value foundation.INSDictionary)
}

// Init initializes the instance.
func (d DYMTLShaderProfilerResult) Init() DYMTLShaderProfilerResult {
	rv := objc.SendIfResponds[DYMTLShaderProfilerResult](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLShaderProfilerResult) Autorelease() DYMTLShaderProfilerResult {
	rv := objc.SendIfResponds[DYMTLShaderProfilerResult](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLShaderProfilerResult creates a new DYMTLShaderProfilerResult instance.
func NewDYMTLShaderProfilerResult() DYMTLShaderProfilerResult {
	class := getDYMTLShaderProfilerResultClass()
	rv := objc.SendIfResponds[DYMTLShaderProfilerResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLShaderProfilerResultWithCoder(coder objectivec.IObject) DYMTLShaderProfilerResult {
	instance := getDYMTLShaderProfilerResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DYMTLShaderProfilerResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYMTLShaderProfilerResultFromID(rv)
}

func (d DYMTLShaderProfilerResult) _addPerLineCostTo(cost objectivec.IObject, to objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_addPerLineCost:to:"), cost, to)
}

// AddPerLineCostTo is an exported wrapper for the private method _addPerLineCostTo.
func (d DYMTLShaderProfilerResult) AddPerLineCostTo(cost objectivec.IObject, to objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_addPerLineCost:to:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_addPerLineCost:to:"}
		return err
	}
	d._addPerLineCostTo(cost, to)
	return nil
}

// CanAddPerLineCostTo reports whether the receiver responds to the private selector _addPerLineCost:to:.
func (d DYMTLShaderProfilerResult) CanAddPerLineCostTo() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_addPerLineCost:to:"))
}
func (d DYMTLShaderProfilerResult) _dividePerLineCostBy(cost objectivec.IObject, by float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_dividePerLineCost:by:"), cost, by)
}

// DividePerLineCostBy is an exported wrapper for the private method _dividePerLineCostBy.
func (d DYMTLShaderProfilerResult) DividePerLineCostBy(cost objectivec.IObject, by float64) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_dividePerLineCost:by:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dividePerLineCost:by:"}
		return err
	}
	d._dividePerLineCostBy(cost, by)
	return nil
}

// CanDividePerLineCostBy reports whether the receiver responds to the private selector _dividePerLineCost:by:.
func (d DYMTLShaderProfilerResult) CanDividePerLineCostBy() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_dividePerLineCost:by:"))
}
func (d DYMTLShaderProfilerResult) CalculateRealTimeInfoWithGPUTime(gPUTime float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("calculateRealTimeInfoWithGPUTime:"), gPUTime)
}
func (d DYMTLShaderProfilerResult) ExportDerivedCounterDataAtPathRenameWhenConflict(path objectivec.IObject, conflict bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("exportDerivedCounterDataAtPath:renameWhenConflict:"), path, conflict)
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) PerLineInfoForFunctionFilePathWithLibraryIdSetAtFunctionIndex(path objectivec.IObject, set unsafe.Pointer, index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perLineInfoForFunctionFilePath:withLibraryIdSet:atFunctionIndex:"), path, set, index)
	return objectivec.Object{ID: rv}
}

func (_DYMTLShaderProfilerResultClass DYMTLShaderProfilerResultClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYMTLShaderProfilerResultClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYMTLShaderProfilerResult) BlitEncoderTimeInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("blitEncoderTimeInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetBlitEncoderTimeInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBlitEncoderTimeInfo:"), value)
}
func (d DYMTLShaderProfilerResult) EncoderCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("encoderCount"))
	return rv
}
func (d DYMTLShaderProfilerResult) SetEncoderCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderCount:"), value)
}
func (d DYMTLShaderProfilerResult) EncoderTilerParamBufBytesUsedArray() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderTilerParamBufBytesUsedArray"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetEncoderTilerParamBufBytesUsedArray(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderTilerParamBufBytesUsedArray:"), value)
}
func (d DYMTLShaderProfilerResult) HasCost() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasCost"))
	return rv
}
func (d DYMTLShaderProfilerResult) SetHasCost(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setHasCost:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferMaxSize() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferMaxSize"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetParameterBufferMaxSize(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferMaxSize:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferMaxSizeEverMemless() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferMaxSizeEverMemless"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetParameterBufferMaxSizeEverMemless(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferMaxSizeEverMemless:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferMaxSizeNeverMemless() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferMaxSizeNeverMemless"))
	return foundation.NSNumberFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetParameterBufferMaxSizeNeverMemless(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferMaxSizeNeverMemless:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferPercentFullDict() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferPercentFullDict"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetParameterBufferPercentFullDict(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferPercentFullDict:"), value)
}
func (d DYMTLShaderProfilerResult) PerRingPerFrameLimiterData() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perRingPerFrameLimiterData"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetPerRingPerFrameLimiterData(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerRingPerFrameLimiterData:"), value)
}
func (d DYMTLShaderProfilerResult) ShaderProfilingFrameTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shaderProfilingFrameTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetShaderProfilingFrameTimes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShaderProfilingFrameTimes:"), value)
}
func (d DYMTLShaderProfilerResult) ShaderProfilingTime() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("shaderProfilingTime"))
	return rv
}
func (d DYMTLShaderProfilerResult) SetShaderProfilingTime(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShaderProfilingTime:"), value)
}
func (d DYMTLShaderProfilerResult) SoftwareCounterInfo() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("softwareCounterInfo"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYMTLShaderProfilerResult) SetSoftwareCounterInfo(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSoftwareCounterInfo:"), value)
}
