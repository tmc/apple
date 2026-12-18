// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTXPCControlService] class.
var (
	_DTXPCControlServiceClass     DTXPCControlServiceClass
	_DTXPCControlServiceClassOnce sync.Once
)

func getDTXPCControlServiceClass() DTXPCControlServiceClass {
	_DTXPCControlServiceClassOnce.Do(func() {
		_DTXPCControlServiceClass = DTXPCControlServiceClass{class: objc.GetClass("DTXPCControlService")}
	})
	return _DTXPCControlServiceClass
}

// GetDTXPCControlServiceClass returns the class object for DTXPCControlService.
func GetDTXPCControlServiceClass() DTXPCControlServiceClass {
	return getDTXPCControlServiceClass()
}

type DTXPCControlServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTXPCControlServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTXPCControlServiceClass) Alloc() DTXPCControlService {
	rv := objc.SendIfResponds[DTXPCControlService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTXPCControlService.MessageReceived]
//   - [DTXPCControlService.ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions]
//   - [DTXPCControlService.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions]
//   - [DTXPCControlService.StopObservationsForIdentifierRequestingProcess]
type DTXPCControlService struct {
	DTProcessControlService
}

// DTXPCControlServiceFromID constructs a [DTXPCControlService] from an objc.ID.
func DTXPCControlServiceFromID(id objc.ID) DTXPCControlService {
	return DTXPCControlService{DTProcessControlService: DTProcessControlServiceFromID(id)}
}

// Ensure DTXPCControlService implements IDTXPCControlService.
var _ IDTXPCControlService = DTXPCControlService{}

// An interface definition for the [DTXPCControlService] class.
//
// # Methods
//
//   - [IDTXPCControlService.MessageReceived]
//   - [IDTXPCControlService.ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions]
//   - [IDTXPCControlService.RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions]
//   - [IDTXPCControlService.StopObservationsForIdentifierRequestingProcess]
type IDTXPCControlService interface {
	IDTProcessControlService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions(identifier objectivec.IObject, process int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject)
	RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions(specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject)
	StopObservationsForIdentifierRequestingProcess(identifier objectivec.IObject, process int32)
}

// Init initializes the instance.
func (d DTXPCControlService) Init() DTXPCControlService {
	rv := objc.SendIfResponds[DTXPCControlService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTXPCControlService) Autorelease() DTXPCControlService {
	rv := objc.SendIfResponds[DTXPCControlService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTXPCControlService creates a new DTXPCControlService instance.
func NewDTXPCControlService() DTXPCControlService {
	class := getDTXPCControlServiceClass()
	rv := objc.SendIfResponds[DTXPCControlService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTXPCControlServiceWithChannel(channel objectivec.IObject) DTXPCControlService {
	instance := getDTXPCControlServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTXPCControlService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTXPCControlServiceFromID(rv)
}

func (d DTXPCControlService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTXPCControlService) ObserveServicesWithIdentifierRequestingProcessEnvironmentArgumentsOptions(identifier objectivec.IObject, process int32, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("observeServicesWithIdentifier:requestingProcess:environment:arguments:options:"), identifier, process, environment, arguments, options)
}
func (d DTXPCControlService) RequestDebugLaunchOfDaemonWithSpecifierProgramPathEnvironmentArgumentsOptions(specifier objectivec.IObject, path objectivec.IObject, environment objectivec.IObject, arguments objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("requestDebugLaunchOfDaemonWithSpecifier:programPath:environment:arguments:options:"), specifier, path, environment, arguments, options)
}
func (d DTXPCControlService) StopObservationsForIdentifierRequestingProcess(identifier objectivec.IObject, process int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopObservationsForIdentifier:requestingProcess:"), identifier, process)
}
