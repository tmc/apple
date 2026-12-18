// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTGraphicsService] class.
var (
	_DTGraphicsServiceClass     DTGraphicsServiceClass
	_DTGraphicsServiceClassOnce sync.Once
)

func getDTGraphicsServiceClass() DTGraphicsServiceClass {
	_DTGraphicsServiceClassOnce.Do(func() {
		_DTGraphicsServiceClass = DTGraphicsServiceClass{class: objc.GetClass("DTGraphicsService")}
	})
	return _DTGraphicsServiceClass
}

// GetDTGraphicsServiceClass returns the class object for DTGraphicsService.
func GetDTGraphicsServiceClass() DTGraphicsServiceClass {
	return getDTGraphicsServiceClass()
}

type DTGraphicsServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTGraphicsServiceClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTGraphicsServiceClass) Alloc() DTGraphicsService {
	rv := objc.SendIfResponds[DTGraphicsService](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTGraphicsService._collectData]
//   - [DTGraphicsService._collectSampleForService]
//   - [DTGraphicsService._releaseIOServices]
//   - [DTGraphicsService._setupIOServices]
//   - [DTGraphicsService.AvailableStatistics]
//   - [DTGraphicsService.Cleanup]
//   - [DTGraphicsService.CurrentFramesPerSecond]
//   - [DTGraphicsService.DriverNames]
//   - [DTGraphicsService.QueryCards]
//   - [DTGraphicsService.QueryGlobalStatistics]
//   - [DTGraphicsService.QueryPidStatistics]
//   - [DTGraphicsService.SetSamplingRate]
//   - [DTGraphicsService.SetValueForSwitchName]
//   - [DTGraphicsService.StartSamplingAtTimeInterval]
//   - [DTGraphicsService.StartSamplingAtTimeIntervalProcessIdentifier]
//   - [DTGraphicsService.StopSampling]
//   - [DTGraphicsService.ValueForSwitch]
//   - [DTGraphicsService.InitWithChannel]
//   - [DTGraphicsService.DebugDescription]
//   - [DTGraphicsService.Description]
//   - [DTGraphicsService.Hash]
//   - [DTGraphicsService.Superclass]
type DTGraphicsService struct {
	objectivec.Object
}

// DTGraphicsServiceFromID constructs a [DTGraphicsService] from an objc.ID.
func DTGraphicsServiceFromID(id objc.ID) DTGraphicsService {
	return DTGraphicsService{objectivec.Object{ID: id}}
}

// NOTE: DTGraphicsService embeds objectivec.Object because the parent type is
// unavailable, but IDTGraphicsService embeds IDTXService, which that fallback
// cannot satisfy; skip compile-time assertion.

// An interface definition for the [DTGraphicsService] class.
//
// # Methods
//
//   - [IDTGraphicsService._collectData]
//   - [IDTGraphicsService._collectSampleForService]
//   - [IDTGraphicsService._releaseIOServices]
//   - [IDTGraphicsService._setupIOServices]
//   - [IDTGraphicsService.AvailableStatistics]
//   - [IDTGraphicsService.Cleanup]
//   - [IDTGraphicsService.CurrentFramesPerSecond]
//   - [IDTGraphicsService.DriverNames]
//   - [IDTGraphicsService.QueryCards]
//   - [IDTGraphicsService.QueryGlobalStatistics]
//   - [IDTGraphicsService.QueryPidStatistics]
//   - [IDTGraphicsService.SetSamplingRate]
//   - [IDTGraphicsService.SetValueForSwitchName]
//   - [IDTGraphicsService.StartSamplingAtTimeInterval]
//   - [IDTGraphicsService.StartSamplingAtTimeIntervalProcessIdentifier]
//   - [IDTGraphicsService.StopSampling]
//   - [IDTGraphicsService.ValueForSwitch]
//   - [IDTGraphicsService.InitWithChannel]
//   - [IDTGraphicsService.DebugDescription]
//   - [IDTGraphicsService.Description]
//   - [IDTGraphicsService.Hash]
//   - [IDTGraphicsService.Superclass]
type IDTGraphicsService interface {
	IDTXService

	// Topic: Methods

	_collectData()
	_collectSampleForService() objectivec.IObject
	_releaseIOServices()
	_setupIOServices()
	AvailableStatistics() objectivec.IObject
	Cleanup()
	CurrentFramesPerSecond(second float64) objectivec.IObject
	DriverNames() objectivec.IObject
	QueryCards()
	QueryGlobalStatistics() objectivec.IObject
	QueryPidStatistics() objectivec.IObject
	SetSamplingRate(rate objectivec.IObject)
	SetValueForSwitchName(value objectivec.IObject, name objectivec.IObject)
	StartSamplingAtTimeInterval(interval objectivec.IObject)
	StartSamplingAtTimeIntervalProcessIdentifier(interval objectivec.IObject, identifier objectivec.IObject)
	StopSampling()
	ValueForSwitch(switch_ objectivec.IObject) objectivec.IObject
	InitWithChannel(channel objectivec.IObject) DTGraphicsService
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (d DTGraphicsService) Init() DTGraphicsService {
	rv := objc.SendIfResponds[DTGraphicsService](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTGraphicsService) Autorelease() DTGraphicsService {
	rv := objc.SendIfResponds[DTGraphicsService](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTGraphicsService creates a new DTGraphicsService instance.
func NewDTGraphicsService() DTGraphicsService {
	class := getDTGraphicsServiceClass()
	rv := objc.SendIfResponds[DTGraphicsService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTGraphicsServiceWithChannel(channel objectivec.IObject) DTGraphicsService {
	instance := getDTGraphicsServiceClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithChannel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTGraphicsService{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithChannel:"), channel)
	return DTGraphicsServiceFromID(rv)
}

func (d DTGraphicsService) _collectData() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_collectData"))
}

// CollectData is an exported wrapper for the private method _collectData.
func (d DTGraphicsService) CollectData() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_collectData")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_collectData"}
		return err
	}
	d._collectData()
	return nil
}

// CanCollectData reports whether the receiver responds to the private selector _collectData.
func (d DTGraphicsService) CanCollectData() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_collectData"))
}
func (d DTGraphicsService) _collectSampleForService() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("_collectSampleForService"))
	return objectivec.Object{ID: rv}
}

// CollectSampleForService is an exported wrapper for the private method _collectSampleForService.
func (d DTGraphicsService) CollectSampleForService() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_collectSampleForService")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_collectSampleForService"}
		return nil, err
	}
	return d._collectSampleForService(), nil
}

