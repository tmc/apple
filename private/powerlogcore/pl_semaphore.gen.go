// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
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
//   - [PLSemaphore.InterestedObjects]
//   - [PLSemaphore.SetInterestedObjects]
//   - [PLSemaphore.IsActive]
//   - [PLSemaphore.Key]
//   - [PLSemaphore.SetKey]
//   - [PLSemaphore.PendingDoneObjects]
//   - [PLSemaphore.SetPendingDoneObjects]
//   - [PLSemaphore.PendingObjectsLock]
//   - [PLSemaphore.SetPendingObjectsLock]
//   - [PLSemaphore.SignalDoneByObject]
//   - [PLSemaphore.SignalInterestByObject]
//   - [PLSemaphore.SignalNonInterestByObject]
//   - [PLSemaphore.SignalStartListening]
//   - [PLSemaphore.Timeout]
//   - [PLSemaphore.SetTimeout]
//   - [PLSemaphore.WaitWithBlock]
//   - [PLSemaphore.WaitWithBlockSync]
//   - [PLSemaphore.InitWithKey]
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
//   - [IPLSemaphore.InterestedObjects]
//   - [IPLSemaphore.SetInterestedObjects]
//   - [IPLSemaphore.IsActive]
//   - [IPLSemaphore.Key]
//   - [IPLSemaphore.SetKey]
//   - [IPLSemaphore.PendingDoneObjects]
//   - [IPLSemaphore.SetPendingDoneObjects]
//   - [IPLSemaphore.PendingObjectsLock]
//   - [IPLSemaphore.SetPendingObjectsLock]
//   - [IPLSemaphore.SignalDoneByObject]
//   - [IPLSemaphore.SignalInterestByObject]
//   - [IPLSemaphore.SignalNonInterestByObject]
//   - [IPLSemaphore.SignalStartListening]
//   - [IPLSemaphore.Timeout]
//   - [IPLSemaphore.SetTimeout]
//   - [IPLSemaphore.WaitWithBlock]
//   - [IPLSemaphore.WaitWithBlockSync]
//   - [IPLSemaphore.InitWithKey]
type IPLSemaphore interface {
	objectivec.IObject

	// Topic: Methods

	InterestedObjects() foundation.INSSet
	SetInterestedObjects(value foundation.INSSet)
	IsActive() bool
	Key() string
	SetKey(value string)
	PendingDoneObjects() foundation.INSSet
	SetPendingDoneObjects(value foundation.INSSet)
	PendingObjectsLock() foundation.NSCondition
	SetPendingObjectsLock(value foundation.NSCondition)
	SignalDoneByObject(object objectivec.IObject)
	SignalInterestByObject(object objectivec.IObject)
	SignalNonInterestByObject(object objectivec.IObject)
	SignalStartListening()
	Timeout() float64
	SetTimeout(value float64)
	WaitWithBlock(block VoidHandler)
	WaitWithBlockSync(sync VoidHandler)
	InitWithKey(key objectivec.IObject) PLSemaphore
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
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithKey:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return PLSemaphore{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithKey:"), key)
	return PLSemaphoreFromID(rv)
}

func (p PLSemaphore) SignalDoneByObject(object objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("signalDoneByObject:"), object)
}
func (p PLSemaphore) SignalInterestByObject(object objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("signalInterestByObject:"), object)
}
func (p PLSemaphore) SignalNonInterestByObject(object objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("signalNonInterestByObject:"), object)
}
func (p PLSemaphore) SignalStartListening() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("signalStartListening"))
}
func (p PLSemaphore) WaitWithBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("waitWithBlock:"), _block0)
}
func (p PLSemaphore) WaitWithBlockSync(sync VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(sync)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("waitWithBlockSync:"), _block0)
}
func (p PLSemaphore) InitWithKey(key objectivec.IObject) PLSemaphore {
	rv := objc.SendIfResponds[PLSemaphore](p.ID, objc.Sel("initWithKey:"), key)
	return rv
}

func (_PLSemaphoreClass PLSemaphoreClass) SharedSemaphoreForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLSemaphoreClass.class), objc.Sel("sharedSemaphoreForKey:"), key)
	return objectivec.Object{ID: rv}
}

func (p PLSemaphore) InterestedObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("interestedObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLSemaphore) SetInterestedObjects(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setInterestedObjects:"), value)
}
func (p PLSemaphore) IsActive() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isActive"))
	return rv
}
func (p PLSemaphore) Key() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("key"))
	return foundation.NSStringFromID(rv).String()
}
func (p PLSemaphore) SetKey(value string) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setKey:"), objc.String(value))
}
func (p PLSemaphore) PendingDoneObjects() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("pendingDoneObjects"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (p PLSemaphore) SetPendingDoneObjects(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setPendingDoneObjects:"), value)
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

// WaitWithBlockSyncSync is a synchronous wrapper around [PLSemaphore.WaitWithBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLSemaphore) WaitWithBlockSyncSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.WaitWithBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// WaitWithBlockSyncSyncSync is a synchronous wrapper around [PLSemaphore.WaitWithBlockSync].
// It blocks until the completion handler fires or the context is cancelled.
func (p PLSemaphore) WaitWithBlockSyncSyncSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	p.WaitWithBlockSync(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
