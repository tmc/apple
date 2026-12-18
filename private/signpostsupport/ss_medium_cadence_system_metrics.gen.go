// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SSMediumCadenceSystemMetrics] class.
var (
	_SSMediumCadenceSystemMetricsClass     SSMediumCadenceSystemMetricsClass
	_SSMediumCadenceSystemMetricsClassOnce sync.Once
)

func getSSMediumCadenceSystemMetricsClass() SSMediumCadenceSystemMetricsClass {
	_SSMediumCadenceSystemMetricsClassOnce.Do(func() {
		_SSMediumCadenceSystemMetricsClass = SSMediumCadenceSystemMetricsClass{class: objc.GetClass("SSMediumCadenceSystemMetrics")}
	})
	return _SSMediumCadenceSystemMetricsClass
}

// GetSSMediumCadenceSystemMetricsClass returns the class object for SSMediumCadenceSystemMetrics.
func GetSSMediumCadenceSystemMetricsClass() SSMediumCadenceSystemMetricsClass {
	return getSSMediumCadenceSystemMetricsClass()
}

type SSMediumCadenceSystemMetricsClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SSMediumCadenceSystemMetricsClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SSMediumCadenceSystemMetricsClass) Alloc() SSMediumCadenceSystemMetrics {
	rv := objc.SendIfResponds[SSMediumCadenceSystemMetrics](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SSMediumCadenceSystemMetrics.GpuPerfStates]
//   - [SSMediumCadenceSystemMetrics.GpuPowerControllerStates]
//   - [SSMediumCadenceSystemMetrics.GpuSwPerfStates]
//   - [SSMediumCadenceSystemMetrics.MediumCadenceBuffer]
//   - [SSMediumCadenceSystemMetrics.VmStats]
type SSMediumCadenceSystemMetrics struct {
	SSPSMMetrics
}

// SSMediumCadenceSystemMetricsFromID constructs a [SSMediumCadenceSystemMetrics] from an objc.ID.
func SSMediumCadenceSystemMetricsFromID(id objc.ID) SSMediumCadenceSystemMetrics {
	return SSMediumCadenceSystemMetrics{SSPSMMetrics: SSPSMMetricsFromID(id)}
}

// Ensure SSMediumCadenceSystemMetrics implements ISSMediumCadenceSystemMetrics.
var _ ISSMediumCadenceSystemMetrics = SSMediumCadenceSystemMetrics{}

// An interface definition for the [SSMediumCadenceSystemMetrics] class.
//
// # Methods
//
//   - [ISSMediumCadenceSystemMetrics.GpuPerfStates]
//   - [ISSMediumCadenceSystemMetrics.GpuPowerControllerStates]
//   - [ISSMediumCadenceSystemMetrics.GpuSwPerfStates]
//   - [ISSMediumCadenceSystemMetrics.MediumCadenceBuffer]
//   - [ISSMediumCadenceSystemMetrics.VmStats]
type ISSMediumCadenceSystemMetrics interface {
	ISSPSMMetrics

	// Topic: Methods

	GpuPerfStates() foundation.INSArray
	GpuPowerControllerStates() foundation.INSArray
	GpuSwPerfStates() foundation.INSArray
	MediumCadenceBuffer() ISSPSMMediumCadenceBuffer
	VmStats() ISSVMStats
}

// Init initializes the instance.
func (s SSMediumCadenceSystemMetrics) Init() SSMediumCadenceSystemMetrics {
	rv := objc.SendIfResponds[SSMediumCadenceSystemMetrics](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SSMediumCadenceSystemMetrics) Autorelease() SSMediumCadenceSystemMetrics {
	rv := objc.SendIfResponds[SSMediumCadenceSystemMetrics](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSSMediumCadenceSystemMetrics creates a new SSMediumCadenceSystemMetrics instance.
func NewSSMediumCadenceSystemMetrics() SSMediumCadenceSystemMetrics {
	class := getSSMediumCadenceSystemMetricsClass()
	rv := objc.SendIfResponds[SSMediumCadenceSystemMetrics](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSSMediumCadenceSystemMetricsWithEventErrorOut(event objectivec.IObject, out *objc.ID) SSMediumCadenceSystemMetrics {
	instance := getSSMediumCadenceSystemMetricsClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEvent:errorOut:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SSMediumCadenceSystemMetrics{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEvent:errorOut:"), event, unsafe.Pointer(out))
	return SSMediumCadenceSystemMetricsFromID(rv)
}

func (s SSMediumCadenceSystemMetrics) GpuPerfStates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuPerfStates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSMediumCadenceSystemMetrics) GpuPowerControllerStates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuPowerControllerStates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSMediumCadenceSystemMetrics) GpuSwPerfStates() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("gpuSwPerfStates"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (s SSMediumCadenceSystemMetrics) MediumCadenceBuffer() ISSPSMMediumCadenceBuffer {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("mediumCadenceBuffer"))
	return SSPSMMediumCadenceBufferFromID(objc.ID(rv))
}
func (s SSMediumCadenceSystemMetrics) VmStats() ISSVMStats {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("vmStats"))
	return SSVMStatsFromID(objc.ID(rv))
}
