// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreAIPerfRunnerService] class.
var (
	_DTCoreAIPerfRunnerServiceClass     DTCoreAIPerfRunnerServiceClass
	_DTCoreAIPerfRunnerServiceClassOnce sync.Once
)

func getDTCoreAIPerfRunnerServiceClass() DTCoreAIPerfRunnerServiceClass {
	_DTCoreAIPerfRunnerServiceClassOnce.Do(func() {
		_DTCoreAIPerfRunnerServiceClass = DTCoreAIPerfRunnerServiceClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI17PerfRunnerService")}
	})
	return _DTCoreAIPerfRunnerServiceClass
}

// GetDTCoreAIPerfRunnerServiceClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI17PerfRunnerService.
func GetDTCoreAIPerfRunnerServiceClass() DTCoreAIPerfRunnerServiceClass {
	return getDTCoreAIPerfRunnerServiceClass()
}

type DTCoreAIPerfRunnerServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreAIPerfRunnerServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreAIPerfRunnerServiceClass) Alloc() DTCoreAIPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCoreAIPerfRunnerService.MessageReceived]
//   - [DTCoreAIPerfRunnerService.InitWithChannel]
type DTCoreAIPerfRunnerService struct {
	DTXService
}

// DTCoreAIPerfRunnerServiceFromID constructs a [DTCoreAIPerfRunnerService] from an objc.ID.
func DTCoreAIPerfRunnerServiceFromID(id objc.ID) DTCoreAIPerfRunnerService {
	return DTCoreAIPerfRunnerService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTCoreAIPerfRunnerService implements IDTCoreAIPerfRunnerService.
var _ IDTCoreAIPerfRunnerService = DTCoreAIPerfRunnerService{}

// An interface definition for the [DTCoreAIPerfRunnerService] class.
//
// # Methods
//
//   - [IDTCoreAIPerfRunnerService.MessageReceived]
//   - [IDTCoreAIPerfRunnerService.InitWithChannel]
type IDTCoreAIPerfRunnerService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTCoreAIPerfRunnerService
}

// Init initializes the instance.
func (d DTCoreAIPerfRunnerService) Init() DTCoreAIPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreAIPerfRunnerService) Autorelease() DTCoreAIPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCoreAIPerfRunnerService creates a new DTCoreAIPerfRunnerService instance.
func NewDTCoreAIPerfRunnerService() DTCoreAIPerfRunnerService {
	class := getDTCoreAIPerfRunnerServiceClass()
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTCoreAIPerfRunnerServiceWithChannel(channel objectivec.IObject) DTCoreAIPerfRunnerService {
	instance := getDTCoreAIPerfRunnerServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCoreAIPerfRunnerService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTCoreAIPerfRunnerServiceFromID(rv)
}

func (d DTCoreAIPerfRunnerService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTCoreAIPerfRunnerService) InitWithChannel(channel objectivec.IObject) DTCoreAIPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreAIPerfRunnerService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTCoreAIPerfRunnerServiceClass DTCoreAIPerfRunnerServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTCoreAIPerfRunnerServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
