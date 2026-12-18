// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreAIModelWriterService] class.
var (
	_DTCoreAIModelWriterServiceClass     DTCoreAIModelWriterServiceClass
	_DTCoreAIModelWriterServiceClassOnce sync.Once
)

func getDTCoreAIModelWriterServiceClass() DTCoreAIModelWriterServiceClass {
	_DTCoreAIModelWriterServiceClassOnce.Do(func() {
		_DTCoreAIModelWriterServiceClass = DTCoreAIModelWriterServiceClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreAI18ModelWriterService")}
	})
	return _DTCoreAIModelWriterServiceClass
}

// GetDTCoreAIModelWriterServiceClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreAI18ModelWriterService.
func GetDTCoreAIModelWriterServiceClass() DTCoreAIModelWriterServiceClass {
	return getDTCoreAIModelWriterServiceClass()
}

type DTCoreAIModelWriterServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreAIModelWriterServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreAIModelWriterServiceClass) Alloc() DTCoreAIModelWriterService {
	rv := objc.SendIfResponds[DTCoreAIModelWriterService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCoreAIModelWriterService.MessageReceived]
//   - [DTCoreAIModelWriterService.InitWithChannel]
type DTCoreAIModelWriterService struct {
	DTXService
}

// DTCoreAIModelWriterServiceFromID constructs a [DTCoreAIModelWriterService] from an objc.ID.
func DTCoreAIModelWriterServiceFromID(id objc.ID) DTCoreAIModelWriterService {
	return DTCoreAIModelWriterService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTCoreAIModelWriterService implements IDTCoreAIModelWriterService.
var _ IDTCoreAIModelWriterService = DTCoreAIModelWriterService{}

// An interface definition for the [DTCoreAIModelWriterService] class.
//
// # Methods
//
//   - [IDTCoreAIModelWriterService.MessageReceived]
//   - [IDTCoreAIModelWriterService.InitWithChannel]
type IDTCoreAIModelWriterService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTCoreAIModelWriterService
}

// Init initializes the instance.
func (d DTCoreAIModelWriterService) Init() DTCoreAIModelWriterService {
	rv := objc.SendIfResponds[DTCoreAIModelWriterService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreAIModelWriterService) Autorelease() DTCoreAIModelWriterService {
	rv := objc.SendIfResponds[DTCoreAIModelWriterService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCoreAIModelWriterService creates a new DTCoreAIModelWriterService instance.
func NewDTCoreAIModelWriterService() DTCoreAIModelWriterService {
	class := getDTCoreAIModelWriterServiceClass()
	rv := objc.SendIfResponds[DTCoreAIModelWriterService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTCoreAIModelWriterServiceWithChannel(channel objectivec.IObject) DTCoreAIModelWriterService {
	instance := getDTCoreAIModelWriterServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCoreAIModelWriterService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTCoreAIModelWriterServiceFromID(rv)
}

func (d DTCoreAIModelWriterService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTCoreAIModelWriterService) InitWithChannel(channel objectivec.IObject) DTCoreAIModelWriterService {
	rv := objc.SendIfResponds[DTCoreAIModelWriterService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTCoreAIModelWriterServiceClass DTCoreAIModelWriterServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTCoreAIModelWriterServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
