// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreMLPerfRunnerService] class.
var (
	_DTCoreMLPerfRunnerServiceClass     DTCoreMLPerfRunnerServiceClass
	_DTCoreMLPerfRunnerServiceClassOnce sync.Once
)

func getDTCoreMLPerfRunnerServiceClass() DTCoreMLPerfRunnerServiceClass {
	_DTCoreMLPerfRunnerServiceClassOnce.Do(func() {
		_DTCoreMLPerfRunnerServiceClass = DTCoreMLPerfRunnerServiceClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML17PerfRunnerService")}
	})
	return _DTCoreMLPerfRunnerServiceClass
}

// GetDTCoreMLPerfRunnerServiceClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML17PerfRunnerService.
func GetDTCoreMLPerfRunnerServiceClass() DTCoreMLPerfRunnerServiceClass {
	return getDTCoreMLPerfRunnerServiceClass()
}

type DTCoreMLPerfRunnerServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreMLPerfRunnerServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreMLPerfRunnerServiceClass) Alloc() DTCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCoreMLPerfRunnerService.MessageReceived]
//   - [DTCoreMLPerfRunnerService.InitWithChannel]
type DTCoreMLPerfRunnerService struct {
	DTXService
}

// DTCoreMLPerfRunnerServiceFromID constructs a [DTCoreMLPerfRunnerService] from an objc.ID.
func DTCoreMLPerfRunnerServiceFromID(id objc.ID) DTCoreMLPerfRunnerService {
	return DTCoreMLPerfRunnerService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTCoreMLPerfRunnerService implements IDTCoreMLPerfRunnerService.
var _ IDTCoreMLPerfRunnerService = DTCoreMLPerfRunnerService{}

// An interface definition for the [DTCoreMLPerfRunnerService] class.
//
// # Methods
//
//   - [IDTCoreMLPerfRunnerService.MessageReceived]
//   - [IDTCoreMLPerfRunnerService.InitWithChannel]
type IDTCoreMLPerfRunnerService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTCoreMLPerfRunnerService
}

// Init initializes the instance.
func (d DTCoreMLPerfRunnerService) Init() DTCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreMLPerfRunnerService) Autorelease() DTCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCoreMLPerfRunnerService creates a new DTCoreMLPerfRunnerService instance.
func NewDTCoreMLPerfRunnerService() DTCoreMLPerfRunnerService {
	class := getDTCoreMLPerfRunnerServiceClass()
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTCoreMLPerfRunnerServiceWithChannel(channel objectivec.IObject) DTCoreMLPerfRunnerService {
	instance := getDTCoreMLPerfRunnerServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCoreMLPerfRunnerService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTCoreMLPerfRunnerServiceFromID(rv)
}

func (d DTCoreMLPerfRunnerService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTCoreMLPerfRunnerService) InitWithChannel(channel objectivec.IObject) DTCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DTCoreMLPerfRunnerService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTCoreMLPerfRunnerServiceClass DTCoreMLPerfRunnerServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTCoreMLPerfRunnerServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
