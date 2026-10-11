// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLSemaphore] class.
var (
	_PLSemaphoreClass     PLSemaphoreClass
	_PLSemaphoreClassOnce sync.Once
)

func getPLSemaphoreClass() PLSemaphoreClass {
	_PLSemaphoreClassOnce.Do(func() {
		_PLSemaphoreClass = PLSemaphoreClass{class: objc.GetClass("PLSemaphore")}
	})
	return _PLSemaphoreClass
}

// GetPLSemaphoreClass returns the class object for PLSemaphore.
func GetPLSemaphoreClass() PLSemaphoreClass {
	return getPLSemaphoreClass()
}

type PLSemaphoreClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLSemaphoreClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLSemaphoreClass) Alloc() PLSemaphore {
	rv := objc.SendIfResponds[PLSemaphore](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLSemaphore.WaitWithBlockSync]
//   - [PLSemaphore.SignalDoneByObject]
//   - [PLSemaphore.WaitWithBlock]
//   - [PLSemaphore.SignalNonInterestByObject]
//   - [PLSemaphore.SignalInterestByObject]
//   - [PLSemaphore.SignalStartListening]
//   - [PLSemaphore.InitWithKey]
//   - [PLSemaphore.PendingObjectsLock]
//   - [PLSemaphore.SetPendingObjectsLock]
//   - [PLSemaphore.Timeout]
//   - [PLSemaphore.SetTimeout]
//   - [PLSemaphore.InterestedObjects]
//   - [PLSemaphore.SetInterestedObjects]
//   - [PLSemaphore.PendingDoneObjects]
//   - [PLSemaphore.SetPendingDoneObjects]
//   - [PLSemaphore.Key]
//   - [PLSemaphore.SetKey]
//   - [PLSemaphore.IsActive]
type PLSemaphore struct {
	objectivec.Object
}

// PLSemaphoreFromID constructs a [PLSemaphore] from an objc.ID.
func PLSemaphoreFromID(id objc.ID) PLSemaphore {
	return PLSemaphore{objectivec.Object{ID: id}}
}

// Ensure PLSemaphore implements IPLSemaphore.
var _ IPLSemaphore = PLSemaphore{}

// An interface definition for the [PLSemaphore] class.
//
// # Methods
//
//   - [IPLSemaphore.WaitWithBlockSync]
//   - [IPLSemaphore.SignalDoneByObject]
//   - [IPLSemaphore.WaitWithBlock]
//   - [IPLSemaphore.SignalNonInterestByObject]
//   - [IPLSemaphore.SignalInterestByObject]
//   - [IPLSemaphore.SignalStartListening]
//   - [IPLSemaphore.InitWithKey]
//   - [IPLSemaphore.PendingObjectsLock]
//   - [IPLSemaphore.SetPendingObjectsLock]
//   - [IPLSemaphore.Timeout]
//   - [IPLSemaphore.SetTimeout]
//   - [IPLSemaphore.InterestedObjects]
//   - [IPLSemaphore.SetInterestedObjects]
//   - [IPLSemaphore.PendingDoneObjects]
//   - [IPLSemaphore.SetPendingDoneObjects]
//   - [IPLSemaphore.Key]
//   - [IPLSemaphore.SetKey]
//   - [IPLSemaphore.IsActive]
type IPLSemaphore interface {
	objectivec.IObject

	// Topic: Methods

	WaitWithBlockSync(sync unsafe.Pointer)
	SignalDoneByObject(object objectivec.IObject)
	WaitWithBlock(block unsafe.Pointer)
	SignalNonInterestByObject(object objectivec.IObject)
	SignalInterestByObject(object objectivec.IObject)
	SignalStartListening()
	InitWithKey(key objectivec.IObject) PLSemaphore
	PendingObjectsLock() foundation.NSCondition
	SetPendingObjectsLock(value foundation.NSCondition)
	Timeout() float64
	SetTimeout(value float64)
	InterestedObjects() foundation.INSSet
	SetInterestedObjects(value foundation.INSSet)
	PendingDoneObjects() foundation.INSSet
	SetPendingDoneObjects(value foundation.INSSet)
	Key() string
	SetKey(value string)
	IsActive() bool
}

// Init initializes the instance.
func (p PLSemaphore) Init() PLSemaphore {
	rv := objc.SendIfResponds[PLSemaphore](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLSemaphore) Autorelease() PLSemaphore {
	rv := objc.SendIfResponds[PLSemaphore](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLSemaphore creates a new PLSemaphore instance.
func NewPLSemaphore() PLSemaphore {
	class := getPLSemaphoreClass()
	rv := objc.SendIfResponds[PLSemaphore](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewPLSemaphoreWithKey(key objectivec.IObject) PLSemaphore {
	instance := getPLSemaphoreClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKey:"), key)
	return PLSemaphoreFromID(rv)
}

func (p PLSemaphore) WaitWithBlockSync(sync unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("waitWithBlockSync:"), sync)
}
func (p PLSemaphore) SignalDoneByObject(object objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signalDoneByObject:"), object)
}
func (p PLSemaphore) WaitWithBlock(block unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("waitWithBlock:"), block)
}
func (p PLSemaphore) SignalNonInterestByObject(object objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signalNonInterestByObject:"), object)
}
func (p PLSemaphore) SignalInterestByObject(object objectivec.IObject) {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signalInterestByObject:"), object)
}
func (p PLSemaphore) SignalStartListening() {
	objc.SendIfResponds[objc.ID](p.ID, objc.Sel("signalStartListening"))
}
func (p PLSemaphore) InitWithKey(key objectivec.IObject) PLSemaphore {
	rv := objc.SendIfResponds[PLSemaphore](p.ID, objc.Sel("initWithKey:"), key)
	return rv
}

func (_PLSemaphoreClass PLSemaphoreClass) SharedSemaphoreForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSemaphoreClass.class), objc.Sel("sharedSemaphoreForKey:"), key)
	return objectivec.Object{ID: rv}
}

func (p PLSemaphore) PendingObjectsLock() foundation.NSCondition {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("pendingObjectsLock"))
	return foundation.NSConditionFromID(objc.ID(rv))
}
func (p PLSemaphore) SetPendingObjectsLock(value foundation.NSCondition) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPendingObjectsLock:"), value)
}
func (p PLSemaphore) Timeout() float64 {
	rv := objc.SendIfResponds[float64](p.ID, objc.Sel("timeout"))
	return rv
}
func (p PLSemaphore) SetTimeout(value float64) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setTimeout:"), value)
}
func (p PLSemaphore) InterestedObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("interestedObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLSemaphore) SetInterestedObjects(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterestedObjects:"), value)
}
func (p PLSemaphore) PendingDoneObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("pendingDoneObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLSemaphore) SetPendingDoneObjects(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPendingDoneObjects:"), value)
}
func (p PLSemaphore) Key() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("key"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSemaphore) SetKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKey:"), objc.String(value))
}
func (p PLSemaphore) IsActive() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isActive"))
	return rv
}
