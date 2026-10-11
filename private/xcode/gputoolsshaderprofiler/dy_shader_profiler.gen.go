// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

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
//   - [DYShaderProfiler.InitializeShaderAnalyzer]
//   - [DYShaderProfiler.ProfileFrameAtConsistentState]
//   - [DYShaderProfiler.CalculateFrameTimeResult]
//   - [DYShaderProfiler.CalculateUtilizationsResult]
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
//   - [IDYShaderProfiler.InitializeShaderAnalyzer]
//   - [IDYShaderProfiler.ProfileFrameAtConsistentState]
//   - [IDYShaderProfiler.CalculateFrameTimeResult]
//   - [IDYShaderProfiler.CalculateUtilizationsResult]
//   - [IDYShaderProfiler.InitWithDelegate]
type IDYShaderProfiler interface {
	objectivec.IObject

	// Topic: Methods

	InitializeShaderAnalyzer() DYShaderProfiler
	ProfileFrameAtConsistentState(state uint32) objectivec.IObject
	CalculateFrameTimeResult(frameTime objectivec.IObject, result objectivec.IObject)
	CalculateUtilizationsResult(utilizations objectivec.IObject, result objectivec.IObject)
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

func (d DYShaderProfiler) InitializeShaderAnalyzer() DYShaderProfiler {
	rv := objc.SendIfResponds[DYShaderProfiler](d.ID, objc.Sel("initializeShaderAnalyzer"))
	return rv
}
func (d DYShaderProfiler) ProfileFrameAtConsistentState(state uint32) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("profileFrameAtConsistentState:"), state)
	return objectivec.Object{ID: rv}
}
func (d DYShaderProfiler) CalculateFrameTimeResult(frameTime objectivec.IObject, result objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("calculateFrameTime:result:"), frameTime, result)
}
func (d DYShaderProfiler) CalculateUtilizationsResult(utilizations objectivec.IObject, result objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("calculateUtilizations:result:"), utilizations, result)
}
func (d DYShaderProfiler) InitWithDelegate(delegate objectivec.IObject) DYShaderProfiler {
	rv := objc.SendIfResponds[DYShaderProfiler](d.ID, objc.Sel("initWithDelegate:"), delegate)
	return rv
}

func (_DYShaderProfilerClass DYShaderProfilerClass) NewShaderProfilerWithDelegate(delegate objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("newShaderProfilerWithDelegate:"), delegate)
	return objectivec.Object{ID: rv}
}
func (_DYShaderProfilerClass DYShaderProfilerClass) IsDisassemblerAvailable() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerClass.class), objc.Sel("isDisassemblerAvailable"))
	return rv
}
func (_DYShaderProfilerClass DYShaderProfilerClass) ExtractShaderBinaryTextSegment(segment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("extractShaderBinaryTextSegment:"), segment)
	return objectivec.Object{ID: rv}
}
func (_DYShaderProfilerClass DYShaderProfilerClass) TemporaryDirectory() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("temporaryDirectory"))
	return objectivec.Object{ID: rv}
}
func (_DYShaderProfilerClass DYShaderProfilerClass) RemoveTemporaryDirectory() {
	objc.SendIfResponds[objc.ID](objc.ID(_DYShaderProfilerClass.class), objc.Sel("removeTemporaryDirectory"))
}
