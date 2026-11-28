// Code generated from Apple documentation for gputoolsshaderprofiler. DO NOT EDIT.

package gputoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DYShaderProfilerTimingWrapper] class.
var (
	_DYShaderProfilerTimingWrapperClass     DYShaderProfilerTimingWrapperClass
	_DYShaderProfilerTimingWrapperClassOnce sync.Once
)

func getDYShaderProfilerTimingWrapperClass() DYShaderProfilerTimingWrapperClass {
	_DYShaderProfilerTimingWrapperClassOnce.Do(func() {
		_DYShaderProfilerTimingWrapperClass = DYShaderProfilerTimingWrapperClass{class: objc.GetClass("DYShaderProfilerTimingWrapper")}
	})
	return _DYShaderProfilerTimingWrapperClass
}

// GetDYShaderProfilerTimingWrapperClass returns the class object for DYShaderProfilerTimingWrapper.
func GetDYShaderProfilerTimingWrapperClass() DYShaderProfilerTimingWrapperClass {
	return getDYShaderProfilerTimingWrapperClass()
}

type DYShaderProfilerTimingWrapperClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DYShaderProfilerTimingWrapperClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DYShaderProfilerTimingWrapperClass) Alloc() DYShaderProfilerTimingWrapper {
	rv := objc.SendIfResponds[DYShaderProfilerTimingWrapper](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DYShaderProfilerTimingWrapper.EncodeWithCoder]
//   - [DYShaderProfilerTimingWrapper.Timing]
//   - [DYShaderProfilerTimingWrapper.SetTiming]
//   - [DYShaderProfilerTimingWrapper.InitWithCoder]
type DYShaderProfilerTimingWrapper struct {
	objectivec.Object
}

// DYShaderProfilerTimingWrapperFromID constructs a [DYShaderProfilerTimingWrapper] from an objc.ID.
func DYShaderProfilerTimingWrapperFromID(id objc.ID) DYShaderProfilerTimingWrapper {
	return DYShaderProfilerTimingWrapper{objectivec.Object{ID: id}}
}

// Ensure DYShaderProfilerTimingWrapper implements IDYShaderProfilerTimingWrapper.
var _ IDYShaderProfilerTimingWrapper = DYShaderProfilerTimingWrapper{}

// An interface definition for the [DYShaderProfilerTimingWrapper] class.
//
// # Methods
//
//   - [IDYShaderProfilerTimingWrapper.EncodeWithCoder]
//   - [IDYShaderProfilerTimingWrapper.Timing]
//   - [IDYShaderProfilerTimingWrapper.SetTiming]
//   - [IDYShaderProfilerTimingWrapper.InitWithCoder]
type IDYShaderProfilerTimingWrapper interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	Timing() DYShaderProfilerTiming
	SetTiming(value DYShaderProfilerTiming)
	InitWithCoder(coder foundation.INSCoder) DYShaderProfilerTimingWrapper
}

// Init initializes the instance.
func (d DYShaderProfilerTimingWrapper) Init() DYShaderProfilerTimingWrapper {
	rv := objc.SendIfResponds[DYShaderProfilerTimingWrapper](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DYShaderProfilerTimingWrapper) Autorelease() DYShaderProfilerTimingWrapper {
	rv := objc.SendIfResponds[DYShaderProfilerTimingWrapper](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDYShaderProfilerTimingWrapper creates a new DYShaderProfilerTimingWrapper instance.
func NewDYShaderProfilerTimingWrapper() DYShaderProfilerTimingWrapper {
	class := getDYShaderProfilerTimingWrapperClass()
	rv := objc.SendIfResponds[DYShaderProfilerTimingWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDYShaderProfilerTimingWrapperWithCoder(coder objectivec.IObject) DYShaderProfilerTimingWrapper {
	instance := getDYShaderProfilerTimingWrapperClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return DYShaderProfilerTimingWrapperFromID(rv)
}

func (d DYShaderProfilerTimingWrapper) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (d DYShaderProfilerTimingWrapper) InitWithCoder(coder foundation.INSCoder) DYShaderProfilerTimingWrapper {
	rv := objc.SendIfResponds[DYShaderProfilerTimingWrapper](d.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

func (_DYShaderProfilerTimingWrapperClass DYShaderProfilerTimingWrapperClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_DYShaderProfilerTimingWrapperClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (d DYShaderProfilerTimingWrapper) Timing() DYShaderProfilerTiming {
	rv := objc.SendIfResponds[DYShaderProfilerTiming](d.ID, objc.Sel("timing"))
	return DYShaderProfilerTiming(rv)
}
func (d DYShaderProfilerTimingWrapper) SetTiming(value DYShaderProfilerTiming) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTiming:"), value)
}
