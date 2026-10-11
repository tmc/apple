// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLCaptureService] class.
var (
	_GTMTLCaptureServiceClass     GTMTLCaptureServiceClass
	_GTMTLCaptureServiceClassOnce sync.Once
)

func getGTMTLCaptureServiceClass() GTMTLCaptureServiceClass {
	_GTMTLCaptureServiceClassOnce.Do(func() {
		_GTMTLCaptureServiceClass = GTMTLCaptureServiceClass{class: objc.GetClass("GTMTLCaptureService")}
	})
	return _GTMTLCaptureServiceClass
}

// GetGTMTLCaptureServiceClass returns the class object for GTMTLCaptureService.
func GetGTMTLCaptureServiceClass() GTMTLCaptureServiceClass {
	return getGTMTLCaptureServiceClass()
}

type GTMTLCaptureServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLCaptureServiceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLCaptureServiceClass) Alloc() GTMTLCaptureService {
	rv := objc.SendIfResponds[GTMTLCaptureService](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLCaptureService.SignalInterposeSemaphore]
//   - [GTMTLCaptureService.WaitForInterposeSignal]
//   - [GTMTLCaptureService.Stop]
//   - [GTMTLCaptureService.RegisterObserver]
//   - [GTMTLCaptureService.HasObservers]
//   - [GTMTLCaptureService.DeregisterObserver]
//   - [GTMTLCaptureService.StartWithDescriptorCompletionHandler]
//   - [GTMTLCaptureService.Update]
//   - [GTMTLCaptureService.Query]
//   - [GTMTLCaptureService.NextRequestID]
//   - [GTMTLCaptureService.NotifyCaptureObjectsChanged]
//   - [GTMTLCaptureService.NotifyCaptureProgress]
type GTMTLCaptureService struct {
	objectivec.Object
}

// GTMTLCaptureServiceFromID constructs a [GTMTLCaptureService] from an objc.ID.
func GTMTLCaptureServiceFromID(id objc.ID) GTMTLCaptureService {
	return GTMTLCaptureService{objectivec.Object{ID: id}}
}

// Ensure GTMTLCaptureService implements IGTMTLCaptureService.
var _ IGTMTLCaptureService = GTMTLCaptureService{}

// An interface definition for the [GTMTLCaptureService] class.
//
// # Methods
//
//   - [IGTMTLCaptureService.SignalInterposeSemaphore]
//   - [IGTMTLCaptureService.WaitForInterposeSignal]
//   - [IGTMTLCaptureService.Stop]
//   - [IGTMTLCaptureService.RegisterObserver]
//   - [IGTMTLCaptureService.HasObservers]
//   - [IGTMTLCaptureService.DeregisterObserver]
//   - [IGTMTLCaptureService.StartWithDescriptorCompletionHandler]
//   - [IGTMTLCaptureService.Update]
//   - [IGTMTLCaptureService.Query]
//   - [IGTMTLCaptureService.NextRequestID]
//   - [IGTMTLCaptureService.NotifyCaptureObjectsChanged]
//   - [IGTMTLCaptureService.NotifyCaptureProgress]
type IGTMTLCaptureService interface {
	objectivec.IObject

	// Topic: Methods

	SignalInterposeSemaphore()
	WaitForInterposeSignal()
	Stop()
	RegisterObserver(observer objectivec.IObject) uint64
	HasObservers() bool
	DeregisterObserver(observer uint64)
	StartWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer) objectivec.IObject
	Update(update objectivec.IObject) objectivec.IObject
	Query(query objectivec.IObject) objectivec.IObject
	NextRequestID() uint64
	NotifyCaptureObjectsChanged(changed objectivec.IObject)
	NotifyCaptureProgress(progress objectivec.IObject)
}

// Init initializes the instance.
func (g GTMTLCaptureService) Init() GTMTLCaptureService {
	rv := objc.SendIfResponds[GTMTLCaptureService](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLCaptureService) Autorelease() GTMTLCaptureService {
	rv := objc.SendIfResponds[GTMTLCaptureService](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLCaptureService creates a new GTMTLCaptureService instance.
func NewGTMTLCaptureService() GTMTLCaptureService {
	class := getGTMTLCaptureServiceClass()
	rv := objc.SendIfResponds[GTMTLCaptureService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLCaptureService) SignalInterposeSemaphore() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("signalInterposeSemaphore"))
}
func (g GTMTLCaptureService) WaitForInterposeSignal() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("waitForInterposeSignal"))
}
func (g GTMTLCaptureService) Stop() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("stop"))
}
func (g GTMTLCaptureService) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMTLCaptureService) HasObservers() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("hasObservers"))
	return rv
}
func (g GTMTLCaptureService) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMTLCaptureService) StartWithDescriptorCompletionHandler(descriptor objectivec.IObject, handler unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("startWithDescriptor:completionHandler:"), descriptor, handler)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureService) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureService) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (g GTMTLCaptureService) NextRequestID() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("nextRequestID"))
	return rv
}
func (g GTMTLCaptureService) NotifyCaptureObjectsChanged(changed objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("notifyCaptureObjectsChanged:"), changed)
}
func (g GTMTLCaptureService) NotifyCaptureProgress(progress objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("notifyCaptureProgress:"), progress)
}
