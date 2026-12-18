// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationCoreMLModelWriterService] class.
var (
	_DVTInstrumentsFoundationCoreMLModelWriterServiceClass     DVTInstrumentsFoundationCoreMLModelWriterServiceClass
	_DVTInstrumentsFoundationCoreMLModelWriterServiceClassOnce sync.Once
)

func getDVTInstrumentsFoundationCoreMLModelWriterServiceClass() DVTInstrumentsFoundationCoreMLModelWriterServiceClass {
	_DVTInstrumentsFoundationCoreMLModelWriterServiceClassOnce.Do(func() {
		_DVTInstrumentsFoundationCoreMLModelWriterServiceClass = DVTInstrumentsFoundationCoreMLModelWriterServiceClass{class: objc.GetClass("DVTInstrumentsFoundation.CoreMLModelWriterService")}
	})
	return _DVTInstrumentsFoundationCoreMLModelWriterServiceClass
}

// GetDVTInstrumentsFoundationCoreMLModelWriterServiceClass returns the class object for DVTInstrumentsFoundation.CoreMLModelWriterService.
func GetDVTInstrumentsFoundationCoreMLModelWriterServiceClass() DVTInstrumentsFoundationCoreMLModelWriterServiceClass {
	return getDVTInstrumentsFoundationCoreMLModelWriterServiceClass()
}

type DVTInstrumentsFoundationCoreMLModelWriterServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationCoreMLModelWriterServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationCoreMLModelWriterServiceClass) Alloc() DVTInstrumentsFoundationCoreMLModelWriterService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTInstrumentsFoundationCoreMLModelWriterService.MessageReceived]
//   - [DVTInstrumentsFoundationCoreMLModelWriterService.InitWithChannel]
type DVTInstrumentsFoundationCoreMLModelWriterService struct {
	objectivec.Object
}

// DVTInstrumentsFoundationCoreMLModelWriterServiceFromID constructs a [DVTInstrumentsFoundationCoreMLModelWriterService] from an objc.ID.
func DVTInstrumentsFoundationCoreMLModelWriterServiceFromID(id objc.ID) DVTInstrumentsFoundationCoreMLModelWriterService {
	return DVTInstrumentsFoundationCoreMLModelWriterService{objectivec.Object{ID: id}}
}

// NOTE: DVTInstrumentsFoundationCoreMLModelWriterService embeds objectivec.Object because the parent type is
// unavailable, but IDVTInstrumentsFoundationCoreMLModelWriterService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DVTInstrumentsFoundationCoreMLModelWriterService] class.
//
// # Methods
//
//   - [IDVTInstrumentsFoundationCoreMLModelWriterService.MessageReceived]
//   - [IDVTInstrumentsFoundationCoreMLModelWriterService.InitWithChannel]
type IDVTInstrumentsFoundationCoreMLModelWriterService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationCoreMLModelWriterService
}

// Init initializes the instance.
func (d DVTInstrumentsFoundationCoreMLModelWriterService) Init() DVTInstrumentsFoundationCoreMLModelWriterService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationCoreMLModelWriterService) Autorelease() DVTInstrumentsFoundationCoreMLModelWriterService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTInstrumentsFoundationCoreMLModelWriterService creates a new DVTInstrumentsFoundationCoreMLModelWriterService instance.
func NewDVTInstrumentsFoundationCoreMLModelWriterService() DVTInstrumentsFoundationCoreMLModelWriterService {
	class := getDVTInstrumentsFoundationCoreMLModelWriterServiceClass()
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTInstrumentsFoundationCoreMLModelWriterServiceWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationCoreMLModelWriterService {
	instance := getDVTInstrumentsFoundationCoreMLModelWriterServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTInstrumentsFoundationCoreMLModelWriterService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DVTInstrumentsFoundationCoreMLModelWriterServiceFromID(rv)
}

func (d DVTInstrumentsFoundationCoreMLModelWriterService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DVTInstrumentsFoundationCoreMLModelWriterService) InitWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationCoreMLModelWriterService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLModelWriterService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DVTInstrumentsFoundationCoreMLModelWriterServiceClass DVTInstrumentsFoundationCoreMLModelWriterServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DVTInstrumentsFoundationCoreMLModelWriterServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
