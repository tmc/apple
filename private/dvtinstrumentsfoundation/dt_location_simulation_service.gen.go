// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTLocationSimulationService] class.
var (
	_DTLocationSimulationServiceClass     DTLocationSimulationServiceClass
	_DTLocationSimulationServiceClassOnce sync.Once
)

func getDTLocationSimulationServiceClass() DTLocationSimulationServiceClass {
	_DTLocationSimulationServiceClassOnce.Do(func() {
		_DTLocationSimulationServiceClass = DTLocationSimulationServiceClass{class: objc.GetClass("DTLocationSimulationService")}
	})
	return _DTLocationSimulationServiceClass
}

// GetDTLocationSimulationServiceClass returns the class object for DTLocationSimulationService.
func GetDTLocationSimulationServiceClass() DTLocationSimulationServiceClass {
	return getDTLocationSimulationServiceClass()
}

type DTLocationSimulationServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTLocationSimulationServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTLocationSimulationServiceClass) Alloc() DTLocationSimulationService {
	rv := objc.SendIfResponds[DTLocationSimulationService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTLocationSimulationService.SimulateLocationWithLatitudeLongitude]
//   - [DTLocationSimulationService.StopLocationSimulation]
//   - [DTLocationSimulationService.InitWithChannel]
//   - [DTLocationSimulationService.DebugDescription]
//   - [DTLocationSimulationService.Description]
//   - [DTLocationSimulationService.Hash]
//   - [DTLocationSimulationService.Superclass]
type DTLocationSimulationService struct {
	objectivec.Object
}

// DTLocationSimulationServiceFromID constructs a [DTLocationSimulationService] from an objc.ID.
func DTLocationSimulationServiceFromID(id objc.ID) DTLocationSimulationService {
	return DTLocationSimulationService{objectivec.Object{ID: id}}
}

// NOTE: DTLocationSimulationService embeds objectivec.Object because the parent type is
// unavailable, but IDTLocationSimulationService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTLocationSimulationService] class.
//
// # Methods
//
//   - [IDTLocationSimulationService.SimulateLocationWithLatitudeLongitude]
//   - [IDTLocationSimulationService.StopLocationSimulation]
//   - [IDTLocationSimulationService.InitWithChannel]
//   - [IDTLocationSimulationService.DebugDescription]
//   - [IDTLocationSimulationService.Description]
//   - [IDTLocationSimulationService.Hash]
//   - [IDTLocationSimulationService.Superclass]
type IDTLocationSimulationService interface {
	IDTXService

	// Topic: Methods

	SimulateLocationWithLatitudeLongitude(latitude objectivec.IObject, longitude objectivec.IObject)
	StopLocationSimulation()
	InitWithChannel(channel objectivec.IObject) DTLocationSimulationService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTLocationSimulationService) Init() DTLocationSimulationService {
	rv := objc.SendIfResponds[DTLocationSimulationService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTLocationSimulationService) Autorelease() DTLocationSimulationService {
	rv := objc.SendIfResponds[DTLocationSimulationService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTLocationSimulationService creates a new DTLocationSimulationService instance.
func NewDTLocationSimulationService() DTLocationSimulationService {
	class := getDTLocationSimulationServiceClass()
	rv := objc.SendIfResponds[DTLocationSimulationService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTLocationSimulationServiceWithChannel(channel objectivec.IObject) DTLocationSimulationService {
	instance := getDTLocationSimulationServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTLocationSimulationService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTLocationSimulationServiceFromID(rv)
}

func (d DTLocationSimulationService) SimulateLocationWithLatitudeLongitude(latitude objectivec.IObject, longitude objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("simulateLocationWithLatitude:longitude:"), latitude, longitude)
}
func (d DTLocationSimulationService) StopLocationSimulation() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopLocationSimulation"))
}
func (d DTLocationSimulationService) InitWithChannel(channel objectivec.IObject) DTLocationSimulationService {
	rv := objc.SendIfResponds[DTLocationSimulationService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTLocationSimulationServiceClass DTLocationSimulationServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTLocationSimulationServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTLocationSimulationService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTLocationSimulationService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTLocationSimulationService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTLocationSimulationService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
