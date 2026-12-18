// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTObjectAllocService] class.
var (
	_DTObjectAllocServiceClass     DTObjectAllocServiceClass
	_DTObjectAllocServiceClassOnce sync.Once
)

func getDTObjectAllocServiceClass() DTObjectAllocServiceClass {
	_DTObjectAllocServiceClassOnce.Do(func() {
		_DTObjectAllocServiceClass = DTObjectAllocServiceClass{class: objc.GetClass("DTObjectAllocService")}
	})
	return _DTObjectAllocServiceClass
}

// GetDTObjectAllocServiceClass returns the class object for DTObjectAllocService.
func GetDTObjectAllocServiceClass() DTObjectAllocServiceClass {
	return getDTObjectAllocServiceClass()
}

type DTObjectAllocServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTObjectAllocServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTObjectAllocServiceClass) Alloc() DTObjectAllocService {
	rv := objc.SendIfResponds[DTObjectAllocService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTObjectAllocService.AttachToPidEventsMask]
//   - [DTObjectAllocService.MessageReceived]
//   - [DTObjectAllocService.PreparedEnvironmentForLaunchEventsMask]
//   - [DTObjectAllocService.StartCollectionWithPid]
//   - [DTObjectAllocService.StopCollection]
//   - [DTObjectAllocService.InitWithChannel]
//   - [DTObjectAllocService.DebugDescription]
//   - [DTObjectAllocService.Description]
//   - [DTObjectAllocService.Hash]
//   - [DTObjectAllocService.Superclass]
type DTObjectAllocService struct {
	objectivec.Object
}

// DTObjectAllocServiceFromID constructs a [DTObjectAllocService] from an objc.ID.
func DTObjectAllocServiceFromID(id objc.ID) DTObjectAllocService {
	return DTObjectAllocService{objectivec.Object{ID: id}}
}

// NOTE: DTObjectAllocService embeds objectivec.Object because the parent type is
// unavailable, but IDTObjectAllocService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTObjectAllocService] class.
//
// # Methods
//
//   - [IDTObjectAllocService.AttachToPidEventsMask]
//   - [IDTObjectAllocService.MessageReceived]
//   - [IDTObjectAllocService.PreparedEnvironmentForLaunchEventsMask]
//   - [IDTObjectAllocService.StartCollectionWithPid]
//   - [IDTObjectAllocService.StopCollection]
//   - [IDTObjectAllocService.InitWithChannel]
//   - [IDTObjectAllocService.DebugDescription]
//   - [IDTObjectAllocService.Description]
//   - [IDTObjectAllocService.Hash]
//   - [IDTObjectAllocService.Superclass]
type IDTObjectAllocService interface {
	IDTXService

	// Topic: Methods

	AttachToPidEventsMask(pid objectivec.IObject, mask objectivec.IObject) objectivec.IObject
	MessageReceived(received objectivec.IObject)
	PreparedEnvironmentForLaunchEventsMask(launch objectivec.IObject, mask objectivec.IObject) objectivec.IObject
	StartCollectionWithPid(pid int32)
	StopCollection()
	InitWithChannel(channel objectivec.IObject) DTObjectAllocService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTObjectAllocService) Init() DTObjectAllocService {
	rv := objc.SendIfResponds[DTObjectAllocService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTObjectAllocService) Autorelease() DTObjectAllocService {
	rv := objc.SendIfResponds[DTObjectAllocService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTObjectAllocService creates a new DTObjectAllocService instance.
func NewDTObjectAllocService() DTObjectAllocService {
	class := getDTObjectAllocServiceClass()
	rv := objc.SendIfResponds[DTObjectAllocService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTObjectAllocServiceWithChannel(channel objectivec.IObject) DTObjectAllocService {
	instance := getDTObjectAllocServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTObjectAllocService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTObjectAllocServiceFromID(rv)
}

func (d DTObjectAllocService) AttachToPidEventsMask(pid objectivec.IObject, mask objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("attachToPid:eventsMask:"), pid, mask)
	return objectivec.Object{ID: rv}
}
func (d DTObjectAllocService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTObjectAllocService) PreparedEnvironmentForLaunchEventsMask(launch objectivec.IObject, mask objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("preparedEnvironmentForLaunch:eventsMask:"), launch, mask)
	return objectivec.Object{ID: rv}
}
func (d DTObjectAllocService) StartCollectionWithPid(pid int32) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startCollectionWithPid:"), pid)
}
func (d DTObjectAllocService) StopCollection() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopCollection"))
}
func (d DTObjectAllocService) InitWithChannel(channel objectivec.IObject) DTObjectAllocService {
	rv := objc.SendIfResponds[DTObjectAllocService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTObjectAllocServiceClass DTObjectAllocServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTObjectAllocServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTObjectAllocService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTObjectAllocService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTObjectAllocService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTObjectAllocService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
