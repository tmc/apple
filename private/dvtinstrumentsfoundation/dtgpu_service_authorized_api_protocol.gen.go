// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTGPUServiceAuthorizedAPI protocol.
type DTGPUServiceAuthorizedAPI interface {
	objectivec.IObject

	// ConfigureAPS protocol.
	ConfigureAPS(aps objectivec.IObject)

	// ConfigureCountersCounterProfileIntervalWindowLimitTracingPID protocol.
	ConfigureCountersCounterProfileIntervalWindowLimitTracingPID(counters uint64, profile uint32, interval uint64, limit uint64, pid int32)

	// DisableConsistentGPUPerformanceState protocol.
	DisableConsistentGPUPerformanceState(state uint64) objectivec.IObject

	// EnableConsistentGPUPerformanceStateAcceleratorID protocol.
	EnableConsistentGPUPerformanceStateAcceleratorID(state uint64, id uint64) bool

	// EnableMultiSourceCounters protocol.
	EnableMultiSourceCounters()

	// EnableShaderProfiler protocol.
	EnableShaderProfiler()

	// FlushRemainingData protocol.
	FlushRemainingData() objectivec.IObject

	// ImportAPSData protocol.
	ImportAPSData(aPSData objectivec.IObject)

	// RequestDeviceGPUInfo protocol.
	RequestDeviceGPUInfo() objectivec.IObject

	// SetAPSCounterConfig protocol.
	SetAPSCounterConfig(config objectivec.IObject)

	// StartCollectingCounters protocol.
	StartCollectingCounters()

	// StopCollectingCounters protocol.
	StopCollectingCounters() objectivec.IObject
}

// DTGPUServiceAuthorizedAPIObject wraps an existing Objective-C object that conforms to the DTGPUServiceAuthorizedAPI protocol.
type DTGPUServiceAuthorizedAPIObject struct {
	objectivec.Object
}

func (o DTGPUServiceAuthorizedAPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTGPUServiceAuthorizedAPIObjectFromID constructs a [DTGPUServiceAuthorizedAPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTGPUServiceAuthorizedAPIObjectFromID(id objc.ID) DTGPUServiceAuthorizedAPIObject {
	return DTGPUServiceAuthorizedAPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTGPUServiceAuthorizedAPIObject) ConfigureAPS(aps objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("configureAPS:"), aps)
}
func (o DTGPUServiceAuthorizedAPIObject) ConfigureCountersCounterProfileIntervalWindowLimitTracingPID(counters uint64, profile uint32, interval uint64, limit uint64, pid int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("configureCounters:counterProfile:interval:windowLimit:tracingPID:"), counters, profile, interval, limit, pid)
}
func (o DTGPUServiceAuthorizedAPIObject) DisableConsistentGPUPerformanceState(state uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("disableConsistentGPUPerformanceState:"), state)
	return objectivec.Object{ID: rv}
}
func (o DTGPUServiceAuthorizedAPIObject) EnableConsistentGPUPerformanceStateAcceleratorID(state uint64, id uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("enableConsistentGPUPerformanceState:acceleratorID:"), state, id)
	return rv
}
func (o DTGPUServiceAuthorizedAPIObject) EnableMultiSourceCounters() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enableMultiSourceCounters"))
}
func (o DTGPUServiceAuthorizedAPIObject) EnableShaderProfiler() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("enableShaderProfiler"))
}
func (o DTGPUServiceAuthorizedAPIObject) FlushRemainingData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("flushRemainingData"))
	return objectivec.Object{ID: rv}
}
func (o DTGPUServiceAuthorizedAPIObject) ImportAPSData(aPSData objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("importAPSData:"), aPSData)
}
func (o DTGPUServiceAuthorizedAPIObject) RequestDeviceGPUInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("requestDeviceGPUInfo"))
	return objectivec.Object{ID: rv}
}
func (o DTGPUServiceAuthorizedAPIObject) SetAPSCounterConfig(config objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setAPSCounterConfig:"), config)
}
func (o DTGPUServiceAuthorizedAPIObject) StartCollectingCounters() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startCollectingCounters"))
}
func (o DTGPUServiceAuthorizedAPIObject) StopCollectingCounters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("stopCollectingCounters"))
	return objectivec.Object{ID: rv}
}
