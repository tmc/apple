// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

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
//   - [DYShaderProfilerResult.DrawCallInfoWithFunctionIndex]
//   - [DYShaderProfilerResult.DrawCallInfoWithFunctionIndexSubCommandIndex]
//   - [DYShaderProfilerResult.ProgramInfoWithId]
//   - [DYShaderProfilerResult.BuildDrawCallIndexMap]
//   - [DYShaderProfilerResult.CalculateRealDrawCallTimeInfo]
//   - [DYShaderProfilerResult.CalculateRealTimeInfoWithGPUTime]
//   - [DYShaderProfilerResult.DrawCallInfoList]
//   - [DYShaderProfilerResult.SetDrawCallInfoList]
//   - [DYShaderProfilerResult.ProgramInfoList]
//   - [DYShaderProfilerResult.SetProgramInfoList]
//   - [DYShaderProfilerResult.EncoderInfoList]
//   - [DYShaderProfilerResult.SetEncoderInfoList]
//   - [DYShaderProfilerResult.DerivedCountersData]
//   - [DYShaderProfilerResult.SetDerivedCountersData]
//   - [DYShaderProfilerResult.VertexCount]
//   - [DYShaderProfilerResult.SetVertexCount]
//   - [DYShaderProfilerResult.FragmentCount]
//   - [DYShaderProfilerResult.SetFragmentCount]
//   - [DYShaderProfilerResult.InstanceCount]
//   - [DYShaderProfilerResult.SetInstanceCount]
//   - [DYShaderProfilerResult.CommandBufferCount]
//   - [DYShaderProfilerResult.SetCommandBufferCount]
//   - [DYShaderProfilerResult.FrameTime]
//   - [DYShaderProfilerResult.SetFrameTime]
//   - [DYShaderProfilerResult.DeviceUtilization]
//   - [DYShaderProfilerResult.SetDeviceUtilization]
//   - [DYShaderProfilerResult.TilerUtilization]
//   - [DYShaderProfilerResult.SetTilerUtilization]
//   - [DYShaderProfilerResult.RendererUtilization]
//   - [DYShaderProfilerResult.SetRendererUtilization]
//   - [DYShaderProfilerResult.GpuTime]
//   - [DYShaderProfilerResult.SetGpuTime]
//   - [DYShaderProfilerResult.ProfiledState]
//   - [DYShaderProfilerResult.SetProfiledState]
//   - [DYShaderProfilerResult.ConsistentStateAchieved]
//   - [DYShaderProfilerResult.SetConsistentStateAchieved]
//   - [DYShaderProfilerResult.HasCost]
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
//   - [IDYShaderProfilerResult.DrawCallInfoWithFunctionIndex]
//   - [IDYShaderProfilerResult.DrawCallInfoWithFunctionIndexSubCommandIndex]
//   - [IDYShaderProfilerResult.ProgramInfoWithId]
//   - [IDYShaderProfilerResult.BuildDrawCallIndexMap]
//   - [IDYShaderProfilerResult.CalculateRealDrawCallTimeInfo]
//   - [IDYShaderProfilerResult.CalculateRealTimeInfoWithGPUTime]
//   - [IDYShaderProfilerResult.DrawCallInfoList]
//   - [IDYShaderProfilerResult.SetDrawCallInfoList]
//   - [IDYShaderProfilerResult.ProgramInfoList]
//   - [IDYShaderProfilerResult.SetProgramInfoList]
//   - [IDYShaderProfilerResult.EncoderInfoList]
//   - [IDYShaderProfilerResult.SetEncoderInfoList]
//   - [IDYShaderProfilerResult.DerivedCountersData]
//   - [IDYShaderProfilerResult.SetDerivedCountersData]
//   - [IDYShaderProfilerResult.VertexCount]
//   - [IDYShaderProfilerResult.SetVertexCount]
//   - [IDYShaderProfilerResult.FragmentCount]
//   - [IDYShaderProfilerResult.SetFragmentCount]
//   - [IDYShaderProfilerResult.InstanceCount]
//   - [IDYShaderProfilerResult.SetInstanceCount]
//   - [IDYShaderProfilerResult.CommandBufferCount]
//   - [IDYShaderProfilerResult.SetCommandBufferCount]
//   - [IDYShaderProfilerResult.FrameTime]
//   - [IDYShaderProfilerResult.SetFrameTime]
//   - [IDYShaderProfilerResult.DeviceUtilization]
//   - [IDYShaderProfilerResult.SetDeviceUtilization]
//   - [IDYShaderProfilerResult.TilerUtilization]
//   - [IDYShaderProfilerResult.SetTilerUtilization]
//   - [IDYShaderProfilerResult.RendererUtilization]
//   - [IDYShaderProfilerResult.SetRendererUtilization]
//   - [IDYShaderProfilerResult.GpuTime]
//   - [IDYShaderProfilerResult.SetGpuTime]
//   - [IDYShaderProfilerResult.ProfiledState]
//   - [IDYShaderProfilerResult.SetProfiledState]
//   - [IDYShaderProfilerResult.ConsistentStateAchieved]
//   - [IDYShaderProfilerResult.SetConsistentStateAchieved]
//   - [IDYShaderProfilerResult.HasCost]
type IDYShaderProfilerResult interface {
	objectivec.IObject

	// Topic: Methods

	DrawCallInfoWithFunctionIndex(functionIndex uint32) objectivec.IObject
	DrawCallInfoWithFunctionIndexSubCommandIndex(functionIndex uint32, subCommandIndex int) objectivec.IObject
	ProgramInfoWithId(programID uint64) objectivec.IObject
	BuildDrawCallIndexMap()
	CalculateRealDrawCallTimeInfo()
	CalculateRealTimeInfoWithGPUTime(gpuTime float64)
	DrawCallInfoList() objectivec.IObject
	SetDrawCallInfoList(value objectivec.IObject)
	ProgramInfoList() objectivec.IObject
	SetProgramInfoList(value objectivec.IObject)
	EncoderInfoList() objectivec.IObject
	SetEncoderInfoList(value objectivec.IObject)
	DerivedCountersData() objectivec.IObject
	SetDerivedCountersData(value objectivec.IObject)
	VertexCount() uint32
	SetVertexCount(value uint32)
	FragmentCount() uint32
	SetFragmentCount(value uint32)
	InstanceCount() uint32
	SetInstanceCount(value uint32)
	CommandBufferCount() uint32
	SetCommandBufferCount(value uint32)
	FrameTime() uint64
	SetFrameTime(value uint64)
	DeviceUtilization() uint32
	SetDeviceUtilization(value uint32)
	TilerUtilization() uint32
	SetTilerUtilization(value uint32)
	RendererUtilization() uint32
	SetRendererUtilization(value uint32)
	GpuTime() float64
	SetGpuTime(value float64)
	ProfiledState() uint32
	SetProfiledState(value uint32)
	ConsistentStateAchieved() bool
	SetConsistentStateAchieved(value bool)
	HasCost() bool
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

func (d DYShaderProfilerResult) DrawCallInfoWithFunctionIndex(functionIndex uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoWithFunctionIndex:"), functionIndex)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) DrawCallInfoWithFunctionIndexSubCommandIndex(functionIndex uint32, subCommandIndex int) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoWithFunctionIndex:subCommandIndex:"), functionIndex, subCommandIndex)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) ProgramInfoWithId(programID uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programInfoWithId:"), programID)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) BuildDrawCallIndexMap() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("buildDrawCallIndexMap"))
}
func (d DYShaderProfilerResult) CalculateRealDrawCallTimeInfo() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("calculateRealDrawCallTimeInfo"))
}
func (d DYShaderProfilerResult) CalculateRealTimeInfoWithGPUTime(gpuTime float64) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("calculateRealTimeInfoWithGPUTime:"), gpuTime)
}

