// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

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

// A parent class referenced by other mtltoolsshaderprofiler classes. [Full Topic]
type DYShaderProfiler struct {
	objectivec.Object
}

// DYShaderProfilerFromID constructs a [DYShaderProfiler] from an objc.ID.
//
// A parent class referenced by other mtltoolsshaderprofiler classes.
func DYShaderProfilerFromID(id objc.ID) DYShaderProfiler {
	return DYShaderProfiler{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfiler implements IDYShaderProfiler.
var _ IDYShaderProfiler = DYShaderProfiler{}

// An interface definition for the [DYShaderProfiler] class.
type IDYShaderProfiler interface {
	objectivec.IObject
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
