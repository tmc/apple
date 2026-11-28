// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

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

// A parent class referenced by other mtltoolsshaderprofiler classes. [Full Topic]
type DYShaderProfilerResult struct {
	objectivec.Object
}

// DYShaderProfilerResultFromID constructs a [DYShaderProfilerResult] from an objc.ID.
//
// A parent class referenced by other mtltoolsshaderprofiler classes.
func DYShaderProfilerResultFromID(id objc.ID) DYShaderProfilerResult {
	return DYShaderProfilerResult{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerResult implements IDYShaderProfilerResult.
var _ IDYShaderProfilerResult = DYShaderProfilerResult{}

// An interface definition for the [DYShaderProfilerResult] class.
type IDYShaderProfilerResult interface {
	objectivec.IObject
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
