// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [PLCoreService] class.
var (
	_PLCoreServiceClass     PLCoreServiceClass
	_PLCoreServiceClassOnce sync.Once
)

func getPLCoreServiceClass() PLCoreServiceClass {
	_PLCoreServiceClassOnce.Do(func() {
		_PLCoreServiceClass = PLCoreServiceClass{class: objc.GetClass("PLCoreService")}
	})
	return _PLCoreServiceClass
}

// GetPLCoreServiceClass returns the class object for PLCoreService.
func GetPLCoreServiceClass() PLCoreServiceClass {
	return getPLCoreServiceClass()
}

type PLCoreServiceClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLCoreServiceClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLCoreServiceClass) Alloc() PLCoreService {
	rv := objc.SendIfResponds[PLCoreService](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLCoreService.StartPreUnlockServices]
//   - [PLCoreService.StopServices]
//   - [PLCoreService.StartServices]
//   - [PLCoreService.Services]
//   - [PLCoreService.SetServices]
type PLCoreService struct {
	PLCoreOperator
}

// PLCoreServiceFromID constructs a [PLCoreService] from an objc.ID.
func PLCoreServiceFromID(id objc.ID) PLCoreService {
	return PLCoreService{PLCoreOperator: PLCoreOperatorFromID(id)}
}

// Ensure PLCoreService implements IPLCoreService.
var _ IPLCoreService = PLCoreService{}

// An interface definition for the [PLCoreService] class.
//
// # Methods
//
//   - [IPLCoreService.StartPreUnlockServices]
//   - [IPLCoreService.StopServices]
//   - [IPLCoreService.StartServices]
//   - [IPLCoreService.Services]
//   - [IPLCoreService.SetServices]
type IPLCoreService interface {
	IPLCoreOperator

	// Topic: Methods

	StartPreUnlockServices()
	StopServices()
	StartServices()
	Services() foundation.INSDictionary
	SetServices(value foundation.INSDictionary)
}

// Init initializes the instance.
func (p PLCoreService) Init() PLCoreService {
	rv := objc.SendIfResponds[PLCoreService](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLCoreService) Autorelease() PLCoreService {
	rv := objc.SendIfResponds[PLCoreService](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLCoreService creates a new PLCoreService instance.
func NewPLCoreService() PLCoreService {
	class := getPLCoreServiceClass()
	rv := objc.SendIfResponds[PLCoreService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLCoreService) StartPreUnlockServices() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startPreUnlockServices"))
}
func (p PLCoreService) StopServices() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("stopServices"))
}
func (p PLCoreService) StartServices() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("startServices"))
}

func (p PLCoreService) Services() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("services"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
func (p PLCoreService) SetServices(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setServices:"), value)
}
