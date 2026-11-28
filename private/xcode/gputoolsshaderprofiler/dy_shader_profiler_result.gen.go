// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfilerResult] class.
var (
	_DYShaderProfilerResultClass     DYShaderProfilerResultClass
	_DYShaderProfilerResultClassOnce sync.Once
)

func getDYShaderProfilerResultClass() DYShaderProfilerResultClass {
	_DYShaderProfilerResultClassOnce.Do(func() {
		_DYShaderProfilerResultClass = DYShaderProfilerResultClass{class: objc.GetClass("DYShaderProfilerResult")}
	})
	return _DYShaderProfilerResultClass
}

// GetDYShaderProfilerResultClass returns the class object for DYShaderProfilerResult.
func GetDYShaderProfilerResultClass() DYShaderProfilerResultClass {
	return getDYShaderProfilerResultClass()
}

type DYShaderProfilerResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerResultClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerResultClass) Alloc() DYShaderProfilerResult {
	rv := objc.SendIfResponds[DYShaderProfilerResult](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderProfilerResult._drawCallInfoWithProgramInfoAtFunctionIndex]
//   - [DYShaderProfilerResult.AllAdditionalKeys]
//   - [DYShaderProfilerResult.AveragePerDrawKickDurations]
//   - [DYShaderProfilerResult.SetAveragePerDrawKickDurations]
//   - [DYShaderProfilerResult.BinaryInfoForKey]
//   - [DYShaderProfilerResult.BlitTimeData]
//   - [DYShaderProfilerResult.SetBlitTimeData]
//   - [DYShaderProfilerResult.BuildDrawCallIndexMap]
//   - [DYShaderProfilerResult.CalculateEncoderProgramInfo]
//   - [DYShaderProfilerResult.CalculateRealDrawCallTimeInfo]
//   - [DYShaderProfilerResult.CalculateRealTimeInfoWithGPUTime]
//   - [DYShaderProfilerResult.CommandBufferCount]
//   - [DYShaderProfilerResult.SetCommandBufferCount]
//   - [DYShaderProfilerResult.ComputeKernelBinaryForDrawCall]
//   - [DYShaderProfilerResult.ComputeTiming]
//   - [DYShaderProfilerResult.SetComputeTiming]
//   - [DYShaderProfilerResult.ConsistentStateAchieved]
//   - [DYShaderProfilerResult.SetConsistentStateAchieved]
//   - [DYShaderProfilerResult.DerivedCountersData]
//   - [DYShaderProfilerResult.SetDerivedCountersData]
//   - [DYShaderProfilerResult.DeviceUtilization]
//   - [DYShaderProfilerResult.SetDeviceUtilization]
//   - [DYShaderProfilerResult.DrawCallInfoList]
//   - [DYShaderProfilerResult.SetDrawCallInfoList]
//   - [DYShaderProfilerResult.DrawCallInfoWithFunctionIndex]
//   - [DYShaderProfilerResult.DrawCallInfoWithFunctionIndexSubCommandIndex]
//   - [DYShaderProfilerResult.EffectiveKickTimes]
//   - [DYShaderProfilerResult.SetEffectiveKickTimes]
//   - [DYShaderProfilerResult.EffectivePerEncoderDrawKickTimes]
//   - [DYShaderProfilerResult.SetEffectivePerEncoderDrawKickTimes]
//   - [DYShaderProfilerResult.EncodeWithCoder]
//   - [DYShaderProfilerResult.EncoderFunctionIndexList]
//   - [DYShaderProfilerResult.SetEncoderFunctionIndexList]
//   - [DYShaderProfilerResult.EncoderFunctionIndexToEncoderIndexMap]
//   - [DYShaderProfilerResult.SetEncoderFunctionIndexToEncoderIndexMap]
//   - [DYShaderProfilerResult.EncoderIndexToLabelMap]
//   - [DYShaderProfilerResult.SetEncoderIndexToLabelMap]
//   - [DYShaderProfilerResult.EncoderInfoList]
//   - [DYShaderProfilerResult.SetEncoderInfoList]
//   - [DYShaderProfilerResult.EncoderProgramInfoList]
//   - [DYShaderProfilerResult.SetEncoderProgramInfoList]
//   - [DYShaderProfilerResult.EncoderTimeData]
//   - [DYShaderProfilerResult.SetEncoderTimeData]
//   - [DYShaderProfilerResult.EncoderTimeWithFunctionIndex]
//   - [DYShaderProfilerResult.ExportDerivedCounterDataAtPathRenameWhenConflict]
//   - [DYShaderProfilerResult.FragmentCount]
//   - [DYShaderProfilerResult.SetFragmentCount]
//   - [DYShaderProfilerResult.FragmentShaderBinaryForDrawCall]
//   - [DYShaderProfilerResult.FragmentTiming]
//   - [DYShaderProfilerResult.SetFragmentTiming]
//   - [DYShaderProfilerResult.FrameTime]
//   - [DYShaderProfilerResult.SetFrameTime]
//   - [DYShaderProfilerResult.GpuTime]
//   - [DYShaderProfilerResult.SetGpuTime]
//   - [DYShaderProfilerResult.HasCost]
//   - [DYShaderProfilerResult.InstanceCount]
//   - [DYShaderProfilerResult.SetInstanceCount]
//   - [DYShaderProfilerResult.LoadActionTimes]
//   - [DYShaderProfilerResult.SetLoadActionTimes]
//   - [DYShaderProfilerResult.PerCommandBufferEncoderCount]
//   - [DYShaderProfilerResult.SetPerCommandBufferEncoderCount]
//   - [DYShaderProfilerResult.PerLineInfoForProgramInfoAtFunctionIndexFragShaderTotalCost]
//   - [DYShaderProfilerResult.ProfiledState]
//   - [DYShaderProfilerResult.SetProfiledState]
//   - [DYShaderProfilerResult.ProgramInfoList]
//   - [DYShaderProfilerResult.SetProgramInfoList]
//   - [DYShaderProfilerResult.ProgramInfoWithId]
//   - [DYShaderProfilerResult.ProgramPipelineInfoList]
//   - [DYShaderProfilerResult.SetProgramPipelineInfoList]
//   - [DYShaderProfilerResult.ProgramPipelineInfoWithId]
//   - [DYShaderProfilerResult.RendererUtilization]
//   - [DYShaderProfilerResult.SetRendererUtilization]
//   - [DYShaderProfilerResult.ShaderSourceForProgramInfoAtFunctionIndex]
//   - [DYShaderProfilerResult.StoreActionTimes]
//   - [DYShaderProfilerResult.SetStoreActionTimes]
//   - [DYShaderProfilerResult.TilerUtilization]
//   - [DYShaderProfilerResult.SetTilerUtilization]
//   - [DYShaderProfilerResult.Timing]
//   - [DYShaderProfilerResult.SetTiming]
//   - [DYShaderProfilerResult.VertexCount]
//   - [DYShaderProfilerResult.SetVertexCount]
//   - [DYShaderProfilerResult.VertexShaderBinaryForDrawCall]
//   - [DYShaderProfilerResult.VertexTiming]
//   - [DYShaderProfilerResult.SetVertexTiming]
//   - [DYShaderProfilerResult.XpState]
//   - [DYShaderProfilerResult.SetXpState]
//   - [DYShaderProfilerResult.InitWithCoder]
type DYShaderProfilerResult struct {
	objectivec.Object
}

// DYShaderProfilerResultFromID constructs a [DYShaderProfilerResult] from an objc.ID.
func DYShaderProfilerResultFromID(id objc.ID) DYShaderProfilerResult {
	return DYShaderProfilerResult{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerResult implements IDYShaderProfilerResult.
var _ IDYShaderProfilerResult = DYShaderProfilerResult{}

// An interface definition for the [DYShaderProfilerResult] class.
//
// # Methods
//
//   - [IDYShaderProfilerResult._drawCallInfoWithProgramInfoAtFunctionIndex]
//   - [IDYShaderProfilerResult.AllAdditionalKeys]
//   - [IDYShaderProfilerResult.AveragePerDrawKickDurations]
//   - [IDYShaderProfilerResult.SetAveragePerDrawKickDurations]
//   - [IDYShaderProfilerResult.BinaryInfoForKey]
//   - [IDYShaderProfilerResult.BlitTimeData]
//   - [IDYShaderProfilerResult.SetBlitTimeData]
//   - [IDYShaderProfilerResult.BuildDrawCallIndexMap]
//   - [IDYShaderProfilerResult.CalculateEncoderProgramInfo]
//   - [IDYShaderProfilerResult.CalculateRealDrawCallTimeInfo]
//   - [IDYShaderProfilerResult.CalculateRealTimeInfoWithGPUTime]
//   - [IDYShaderProfilerResult.CommandBufferCount]
//   - [IDYShaderProfilerResult.SetCommandBufferCount]
//   - [IDYShaderProfilerResult.ComputeKernelBinaryForDrawCall]
//   - [IDYShaderProfilerResult.ComputeTiming]
//   - [IDYShaderProfilerResult.SetComputeTiming]
//   - [IDYShaderProfilerResult.ConsistentStateAchieved]
//   - [IDYShaderProfilerResult.SetConsistentStateAchieved]
//   - [IDYShaderProfilerResult.DerivedCountersData]
//   - [IDYShaderProfilerResult.SetDerivedCountersData]
//   - [IDYShaderProfilerResult.DeviceUtilization]
//   - [IDYShaderProfilerResult.SetDeviceUtilization]
//   - [IDYShaderProfilerResult.DrawCallInfoList]
//   - [IDYShaderProfilerResult.SetDrawCallInfoList]
//   - [IDYShaderProfilerResult.DrawCallInfoWithFunctionIndex]
//   - [IDYShaderProfilerResult.DrawCallInfoWithFunctionIndexSubCommandIndex]
//   - [IDYShaderProfilerResult.EffectiveKickTimes]
//   - [IDYShaderProfilerResult.SetEffectiveKickTimes]
//   - [IDYShaderProfilerResult.EffectivePerEncoderDrawKickTimes]
//   - [IDYShaderProfilerResult.SetEffectivePerEncoderDrawKickTimes]
//   - [IDYShaderProfilerResult.EncodeWithCoder]
//   - [IDYShaderProfilerResult.EncoderFunctionIndexList]
//   - [IDYShaderProfilerResult.SetEncoderFunctionIndexList]
//   - [IDYShaderProfilerResult.EncoderFunctionIndexToEncoderIndexMap]
//   - [IDYShaderProfilerResult.SetEncoderFunctionIndexToEncoderIndexMap]
//   - [IDYShaderProfilerResult.EncoderIndexToLabelMap]
//   - [IDYShaderProfilerResult.SetEncoderIndexToLabelMap]
//   - [IDYShaderProfilerResult.EncoderInfoList]
//   - [IDYShaderProfilerResult.SetEncoderInfoList]
//   - [IDYShaderProfilerResult.EncoderProgramInfoList]
//   - [IDYShaderProfilerResult.SetEncoderProgramInfoList]
//   - [IDYShaderProfilerResult.EncoderTimeData]
//   - [IDYShaderProfilerResult.SetEncoderTimeData]
//   - [IDYShaderProfilerResult.EncoderTimeWithFunctionIndex]
//   - [IDYShaderProfilerResult.ExportDerivedCounterDataAtPathRenameWhenConflict]
//   - [IDYShaderProfilerResult.FragmentCount]
//   - [IDYShaderProfilerResult.SetFragmentCount]
//   - [IDYShaderProfilerResult.FragmentShaderBinaryForDrawCall]
//   - [IDYShaderProfilerResult.FragmentTiming]
//   - [IDYShaderProfilerResult.SetFragmentTiming]
//   - [IDYShaderProfilerResult.FrameTime]
//   - [IDYShaderProfilerResult.SetFrameTime]
//   - [IDYShaderProfilerResult.GpuTime]
//   - [IDYShaderProfilerResult.SetGpuTime]
//   - [IDYShaderProfilerResult.HasCost]
//   - [IDYShaderProfilerResult.InstanceCount]
//   - [IDYShaderProfilerResult.SetInstanceCount]
//   - [IDYShaderProfilerResult.LoadActionTimes]
//   - [IDYShaderProfilerResult.SetLoadActionTimes]
//   - [IDYShaderProfilerResult.PerCommandBufferEncoderCount]
//   - [IDYShaderProfilerResult.SetPerCommandBufferEncoderCount]
//   - [IDYShaderProfilerResult.PerLineInfoForProgramInfoAtFunctionIndexFragShaderTotalCost]
//   - [IDYShaderProfilerResult.ProfiledState]
//   - [IDYShaderProfilerResult.SetProfiledState]
//   - [IDYShaderProfilerResult.ProgramInfoList]
//   - [IDYShaderProfilerResult.SetProgramInfoList]
//   - [IDYShaderProfilerResult.ProgramInfoWithId]
//   - [IDYShaderProfilerResult.ProgramPipelineInfoList]
//   - [IDYShaderProfilerResult.SetProgramPipelineInfoList]
//   - [IDYShaderProfilerResult.ProgramPipelineInfoWithId]
//   - [IDYShaderProfilerResult.RendererUtilization]
//   - [IDYShaderProfilerResult.SetRendererUtilization]
//   - [IDYShaderProfilerResult.ShaderSourceForProgramInfoAtFunctionIndex]
//   - [IDYShaderProfilerResult.StoreActionTimes]
//   - [IDYShaderProfilerResult.SetStoreActionTimes]
//   - [IDYShaderProfilerResult.TilerUtilization]
//   - [IDYShaderProfilerResult.SetTilerUtilization]
//   - [IDYShaderProfilerResult.Timing]
//   - [IDYShaderProfilerResult.SetTiming]
//   - [IDYShaderProfilerResult.VertexCount]
//   - [IDYShaderProfilerResult.SetVertexCount]
//   - [IDYShaderProfilerResult.VertexShaderBinaryForDrawCall]
//   - [IDYShaderProfilerResult.VertexTiming]
//   - [IDYShaderProfilerResult.SetVertexTiming]
//   - [IDYShaderProfilerResult.XpState]
//   - [IDYShaderProfilerResult.SetXpState]
//   - [IDYShaderProfilerResult.InitWithCoder]
type IDYShaderProfilerResult interface {
	objectivec.IObject

	// Topic: Methods

	_drawCallInfoWithProgramInfoAtFunctionIndex(info objectivec.IObject, index uint32) objectivec.IObject
	AllAdditionalKeys(keys objectivec.IObject) objectivec.IObject
	AveragePerDrawKickDurations() foundation.INSArray
	SetAveragePerDrawKickDurations(value foundation.INSArray)
	BinaryInfoForKey(key objectivec.IObject) objectivec.IObject
	BlitTimeData() foundation.INSArray
	SetBlitTimeData(value foundation.INSArray)
	BuildDrawCallIndexMap()
	CalculateEncoderProgramInfo()
	CalculateRealDrawCallTimeInfo()
	CalculateRealTimeInfoWithGPUTime(gPUTime float64)
	CommandBufferCount() uint32
	SetCommandBufferCount(value uint32)
	ComputeKernelBinaryForDrawCall(call objectivec.IObject) objectivec.IObject
	ComputeTiming() DYShaderProfilerTiming
	SetComputeTiming(value DYShaderProfilerTiming)
	ConsistentStateAchieved() bool
	SetConsistentStateAchieved(value bool)
	DerivedCountersData() foundation.INSDictionary
	SetDerivedCountersData(value foundation.INSDictionary)
	DeviceUtilization() uint32
	SetDeviceUtilization(value uint32)
	DrawCallInfoList() foundation.INSArray
	SetDrawCallInfoList(value foundation.INSArray)
	DrawCallInfoWithFunctionIndex(index uint32) objectivec.IObject
	DrawCallInfoWithFunctionIndexSubCommandIndex(index uint32, index2 int32) objectivec.IObject
	EffectiveKickTimes() foundation.INSArray
	SetEffectiveKickTimes(value foundation.INSArray)
	EffectivePerEncoderDrawKickTimes() foundation.INSArray
	SetEffectivePerEncoderDrawKickTimes(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	EncoderFunctionIndexList() foundation.INSArray
	SetEncoderFunctionIndexList(value foundation.INSArray)
	EncoderFunctionIndexToEncoderIndexMap() foundation.INSDictionary
	SetEncoderFunctionIndexToEncoderIndexMap(value foundation.INSDictionary)
	EncoderIndexToLabelMap() foundation.INSDictionary
	SetEncoderIndexToLabelMap(value foundation.INSDictionary)
	EncoderInfoList() foundation.INSArray
	SetEncoderInfoList(value foundation.INSArray)
	EncoderProgramInfoList() foundation.INSArray
	SetEncoderProgramInfoList(value foundation.INSArray)
	EncoderTimeData() foundation.INSArray
	SetEncoderTimeData(value foundation.INSArray)
	EncoderTimeWithFunctionIndex(index uint32) objectivec.IObject
	ExportDerivedCounterDataAtPathRenameWhenConflict(path objectivec.IObject, conflict bool) objectivec.IObject
	FragmentCount() uint32
	SetFragmentCount(value uint32)
	FragmentShaderBinaryForDrawCall(call objectivec.IObject) objectivec.IObject
	FragmentTiming() DYShaderProfilerTiming
	SetFragmentTiming(value DYShaderProfilerTiming)
	FrameTime() uint64
	SetFrameTime(value uint64)
	GpuTime() float64
	SetGpuTime(value float64)
	HasCost() bool
	InstanceCount() uint32
	SetInstanceCount(value uint32)
	LoadActionTimes() foundation.INSArray
	SetLoadActionTimes(value foundation.INSArray)
	PerCommandBufferEncoderCount() foundation.INSArray
	SetPerCommandBufferEncoderCount(value foundation.INSArray)
	PerLineInfoForProgramInfoAtFunctionIndexFragShaderTotalCost(info objectivec.IObject, index uint32, shader bool, cost bool) objectivec.IObject
	ProfiledState() uint32
	SetProfiledState(value uint32)
	ProgramInfoList() foundation.INSArray
	SetProgramInfoList(value foundation.INSArray)
	ProgramInfoWithId(id uint64) objectivec.IObject
	ProgramPipelineInfoList() foundation.INSArray
	SetProgramPipelineInfoList(value foundation.INSArray)
	ProgramPipelineInfoWithId(id uint64) objectivec.IObject
	RendererUtilization() uint32
	SetRendererUtilization(value uint32)
	ShaderSourceForProgramInfoAtFunctionIndex(info objectivec.IObject, index uint32) objectivec.IObject
	StoreActionTimes() foundation.INSArray
	SetStoreActionTimes(value foundation.INSArray)
	TilerUtilization() uint32
	SetTilerUtilization(value uint32)
	Timing() DYShaderProfilerTiming
	SetTiming(value DYShaderProfilerTiming)
	VertexCount() uint32
	SetVertexCount(value uint32)
	VertexShaderBinaryForDrawCall(call objectivec.IObject) objectivec.IObject
	VertexTiming() DYShaderProfilerTiming
	SetVertexTiming(value DYShaderProfilerTiming)
	XpState() float64
	SetXpState(value float64)
	InitWithCoder(coder foundation.INSCoder) DYShaderProfilerResult
}

// Init initializes the instance.
func (d DYShaderProfilerResult) Init() DYShaderProfilerResult {
	rv := objc.SendIfResponds[DYShaderProfilerResult](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfilerResult) Autorelease() DYShaderProfilerResult {
	rv := objc.SendIfResponds[DYShaderProfilerResult](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfilerResult creates a new DYShaderProfilerResult instance.
func NewDYShaderProfilerResult() DYShaderProfilerResult {
	class := getDYShaderProfilerResultClass()
	rv := objc.SendIfResponds[DYShaderProfilerResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderProfilerResultWithCoder(coder objectivec.IObject) DYShaderProfilerResult {
	instance := getDYShaderProfilerResultClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderProfilerResultFromID(rv)
}

func (d DYShaderProfilerResult) _drawCallInfoWithProgramInfoAtFunctionIndex(info objectivec.IObject, index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_drawCallInfoWithProgramInfo:atFunctionIndex:"), info, index)
	return objectivec.Object{ID: rv}
}

// DrawCallInfoWithProgramInfoAtFunctionIndex is an exported wrapper for the private method _drawCallInfoWithProgramInfoAtFunctionIndex.
func (d DYShaderProfilerResult) DrawCallInfoWithProgramInfoAtFunctionIndex(info objectivec.IObject, index uint32) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_drawCallInfoWithProgramInfo:atFunctionIndex:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_drawCallInfoWithProgramInfo:atFunctionIndex:"}
		return nil, err
	}
	return d._drawCallInfoWithProgramInfoAtFunctionIndex(info, index), nil
}

// CanDrawCallInfoWithProgramInfoAtFunctionIndex reports whether the receiver responds to the private selector _drawCallInfoWithProgramInfo:atFunctionIndex:.
func (d DYShaderProfilerResult) CanDrawCallInfoWithProgramInfoAtFunctionIndex() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_drawCallInfoWithProgramInfo:atFunctionIndex:"))
}
func (d DYShaderProfilerResult) AllAdditionalKeys(keys objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allAdditionalKeys:"), keys)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) BinaryInfoForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("binaryInfoForKey:"), key)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) BuildDrawCallIndexMap() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("buildDrawCallIndexMap"))
}
func (d DYShaderProfilerResult) CalculateEncoderProgramInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("calculateEncoderProgramInfo"))
}
func (d DYShaderProfilerResult) CalculateRealDrawCallTimeInfo() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("calculateRealDrawCallTimeInfo"))
}
func (d DYShaderProfilerResult) CalculateRealTimeInfoWithGPUTime(gPUTime float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("calculateRealTimeInfoWithGPUTime:"), gPUTime)
}
func (d DYShaderProfilerResult) ComputeKernelBinaryForDrawCall(call objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("computeKernelBinaryForDrawCall:"), call)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) DrawCallInfoWithFunctionIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoWithFunctionIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) DrawCallInfoWithFunctionIndexSubCommandIndex(index uint32, index2 int32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoWithFunctionIndex:subCommandIndex:"), index, index2)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderProfilerResult) EncoderTimeWithFunctionIndex(index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderTimeWithFunctionIndex:"), index)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) ExportDerivedCounterDataAtPathRenameWhenConflict(path objectivec.IObject, conflict bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("exportDerivedCounterDataAtPath:renameWhenConflict:"), path, conflict)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) FragmentShaderBinaryForDrawCall(call objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fragmentShaderBinaryForDrawCall:"), call)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) PerLineInfoForProgramInfoAtFunctionIndexFragShaderTotalCost(info objectivec.IObject, index uint32, shader bool, cost bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perLineInfoForProgramInfo:atFunctionIndex:fragShader:totalCost:"), info, index, shader, cost)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) ProgramInfoWithId(id uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programInfoWithId:"), id)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) ProgramPipelineInfoWithId(id uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programPipelineInfoWithId:"), id)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) ShaderSourceForProgramInfoAtFunctionIndex(info objectivec.IObject, index uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("shaderSourceForProgramInfo:atFunctionIndex:"), info, index)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) VertexShaderBinaryForDrawCall(call objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vertexShaderBinaryForDrawCall:"), call)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) InitWithCoder(coder foundation.INSCoder) DYShaderProfilerResult {
	rv := objc.SendIfResponds[DYShaderProfilerResult](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderProfilerResultClass DYShaderProfilerResultClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerResultClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderProfilerResult) AveragePerDrawKickDurations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("averagePerDrawKickDurations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetAveragePerDrawKickDurations(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAveragePerDrawKickDurations:"), value)
}
func (d DYShaderProfilerResult) BlitTimeData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("blitTimeData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetBlitTimeData(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBlitTimeData:"), value)
}
func (d DYShaderProfilerResult) CommandBufferCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("commandBufferCount"))
	return rv
}
func (d DYShaderProfilerResult) SetCommandBufferCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCommandBufferCount:"), value)
}
func (d DYShaderProfilerResult) ComputeTiming() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("computeTiming"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerResult) SetComputeTiming(value DYShaderProfilerTiming) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setComputeTiming:"), value)
}
func (d DYShaderProfilerResult) ConsistentStateAchieved() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("consistentStateAchieved"))
	return rv
}
func (d DYShaderProfilerResult) SetConsistentStateAchieved(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConsistentStateAchieved:"), value)
}
func (d DYShaderProfilerResult) DerivedCountersData() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("derivedCountersData"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetDerivedCountersData(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDerivedCountersData:"), value)
}
func (d DYShaderProfilerResult) DeviceUtilization() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("deviceUtilization"))
	return rv
}
func (d DYShaderProfilerResult) SetDeviceUtilization(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceUtilization:"), value)
}
func (d DYShaderProfilerResult) DrawCallInfoList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetDrawCallInfoList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDrawCallInfoList:"), value)
}
func (d DYShaderProfilerResult) EffectiveKickTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("effectiveKickTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEffectiveKickTimes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEffectiveKickTimes:"), value)
}
func (d DYShaderProfilerResult) EffectivePerEncoderDrawKickTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("effectivePerEncoderDrawKickTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEffectivePerEncoderDrawKickTimes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEffectivePerEncoderDrawKickTimes:"), value)
}
func (d DYShaderProfilerResult) EncoderFunctionIndexList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderFunctionIndexList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEncoderFunctionIndexList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderFunctionIndexList:"), value)
}
func (d DYShaderProfilerResult) EncoderFunctionIndexToEncoderIndexMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderFunctionIndexToEncoderIndexMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEncoderFunctionIndexToEncoderIndexMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderFunctionIndexToEncoderIndexMap:"), value)
}
func (d DYShaderProfilerResult) EncoderIndexToLabelMap() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderIndexToLabelMap"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEncoderIndexToLabelMap(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderIndexToLabelMap:"), value)
}
func (d DYShaderProfilerResult) EncoderInfoList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderInfoList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEncoderInfoList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderInfoList:"), value)
}
func (d DYShaderProfilerResult) EncoderProgramInfoList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderProgramInfoList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEncoderProgramInfoList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderProgramInfoList:"), value)
}
func (d DYShaderProfilerResult) EncoderTimeData() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderTimeData"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetEncoderTimeData(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderTimeData:"), value)
}
func (d DYShaderProfilerResult) FragmentCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("fragmentCount"))
	return rv
}
func (d DYShaderProfilerResult) SetFragmentCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentCount:"), value)
}
func (d DYShaderProfilerResult) FragmentTiming() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("fragmentTiming"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerResult) SetFragmentTiming(value DYShaderProfilerTiming) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentTiming:"), value)
}
func (d DYShaderProfilerResult) FrameTime() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("frameTime"))
	return rv
}
func (d DYShaderProfilerResult) SetFrameTime(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFrameTime:"), value)
}
func (d DYShaderProfilerResult) GpuTime() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("gpuTime"))
	return rv
}
func (d DYShaderProfilerResult) SetGpuTime(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGpuTime:"), value)
}
func (d DYShaderProfilerResult) HasCost() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasCost"))
	return rv
}
func (d DYShaderProfilerResult) InstanceCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("instanceCount"))
	return rv
}
func (d DYShaderProfilerResult) SetInstanceCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceCount:"), value)
}
func (d DYShaderProfilerResult) LoadActionTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("loadActionTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetLoadActionTimes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setLoadActionTimes:"), value)
}
func (d DYShaderProfilerResult) PerCommandBufferEncoderCount() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("perCommandBufferEncoderCount"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetPerCommandBufferEncoderCount(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPerCommandBufferEncoderCount:"), value)
}
func (d DYShaderProfilerResult) ProfiledState() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("profiledState"))
	return rv
}
func (d DYShaderProfilerResult) SetProfiledState(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfiledState:"), value)
}
func (d DYShaderProfilerResult) ProgramInfoList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programInfoList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetProgramInfoList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramInfoList:"), value)
}
func (d DYShaderProfilerResult) ProgramPipelineInfoList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programPipelineInfoList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetProgramPipelineInfoList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramPipelineInfoList:"), value)
}
func (d DYShaderProfilerResult) RendererUtilization() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("rendererUtilization"))
	return rv
}
func (d DYShaderProfilerResult) SetRendererUtilization(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRendererUtilization:"), value)
}
func (d DYShaderProfilerResult) StoreActionTimes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("storeActionTimes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerResult) SetStoreActionTimes(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setStoreActionTimes:"), value)
}
func (d DYShaderProfilerResult) TilerUtilization() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("tilerUtilization"))
	return rv
}
func (d DYShaderProfilerResult) SetTilerUtilization(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTilerUtilization:"), value)
}
func (d DYShaderProfilerResult) Timing() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("timing"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerResult) SetTiming(value DYShaderProfilerTiming) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTiming:"), value)
}
func (d DYShaderProfilerResult) VertexCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vertexCount"))
	return rv
}
func (d DYShaderProfilerResult) SetVertexCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexCount:"), value)
}
func (d DYShaderProfilerResult) VertexTiming() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("vertexTiming"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerResult) SetVertexTiming(value DYShaderProfilerTiming) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexTiming:"), value)
}
func (d DYShaderProfilerResult) XpState() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("xpState"))
	return rv
}
func (d DYShaderProfilerResult) SetXpState(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setXpState:"), value)
}
