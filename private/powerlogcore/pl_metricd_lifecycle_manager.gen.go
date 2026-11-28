// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLMetricdLifecycleManager] class.
var (
	_PLMetricdLifecycleManagerClass     PLMetricdLifecycleManagerClass
	_PLMetricdLifecycleManagerClassOnce sync.Once
)

func getPLMetricdLifecycleManagerClass() PLMetricdLifecycleManagerClass {
	_PLMetricdLifecycleManagerClassOnce.Do(func() {
		_PLMetricdLifecycleManagerClass = PLMetricdLifecycleManagerClass{class: objc.GetClass("PLMetricdLifecycleManager")}
	})
	return _PLMetricdLifecycleManagerClass
}

// GetPLMetricdLifecycleManagerClass returns the class object for PLMetricdLifecycleManager.
func GetPLMetricdLifecycleManagerClass() PLMetricdLifecycleManagerClass {
	return getPLMetricdLifecycleManagerClass()
}

type PLMetricdLifecycleManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLMetricdLifecycleManagerClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLMetricdLifecycleManagerClass) Alloc() PLMetricdLifecycleManager {
	rv := objc.SendIfResponds[PLMetricdLifecycleManager](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLMetricdLifecycleManager.IsActive]
//   - [PLMetricdLifecycleManager.SetIsActive]
//   - [PLMetricdLifecycleManager.SignalActive]
//   - [PLMetricdLifecycleManager.SignalInactive]
//   - [PLMetricdLifecycleManager.StopMetricd]
type PLMetricdLifecycleManager struct {
	objectivec.Object
}

// PLMetricdLifecycleManagerFromID constructs a [PLMetricdLifecycleManager] from an objc.ID.
func PLMetricdLifecycleManagerFromID(id objc.ID) PLMetricdLifecycleManager {
	return PLMetricdLifecycleManager{objectivec.Object{ID: id}}
}

// Ensure PLMetricdLifecycleManager implements IPLMetricdLifecycleManager.
var _ IPLMetricdLifecycleManager = PLMetricdLifecycleManager{}

// An interface definition for the [PLMetricdLifecycleManager] class.
//
// # Methods
//
//   - [IPLMetricdLifecycleManager.IsActive]
//   - [IPLMetricdLifecycleManager.SetIsActive]
//   - [IPLMetricdLifecycleManager.SignalActive]
//   - [IPLMetricdLifecycleManager.SignalInactive]
//   - [IPLMetricdLifecycleManager.StopMetricd]
type IPLMetricdLifecycleManager interface {
	objectivec.IObject

	// Topic: Methods

	IsActive() bool
	SetIsActive(value bool)
	SignalActive()
	SignalInactive()
	StopMetricd()
}

// Init initializes the instance.
func (p PLMetricdLifecycleManager) Init() PLMetricdLifecycleManager {
	rv := objc.SendIfResponds[PLMetricdLifecycleManager](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLMetricdLifecycleManager) Autorelease() PLMetricdLifecycleManager {
	rv := objc.SendIfResponds[PLMetricdLifecycleManager](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLMetricdLifecycleManager creates a new PLMetricdLifecycleManager instance.
func NewPLMetricdLifecycleManager() PLMetricdLifecycleManager {
	class := getPLMetricdLifecycleManagerClass()
	rv := objc.SendIfResponds[PLMetricdLifecycleManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLMetricdLifecycleManager) SignalActive() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("signalActive"))
}
func (p PLMetricdLifecycleManager) SignalInactive() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("signalInactive"))
}
func (p PLMetricdLifecycleManager) StopMetricd() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopMetricd"))
}

func (_PLMetricdLifecycleManagerClass PLMetricdLifecycleManagerClass) SharedManager() PLMetricdLifecycleManager {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLMetricdLifecycleManagerClass.class), objc.Sel("sharedManager"))
	return PLMetricdLifecycleManagerFromID(rv)
}

func (p PLMetricdLifecycleManager) IsActive() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isActive"))
	return rv
}
func (p PLMetricdLifecycleManager) SetIsActive(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setIsActive:"), value)
}
