// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfilerDrawCallInfo] class.
var (
	_DYShaderProfilerDrawCallInfoClass     DYShaderProfilerDrawCallInfoClass
	_DYShaderProfilerDrawCallInfoClassOnce sync.Once
)

func getDYShaderProfilerDrawCallInfoClass() DYShaderProfilerDrawCallInfoClass {
	_DYShaderProfilerDrawCallInfoClassOnce.Do(func() {
		_DYShaderProfilerDrawCallInfoClass = DYShaderProfilerDrawCallInfoClass{class: objc.GetClass("DYShaderProfilerDrawCallInfo")}
	})
	return _DYShaderProfilerDrawCallInfoClass
}

// GetDYShaderProfilerDrawCallInfoClass returns the class object for DYShaderProfilerDrawCallInfo.
func GetDYShaderProfilerDrawCallInfoClass() DYShaderProfilerDrawCallInfoClass {
	return getDYShaderProfilerDrawCallInfoClass()
}

type DYShaderProfilerDrawCallInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerDrawCallInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerDrawCallInfoClass) Alloc() DYShaderProfilerDrawCallInfo {
	rv := objc.SendIfResponds[DYShaderProfilerDrawCallInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderProfilerDrawCallInfo.AllShaderKeys]
//   - [DYShaderProfilerDrawCallInfo.SetAllShaderKeys]
//   - [DYShaderProfilerDrawCallInfo.BlendingIsEnabled]
//   - [DYShaderProfilerDrawCallInfo.SetBlendingIsEnabled]
//   - [DYShaderProfilerDrawCallInfo.ComanndBufferIndex]
//   - [DYShaderProfilerDrawCallInfo.CommandBufferIndex]
//   - [DYShaderProfilerDrawCallInfo.SetCommandBufferIndex]
//   - [DYShaderProfilerDrawCallInfo.CommandType]
//   - [DYShaderProfilerDrawCallInfo.SetCommandType]
//   - [DYShaderProfilerDrawCallInfo.ComputeTiming]
//   - [DYShaderProfilerDrawCallInfo.DrawCallIndex]
//   - [DYShaderProfilerDrawCallInfo.SetDrawCallIndex]
//   - [DYShaderProfilerDrawCallInfo.EncodeWithCoder]
//   - [DYShaderProfilerDrawCallInfo.EncoderFunctionIndex]
//   - [DYShaderProfilerDrawCallInfo.SetEncoderFunctionIndex]
//   - [DYShaderProfilerDrawCallInfo.EncoderIndex]
//   - [DYShaderProfilerDrawCallInfo.SetEncoderIndex]
//   - [DYShaderProfilerDrawCallInfo.EncoderStateId]
//   - [DYShaderProfilerDrawCallInfo.SetEncoderStateId]
//   - [DYShaderProfilerDrawCallInfo.FragmentCount]
//   - [DYShaderProfilerDrawCallInfo.SetFragmentCount]
//   - [DYShaderProfilerDrawCallInfo.FragmentCountPercentage]
//   - [DYShaderProfilerDrawCallInfo.SetFragmentCountPercentage]
//   - [DYShaderProfilerDrawCallInfo.FragmentShaderUseDiscard]
//   - [DYShaderProfilerDrawCallInfo.SetFragmentShaderUseDiscard]
//   - [DYShaderProfilerDrawCallInfo.FragmentShaderWriteDepth]
//   - [DYShaderProfilerDrawCallInfo.SetFragmentShaderWriteDepth]
//   - [DYShaderProfilerDrawCallInfo.FragmentTiming]
//   - [DYShaderProfilerDrawCallInfo.FunctionIndex]
//   - [DYShaderProfilerDrawCallInfo.SetFunctionIndex]
//   - [DYShaderProfilerDrawCallInfo.InstanceCount]
//   - [DYShaderProfilerDrawCallInfo.SetInstanceCount]
//   - [DYShaderProfilerDrawCallInfo.InstanceCountPercentage]
//   - [DYShaderProfilerDrawCallInfo.SetInstanceCountPercentage]
//   - [DYShaderProfilerDrawCallInfo.IsComputeDispatchCall]
//   - [DYShaderProfilerDrawCallInfo.PipelineStateFunctionIndex]
//   - [DYShaderProfilerDrawCallInfo.SetPipelineStateFunctionIndex]
//   - [DYShaderProfilerDrawCallInfo.PipelineStateId]
//   - [DYShaderProfilerDrawCallInfo.SetPipelineStateId]
//   - [DYShaderProfilerDrawCallInfo.PipelineStateIndex]
//   - [DYShaderProfilerDrawCallInfo.SetPipelineStateIndex]
//   - [DYShaderProfilerDrawCallInfo.ProgramInfo]
//   - [DYShaderProfilerDrawCallInfo.SetProgramInfo]
//   - [DYShaderProfilerDrawCallInfo.SubCommandIndex]
//   - [DYShaderProfilerDrawCallInfo.SetSubCommandIndex]
//   - [DYShaderProfilerDrawCallInfo.Timing]
//   - [DYShaderProfilerDrawCallInfo.VertexCount]
//   - [DYShaderProfilerDrawCallInfo.SetVertexCount]
//   - [DYShaderProfilerDrawCallInfo.VertexCountPercentage]
//   - [DYShaderProfilerDrawCallInfo.SetVertexCountPercentage]
//   - [DYShaderProfilerDrawCallInfo.VertexTiming]
//   - [DYShaderProfilerDrawCallInfo.InitWithCoder]
type DYShaderProfilerDrawCallInfo struct {
	objectivec.Object
}

// DYShaderProfilerDrawCallInfoFromID constructs a [DYShaderProfilerDrawCallInfo] from an objc.ID.
func DYShaderProfilerDrawCallInfoFromID(id objc.ID) DYShaderProfilerDrawCallInfo {
	return DYShaderProfilerDrawCallInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerDrawCallInfo implements IDYShaderProfilerDrawCallInfo.
var _ IDYShaderProfilerDrawCallInfo = DYShaderProfilerDrawCallInfo{}

// An interface definition for the [DYShaderProfilerDrawCallInfo] class.
//
// # Methods
//
//   - [IDYShaderProfilerDrawCallInfo.AllShaderKeys]
//   - [IDYShaderProfilerDrawCallInfo.SetAllShaderKeys]
//   - [IDYShaderProfilerDrawCallInfo.BlendingIsEnabled]
//   - [IDYShaderProfilerDrawCallInfo.SetBlendingIsEnabled]
//   - [IDYShaderProfilerDrawCallInfo.ComanndBufferIndex]
//   - [IDYShaderProfilerDrawCallInfo.CommandBufferIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetCommandBufferIndex]
//   - [IDYShaderProfilerDrawCallInfo.CommandType]
//   - [IDYShaderProfilerDrawCallInfo.SetCommandType]
//   - [IDYShaderProfilerDrawCallInfo.ComputeTiming]
//   - [IDYShaderProfilerDrawCallInfo.DrawCallIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetDrawCallIndex]
//   - [IDYShaderProfilerDrawCallInfo.EncodeWithCoder]
//   - [IDYShaderProfilerDrawCallInfo.EncoderFunctionIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetEncoderFunctionIndex]
//   - [IDYShaderProfilerDrawCallInfo.EncoderIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetEncoderIndex]
//   - [IDYShaderProfilerDrawCallInfo.EncoderStateId]
//   - [IDYShaderProfilerDrawCallInfo.SetEncoderStateId]
//   - [IDYShaderProfilerDrawCallInfo.FragmentCount]
//   - [IDYShaderProfilerDrawCallInfo.SetFragmentCount]
//   - [IDYShaderProfilerDrawCallInfo.FragmentCountPercentage]
//   - [IDYShaderProfilerDrawCallInfo.SetFragmentCountPercentage]
//   - [IDYShaderProfilerDrawCallInfo.FragmentShaderUseDiscard]
//   - [IDYShaderProfilerDrawCallInfo.SetFragmentShaderUseDiscard]
//   - [IDYShaderProfilerDrawCallInfo.FragmentShaderWriteDepth]
//   - [IDYShaderProfilerDrawCallInfo.SetFragmentShaderWriteDepth]
//   - [IDYShaderProfilerDrawCallInfo.FragmentTiming]
//   - [IDYShaderProfilerDrawCallInfo.FunctionIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetFunctionIndex]
//   - [IDYShaderProfilerDrawCallInfo.InstanceCount]
//   - [IDYShaderProfilerDrawCallInfo.SetInstanceCount]
//   - [IDYShaderProfilerDrawCallInfo.InstanceCountPercentage]
//   - [IDYShaderProfilerDrawCallInfo.SetInstanceCountPercentage]
//   - [IDYShaderProfilerDrawCallInfo.IsComputeDispatchCall]
//   - [IDYShaderProfilerDrawCallInfo.PipelineStateFunctionIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetPipelineStateFunctionIndex]
//   - [IDYShaderProfilerDrawCallInfo.PipelineStateId]
//   - [IDYShaderProfilerDrawCallInfo.SetPipelineStateId]
//   - [IDYShaderProfilerDrawCallInfo.PipelineStateIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetPipelineStateIndex]
//   - [IDYShaderProfilerDrawCallInfo.ProgramInfo]
//   - [IDYShaderProfilerDrawCallInfo.SetProgramInfo]
//   - [IDYShaderProfilerDrawCallInfo.SubCommandIndex]
//   - [IDYShaderProfilerDrawCallInfo.SetSubCommandIndex]
//   - [IDYShaderProfilerDrawCallInfo.Timing]
//   - [IDYShaderProfilerDrawCallInfo.VertexCount]
//   - [IDYShaderProfilerDrawCallInfo.SetVertexCount]
//   - [IDYShaderProfilerDrawCallInfo.VertexCountPercentage]
//   - [IDYShaderProfilerDrawCallInfo.SetVertexCountPercentage]
//   - [IDYShaderProfilerDrawCallInfo.VertexTiming]
//   - [IDYShaderProfilerDrawCallInfo.InitWithCoder]
type IDYShaderProfilerDrawCallInfo interface {
	objectivec.IObject

	// Topic: Methods

	AllShaderKeys() foundation.INSArray
	SetAllShaderKeys(value foundation.INSArray)
	BlendingIsEnabled() bool
	SetBlendingIsEnabled(value bool)
	ComanndBufferIndex() uint32
	CommandBufferIndex() uint32
	SetCommandBufferIndex(value uint32)
	CommandType() uint32
	SetCommandType(value uint32)
	ComputeTiming() DYShaderProfilerTiming
	DrawCallIndex() uint32
	SetDrawCallIndex(value uint32)
	EncodeWithCoder(coder foundation.INSCoder)
	EncoderFunctionIndex() uint64
	SetEncoderFunctionIndex(value uint64)
	EncoderIndex() uint32
	SetEncoderIndex(value uint32)
	EncoderStateId() uint64
	SetEncoderStateId(value uint64)
	FragmentCount() uint32
	SetFragmentCount(value uint32)
	FragmentCountPercentage() float64
	SetFragmentCountPercentage(value float64)
	FragmentShaderUseDiscard() bool
	SetFragmentShaderUseDiscard(value bool)
	FragmentShaderWriteDepth() bool
	SetFragmentShaderWriteDepth(value bool)
	FragmentTiming() DYShaderProfilerTiming
	FunctionIndex() uint32
	SetFunctionIndex(value uint32)
	InstanceCount() uint32
	SetInstanceCount(value uint32)
	InstanceCountPercentage() float64
	SetInstanceCountPercentage(value float64)
	IsComputeDispatchCall() bool
	PipelineStateFunctionIndex() uint64
	SetPipelineStateFunctionIndex(value uint64)
	PipelineStateId() uint64
	SetPipelineStateId(value uint64)
	PipelineStateIndex() uint32
	SetPipelineStateIndex(value uint32)
	ProgramInfo() IDYShaderProfilerProgramInfo
	SetProgramInfo(value IDYShaderProfilerProgramInfo)
	SubCommandIndex() int32
	SetSubCommandIndex(value int32)
	Timing() DYShaderProfilerTiming
	VertexCount() uint32
	SetVertexCount(value uint32)
	VertexCountPercentage() float64
	SetVertexCountPercentage(value float64)
	VertexTiming() DYShaderProfilerTiming
	InitWithCoder(coder foundation.INSCoder) DYShaderProfilerDrawCallInfo
}

// Init initializes the instance.
func (d DYShaderProfilerDrawCallInfo) Init() DYShaderProfilerDrawCallInfo {
	rv := objc.SendIfResponds[DYShaderProfilerDrawCallInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfilerDrawCallInfo) Autorelease() DYShaderProfilerDrawCallInfo {
	rv := objc.SendIfResponds[DYShaderProfilerDrawCallInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfilerDrawCallInfo creates a new DYShaderProfilerDrawCallInfo instance.
func NewDYShaderProfilerDrawCallInfo() DYShaderProfilerDrawCallInfo {
	class := getDYShaderProfilerDrawCallInfoClass()
	rv := objc.SendIfResponds[DYShaderProfilerDrawCallInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderProfilerDrawCallInfoWithCoder(coder objectivec.IObject) DYShaderProfilerDrawCallInfo {
	instance := getDYShaderProfilerDrawCallInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderProfilerDrawCallInfoFromID(rv)
}

func (d DYShaderProfilerDrawCallInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderProfilerDrawCallInfo) IsComputeDispatchCall() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isComputeDispatchCall"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) InitWithCoder(coder foundation.INSCoder) DYShaderProfilerDrawCallInfo {
	rv := objc.SendIfResponds[DYShaderProfilerDrawCallInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderProfilerDrawCallInfoClass DYShaderProfilerDrawCallInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerDrawCallInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderProfilerDrawCallInfo) AllShaderKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allShaderKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerDrawCallInfo) SetAllShaderKeys(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAllShaderKeys:"), value)
}
func (d DYShaderProfilerDrawCallInfo) BlendingIsEnabled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("blendingIsEnabled"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetBlendingIsEnabled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setBlendingIsEnabled:"), value)
}
func (d DYShaderProfilerDrawCallInfo) ComanndBufferIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("comanndBufferIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) CommandBufferIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("commandBufferIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetCommandBufferIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCommandBufferIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) CommandType() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("commandType"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetCommandType(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCommandType:"), value)
}
func (d DYShaderProfilerDrawCallInfo) ComputeTiming() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("computeTiming"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerDrawCallInfo) DrawCallIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("drawCallIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetDrawCallIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDrawCallIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) EncoderFunctionIndex() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("encoderFunctionIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetEncoderFunctionIndex(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderFunctionIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) EncoderIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("encoderIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetEncoderIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) EncoderStateId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("encoderStateId"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetEncoderStateId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderStateId:"), value)
}
func (d DYShaderProfilerDrawCallInfo) FragmentCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("fragmentCount"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetFragmentCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentCount:"), value)
}
func (d DYShaderProfilerDrawCallInfo) FragmentCountPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("fragmentCountPercentage"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetFragmentCountPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentCountPercentage:"), value)
}
func (d DYShaderProfilerDrawCallInfo) FragmentShaderUseDiscard() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fragmentShaderUseDiscard"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetFragmentShaderUseDiscard(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentShaderUseDiscard:"), value)
}
func (d DYShaderProfilerDrawCallInfo) FragmentShaderWriteDepth() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("fragmentShaderWriteDepth"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetFragmentShaderWriteDepth(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentShaderWriteDepth:"), value)
}
func (d DYShaderProfilerDrawCallInfo) FragmentTiming() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("fragmentTiming"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerDrawCallInfo) FunctionIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("functionIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetFunctionIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFunctionIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) InstanceCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("instanceCount"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetInstanceCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceCount:"), value)
}
func (d DYShaderProfilerDrawCallInfo) InstanceCountPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("instanceCountPercentage"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetInstanceCountPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceCountPercentage:"), value)
}
func (d DYShaderProfilerDrawCallInfo) PipelineStateFunctionIndex() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pipelineStateFunctionIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetPipelineStateFunctionIndex(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPipelineStateFunctionIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) PipelineStateId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pipelineStateId"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetPipelineStateId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPipelineStateId:"), value)
}
func (d DYShaderProfilerDrawCallInfo) PipelineStateIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("pipelineStateIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetPipelineStateIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPipelineStateIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) ProgramInfo() IDYShaderProfilerProgramInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programInfo"))
	return DYShaderProfilerProgramInfoFromID(objc.ID(rv))
}
func (d DYShaderProfilerDrawCallInfo) SetProgramInfo(value IDYShaderProfilerProgramInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramInfo:"), value)
}
func (d DYShaderProfilerDrawCallInfo) SubCommandIndex() int32 {
	rv := objc.SendIfResponds[int32](d.ID, objc.Sel("subCommandIndex"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetSubCommandIndex(value int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSubCommandIndex:"), value)
}
func (d DYShaderProfilerDrawCallInfo) Timing() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("timing"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerDrawCallInfo) VertexCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vertexCount"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetVertexCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexCount:"), value)
}
func (d DYShaderProfilerDrawCallInfo) VertexCountPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("vertexCountPercentage"))
	return rv
}
func (d DYShaderProfilerDrawCallInfo) SetVertexCountPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexCountPercentage:"), value)
}
func (d DYShaderProfilerDrawCallInfo) VertexTiming() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("vertexTiming"))
	return DYShaderProfilerTiming(rv)
}
