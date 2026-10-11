// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTXPCControlServiceRequests protocol.
type DTXPCControlServiceRequests interface {
	objectivec.IObject

	// ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions protocol.
	ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions(identifier objectivec.IObject, process int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject)

	// RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions protocol.
	RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions(specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject)

	// StopObservationsForIdentifierRequestingProcess protocol.
	StopObservationsForIdentifierRequestingProcess(identifier objectivec.IObject, process int32)
}

// DTXPCControlServiceRequestsObject wraps an existing Objective-C object that conforms to the DTXPCControlServiceRequests protocol.
type DTXPCControlServiceRequestsObject struct {
	objectivec.Object
}

func (o DTXPCControlServiceRequestsObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTXPCControlServiceRequestsObjectFromID constructs a [DTXPCControlServiceRequestsObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTXPCControlServiceRequestsObjectFromID(id objc.ID) DTXPCControlServiceRequestsObject {
	return DTXPCControlServiceRequestsObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTXPCControlServiceRequestsObject) ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions(identifier objectivec.IObject, process int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("observeServicesWithIdentifier:requestingProcess:environment:arguments:options:"), identifier, process, environment, arguments, options)
}
func (o DTXPCControlServiceRequestsObject) RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions(specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("requestDebugLaunchOfDaemonWithSpecifier:programPath:environment:arguments:options:"), specifier, path, environment, arguments, options)
}
func (o DTXPCControlServiceRequestsObject) StopObservationsForIdentifierRequestingProcess(identifier objectivec.IObject, process int32) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("stopObservationsForIdentifier:requestingProcess:"), identifier, process)
}
