// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTVMTrackingService] class.
var (
	_DTVMTrackingServiceClass     DTVMTrackingServiceClass
	_DTVMTrackingServiceClassOnce sync.Once
)

func getDTVMTrackingServiceClass() DTVMTrackingServiceClass {
	_DTVMTrackingServiceClassOnce.Do(func() {
		_DTVMTrackingServiceClass = DTVMTrackingServiceClass{class: objc.GetClass("DTVMTrackingService")}
	})
	return _DTVMTrackingServiceClass
}

// GetDTVMTrackingServiceClass returns the class object for DTVMTrackingService.
func GetDTVMTrackingServiceClass() DTVMTrackingServiceClass {
	return getDTVMTrackingServiceClass()
}

type DTVMTrackingServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTVMTrackingServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTVMTrackingServiceClass) Alloc() DTVMTrackingService {
	rv := objc.SendIfResponds[DTVMTrackingService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTVMTrackingService.ConfigureLaunchEnvironment]
//   - [DTVMTrackingService.MessageReceived]
//   - [DTVMTrackingService.RequestVMSnapshot]
//   - [DTVMTrackingService.SetTargetPidReferenceDate]
//   - [DTVMTrackingService.StartTracking]
//   - [DTVMTrackingService.StopTracking]
//   - [DTVMTrackingService.DebugDescription]
//   - [DTVMTrackingService.Description]
//   - [DTVMTrackingService.Hash]
//   - [DTVMTrackingService.Superclass]
type DTVMTrackingService struct {
	objectivec.Object
}

// DTVMTrackingServiceFromID constructs a [DTVMTrackingService] from an objc.ID.
func DTVMTrackingServiceFromID(id objc.ID) DTVMTrackingService {
	return DTVMTrackingService{objectivec.Object{ID: id}}
}

// NOTE: DTVMTrackingService embeds objectivec.Object because the parent type is
// unavailable, but IDTVMTrackingService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTVMTrackingService] class.
//
// # Methods
//
//   - [IDTVMTrackingService.ConfigureLaunchEnvironment]
//   - [IDTVMTrackingService.MessageReceived]
//   - [IDTVMTrackingService.RequestVMSnapshot]
//   - [IDTVMTrackingService.SetTargetPidReferenceDate]
//   - [IDTVMTrackingService.StartTracking]
//   - [IDTVMTrackingService.StopTracking]
//   - [IDTVMTrackingService.DebugDescription]
//   - [IDTVMTrackingService.Description]
//   - [IDTVMTrackingService.Hash]
//   - [IDTVMTrackingService.Superclass]
type IDTVMTrackingService interface {
	IDTXService

	// Topic: Methods

	ConfigureLaunchEnvironment(environment objectivec.IObject) objectivec.IObject
	MessageReceived(received objectivec.IObject)
	RequestVMSnapshot() objectivec.IObject
	SetTargetPidReferenceDate(pid objectivec.IObject, date objectivec.IObject)
	StartTracking()
	StopTracking()
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTVMTrackingService) Init() DTVMTrackingService {
	rv := objc.SendIfResponds[DTVMTrackingService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTVMTrackingService) Autorelease() DTVMTrackingService {
	rv := objc.SendIfResponds[DTVMTrackingService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTVMTrackingService creates a new DTVMTrackingService instance.
func NewDTVMTrackingService() DTVMTrackingService {
	class := getDTVMTrackingServiceClass()
	rv := objc.SendIfResponds[DTVMTrackingService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTVMTrackingService) ConfigureLaunchEnvironment(environment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("configureLaunchEnvironment:"), environment)
	return objectivec.Object{ID: rv}
}
func (d DTVMTrackingService) MessageReceived(received objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("messageReceived:"), received)
}
func (d DTVMTrackingService) RequestVMSnapshot() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("requestVMSnapshot"))
	return objectivec.Object{ID: rv}
}
func (d DTVMTrackingService) SetTargetPidReferenceDate(pid objectivec.IObject, date objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setTargetPid:referenceDate:"), pid, date)
}
func (d DTVMTrackingService) StartTracking() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startTracking"))
}
func (d DTVMTrackingService) StopTracking() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopTracking"))
}

func (_DTVMTrackingServiceClass DTVMTrackingServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTVMTrackingServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTVMTrackingService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTVMTrackingService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTVMTrackingService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTVMTrackingService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
