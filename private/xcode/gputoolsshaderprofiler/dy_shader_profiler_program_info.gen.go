// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfilerProgramInfo] class.
var (
	_DYShaderProfilerProgramInfoClass     DYShaderProfilerProgramInfoClass
	_DYShaderProfilerProgramInfoClassOnce sync.Once
)

func getDYShaderProfilerProgramInfoClass() DYShaderProfilerProgramInfoClass {
	_DYShaderProfilerProgramInfoClassOnce.Do(func() {
		_DYShaderProfilerProgramInfoClass = DYShaderProfilerProgramInfoClass{class: objc.GetClass("DYShaderProfilerProgramInfo")}
	})
	return _DYShaderProfilerProgramInfoClass
}

// GetDYShaderProfilerProgramInfoClass returns the class object for DYShaderProfilerProgramInfo.
func GetDYShaderProfilerProgramInfoClass() DYShaderProfilerProgramInfoClass {
	return getDYShaderProfilerProgramInfoClass()
}

type DYShaderProfilerProgramInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerProgramInfoClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerProgramInfoClass) Alloc() DYShaderProfilerProgramInfo {
	rv := objc.SendIfResponds[DYShaderProfilerProgramInfo](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderProfilerProgramInfo.ComputeProgramId]
//   - [DYShaderProfilerProgramInfo.SetComputeProgramId]
//   - [DYShaderProfilerProgramInfo.ComputeProgramInfo]
//   - [DYShaderProfilerProgramInfo.SetComputeProgramInfo]
//   - [DYShaderProfilerProgramInfo.DrawCallInfoIndices]
//   - [DYShaderProfilerProgramInfo.SetDrawCallInfoIndices]
//   - [DYShaderProfilerProgramInfo.EncodeWithCoder]
//   - [DYShaderProfilerProgramInfo.FragmentCount]
//   - [DYShaderProfilerProgramInfo.SetFragmentCount]
//   - [DYShaderProfilerProgramInfo.FragmentCountPercentage]
//   - [DYShaderProfilerProgramInfo.SetFragmentCountPercentage]
//   - [DYShaderProfilerProgramInfo.FragmentProgramId]
//   - [DYShaderProfilerProgramInfo.SetFragmentProgramId]
//   - [DYShaderProfilerProgramInfo.FragmentShaderInfo]
//   - [DYShaderProfilerProgramInfo.SetFragmentShaderInfo]
//   - [DYShaderProfilerProgramInfo.InstanceCount]
//   - [DYShaderProfilerProgramInfo.SetInstanceCount]
//   - [DYShaderProfilerProgramInfo.InstanceCountPercentage]
//   - [DYShaderProfilerProgramInfo.SetInstanceCountPercentage]
//   - [DYShaderProfilerProgramInfo.IsFragmentShaderMostExpensive]
//   - [DYShaderProfilerProgramInfo.PipelineStateFunctionIndex]
//   - [DYShaderProfilerProgramInfo.SetPipelineStateFunctionIndex]
//   - [DYShaderProfilerProgramInfo.ProgramFunctionIndex]
//   - [DYShaderProfilerProgramInfo.SetProgramFunctionIndex]
//   - [DYShaderProfilerProgramInfo.ProgramId]
//   - [DYShaderProfilerProgramInfo.SetProgramId]
//   - [DYShaderProfilerProgramInfo.ProgramIndex]
//   - [DYShaderProfilerProgramInfo.SetProgramIndex]
//   - [DYShaderProfilerProgramInfo.Separable]
//   - [DYShaderProfilerProgramInfo.SetSeparable]
//   - [DYShaderProfilerProgramInfo.Timing]
//   - [DYShaderProfilerProgramInfo.Valid]
//   - [DYShaderProfilerProgramInfo.SetValid]
//   - [DYShaderProfilerProgramInfo.VertexCount]
//   - [DYShaderProfilerProgramInfo.SetVertexCount]
//   - [DYShaderProfilerProgramInfo.VertexCountPercentage]
//   - [DYShaderProfilerProgramInfo.SetVertexCountPercentage]
//   - [DYShaderProfilerProgramInfo.VertexProgramId]
//   - [DYShaderProfilerProgramInfo.SetVertexProgramId]
//   - [DYShaderProfilerProgramInfo.VertexShaderInfo]
//   - [DYShaderProfilerProgramInfo.SetVertexShaderInfo]
//   - [DYShaderProfilerProgramInfo.InitWithCoder]
type DYShaderProfilerProgramInfo struct {
	objectivec.Object
}

// DYShaderProfilerProgramInfoFromID constructs a [DYShaderProfilerProgramInfo] from an objc.ID.
func DYShaderProfilerProgramInfoFromID(id objc.ID) DYShaderProfilerProgramInfo {
	return DYShaderProfilerProgramInfo{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerProgramInfo implements IDYShaderProfilerProgramInfo.
var _ IDYShaderProfilerProgramInfo = DYShaderProfilerProgramInfo{}

// An interface definition for the [DYShaderProfilerProgramInfo] class.
//
// # Methods
//
//   - [IDYShaderProfilerProgramInfo.ComputeProgramId]
//   - [IDYShaderProfilerProgramInfo.SetComputeProgramId]
//   - [IDYShaderProfilerProgramInfo.ComputeProgramInfo]
//   - [IDYShaderProfilerProgramInfo.SetComputeProgramInfo]
//   - [IDYShaderProfilerProgramInfo.DrawCallInfoIndices]
//   - [IDYShaderProfilerProgramInfo.SetDrawCallInfoIndices]
//   - [IDYShaderProfilerProgramInfo.EncodeWithCoder]
//   - [IDYShaderProfilerProgramInfo.FragmentCount]
//   - [IDYShaderProfilerProgramInfo.SetFragmentCount]
//   - [IDYShaderProfilerProgramInfo.FragmentCountPercentage]
//   - [IDYShaderProfilerProgramInfo.SetFragmentCountPercentage]
//   - [IDYShaderProfilerProgramInfo.FragmentProgramId]
//   - [IDYShaderProfilerProgramInfo.SetFragmentProgramId]
//   - [IDYShaderProfilerProgramInfo.FragmentShaderInfo]
//   - [IDYShaderProfilerProgramInfo.SetFragmentShaderInfo]
//   - [IDYShaderProfilerProgramInfo.InstanceCount]
//   - [IDYShaderProfilerProgramInfo.SetInstanceCount]
//   - [IDYShaderProfilerProgramInfo.InstanceCountPercentage]
//   - [IDYShaderProfilerProgramInfo.SetInstanceCountPercentage]
//   - [IDYShaderProfilerProgramInfo.IsFragmentShaderMostExpensive]
//   - [IDYShaderProfilerProgramInfo.PipelineStateFunctionIndex]
//   - [IDYShaderProfilerProgramInfo.SetPipelineStateFunctionIndex]
//   - [IDYShaderProfilerProgramInfo.ProgramFunctionIndex]
//   - [IDYShaderProfilerProgramInfo.SetProgramFunctionIndex]
//   - [IDYShaderProfilerProgramInfo.ProgramId]
//   - [IDYShaderProfilerProgramInfo.SetProgramId]
//   - [IDYShaderProfilerProgramInfo.ProgramIndex]
//   - [IDYShaderProfilerProgramInfo.SetProgramIndex]
//   - [IDYShaderProfilerProgramInfo.Separable]
//   - [IDYShaderProfilerProgramInfo.SetSeparable]
//   - [IDYShaderProfilerProgramInfo.Timing]
//   - [IDYShaderProfilerProgramInfo.Valid]
//   - [IDYShaderProfilerProgramInfo.SetValid]
//   - [IDYShaderProfilerProgramInfo.VertexCount]
//   - [IDYShaderProfilerProgramInfo.SetVertexCount]
//   - [IDYShaderProfilerProgramInfo.VertexCountPercentage]
//   - [IDYShaderProfilerProgramInfo.SetVertexCountPercentage]
//   - [IDYShaderProfilerProgramInfo.VertexProgramId]
//   - [IDYShaderProfilerProgramInfo.SetVertexProgramId]
//   - [IDYShaderProfilerProgramInfo.VertexShaderInfo]
//   - [IDYShaderProfilerProgramInfo.SetVertexShaderInfo]
//   - [IDYShaderProfilerProgramInfo.InitWithCoder]
type IDYShaderProfilerProgramInfo interface {
	objectivec.IObject

	// Topic: Methods

	ComputeProgramId() uint64
	SetComputeProgramId(value uint64)
	ComputeProgramInfo() IDYShaderProfilerShaderInfo
	SetComputeProgramInfo(value IDYShaderProfilerShaderInfo)
	DrawCallInfoIndices() foundation.INSArray
	SetDrawCallInfoIndices(value foundation.INSArray)
	EncodeWithCoder(coder foundation.INSCoder)
	FragmentCount() uint32
	SetFragmentCount(value uint32)
	FragmentCountPercentage() float64
	SetFragmentCountPercentage(value float64)
	FragmentProgramId() uint64
	SetFragmentProgramId(value uint64)
	FragmentShaderInfo() IDYShaderProfilerShaderInfo
	SetFragmentShaderInfo(value IDYShaderProfilerShaderInfo)
	InstanceCount() uint32
	SetInstanceCount(value uint32)
	InstanceCountPercentage() float64
	SetInstanceCountPercentage(value float64)
	IsFragmentShaderMostExpensive() bool
	PipelineStateFunctionIndex() uint64
	SetPipelineStateFunctionIndex(value uint64)
	ProgramFunctionIndex() uint64
	SetProgramFunctionIndex(value uint64)
	ProgramId() uint64
	SetProgramId(value uint64)
	ProgramIndex() uint32
	SetProgramIndex(value uint32)
	Separable() bool
	SetSeparable(value bool)
	Timing() DYShaderProfilerTiming
	Valid() bool
	SetValid(value bool)
	VertexCount() uint32
	SetVertexCount(value uint32)
	VertexCountPercentage() float64
	SetVertexCountPercentage(value float64)
	VertexProgramId() uint64
	SetVertexProgramId(value uint64)
	VertexShaderInfo() IDYShaderProfilerShaderInfo
	SetVertexShaderInfo(value IDYShaderProfilerShaderInfo)
	InitWithCoder(coder foundation.INSCoder) DYShaderProfilerProgramInfo
}

// Init initializes the instance.
func (d DYShaderProfilerProgramInfo) Init() DYShaderProfilerProgramInfo {
	rv := objc.SendIfResponds[DYShaderProfilerProgramInfo](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfilerProgramInfo) Autorelease() DYShaderProfilerProgramInfo {
	rv := objc.SendIfResponds[DYShaderProfilerProgramInfo](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfilerProgramInfo creates a new DYShaderProfilerProgramInfo instance.
func NewDYShaderProfilerProgramInfo() DYShaderProfilerProgramInfo {
	class := getDYShaderProfilerProgramInfoClass()
	rv := objc.SendIfResponds[DYShaderProfilerProgramInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderProfilerProgramInfoWithCoder(coder objectivec.IObject) DYShaderProfilerProgramInfo {
	instance := getDYShaderProfilerProgramInfoClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderProfilerProgramInfoFromID(rv)
}

func (d DYShaderProfilerProgramInfo) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderProfilerProgramInfo) InitWithCoder(coder foundation.INSCoder) DYShaderProfilerProgramInfo {
	rv := objc.SendIfResponds[DYShaderProfilerProgramInfo](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderProfilerProgramInfoClass DYShaderProfilerProgramInfoClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerProgramInfoClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderProfilerProgramInfo) ComputeProgramId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("computeProgramId"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetComputeProgramId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setComputeProgramId:"), value)
}
func (d DYShaderProfilerProgramInfo) ComputeProgramInfo() IDYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("computeProgramInfo"))
	return DYShaderProfilerShaderInfoFromID(objc.ID(rv))
}
func (d DYShaderProfilerProgramInfo) SetComputeProgramInfo(value IDYShaderProfilerShaderInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setComputeProgramInfo:"), value)
}
func (d DYShaderProfilerProgramInfo) DrawCallInfoIndices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("drawCallInfoIndices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (d DYShaderProfilerProgramInfo) SetDrawCallInfoIndices(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDrawCallInfoIndices:"), value)
}
func (d DYShaderProfilerProgramInfo) FragmentCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("fragmentCount"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetFragmentCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentCount:"), value)
}
func (d DYShaderProfilerProgramInfo) FragmentCountPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("fragmentCountPercentage"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetFragmentCountPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentCountPercentage:"), value)
}
func (d DYShaderProfilerProgramInfo) FragmentProgramId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("fragmentProgramId"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetFragmentProgramId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentProgramId:"), value)
}
func (d DYShaderProfilerProgramInfo) FragmentShaderInfo() IDYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("fragmentShaderInfo"))
	return DYShaderProfilerShaderInfoFromID(objc.ID(rv))
}
func (d DYShaderProfilerProgramInfo) SetFragmentShaderInfo(value IDYShaderProfilerShaderInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setFragmentShaderInfo:"), value)
}
func (d DYShaderProfilerProgramInfo) InstanceCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("instanceCount"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetInstanceCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceCount:"), value)
}
func (d DYShaderProfilerProgramInfo) InstanceCountPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("instanceCountPercentage"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetInstanceCountPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setInstanceCountPercentage:"), value)
}
func (d DYShaderProfilerProgramInfo) IsFragmentShaderMostExpensive() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isFragmentShaderMostExpensive"))
	return rv
}
func (d DYShaderProfilerProgramInfo) PipelineStateFunctionIndex() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pipelineStateFunctionIndex"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetPipelineStateFunctionIndex(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPipelineStateFunctionIndex:"), value)
}
func (d DYShaderProfilerProgramInfo) ProgramFunctionIndex() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("programFunctionIndex"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetProgramFunctionIndex(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramFunctionIndex:"), value)
}
func (d DYShaderProfilerProgramInfo) ProgramId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("programId"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetProgramId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramId:"), value)
}
func (d DYShaderProfilerProgramInfo) ProgramIndex() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("programIndex"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetProgramIndex(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setProgramIndex:"), value)
}
func (d DYShaderProfilerProgramInfo) Separable() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("separable"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetSeparable(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSeparable:"), value)
}
func (d DYShaderProfilerProgramInfo) Timing() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("timing"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerProgramInfo) Valid() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("valid"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetValid(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setValid:"), value)
}
func (d DYShaderProfilerProgramInfo) VertexCount() uint32 {
	rv := objc.SendIfResponds[uint32](d.ID, objc.Sel("vertexCount"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetVertexCount(value uint32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexCount:"), value)
}
func (d DYShaderProfilerProgramInfo) VertexCountPercentage() float64 {
	rv := objc.SendIfResponds[float64](d.ID, objc.Sel("vertexCountPercentage"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetVertexCountPercentage(value float64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexCountPercentage:"), value)
}
func (d DYShaderProfilerProgramInfo) VertexProgramId() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("vertexProgramId"))
	return rv
}
func (d DYShaderProfilerProgramInfo) SetVertexProgramId(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexProgramId:"), value)
}
func (d DYShaderProfilerProgramInfo) VertexShaderInfo() IDYShaderProfilerShaderInfo {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("vertexShaderInfo"))
	return DYShaderProfilerShaderInfoFromID(objc.ID(rv))
}
func (d DYShaderProfilerProgramInfo) SetVertexShaderInfo(value IDYShaderProfilerShaderInfo) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setVertexShaderInfo:"), value)
}
