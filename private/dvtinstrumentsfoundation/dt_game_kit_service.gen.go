// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGameKitService] class.
var (
	_DTGameKitServiceClass     DTGameKitServiceClass
	_DTGameKitServiceClassOnce sync.Once
)

func getDTGameKitServiceClass() DTGameKitServiceClass {
	_DTGameKitServiceClassOnce.Do(func() {
		_DTGameKitServiceClass = DTGameKitServiceClass{class: objc.GetClass("DTGameKitService")}
	})
	return _DTGameKitServiceClass
}

// GetDTGameKitServiceClass returns the class object for DTGameKitService.
func GetDTGameKitServiceClass() DTGameKitServiceClass {
	return getDTGameKitServiceClass()
}

type DTGameKitServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGameKitServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGameKitServiceClass) Alloc() DTGameKitService {
	rv := objc.SendIfResponds[DTGameKitService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGameKitService.MessageReceived]
//   - [DTGameKitService.InitWithChannel]
type DTGameKitService struct {
	objectivec.Object
}

// DTGameKitServiceFromID constructs a [DTGameKitService] from an objc.ID.
func DTGameKitServiceFromID(id objc.ID) DTGameKitService {
	return DTGameKitService{objectivec.Object{ID: id}}
}

// NOTE: DTGameKitService embeds objectivec.Object because the parent type is
// unavailable, but IDTGameKitService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTGameKitService] class.
//
// # Methods
//
//   - [IDTGameKitService.MessageReceived]
//   - [IDTGameKitService.InitWithChannel]
type IDTGameKitService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTGameKitService
}

// Init initializes the instance.
func (d DTGameKitService) Init() DTGameKitService {
	rv := objc.SendIfResponds[DTGameKitService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGameKitService) Autorelease() DTGameKitService {
	rv := objc.SendIfResponds[DTGameKitService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGameKitService creates a new DTGameKitService instance.
func NewDTGameKitService() DTGameKitService {
	class := getDTGameKitServiceClass()
	rv := objc.SendIfResponds[DTGameKitService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGameKitServiceWithChannel(channel objectivec.IObject) DTGameKitService {
	instance := getDTGameKitServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGameKitService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTGameKitServiceFromID(rv)
}

func (d DTGameKitService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTGameKitService) InitWithChannel(channel objectivec.IObject) DTGameKitService {
	rv := objc.SendIfResponds[DTGameKitService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTGameKitServiceClass DTGameKitServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTGameKitServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
