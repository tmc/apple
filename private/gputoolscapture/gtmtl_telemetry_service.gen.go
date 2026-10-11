// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMTLTelemetryService] class.
var (
	_GTMTLTelemetryServiceClass     GTMTLTelemetryServiceClass
	_GTMTLTelemetryServiceClassOnce sync.Once
)

func getGTMTLTelemetryServiceClass() GTMTLTelemetryServiceClass {
	_GTMTLTelemetryServiceClassOnce.Do(func() {
		_GTMTLTelemetryServiceClass = GTMTLTelemetryServiceClass{class: objc.GetClass("GTMTLTelemetryService")}
	})
	return _GTMTLTelemetryServiceClass
}

// GetGTMTLTelemetryServiceClass returns the class object for GTMTLTelemetryService.
func GetGTMTLTelemetryServiceClass() GTMTLTelemetryServiceClass {
	return getGTMTLTelemetryServiceClass()
}

type GTMTLTelemetryServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMTLTelemetryServiceClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMTLTelemetryServiceClass) Alloc() GTMTLTelemetryService {
	rv := objc.SendIfResponds[GTMTLTelemetryService](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMTLTelemetryService.RegisterObserver]
//   - [GTMTLTelemetryService.DeregisterObserver]
//   - [GTMTLTelemetryService.DeregisterObserversForConnectionPath]
//   - [GTMTLTelemetryService.Query]
//   - [GTMTLTelemetryService.Update]
//   - [GTMTLTelemetryService.NotifyStatistics]
type GTMTLTelemetryService struct {
	objectivec.Object
}

// GTMTLTelemetryServiceFromID constructs a [GTMTLTelemetryService] from an objc.ID.
func GTMTLTelemetryServiceFromID(id objc.ID) GTMTLTelemetryService {
	return GTMTLTelemetryService{objectivec.Object{ID: id}}
}

// Ensure GTMTLTelemetryService implements IGTMTLTelemetryService.
var _ IGTMTLTelemetryService = GTMTLTelemetryService{}

// An interface definition for the [GTMTLTelemetryService] class.
//
// # Methods
//
//   - [IGTMTLTelemetryService.RegisterObserver]
//   - [IGTMTLTelemetryService.DeregisterObserver]
//   - [IGTMTLTelemetryService.DeregisterObserversForConnectionPath]
//   - [IGTMTLTelemetryService.Query]
//   - [IGTMTLTelemetryService.Update]
//   - [IGTMTLTelemetryService.NotifyStatistics]
type IGTMTLTelemetryService interface {
	objectivec.IObject

	// Topic: Methods

	RegisterObserver(observer objectivec.IObject) uint64
	DeregisterObserver(observer uint64)
	DeregisterObserversForConnectionPath(connection objectivec.IObject, path objectivec.IObject)
	Query(query objectivec.IObject) objectivec.IObject
	Update(update objectivec.IObject) objectivec.IObject
	NotifyStatistics(statistics objectivec.IObject)
}

// Init initializes the instance.
func (g GTMTLTelemetryService) Init() GTMTLTelemetryService {
	rv := objc.SendIfResponds[GTMTLTelemetryService](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMTLTelemetryService) Autorelease() GTMTLTelemetryService {
	rv := objc.SendIfResponds[GTMTLTelemetryService](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMTLTelemetryService creates a new GTMTLTelemetryService instance.
func NewGTMTLTelemetryService() GTMTLTelemetryService {
	class := getGTMTLTelemetryServiceClass()
	rv := objc.SendIfResponds[GTMTLTelemetryService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMTLTelemetryService) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTMTLTelemetryService) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTMTLTelemetryService) DeregisterObserversForConnectionPath(connection objectivec.IObject, path objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("deregisterObserversForConnection:path:"), connection, path)
}
func (g GTMTLTelemetryService) Query(query objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("query:"), query)
	return objectivec.Object{ID: rv}
}
func (g GTMTLTelemetryService) Update(update objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("update:"), update)
	return objectivec.Object{ID: rv}
}
func (g GTMTLTelemetryService) NotifyStatistics(statistics objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("notifyStatistics:"), statistics)
}
