// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYMTLShaderProfiler] class.
var (
	_DYMTLShaderProfilerClass     DYMTLShaderProfilerClass
	_DYMTLShaderProfilerClassOnce sync.Once
)

func getDYMTLShaderProfilerClass() DYMTLShaderProfilerClass {
	_DYMTLShaderProfilerClassOnce.Do(func() {
		_DYMTLShaderProfilerClass = DYMTLShaderProfilerClass{class: objc.GetClass("DYMTLShaderProfiler")}
	})
	return _DYMTLShaderProfilerClass
}

// GetDYMTLShaderProfilerClass returns the class object for DYMTLShaderProfiler.
func GetDYMTLShaderProfilerClass() DYMTLShaderProfilerClass {
	return getDYMTLShaderProfilerClass()
}

type DYMTLShaderProfilerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYMTLShaderProfilerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYMTLShaderProfilerClass) Alloc() DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYMTLShaderProfiler.HandleCaptureSessionTearDown]
//   - [DYMTLShaderProfiler.CollectBatchFilteredDataForShaderProfilerResult]
type DYMTLShaderProfiler struct {
	objectivec.Object
}

// DYMTLShaderProfilerFromID constructs a [DYMTLShaderProfiler] from an objc.ID.
func DYMTLShaderProfilerFromID(id objc.ID) DYMTLShaderProfiler {
	return DYMTLShaderProfiler{objectivec.Object{ID: id}}
}

// NOTE: DYMTLShaderProfiler struct embeds objectivec.Object (parent type unavailable) but
// IDYMTLShaderProfiler embeds the parent interface; skip compile-time assertion.

// An interface definition for the [DYMTLShaderProfiler] class.
//
// # Methods
//
//   - [IDYMTLShaderProfiler.HandleCaptureSessionTearDown]
//   - [IDYMTLShaderProfiler.CollectBatchFilteredDataForShaderProfilerResult]
type IDYMTLShaderProfiler interface {
	objectivec.IObject

	// Topic: Methods

	HandleCaptureSessionTearDown()
	CollectBatchFilteredDataForShaderProfilerResult(result objectivec.IObject)
}

// Init initializes the instance.
func (d DYMTLShaderProfiler) Init() DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYMTLShaderProfiler) Autorelease() DYMTLShaderProfiler {
	rv := objc.SendIfResponds[DYMTLShaderProfiler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYMTLShaderProfiler creates a new DYMTLShaderProfiler instance.
func NewDYMTLShaderProfiler() DYMTLShaderProfiler {
	class := getDYMTLShaderProfilerClass()
	rv := objc.SendIfResponds[DYMTLShaderProfiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYMTLShaderProfilerWithDelegate(delegate objectivec.IObject) DYMTLShaderProfiler {
	instance := getDYMTLShaderProfilerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:"), delegate)
	return DYMTLShaderProfilerFromID(rv)
}

func (d DYMTLShaderProfiler) HandleCaptureSessionTearDown() {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("handleCaptureSessionTearDown"))
}
func (d DYMTLShaderProfiler) CollectBatchFilteredDataForShaderProfilerResult(result objectivec.IObject) {
	objc.SendIfResponds[objc.ID](d.ID, objc.Sel("collectBatchFilteredDataForShaderProfilerResult:"), result)
}
