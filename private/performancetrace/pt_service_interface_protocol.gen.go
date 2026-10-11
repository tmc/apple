// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// PTServiceInterface protocol.
type PTServiceInterface interface {
	objectivec.IObject

	// ApplyConfigWithError protocol.
	ApplyConfigWithError(config objectivec.IObject, error_ unsafe.Pointer)

	// GetCurrentStoredConfig protocol.
	GetCurrentStoredConfig(config unsafe.Pointer)

	// IsInRecordingWorkflow protocol.
	IsInRecordingWorkflow(workflow unsafe.Pointer)

	// PingService protocol.
	PingService(service objectivec.IObject)

	// ResetConfig protocol.
	ResetConfig(config unsafe.Pointer)

	// StartPerformanceTrace protocol.
	StartPerformanceTrace(trace objectivec.IObject)

	// StopPerformanceTrace protocol.
	StopPerformanceTrace()
}

// PTServiceInterfaceObject wraps an existing Objective-C object that conforms to the PTServiceInterface protocol.
type PTServiceInterfaceObject struct {
	objectivec.Object
}

func (o PTServiceInterfaceObject) BaseObject() objectivec.Object {
	return o.Object
}

// PTServiceInterfaceObjectFromID constructs a [PTServiceInterfaceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PTServiceInterfaceObjectFromID(id objc.ID) PTServiceInterfaceObject {
	return PTServiceInterfaceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PTServiceInterfaceObject) ApplyConfigWithError(config objectivec.IObject, error_ unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("applyConfig:withError:"), config, error_)
}
func (o PTServiceInterfaceObject) GetCurrentStoredConfig(config unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getCurrentStoredConfig:"), config)
}
func (o PTServiceInterfaceObject) IsInRecordingWorkflow(workflow unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("isInRecordingWorkflow:"), workflow)
}
func (o PTServiceInterfaceObject) PingService(service objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pingService:"), service)
}
func (o PTServiceInterfaceObject) ResetConfig(config unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resetConfig:"), config)
}
func (o PTServiceInterfaceObject) StartPerformanceTrace(trace objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("startPerformanceTrace:"), trace)
}
func (o PTServiceInterfaceObject) StopPerformanceTrace() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopPerformanceTrace"))
}
