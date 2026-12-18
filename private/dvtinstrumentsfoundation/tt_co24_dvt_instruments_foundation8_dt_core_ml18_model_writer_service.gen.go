// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTCoreMLModelWriterService] class.
var (
	_DTCoreMLModelWriterServiceClass     DTCoreMLModelWriterServiceClass
	_DTCoreMLModelWriterServiceClassOnce sync.Once
)

func getDTCoreMLModelWriterServiceClass() DTCoreMLModelWriterServiceClass {
	_DTCoreMLModelWriterServiceClassOnce.Do(func() {
		_DTCoreMLModelWriterServiceClass = DTCoreMLModelWriterServiceClass{class: objc.GetClass("_TtCO24DVTInstrumentsFoundation8DTCoreML18ModelWriterService")}
	})
	return _DTCoreMLModelWriterServiceClass
}

// GetDTCoreMLModelWriterServiceClass returns the class object for _TtCO24DVTInstrumentsFoundation8DTCoreML18ModelWriterService.
func GetDTCoreMLModelWriterServiceClass() DTCoreMLModelWriterServiceClass {
	return getDTCoreMLModelWriterServiceClass()
}

type DTCoreMLModelWriterServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTCoreMLModelWriterServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTCoreMLModelWriterServiceClass) Alloc() DTCoreMLModelWriterService {
	rv := objc.SendIfResponds[DTCoreMLModelWriterService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTCoreMLModelWriterService.MessageReceived]
//   - [DTCoreMLModelWriterService.InitWithChannel]
type DTCoreMLModelWriterService struct {
	DTXService
}

// DTCoreMLModelWriterServiceFromID constructs a [DTCoreMLModelWriterService] from an objc.ID.
func DTCoreMLModelWriterServiceFromID(id objc.ID) DTCoreMLModelWriterService {
	return DTCoreMLModelWriterService{DTXService: DTXServiceFromID(id)}
}

// Ensure DTCoreMLModelWriterService implements IDTCoreMLModelWriterService.
var _ IDTCoreMLModelWriterService = DTCoreMLModelWriterService{}

// An interface definition for the [DTCoreMLModelWriterService] class.
//
// # Methods
//
//   - [IDTCoreMLModelWriterService.MessageReceived]
//   - [IDTCoreMLModelWriterService.InitWithChannel]
type IDTCoreMLModelWriterService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DTCoreMLModelWriterService
}

// Init initializes the instance.
func (d DTCoreMLModelWriterService) Init() DTCoreMLModelWriterService {
	rv := objc.SendIfResponds[DTCoreMLModelWriterService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTCoreMLModelWriterService) Autorelease() DTCoreMLModelWriterService {
	rv := objc.SendIfResponds[DTCoreMLModelWriterService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTCoreMLModelWriterService creates a new DTCoreMLModelWriterService instance.
func NewDTCoreMLModelWriterService() DTCoreMLModelWriterService {
	class := getDTCoreMLModelWriterServiceClass()
	rv := objc.SendIfResponds[DTCoreMLModelWriterService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTCoreMLModelWriterServiceWithChannel(channel objectivec.IObject) DTCoreMLModelWriterService {
	instance := getDTCoreMLModelWriterServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTCoreMLModelWriterService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTCoreMLModelWriterServiceFromID(rv)
}

func (d DTCoreMLModelWriterService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTCoreMLModelWriterService) InitWithChannel(channel objectivec.IObject) DTCoreMLModelWriterService {
	rv := objc.SendIfResponds[DTCoreMLModelWriterService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTCoreMLModelWriterServiceClass DTCoreMLModelWriterServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTCoreMLModelWriterServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
