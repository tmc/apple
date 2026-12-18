// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceRemoveOwnerOperation] class.
var (
	_SLSBridgedSpaceRemoveOwnerOperationClass     SLSBridgedSpaceRemoveOwnerOperationClass
	_SLSBridgedSpaceRemoveOwnerOperationClassOnce sync.Once
)

func getSLSBridgedSpaceRemoveOwnerOperationClass() SLSBridgedSpaceRemoveOwnerOperationClass {
	_SLSBridgedSpaceRemoveOwnerOperationClassOnce.Do(func() {
		_SLSBridgedSpaceRemoveOwnerOperationClass = SLSBridgedSpaceRemoveOwnerOperationClass{class: objc.GetClass("SLSBridgedSpaceRemoveOwnerOperation")}
	})
	return _SLSBridgedSpaceRemoveOwnerOperationClass
}

// GetSLSBridgedSpaceRemoveOwnerOperationClass returns the class object for SLSBridgedSpaceRemoveOwnerOperation.
func GetSLSBridgedSpaceRemoveOwnerOperationClass() SLSBridgedSpaceRemoveOwnerOperationClass {
	return getSLSBridgedSpaceRemoveOwnerOperationClass()
}

type SLSBridgedSpaceRemoveOwnerOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceRemoveOwnerOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceRemoveOwnerOperationClass) Alloc() SLSBridgedSpaceRemoveOwnerOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceRemoveOwnerOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceRemoveOwnerOperation.Owner]
//   - [SLSBridgedSpaceRemoveOwnerOperation.SpaceID]
//   - [SLSBridgedSpaceRemoveOwnerOperation.InitWithSpaceIDOwner]
type SLSBridgedSpaceRemoveOwnerOperation struct {
	SLSAsynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceRemoveOwnerOperationFromID constructs a [SLSBridgedSpaceRemoveOwnerOperation] from an objc.ID.
func SLSBridgedSpaceRemoveOwnerOperationFromID(id objc.ID) SLSBridgedSpaceRemoveOwnerOperation {
	return SLSBridgedSpaceRemoveOwnerOperation{SLSAsynchronousBridgedWindowManagementOperation: SLSAsynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceRemoveOwnerOperation implements ISLSBridgedSpaceRemoveOwnerOperation.
var _ ISLSBridgedSpaceRemoveOwnerOperation = SLSBridgedSpaceRemoveOwnerOperation{}

// An interface definition for the [SLSBridgedSpaceRemoveOwnerOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceRemoveOwnerOperation.Owner]
//   - [ISLSBridgedSpaceRemoveOwnerOperation.SpaceID]
//   - [ISLSBridgedSpaceRemoveOwnerOperation.InitWithSpaceIDOwner]
type ISLSBridgedSpaceRemoveOwnerOperation interface {
	ISLSAsynchronousBridgedWindowManagementOperation

	// Topic: Methods

	Owner() int32
	SpaceID() uint64
	InitWithSpaceIDOwner(id uint64, owner int32) SLSBridgedSpaceRemoveOwnerOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceRemoveOwnerOperation) Init() SLSBridgedSpaceRemoveOwnerOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceRemoveOwnerOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceRemoveOwnerOperation) Autorelease() SLSBridgedSpaceRemoveOwnerOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceRemoveOwnerOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceRemoveOwnerOperation creates a new SLSBridgedSpaceRemoveOwnerOperation instance.
func NewSLSBridgedSpaceRemoveOwnerOperation() SLSBridgedSpaceRemoveOwnerOperation {
	class := getSLSBridgedSpaceRemoveOwnerOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceRemoveOwnerOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceRemoveOwnerOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceRemoveOwnerOperation {
	instance := getSLSBridgedSpaceRemoveOwnerOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceRemoveOwnerOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceRemoveOwnerOperationFromID(rv)
}

func NewSLSBridgedSpaceRemoveOwnerOperationWithSpaceIDOwner(id uint64, owner int32) SLSBridgedSpaceRemoveOwnerOperation {
	instance := getSLSBridgedSpaceRemoveOwnerOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:owner:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceRemoveOwnerOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:owner:"), id, owner)
	return SLSBridgedSpaceRemoveOwnerOperationFromID(rv)
}

func (s SLSBridgedSpaceRemoveOwnerOperation) InitWithSpaceIDOwner(id uint64, owner int32) SLSBridgedSpaceRemoveOwnerOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceRemoveOwnerOperation](s.ID, objc.Sel("initWithSpaceID:owner:"), id, owner)
	return rv
}

func (s SLSBridgedSpaceRemoveOwnerOperation) Owner() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("owner"))
	return rv
}
func (s SLSBridgedSpaceRemoveOwnerOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
