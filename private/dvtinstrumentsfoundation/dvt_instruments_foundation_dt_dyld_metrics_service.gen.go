// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTInstrumentsFoundationDTDyldMetricsService] class.
var (
	_DVTInstrumentsFoundationDTDyldMetricsServiceClass     DVTInstrumentsFoundationDTDyldMetricsServiceClass
	_DVTInstrumentsFoundationDTDyldMetricsServiceClassOnce sync.Once
)

func getDVTInstrumentsFoundationDTDyldMetricsServiceClass() DVTInstrumentsFoundationDTDyldMetricsServiceClass {
	_DVTInstrumentsFoundationDTDyldMetricsServiceClassOnce.Do(func() {
		_DVTInstrumentsFoundationDTDyldMetricsServiceClass = DVTInstrumentsFoundationDTDyldMetricsServiceClass{class: objc.GetClass("DVTInstrumentsFoundation.DTDyldMetricsService")}
	})
	return _DVTInstrumentsFoundationDTDyldMetricsServiceClass
}

// GetDVTInstrumentsFoundationDTDyldMetricsServiceClass returns the class object for DVTInstrumentsFoundation.DTDyldMetricsService.
func GetDVTInstrumentsFoundationDTDyldMetricsServiceClass() DVTInstrumentsFoundationDTDyldMetricsServiceClass {
	return getDVTInstrumentsFoundationDTDyldMetricsServiceClass()
}

type DVTInstrumentsFoundationDTDyldMetricsServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTInstrumentsFoundationDTDyldMetricsServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTInstrumentsFoundationDTDyldMetricsServiceClass) Alloc() DVTInstrumentsFoundationDTDyldMetricsService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTDyldMetricsService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTInstrumentsFoundationDTDyldMetricsService.MessageReceived]
//   - [DVTInstrumentsFoundationDTDyldMetricsService.InitWithChannel]
type DVTInstrumentsFoundationDTDyldMetricsService struct {
	DTXService
}

// DVTInstrumentsFoundationDTDyldMetricsServiceFromID constructs a [DVTInstrumentsFoundationDTDyldMetricsService] from an objc.ID.
func DVTInstrumentsFoundationDTDyldMetricsServiceFromID(id objc.ID) DVTInstrumentsFoundationDTDyldMetricsService {
	return DVTInstrumentsFoundationDTDyldMetricsService{DTXService: DTXServiceFromID(id)}
}

// Ensure DVTInstrumentsFoundationDTDyldMetricsService implements IDVTInstrumentsFoundationDTDyldMetricsService.
var _ IDVTInstrumentsFoundationDTDyldMetricsService = DVTInstrumentsFoundationDTDyldMetricsService{}

// An interface definition for the [DVTInstrumentsFoundationDTDyldMetricsService] class.
//
// # Methods
//
//   - [IDVTInstrumentsFoundationDTDyldMetricsService.MessageReceived]
//   - [IDVTInstrumentsFoundationDTDyldMetricsService.InitWithChannel]
type IDVTInstrumentsFoundationDTDyldMetricsService interface {
	IDTXService

	// Topic: Methods

	MessageReceived(received objectivec.IObject)
	InitWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationDTDyldMetricsService
}

// Init initializes the instance.
func (d DVTInstrumentsFoundationDTDyldMetricsService) Init() DVTInstrumentsFoundationDTDyldMetricsService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTDyldMetricsService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTInstrumentsFoundationDTDyldMetricsService) Autorelease() DVTInstrumentsFoundationDTDyldMetricsService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTDyldMetricsService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTInstrumentsFoundationDTDyldMetricsService creates a new DVTInstrumentsFoundationDTDyldMetricsService instance.
func NewDVTInstrumentsFoundationDTDyldMetricsService() DVTInstrumentsFoundationDTDyldMetricsService {
	class := getDVTInstrumentsFoundationDTDyldMetricsServiceClass()
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTDyldMetricsService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDVTInstrumentsFoundationDTDyldMetricsServiceWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationDTDyldMetricsService {
	instance := getDVTInstrumentsFoundationDTDyldMetricsServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DVTInstrumentsFoundationDTDyldMetricsService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DVTInstrumentsFoundationDTDyldMetricsServiceFromID(rv)
}

func (d DVTInstrumentsFoundationDTDyldMetricsService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DVTInstrumentsFoundationDTDyldMetricsService) InitWithChannel(channel objectivec.IObject) DVTInstrumentsFoundationDTDyldMetricsService {
	rv := objc.SendIfResponds[DVTInstrumentsFoundationDTDyldMetricsService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DVTInstrumentsFoundationDTDyldMetricsServiceClass DVTInstrumentsFoundationDTDyldMetricsServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DVTInstrumentsFoundationDTDyldMetricsServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}
