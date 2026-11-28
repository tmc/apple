// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfiler] class.
var (
	_DYShaderProfilerClass     DYShaderProfilerClass
	_DYShaderProfilerClassOnce sync.Once
)

func getDYShaderProfilerClass() DYShaderProfilerClass {
	_DYShaderProfilerClassOnce.Do(func() {
		_DYShaderProfilerClass = DYShaderProfilerClass{class: objc.GetClass("DYShaderProfiler")}
	})
	return _DYShaderProfilerClass
}

// GetDYShaderProfilerClass returns the class object for DYShaderProfiler.
func GetDYShaderProfilerClass() DYShaderProfilerClass {
	return getDYShaderProfilerClass()
}

type DYShaderProfilerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerClass) Alloc() DYShaderProfiler {
	rv := objc.SendIfResponds[DYShaderProfiler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderProfiler.CalculateFrameTimeResult]
//   - [DYShaderProfiler.CalculateUtilizationsResult]
//   - [DYShaderProfiler.CollectBatchFilteredDataForShaderProfilerResult]
//   - [DYShaderProfiler.Delegate]
//   - [DYShaderProfiler.InitializeShaderAnalyzer]
//   - [DYShaderProfiler.ProfileFrameAtConsistentState]
//   - [DYShaderProfiler.ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled]
//   - [DYShaderProfiler.InitWithDelegate]
type DYShaderProfiler struct {
	objectivec.Object
}

// DYShaderProfilerFromID constructs a [DYShaderProfiler] from an objc.ID.
func DYShaderProfilerFromID(id objc.ID) DYShaderProfiler {
	return DYShaderProfiler{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfiler implements IDYShaderProfiler.
var _ IDYShaderProfiler = DYShaderProfiler{}

// An interface definition for the [DYShaderProfiler] class.
//
// # Methods
//
//   - [IDYShaderProfiler.CalculateFrameTimeResult]
//   - [IDYShaderProfiler.CalculateUtilizationsResult]
//   - [IDYShaderProfiler.CollectBatchFilteredDataForShaderProfilerResult]
//   - [IDYShaderProfiler.Delegate]
//   - [IDYShaderProfiler.InitializeShaderAnalyzer]
//   - [IDYShaderProfiler.ProfileFrameAtConsistentState]
//   - [IDYShaderProfiler.ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled]
//   - [IDYShaderProfiler.InitWithDelegate]
type IDYShaderProfiler interface {
	objectivec.IObject

	// Topic: Methods

	CalculateFrameTimeResult(time objectivec.IObject, result objectivec.IObject)
	CalculateUtilizationsResult(utilizations objectivec.IObject, result objectivec.IObject)
	CollectBatchFilteredDataForShaderProfilerResult(result objectivec.IObject)
	Delegate() unsafe.Pointer
	InitializeShaderAnalyzer()
	ProfileFrameAtConsistentState(state uint32) objectivec.IObject
	ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled(shader objectivec.IObject, gather objectivec.IObject, state uint32, enabled bool) objectivec.IObject
	InitWithDelegate(delegate objectivec.IObject) DYShaderProfiler
}

// Init initializes the instance.
func (d DYShaderProfiler) Init() DYShaderProfiler {
	rv := objc.SendIfResponds[DYShaderProfiler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfiler) Autorelease() DYShaderProfiler {
	rv := objc.SendIfResponds[DYShaderProfiler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfiler creates a new DYShaderProfiler instance.
func NewDYShaderProfiler() DYShaderProfiler {
	class := getDYShaderProfilerClass()
	rv := objc.SendIfResponds[DYShaderProfiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderProfilerWithDelegate(delegate objectivec.IObject) DYShaderProfiler {
	instance := getDYShaderProfilerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:"), delegate)
	return DYShaderProfilerFromID(rv)
}

func (d DYShaderProfiler) CalculateFrameTimeResult(time objectivec.IObject, result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("calculateFrameTime:result:"), time, result)
}
func (d DYShaderProfiler) CalculateUtilizationsResult(utilizations objectivec.IObject, result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("calculateUtilizations:result:"), utilizations, result)
}
func (d DYShaderProfiler) CollectBatchFilteredDataForShaderProfilerResult(result objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("collectBatchFilteredDataForShaderProfilerResult:"), result)
}
func (d DYShaderProfiler) InitializeShaderAnalyzer() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("initializeShaderAnalyzer"))
}
func (d DYShaderProfiler) ProfileFrameAtConsistentState(state uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profileFrameAtConsistentState:"), state)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfiler) ProfileShaderAfterGPUTimelineGatherAtConsistentStateWithOverlappingEnabled(shader objectivec.IObject, gather objectivec.IObject, state uint32, enabled bool) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profileShader:afterGPUTimelineGather:atConsistentState:withOverlappingEnabled:"), shader, gather, state, enabled)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfiler) InitWithDelegate(delegate objectivec.IObject) DYShaderProfiler {
	rv := objc.SendIfResponds[DYShaderProfiler](d.ID, objc.Sel("initWithDelegate:"), delegate)
	return rv
}

func (_DYShaderProfilerClass DYShaderProfilerClass) ExtractShaderBinaryTextSegment(segment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("extractShaderBinaryTextSegment:"), segment)
	return objectivec.Object{ID: rv}
}
func (_DYShaderProfilerClass DYShaderProfilerClass) IsDisassemblerAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerClass.class), objc.Sel("isDisassemblerAvailable"))
	return rv
}
func (_DYShaderProfilerClass DYShaderProfilerClass) IsFramebufferFetchWithEventsType(events unsafe.Pointer, type_ uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerClass.class), objc.Sel("isFramebufferFetchWithEvents:type:"), events, type_)
	return rv
}
func (_DYShaderProfilerClass DYShaderProfilerClass) IsRenderBeginWithEventsType(events unsafe.Pointer, type_ uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerClass.class), objc.Sel("isRenderBeginWithEvents:type:"), events, type_)
	return rv
}
func (_DYShaderProfilerClass DYShaderProfilerClass) IsRenderEndWithEventsType(events unsafe.Pointer, type_ uint32) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerClass.class), objc.Sel("isRenderEndWithEvents:type:"), events, type_)
	return rv
}
func (_DYShaderProfilerClass DYShaderProfilerClass) NewShaderProfilerWithDelegate(delegate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("newShaderProfilerWithDelegate:"), delegate)
	return objectivec.Object{ID: rv}
}
func (_DYShaderProfilerClass DYShaderProfilerClass) RemoveTemporaryDirectory() {
	objc.SendIfResponds[struct{}](objc.ID(_DYShaderProfilerClass.class), objc.Sel("removeTemporaryDirectory"))
}
func (_DYShaderProfilerClass DYShaderProfilerClass) TemporaryDirectory() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("temporaryDirectory"))
	return objectivec.Object{ID: rv}
}

func (d DYShaderProfiler) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("delegate"))
	return rv
}
