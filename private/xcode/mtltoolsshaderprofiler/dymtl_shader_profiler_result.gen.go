// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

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
//   - [DYMTLShaderProfilerResult.ExportDerivedCounterDataAtPathRenameWhenConflict]
//   - [DYMTLShaderProfilerResult.ShaderProfilingFrameTimes]
//   - [DYMTLShaderProfilerResult.SetShaderProfilingFrameTimes]
//   - [DYMTLShaderProfilerResult.BlitEncoderTimeInfo]
//   - [DYMTLShaderProfilerResult.SetBlitEncoderTimeInfo]
//   - [DYMTLShaderProfilerResult.ShaderProfilingTime]
//   - [DYMTLShaderProfilerResult.SetShaderProfilingTime]
//   - [DYMTLShaderProfilerResult.EncoderCount]
//   - [DYMTLShaderProfilerResult.SetEncoderCount]
//   - [DYMTLShaderProfilerResult.EncoderTilerParamBufBytesUsedArray]
//   - [DYMTLShaderProfilerResult.SetEncoderTilerParamBufBytesUsedArray]
//   - [DYMTLShaderProfilerResult.ParameterBufferMaxSize]
//   - [DYMTLShaderProfilerResult.SetParameterBufferMaxSize]
//   - [DYMTLShaderProfilerResult.ParameterBufferMaxSizeEverMemless]
//   - [DYMTLShaderProfilerResult.SetParameterBufferMaxSizeEverMemless]
//   - [DYMTLShaderProfilerResult.ParameterBufferMaxSizeNeverMemless]
//   - [DYMTLShaderProfilerResult.SetParameterBufferMaxSizeNeverMemless]
//   - [DYMTLShaderProfilerResult.ParameterBufferPercentFullDict]
//   - [DYMTLShaderProfilerResult.SetParameterBufferPercentFullDict]
//   - [DYMTLShaderProfilerResult.SoftwareCounterInfo]
//   - [DYMTLShaderProfilerResult.SetSoftwareCounterInfo]
//   - [DYMTLShaderProfilerResult.PerRingPerFrameLimiterData]
//   - [DYMTLShaderProfilerResult.SetPerRingPerFrameLimiterData]
type DYMTLShaderProfilerResult struct {
	objectivec.Object
}

// DYMTLShaderProfilerResultFromID constructs a [DYMTLShaderProfilerResult] from an objc.ID.
func DYMTLShaderProfilerResultFromID(id objc.ID) DYMTLShaderProfilerResult {
	return DYMTLShaderProfilerResult{objectivec.Object{ID: id}}
}

// NOTE: DYMTLShaderProfilerResult struct embeds objectivec.Object (parent type unavailable) but
// IDYMTLShaderProfilerResult embeds the parent interface; skip compile-time assertion.

