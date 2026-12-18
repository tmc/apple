// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CPXEventDeferringManager] class.
var (
	_CPXEventDeferringManagerClass     CPXEventDeferringManagerClass
	_CPXEventDeferringManagerClassOnce sync.Once
)

func getCPXEventDeferringManagerClass() CPXEventDeferringManagerClass {
	_CPXEventDeferringManagerClassOnce.Do(func() {
		_CPXEventDeferringManagerClass = CPXEventDeferringManagerClass{class: objc.GetClass("CPXEventDeferringManager")}
	})
	return _CPXEventDeferringManagerClass
}

// GetCPXEventDeferringManagerClass returns the class object for CPXEventDeferringManager.
func GetCPXEventDeferringManagerClass() CPXEventDeferringManagerClass {
	return getCPXEventDeferringManagerClass()
}

type CPXEventDeferringManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CPXEventDeferringManagerClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CPXEventDeferringManagerClass) Alloc() CPXEventDeferringManager {
	rv := objc.SendIfResponds[CPXEventDeferringManager](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CPXEventDeferringManager.EnforcedPolicy]
//   - [CPXEventDeferringManager.UpdatePolicyReason]
//   - [CPXEventDeferringManager.InitWithDeliveryManagerProcessManagerConnectionManager]
type CPXEventDeferringManager struct {
	objectivec.Object
}

// CPXEventDeferringManagerFromID constructs a [CPXEventDeferringManager] from an objc.ID.
func CPXEventDeferringManagerFromID(id objc.ID) CPXEventDeferringManager {
	return CPXEventDeferringManager{objectivec.Object{ID: id}}
}

// Ensure CPXEventDeferringManager implements ICPXEventDeferringManager.
var _ ICPXEventDeferringManager = CPXEventDeferringManager{}

// An interface definition for the [CPXEventDeferringManager] class.
//
// # Methods
//
//   - [ICPXEventDeferringManager.EnforcedPolicy]
//   - [ICPXEventDeferringManager.UpdatePolicyReason]
//   - [ICPXEventDeferringManager.InitWithDeliveryManagerProcessManagerConnectionManager]
type ICPXEventDeferringManager interface {
	objectivec.IObject

	// Topic: Methods

	EnforcedPolicy() ICPXEventDeferringPolicy
	UpdatePolicyReason(policy objectivec.IObject, reason objectivec.IObject)
	InitWithDeliveryManagerProcessManagerConnectionManager(manager objectivec.IObject, manager2 objectivec.IObject, manager3 objectivec.IObject) CPXEventDeferringManager
}

// Init initializes the instance.
func (c CPXEventDeferringManager) Init() CPXEventDeferringManager {
	rv := objc.SendIfResponds[CPXEventDeferringManager](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CPXEventDeferringManager) Autorelease() CPXEventDeferringManager {
	rv := objc.SendIfResponds[CPXEventDeferringManager](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCPXEventDeferringManager creates a new CPXEventDeferringManager instance.
func NewCPXEventDeferringManager() CPXEventDeferringManager {
	class := getCPXEventDeferringManagerClass()
	rv := objc.SendIfResponds[CPXEventDeferringManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCPXEventDeferringManagerWithDeliveryManagerProcessManagerConnectionManager(manager objectivec.IObject, manager2 objectivec.IObject, manager3 objectivec.IObject) CPXEventDeferringManager {
	instance := getCPXEventDeferringManagerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeliveryManager:processManager:connectionManager:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CPXEventDeferringManager{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeliveryManager:processManager:connectionManager:"), manager, manager2, manager3)
	return CPXEventDeferringManagerFromID(rv)
}

func (c CPXEventDeferringManager) UpdatePolicyReason(policy objectivec.IObject, reason objectivec.IObject) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("updatePolicy:reason:"), policy, reason)
}
func (c CPXEventDeferringManager) InitWithDeliveryManagerProcessManagerConnectionManager(manager objectivec.IObject, manager2 objectivec.IObject, manager3 objectivec.IObject) CPXEventDeferringManager {
	rv := objc.SendIfResponds[CPXEventDeferringManager](c.ID, objc.Sel("initWithDeliveryManager:processManager:connectionManager:"), manager, manager2, manager3)
	return rv
}

func (_CPXEventDeferringManagerClass CPXEventDeferringManagerClass) _symbolicLinkTokenForProcess(process *CPSProcessRec) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CPXEventDeferringManagerClass.class), objc.Sel("_symbolicLinkTokenForProcess:"), unsafe.Pointer(process))
	return objectivec.Object{ID: rv}
}

// SymbolicLinkTokenForProcess is an exported wrapper for the private method _symbolicLinkTokenForProcess.
func (_CPXEventDeferringManagerClass CPXEventDeferringManagerClass) SymbolicLinkTokenForProcess(process *CPSProcessRec) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_CPXEventDeferringManagerClass.class), objc.Sel("_symbolicLinkTokenForProcess:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_symbolicLinkTokenForProcess:"}
		return nil, err
	}
	return _CPXEventDeferringManagerClass._symbolicLinkTokenForProcess(process), nil
}

// CanSymbolicLinkTokenForProcess reports whether the receiver responds to the private selector _symbolicLinkTokenForProcess:.
func (_CPXEventDeferringManagerClass CPXEventDeferringManagerClass) CanSymbolicLinkTokenForProcess() bool {
	return objc.RespondsToSelector(objc.ID(_CPXEventDeferringManagerClass.class), objc.Sel("_symbolicLinkTokenForProcess:"))
}

func (c CPXEventDeferringManager) EnforcedPolicy() ICPXEventDeferringPolicy {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("enforcedPolicy"))
	return CPXEventDeferringPolicyFromID(objc.ID(rv))
}