func (_DYShaderProfilerResultClass DYShaderProfilerResultClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerResultClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderProfilerResult) DrawCallInfoList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoList"))
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) SetDrawCallInfoList(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDrawCallInfoList:"), value)
}
func (d DYShaderProfilerResult) ProgramInfoList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("programInfoList"))
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) SetProgramInfoList(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramInfoList:"), value)
}
func (d DYShaderProfilerResult) EncoderInfoList() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("encoderInfoList"))
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) SetEncoderInfoList(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setEncoderInfoList:"), value)
}
func (d DYShaderProfilerResult) DerivedCountersData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("derivedCountersData"))
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfilerResult) SetDerivedCountersData(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDerivedCountersData:"), value)
}
func (d DYShaderProfilerResult) VertexCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vertexCount"))
	return rv
}
func (d DYShaderProfilerResult) SetVertexCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexCount:"), value)
}
func (d DYShaderProfilerResult) FragmentCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("fragmentCount"))
	return rv
}
func (d DYShaderProfilerResult) SetFragmentCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentCount:"), value)
}
func (d DYShaderProfilerResult) InstanceCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("instanceCount"))
	return rv
}
func (d DYShaderProfilerResult) SetInstanceCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceCount:"), value)
}
func (d DYShaderProfilerResult) CommandBufferCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("commandBufferCount"))
	return rv
}
func (d DYShaderProfilerResult) SetCommandBufferCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCommandBufferCount:"), value)
}
func (d DYShaderProfilerResult) FrameTime() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("frameTime"))
	return rv
}
func (d DYShaderProfilerResult) SetFrameTime(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFrameTime:"), value)
}
func (d DYShaderProfilerResult) DeviceUtilization() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("deviceUtilization"))
	return rv
}
func (d DYShaderProfilerResult) SetDeviceUtilization(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDeviceUtilization:"), value)
}
func (d DYShaderProfilerResult) TilerUtilization() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("tilerUtilization"))
	return rv
}
func (d DYShaderProfilerResult) SetTilerUtilization(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTilerUtilization:"), value)
}
func (d DYShaderProfilerResult) RendererUtilization() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("rendererUtilization"))
	return rv
}
func (d DYShaderProfilerResult) SetRendererUtilization(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRendererUtilization:"), value)
}
func (d DYShaderProfilerResult) GpuTime() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("gpuTime"))
	return rv
}
func (d DYShaderProfilerResult) SetGpuTime(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setGpuTime:"), value)
}
func (d DYShaderProfilerResult) ProfiledState() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("profiledState"))
	return rv
}
func (d DYShaderProfilerResult) SetProfiledState(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProfiledState:"), value)
}
func (d DYShaderProfilerResult) ConsistentStateAchieved() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("consistentStateAchieved"))
	return rv
}
func (d DYShaderProfilerResult) SetConsistentStateAchieved(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConsistentStateAchieved:"), value)
}
func (d DYShaderProfilerResult) HasCost() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("hasCost"))
	return rv
}