// An interface definition for the [DYMTLShaderProfilerResult] class.
//
// # Methods
//
//   - [IDYMTLShaderProfilerResult.ExportDerivedCounterDataAtPathRenameWhenConflict]
//   - [IDYMTLShaderProfilerResult.ShaderProfilingFrameTimes]
//   - [IDYMTLShaderProfilerResult.SetShaderProfilingFrameTimes]
//   - [IDYMTLShaderProfilerResult.BlitEncoderTimeInfo]
//   - [IDYMTLShaderProfilerResult.SetBlitEncoderTimeInfo]
//   - [IDYMTLShaderProfilerResult.ShaderProfilingTime]
//   - [IDYMTLShaderProfilerResult.SetShaderProfilingTime]
//   - [IDYMTLShaderProfilerResult.EncoderCount]
//   - [IDYMTLShaderProfilerResult.SetEncoderCount]
//   - [IDYMTLShaderProfilerResult.EncoderTilerParamBufBytesUsedArray]
//   - [IDYMTLShaderProfilerResult.SetEncoderTilerParamBufBytesUsedArray]
//   - [IDYMTLShaderProfilerResult.ParameterBufferMaxSize]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferMaxSize]
//   - [IDYMTLShaderProfilerResult.ParameterBufferMaxSizeEverMemless]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferMaxSizeEverMemless]
//   - [IDYMTLShaderProfilerResult.ParameterBufferMaxSizeNeverMemless]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferMaxSizeNeverMemless]
//   - [IDYMTLShaderProfilerResult.ParameterBufferPercentFullDict]
//   - [IDYMTLShaderProfilerResult.SetParameterBufferPercentFullDict]
//   - [IDYMTLShaderProfilerResult.SoftwareCounterInfo]
//   - [IDYMTLShaderProfilerResult.SetSoftwareCounterInfo]
//   - [IDYMTLShaderProfilerResult.PerRingPerFrameLimiterData]
//   - [IDYMTLShaderProfilerResult.SetPerRingPerFrameLimiterData]
type IDYMTLShaderProfilerResult interface {
	objectivec.IObject

	// Topic: Methods

	ExportDerivedCounterDataAtPathRenameWhenConflict(path objectivec.IObject, renameWhenConflict bool) objectivec.IObject
	ShaderProfilingFrameTimes() objectivec.IObject
	SetShaderProfilingFrameTimes(value objectivec.IObject)
	BlitEncoderTimeInfo() objectivec.IObject
	SetBlitEncoderTimeInfo(value objectivec.IObject)
	ShaderProfilingTime() float64
	SetShaderProfilingTime(value float64)
	EncoderCount() uint32
	SetEncoderCount(value uint32)
	EncoderTilerParamBufBytesUsedArray() objectivec.IObject
	SetEncoderTilerParamBufBytesUsedArray(value objectivec.IObject)
	ParameterBufferMaxSize() objectivec.IObject
	SetParameterBufferMaxSize(value objectivec.IObject)
	ParameterBufferMaxSizeEverMemless() objectivec.IObject
	SetParameterBufferMaxSizeEverMemless(value objectivec.IObject)
	ParameterBufferMaxSizeNeverMemless() objectivec.IObject
	SetParameterBufferMaxSizeNeverMemless(value objectivec.IObject)
	ParameterBufferPercentFullDict() objectivec.IObject
	SetParameterBufferPercentFullDict(value objectivec.IObject)
	SoftwareCounterInfo() objectivec.IObject
	SetSoftwareCounterInfo(value objectivec.IObject)
	PerRingPerFrameLimiterData() objectivec.IObject
	SetPerRingPerFrameLimiterData(value objectivec.IObject)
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

func (d DYMTLShaderProfilerResult) ExportDerivedCounterDataAtPathRenameWhenConflict(path objectivec.IObject, renameWhenConflict bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("exportDerivedCounterDataAtPath:renameWhenConflict:"), path, renameWhenConflict)
	return objectivec.Object{ID: rv}
}

func (d DYMTLShaderProfilerResult) ShaderProfilingFrameTimes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shaderProfilingFrameTimes"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetShaderProfilingFrameTimes(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShaderProfilingFrameTimes:"), value)
}
func (d DYMTLShaderProfilerResult) BlitEncoderTimeInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("blitEncoderTimeInfo"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetBlitEncoderTimeInfo(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBlitEncoderTimeInfo:"), value)
}
func (d DYMTLShaderProfilerResult) ShaderProfilingTime() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("shaderProfilingTime"))
	return rv
}
func (d DYMTLShaderProfilerResult) SetShaderProfilingTime(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setShaderProfilingTime:"), value)
}
func (d DYMTLShaderProfilerResult) EncoderCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("encoderCount"))
	return rv
}
func (d DYMTLShaderProfilerResult) SetEncoderCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderCount:"), value)
}
func (d DYMTLShaderProfilerResult) EncoderTilerParamBufBytesUsedArray() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderTilerParamBufBytesUsedArray"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetEncoderTilerParamBufBytesUsedArray(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderTilerParamBufBytesUsedArray:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferMaxSize() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferMaxSize"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetParameterBufferMaxSize(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferMaxSize:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferMaxSizeEverMemless() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferMaxSizeEverMemless"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetParameterBufferMaxSizeEverMemless(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferMaxSizeEverMemless:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferMaxSizeNeverMemless() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferMaxSizeNeverMemless"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetParameterBufferMaxSizeNeverMemless(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferMaxSizeNeverMemless:"), value)
}
func (d DYMTLShaderProfilerResult) ParameterBufferPercentFullDict() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("parameterBufferPercentFullDict"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetParameterBufferPercentFullDict(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setParameterBufferPercentFullDict:"), value)
}
func (d DYMTLShaderProfilerResult) SoftwareCounterInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("softwareCounterInfo"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetSoftwareCounterInfo(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSoftwareCounterInfo:"), value)
}
func (d DYMTLShaderProfilerResult) PerRingPerFrameLimiterData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perRingPerFrameLimiterData"))
	return objectivec.Object{ID: rv}
}
func (d DYMTLShaderProfilerResult) SetPerRingPerFrameLimiterData(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerRingPerFrameLimiterData:"), value)
}
