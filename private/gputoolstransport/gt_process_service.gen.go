// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTProcessService] class.
var (
	_GTProcessServiceClass     GTProcessServiceClass
	_GTProcessServiceClassOnce sync.Once
)

func getGTProcessServiceClass() GTProcessServiceClass {
	_GTProcessServiceClassOnce.Do(func() {
		_GTProcessServiceClass = GTProcessServiceClass{class: objc.GetClass("GTProcessService")}
	})
	return _GTProcessServiceClass
}

// GetGTProcessServiceClass returns the class object for GTProcessService.
func GetGTProcessServiceClass() GTProcessServiceClass {
	return getGTProcessServiceClass()
}

type GTProcessServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTProcessServiceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTProcessServiceClass) Alloc() GTProcessService {
	rv := objc.SendIfResponds[GTProcessService](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTProcessService.EncodeWithCoder]
//   - [GTProcessService.ProcessInfo]
//   - [GTProcessService.SetProcessInfo]
//   - [GTProcessService.ServiceProperties]
//   - [GTProcessService.SetServiceProperties]
//   - [GTProcessService.InitWithCoder]
//   - [GTProcessService.InitWithServiceProcessInfo]
type GTProcessService struct {
	objectivec.Object
}

// GTProcessServiceFromID constructs a [GTProcessService] from an objc.ID.
func GTProcessServiceFromID(id objc.ID) GTProcessService {
	return GTProcessService{objectivec.Object{ID: id}}
}

// Ensure GTProcessService implements IGTProcessService.
var _ IGTProcessService = GTProcessService{}

// An interface definition for the [GTProcessService] class.
//
// # Methods
//
//   - [IGTProcessService.EncodeWithCoder]
//   - [IGTProcessService.ProcessInfo]
//   - [IGTProcessService.SetProcessInfo]
//   - [IGTProcessService.ServiceProperties]
//   - [IGTProcessService.SetServiceProperties]
//   - [IGTProcessService.InitWithCoder]
//   - [IGTProcessService.InitWithServiceProcessInfo]
type IGTProcessService interface {
	objectivec.IObject

	// Topic: Methods

	EncodeWithCoder(coder foundation.INSCoder)
	ProcessInfo() IGTProcessInfo
	SetProcessInfo(value IGTProcessInfo)
	ServiceProperties() IGTServiceProperties
	SetServiceProperties(value IGTServiceProperties)
	InitWithCoder(coder foundation.INSCoder) GTProcessService
	InitWithServiceProcessInfo(service objectivec.IObject, info objectivec.IObject) GTProcessService
}

// Init initializes the instance.
func (g GTProcessService) Init() GTProcessService {
	rv := objc.SendIfResponds[GTProcessService](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTProcessService) Autorelease() GTProcessService {
	rv := objc.SendIfResponds[GTProcessService](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTProcessService creates a new GTProcessService instance.
func NewGTProcessService() GTProcessService {
	class := getGTProcessServiceClass()
	rv := objc.SendIfResponds[GTProcessService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTProcessServiceWithCoder(coder objectivec.IObject) GTProcessService {
	instance := getGTProcessServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTProcessService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTProcessServiceFromID(rv)
}

func NewGTProcessServiceWithServiceProcessInfo(service objectivec.IObject, info objectivec.IObject) GTProcessService {
	instance := getGTProcessServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithService:processInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTProcessService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithService:processInfo:"), service, info)
	return GTProcessServiceFromID(rv)
}

func (g GTProcessService) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("encodeWithCoder:"), coder)
}
func (g GTProcessService) InitWithCoder(coder foundation.INSCoder) GTProcessService {
	rv := objc.SendIfResponds[GTProcessService](g.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}
func (g GTProcessService) InitWithServiceProcessInfo(service objectivec.IObject, info objectivec.IObject) GTProcessService {
	rv := objc.SendIfResponds[GTProcessService](g.ID, objc.Sel("initWithService:processInfo:"), service, info)
	return rv
}

func (_GTProcessServiceClass GTProcessServiceClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_GTProcessServiceClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

func (g GTProcessService) ProcessInfo() IGTProcessInfo {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("processInfo"))
	return GTProcessInfoFromID(objc.ID(rv))
}
func (g GTProcessService) SetProcessInfo(value IGTProcessInfo) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setProcessInfo:"), value)
}
func (g GTProcessService) ServiceProperties() IGTServiceProperties {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("serviceProperties"))
	return GTServicePropertiesFromID(objc.ID(rv))
}
func (g GTProcessService) SetServiceProperties(value IGTServiceProperties) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setServiceProperties:"), value)
}
