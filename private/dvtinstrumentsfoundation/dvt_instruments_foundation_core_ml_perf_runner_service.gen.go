// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationCoreMLPerfRunnerService] class.
var (
	_DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass     DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass
	_DVTInstrumentsFoundationCoreMLPerfRunnerServiceClassOnce sync.Once
)

func getDVTInstrumentsFoundationCoreMLPerfRunnerServiceClass() DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass {
	_DVTInstrumentsFoundationCoreMLPerfRunnerServiceClassOnce.Do(func() {
		_DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass = DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass{class: objc.GetClass("DVTInstrumentsFoundation.CoreMLPerfRunnerService")}
	})
	return _DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass
}

// GetDVTInstrumentsFoundationCoreMLPerfRunnerServiceClass returns the class object for DVTInstrumentsFoundation.CoreMLPerfRunnerService.
func GetDVTInstrumentsFoundationCoreMLPerfRunnerServiceClass() DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass {
	return getDVTInstrumentsFoundationCoreMLPerfRunnerServiceClass()
}

type DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass) Alloc() DVTInstrumentsFoundationCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTInstrumentsFoundationCoreMLPerfRunnerService.MessageReceived]
//   - [DVTInstrumentsFoundationCoreMLPerfRunnerService.InitWithChannel]
type DVTInstrumentsFoundationCoreMLPerfRunnerService struct {
	objectivec.Object
}

// DVTInstrumentsFoundationCoreMLPerfRunnerServiceFromID constructs a [DVTInstrumentsFoundationCoreMLPerfRunnerService] from an objc.ID.
func DVTInstrumentsFoundationCoreMLPerfRunnerServiceFromID(id objc.ID) DVTInstrumentsFoundationCoreMLPerfRunnerService {
	return DVTInstrumentsFoundationCoreMLPerfRunnerService{objectivec.Object{ID: id}}
}

// NOTE: DVTInstrumentsFoundationCoreMLPerfRunnerService embeds objectivec.Object because the parent type is
// unavailable, but IDVTInstrumentsFoundationCoreMLPerfRunnerService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DVTInstrumentsFoundationCoreMLPerfRunnerService] class.
//
// # Methods
//
//   - [IDVTInstrumentsFoundationCoreMLPerfRunnerService.MessageReceived]
//   - [IDVTInstrumentsFoundationCoreMLPerfRunnerService.InitWithChannel]
type IDVTInstrumentsFoundationCoreMLPerfRunnerService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationCoreMLPerfRunnerService
}

// Init initializes the instance.
func (d DVTInstrumentsFoundationCoreMLPerfRunnerService) Init() DVTInstrumentsFoundationCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationCoreMLPerfRunnerService) Autorelease() DVTInstrumentsFoundationCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTInstrumentsFoundationCoreMLPerfRunnerService creates a new DVTInstrumentsFoundationCoreMLPerfRunnerService instance.
func NewDVTInstrumentsFoundationCoreMLPerfRunnerService() DVTInstrumentsFoundationCoreMLPerfRunnerService {
	class := getDVTInstrumentsFoundationCoreMLPerfRunnerServiceClass()
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTInstrumentsFoundationCoreMLPerfRunnerServiceWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationCoreMLPerfRunnerService {
	instance := getDVTInstrumentsFoundationCoreMLPerfRunnerServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTInstrumentsFoundationCoreMLPerfRunnerService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DVTInstrumentsFoundationCoreMLPerfRunnerServiceFromID(rv)
}

func (d DVTInstrumentsFoundationCoreMLPerfRunnerService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DVTInstrumentsFoundationCoreMLPerfRunnerService) InitWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationCoreMLPerfRunnerService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationCoreMLPerfRunnerService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DVTInstrumentsFoundationCoreMLPerfRunnerServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
