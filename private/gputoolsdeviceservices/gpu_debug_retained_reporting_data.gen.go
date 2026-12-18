// Code generated from Apple documentation for gputoolsdeviceservices. DO NOT EDIT.

package gputoolsdeviceservices

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GPUDebugRetainedReportingData] class.
var (
	_GPUDebugRetainedReportingDataClass     GPUDebugRetainedReportingDataClass
	_GPUDebugRetainedReportingDataClassOnce sync.Once
)

func getGPUDebugRetainedReportingDataClass() GPUDebugRetainedReportingDataClass {
	_GPUDebugRetainedReportingDataClassOnce.Do(func() {
		_GPUDebugRetainedReportingDataClass = GPUDebugRetainedReportingDataClass{class: objc.GetClass("GPUDebugRetainedReportingData")}
	})
	return _GPUDebugRetainedReportingDataClass
}

// GetGPUDebugRetainedReportingDataClass returns the class object for GPUDebugRetainedReportingData.
func GetGPUDebugRetainedReportingDataClass() GPUDebugRetainedReportingDataClass {
	return getGPUDebugRetainedReportingDataClass()
}

type GPUDebugRetainedReportingDataClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GPUDebugRetainedReportingDataClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GPUDebugRetainedReportingDataClass) Alloc() GPUDebugRetainedReportingData {
	rv := objc.SendIfResponds[GPUDebugRetainedReportingData](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GPUDebugRetainedReportingData.AddUsedBuffer]
//   - [GPUDebugRetainedReportingData.CbAllocations]
//   - [GPUDebugRetainedReportingData.SetCbAllocations]
//   - [GPUDebugRetainedReportingData.CbResidencySet]
//   - [GPUDebugRetainedReportingData.SetCbResidencySet]
//   - [GPUDebugRetainedReportingData.PrivateData]
//   - [GPUDebugRetainedReportingData.SetPrivateData]
//   - [GPUDebugRetainedReportingData.SetEncoderLabelForIndexEncoderIndex]
//   - [GPUDebugRetainedReportingData.UsedPipelineStates]
//   - [GPUDebugRetainedReportingData.SetUsedPipelineStates]
//   - [GPUDebugRetainedReportingData.InitWithValue]
type GPUDebugRetainedReportingData struct {
	objectivec.Object
}

// GPUDebugRetainedReportingDataFromID constructs a [GPUDebugRetainedReportingData] from an objc.ID.
func GPUDebugRetainedReportingDataFromID(id objc.ID) GPUDebugRetainedReportingData {
	return GPUDebugRetainedReportingData{objectivec.Object{ID: id}}
}

// Ensure GPUDebugRetainedReportingData implements IGPUDebugRetainedReportingData.
var _ IGPUDebugRetainedReportingData = GPUDebugRetainedReportingData{}

// An interface definition for the [GPUDebugRetainedReportingData] class.
//
// # Methods
//
//   - [IGPUDebugRetainedReportingData.AddUsedBuffer]
//   - [IGPUDebugRetainedReportingData.CbAllocations]
//   - [IGPUDebugRetainedReportingData.SetCbAllocations]
//   - [IGPUDebugRetainedReportingData.CbResidencySet]
//   - [IGPUDebugRetainedReportingData.SetCbResidencySet]
//   - [IGPUDebugRetainedReportingData.PrivateData]
//   - [IGPUDebugRetainedReportingData.SetPrivateData]
//   - [IGPUDebugRetainedReportingData.SetEncoderLabelForIndexEncoderIndex]
//   - [IGPUDebugRetainedReportingData.UsedPipelineStates]
//   - [IGPUDebugRetainedReportingData.SetUsedPipelineStates]
//   - [IGPUDebugRetainedReportingData.InitWithValue]
type IGPUDebugRetainedReportingData interface {
	objectivec.IObject

	// Topic: Methods

	AddUsedBuffer(buffer MetalBuffer)
	CbAllocations() foundation.INSArray
	SetCbAllocations(value foundation.INSArray)
	CbResidencySet() unsafe.Pointer
	SetCbResidencySet(value unsafe.Pointer)
	PrivateData() unsafe.Pointer
	SetPrivateData(value unsafe.Pointer)
	SetEncoderLabelForIndexEncoderIndex(index objectivec.IObject, index2 uint32)
	UsedPipelineStates() foundation.INSArray
	SetUsedPipelineStates(value foundation.INSArray)
	InitWithValue(init_ objectivec.IObject) GPUDebugRetainedReportingData
}

// Init initializes the instance.
func (g GPUDebugRetainedReportingData) Init() GPUDebugRetainedReportingData {
	rv := objc.SendIfResponds[GPUDebugRetainedReportingData](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GPUDebugRetainedReportingData) Autorelease() GPUDebugRetainedReportingData {
	rv := objc.SendIfResponds[GPUDebugRetainedReportingData](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGPUDebugRetainedReportingData creates a new GPUDebugRetainedReportingData instance.
func NewGPUDebugRetainedReportingData() GPUDebugRetainedReportingData {
	class := getGPUDebugRetainedReportingDataClass()
	rv := objc.SendIfResponds[GPUDebugRetainedReportingData](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGPUDebugRetainedReportingDataWithValue(init_ objectivec.IObject) GPUDebugRetainedReportingData {
	instance := getGPUDebugRetainedReportingDataClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("init:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GPUDebugRetainedReportingData{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("init:"), init_)
	return GPUDebugRetainedReportingDataFromID(rv)
}

func (g GPUDebugRetainedReportingData) AddUsedBuffer(buffer MetalBuffer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("addUsedBuffer:"), buffer)
}
func (g GPUDebugRetainedReportingData) SetEncoderLabelForIndexEncoderIndex(index objectivec.IObject, index2 uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setEncoderLabelForIndex:encoderIndex:"), index, index2)
}
func (g GPUDebugRetainedReportingData) InitWithValue(init_ objectivec.IObject) GPUDebugRetainedReportingData {
	rv := objc.SendIfResponds[GPUDebugRetainedReportingData](g.ID, objc.Sel("init:"), init_)
	return rv
}

func (g GPUDebugRetainedReportingData) CbAllocations() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cbAllocations"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GPUDebugRetainedReportingData) SetCbAllocations(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCbAllocations:"), value)
}
func (g GPUDebugRetainedReportingData) CbResidencySet() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cbResidencySet"))
	return rv
}
func (g GPUDebugRetainedReportingData) SetCbResidencySet(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCbResidencySet:"), value)
}
func (g GPUDebugRetainedReportingData) PrivateData() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("privateData"))
	return rv
}
func (g GPUDebugRetainedReportingData) SetPrivateData(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPrivateData:"), value)
}
func (g GPUDebugRetainedReportingData) UsedPipelineStates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("usedPipelineStates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (g GPUDebugRetainedReportingData) SetUsedPipelineStates(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUsedPipelineStates:"), value)
}