// CanCollectSampleForService reports whether the receiver responds to the private selector _collectSampleForService.
func (d DTGraphicsService) CanCollectSampleForService() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_collectSampleForService"))
}
func (d DTGraphicsService) _releaseIOServices() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_releaseIOServices"))
}

// ReleaseIOServices is an exported wrapper for the private method _releaseIOServices.
func (d DTGraphicsService) ReleaseIOServices() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_releaseIOServices")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releaseIOServices"}
		return err
	}
	d._releaseIOServices()
	return nil
}

// CanReleaseIOServices reports whether the receiver responds to the private selector _releaseIOServices.
func (d DTGraphicsService) CanReleaseIOServices() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_releaseIOServices"))
}
func (d DTGraphicsService) _setupIOServices() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_setupIOServices"))
}

// SetupIOServices is an exported wrapper for the private method _setupIOServices.
func (d DTGraphicsService) SetupIOServices() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_setupIOServices")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setupIOServices"}
		return err
	}
	d._setupIOServices()
	return nil
}

// CanSetupIOServices reports whether the receiver responds to the private selector _setupIOServices.
func (d DTGraphicsService) CanSetupIOServices() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_setupIOServices"))
}
func (d DTGraphicsService) AvailableStatistics() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("availableStatistics"))
	return objectivec.Object{ID: rv}
}
func (d DTGraphicsService) Cleanup() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("cleanup"))
}
func (d DTGraphicsService) CurrentFramesPerSecond(second float64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("currentFramesPerSecond:"), second)
	return objectivec.Object{ID: rv}
}
func (d DTGraphicsService) DriverNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("driverNames"))
	return objectivec.Object{ID: rv}
}
func (d DTGraphicsService) QueryCards() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("queryCards"))
}
func (d DTGraphicsService) QueryGlobalStatistics() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("queryGlobalStatistics"))
	return objectivec.Object{ID: rv}
}
func (d DTGraphicsService) QueryPidStatistics() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("queryPidStatistics"))
	return objectivec.Object{ID: rv}
}
func (d DTGraphicsService) SetSamplingRate(rate objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSamplingRate:"), rate)
}
func (d DTGraphicsService) SetValueForSwitchName(value objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setValue:forSwitchName:"), value, name)
}
func (d DTGraphicsService) StartSamplingAtTimeInterval(interval objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startSamplingAtTimeInterval:"), interval)
}
func (d DTGraphicsService) StartSamplingAtTimeIntervalProcessIdentifier(interval objectivec.IObject, identifier objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startSamplingAtTimeInterval:processIdentifier:"), interval, identifier)
}
func (d DTGraphicsService) StopSampling() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopSampling"))
}
func (d DTGraphicsService) ValueForSwitch(switch_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("valueForSwitch:"), switch_)
	return objectivec.Object{ID: rv}
}
func (d DTGraphicsService) InitWithChannel(channel objectivec.IObject) DTGraphicsService {
	rv := objc.SendIfResponds[DTGraphicsService](d.ID, objc.Sel("initWithChannel:"), channel)
	return rv
}

func (_DTGraphicsServiceClass DTGraphicsServiceClass) RegisterCapabilities(capabilities objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_DTGraphicsServiceClass.class), objc.Sel("registerCapabilities:"), capabilities)
}

func (d DTGraphicsService) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGraphicsService) Description() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTGraphicsService) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("hash"))
	return rv
}
func (d DTGraphicsService) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](d.ID, objc.Sel("superclass"))
	return rv
}
