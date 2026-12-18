// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssertionManager] class.
var (
	_DTAssertionManagerClass     DTAssertionManagerClass
	_DTAssertionManagerClassOnce sync.Once
)

func getDTAssertionManagerClass() DTAssertionManagerClass {
	_DTAssertionManagerClassOnce.Do(func() {
		_DTAssertionManagerClass = DTAssertionManagerClass{class: objc.GetClass("DTAssertionManager")}
	})
	return _DTAssertionManagerClass
}

// GetDTAssertionManagerClass returns the class object for DTAssertionManager.
func GetDTAssertionManagerClass() DTAssertionManagerClass {
	return getDTAssertionManagerClass()
}

type DTAssertionManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssertionManagerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssertionManagerClass) Alloc() DTAssertionManager {
	rv := objc.SendIfResponds[DTAssertionManager](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssertionManager.RemoveAssertionsForPidOnBehalfOfClient]
//   - [DTAssertionManager.RemoveClaimsHeldByClient]
//   - [DTAssertionManager.TakeAssertionsForPidOnBehalfOfClientWithOptions]
//   - [DTAssertionManager.InitWithAssertionFactoriesAndDisableKeys]
type DTAssertionManager struct {
	objectivec.Object
}

// DTAssertionManagerFromID constructs a [DTAssertionManager] from an objc.ID.
func DTAssertionManagerFromID(id objc.ID) DTAssertionManager {
	return DTAssertionManager{objectivec.Object{ID: id}}
}

// Ensure DTAssertionManager implements IDTAssertionManager.
var _ IDTAssertionManager = DTAssertionManager{}

// An interface definition for the [DTAssertionManager] class.
//
// # Methods
//
//   - [IDTAssertionManager.RemoveAssertionsForPidOnBehalfOfClient]
//   - [IDTAssertionManager.RemoveClaimsHeldByClient]
//   - [IDTAssertionManager.TakeAssertionsForPidOnBehalfOfClientWithOptions]
//   - [IDTAssertionManager.InitWithAssertionFactoriesAndDisableKeys]
type IDTAssertionManager interface {
	objectivec.IObject

	// Topic: Methods

	RemoveAssertionsForPidOnBehalfOfClient(pid int32, client objectivec.IObject)
	RemoveClaimsHeldByClient(client objectivec.IObject)
	TakeAssertionsForPidOnBehalfOfClientWithOptions(pid int32, client objectivec.IObject, options objectivec.IObject)
	InitWithAssertionFactoriesAndDisableKeys(factories objectivec.IObject, keys objectivec.IObject) DTAssertionManager
}

// Init initializes the instance.
func (d DTAssertionManager) Init() DTAssertionManager {
	rv := objc.SendIfResponds[DTAssertionManager](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssertionManager) Autorelease() DTAssertionManager {
	rv := objc.SendIfResponds[DTAssertionManager](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssertionManager creates a new DTAssertionManager instance.
func NewDTAssertionManager() DTAssertionManager {
	class := getDTAssertionManagerClass()
	rv := objc.SendIfResponds[DTAssertionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTAssertionManagerWithAssertionFactoriesAndDisableKeys(factories objectivec.IObject, keys objectivec.IObject) DTAssertionManager {
	instance := getDTAssertionManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithAssertionFactories:andDisableKeys:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssertionManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithAssertionFactories:andDisableKeys:"), factories, keys)
	return DTAssertionManagerFromID(rv)
}

func (d DTAssertionManager) RemoveAssertionsForPidOnBehalfOfClient(pid int32, client objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeAssertionsForPid:onBehalfOfClient:"), pid, client)
}
func (d DTAssertionManager) RemoveClaimsHeldByClient(client objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("removeClaimsHeldByClient:"), client)
}
func (d DTAssertionManager) TakeAssertionsForPidOnBehalfOfClientWithOptions(pid int32, client objectivec.IObject, options objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("takeAssertionsForPid:onBehalfOfClient:withOptions:"), pid, client, options)
}
func (d DTAssertionManager) InitWithAssertionFactoriesAndDisableKeys(factories objectivec.IObject, keys objectivec.IObject) DTAssertionManager {
	rv := objc.SendIfResponds[DTAssertionManager](d.ID, objc.Sel("initWithAssertionFactories:andDisableKeys:"), factories, keys)
	return rv
}

func (_DTAssertionManagerClass DTAssertionManagerClass) DefaultAssertionFactoriesAndDisableKeys(factories *objc.ID, keys *objc.ID) {
	objc.SendIfResponds[struct{}](objc.ID(_DTAssertionManagerClass.class), objc.Sel("defaultAssertionFactories:andDisableKeys:"), unsafe.Pointer(factories), unsafe.Pointer(keys))
}
func (_DTAssertionManagerClass DTAssertionManagerClass) SharedInstance() DTAssertionManager {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_DTAssertionManagerClass.class), objc.Sel("sharedInstance"))
	return DTAssertionManagerFromID(rv)
}
