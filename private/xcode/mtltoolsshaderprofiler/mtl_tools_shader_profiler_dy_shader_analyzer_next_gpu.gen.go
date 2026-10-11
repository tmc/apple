// Code generated from Apple documentation for mtltoolsshaderprofiler. DO NOT EDIT.

package mtltoolsshaderprofiler

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU] class.
var (
	_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass     MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass
	_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClassOnce sync.Once
)

func getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass() MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass {
	_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClassOnce.Do(func() {
		_MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass = MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass{class: objc.GetClass("MTLToolsShaderProfilerDYShaderAnalyzerNextGPU")}
	})
	return _MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass
}

// GetMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass returns the class object for MTLToolsShaderProfilerDYShaderAnalyzerNextGPU.
func GetMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass() MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass {
	return getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass()
}

type MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass) Alloc() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

type MTLToolsShaderProfilerDYShaderAnalyzerNextGPU struct {
	objectivec.Object
}

// MTLToolsShaderProfilerDYShaderAnalyzerNextGPUFromID constructs a [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU] from an objc.ID.
func MTLToolsShaderProfilerDYShaderAnalyzerNextGPUFromID(id objc.ID) MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	return MTLToolsShaderProfilerDYShaderAnalyzerNextGPU{objectivec.Object{ID: id}}
}

// NOTE: MTLToolsShaderProfilerDYShaderAnalyzerNextGPU struct embeds objectivec.Object (parent type unavailable) but
// IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU embeds the parent interface; skip compile-time assertion.

// An interface definition for the [MTLToolsShaderProfilerDYShaderAnalyzerNextGPU] class.
type IMTLToolsShaderProfilerDYShaderAnalyzerNextGPU interface {
	objectivec.IObject
}

// Init initializes the instance.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) Init() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MTLToolsShaderProfilerDYShaderAnalyzerNextGPU) Autorelease() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMTLToolsShaderProfilerDYShaderAnalyzerNextGPU creates a new MTLToolsShaderProfilerDYShaderAnalyzerNextGPU instance.
func NewMTLToolsShaderProfilerDYShaderAnalyzerNextGPU() MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	class := getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass()
	rv := objc.SendIfResponds[MTLToolsShaderProfilerDYShaderAnalyzerNextGPU](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewToolsShaderProfilerDYShaderAnalyzerNextGPUWithDelegate(delegate objectivec.IObject) MTLToolsShaderProfilerDYShaderAnalyzerNextGPU {
	instance := getMTLToolsShaderProfilerDYShaderAnalyzerNextGPUClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDelegate:"), delegate)
	return MTLToolsShaderProfilerDYShaderAnalyzerNextGPUFromID(rv)
}
