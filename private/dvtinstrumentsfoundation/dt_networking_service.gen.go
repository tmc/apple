// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTNetworkingService] class.
var (
	_DTNetworkingServiceClass     DTNetworkingServiceClass
	_DTNetworkingServiceClassOnce sync.Once
)

func getDTNetworkingServiceClass() DTNetworkingServiceClass {
	_DTNetworkingServiceClassOnce.Do(func() {
		_DTNetworkingServiceClass = DTNetworkingServiceClass{class: objc.GetClass("DTNetworkingService")}
	})
	return _DTNetworkingServiceClass
}

// GetDTNetworkingServiceClass returns the class object for DTNetworkingService.
func GetDTNetworkingServiceClass() DTNetworkingServiceClass {
	return getDTNetworkingServiceClass()
}

type DTNetworkingServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTNetworkingServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTNetworkingServiceClass) Alloc() DTNetworkingService {
	rv := objc.SendIfResponds[DTNetworkingService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTNetworkingService.MessageReceived]
//   - [DTNetworkingService.SetTargetPID]
//   - [DTNetworkingService.StartMonitoring]
//   - [DTNetworkingService.StopMonitoring]
//   - [DTNetworkingService.InitWithChannel]
//   - [DTNetworkingService.DebugDescription]
//   - [DTNetworkingService.Description]
//   - [DTNetworkingService.Hash]
//   - [DTNetworkingService.Superclass]
type DTNetworkingService struct {
	objectivec.Object
}

// DTNetworkingServiceFromID constructs a [DTNetworkingService] from an objc.ID.
func DTNetworkingServiceFromID(id objc.ID) DTNetworkingService {
	return DTNetworkingService{objectivec.Object{ID: id}}
}

// NOTE: DTNetworkingService embeds objectivec.Object because the parent type is
// unavailable, but IDTNetworkingService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTNetworkingService] class.
//
// # Methods
//
//   - [IDTNetworkingService.MessageReceived]
//   - [IDTNetworkingService.SetTargetPID]
//   - [IDTNetworkingService.StartMonitoring]
//   - [IDTNetworkingService.StopMonitoring]
//   - [IDTNetworkingService.InitWithChannel]
//   - [IDTNetworkingService.DebugDescription]
//   - [IDTNetworkingService.Description]
//   - [IDTNetworkingService.Hash]
//   - [IDTNetworkingService.Superclass]
type IDTNetworkingService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	SetTargetPID(pid objectivec.IObject)
	StartMonitoring()
	StopMonitoring()
	InitWithChannel(channel objectivec.IObject) DTNetworkingService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTNetworkingService) Init() DTNetworkingService {
	rv := objc.SendIfResponds[DTNetworkingService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTNetworkingService) Autorelease() DTNetworkingService {
	rv := objc.SendIfResponds[DTNetworkingService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTNetworkingService creates a new DTNetworkingService instance.
func NewDTNetworkingService() DTNetworkingService {
	class := getDTNetworkingServiceClass()
	rv := objc.SendIfResponds[DTNetworkingService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTNetworkingServiceWithChannel(channel objectivec.IObject) DTNetworkingService {
	instance := getDTNetworkingServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTNetworkingService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTNetworkingServiceFromID(rv)
}

func (d DTNetworkingService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTNetworkingService) SetTargetPID(pid objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetPID:"), pid)
}
func (d DTNetworkingService) StartMonitoring() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startMonitoring"))
}
func (d DTNetworkingService) StopMonitoring() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopMonitoring"))
}
func (d DTNetworkingService) InitWithChannel(channel objectivec.IObject) DTNetworkingService {
	rv := objc.SendIfResponds[DTNetworkingService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTNetworkingServiceClass DTNetworkingServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTNetworkingServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
func (_DTNetworkingServiceClass DTNetworkingServiceClass) ServiceName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTNetworkingServiceClass.class), objc.Sel("serviceName"))
	return objectivec.Object{ID: rv}
}

func (d DTNetworkingService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTNetworkingService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTNetworkingService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTNetworkingService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
