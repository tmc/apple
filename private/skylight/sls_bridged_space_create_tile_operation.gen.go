// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceCreateTileOperation] class.
var (
	_SLSBridgedSpaceCreateTileOperationClass     SLSBridgedSpaceCreateTileOperationClass
	_SLSBridgedSpaceCreateTileOperationClassOnce sync.Once
)

func getSLSBridgedSpaceCreateTileOperationClass() SLSBridgedSpaceCreateTileOperationClass {
	_SLSBridgedSpaceCreateTileOperationClassOnce.Do(func() {
		_SLSBridgedSpaceCreateTileOperationClass = SLSBridgedSpaceCreateTileOperationClass{class: objc.GetClass("SLSBridgedSpaceCreateTileOperation")}
	})
	return _SLSBridgedSpaceCreateTileOperationClass
}

// GetSLSBridgedSpaceCreateTileOperationClass returns the class object for SLSBridgedSpaceCreateTileOperation.
func GetSLSBridgedSpaceCreateTileOperationClass() SLSBridgedSpaceCreateTileOperationClass {
	return getSLSBridgedSpaceCreateTileOperationClass()
}

type SLSBridgedSpaceCreateTileOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceCreateTileOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceCreateTileOperationClass) Alloc() SLSBridgedSpaceCreateTileOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCreateTileOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceCreateTileOperation.MakeResultWithSpaceID]
//   - [SLSBridgedSpaceCreateTileOperation.SpaceID]
//   - [SLSBridgedSpaceCreateTileOperation.Values]
//   - [SLSBridgedSpaceCreateTileOperation.InitWithSpaceIDValues]
type SLSBridgedSpaceCreateTileOperation struct {
	SLSSynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceCreateTileOperationFromID constructs a [SLSBridgedSpaceCreateTileOperation] from an objc.ID.
func SLSBridgedSpaceCreateTileOperationFromID(id objc.ID) SLSBridgedSpaceCreateTileOperation {
	return SLSBridgedSpaceCreateTileOperation{SLSSynchronousBridgedWindowManagementOperation: SLSSynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceCreateTileOperation implements ISLSBridgedSpaceCreateTileOperation.
var _ ISLSBridgedSpaceCreateTileOperation = SLSBridgedSpaceCreateTileOperation{}

// An interface definition for the [SLSBridgedSpaceCreateTileOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceCreateTileOperation.MakeResultWithSpaceID]
//   - [ISLSBridgedSpaceCreateTileOperation.SpaceID]
//   - [ISLSBridgedSpaceCreateTileOperation.Values]
//   - [ISLSBridgedSpaceCreateTileOperation.InitWithSpaceIDValues]
type ISLSBridgedSpaceCreateTileOperation interface {
	ISLSSynchronousBridgedWindowManagementOperation

	// Topic: Methods

	MakeResultWithSpaceID(id uint64) objectivec.IObject
	SpaceID() uint64
	Values() foundation.INSDictionary
	InitWithSpaceIDValues(id uint64, values objectivec.IObject) SLSBridgedSpaceCreateTileOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceCreateTileOperation) Init() SLSBridgedSpaceCreateTileOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCreateTileOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceCreateTileOperation) Autorelease() SLSBridgedSpaceCreateTileOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCreateTileOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceCreateTileOperation creates a new SLSBridgedSpaceCreateTileOperation instance.
func NewSLSBridgedSpaceCreateTileOperation() SLSBridgedSpaceCreateTileOperation {
	class := getSLSBridgedSpaceCreateTileOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceCreateTileOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceCreateTileOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceCreateTileOperation {
	instance := getSLSBridgedSpaceCreateTileOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceCreateTileOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceCreateTileOperationFromID(rv)
}

func NewSLSBridgedSpaceCreateTileOperationWithSpaceIDValues(id uint64, values objectivec.IObject) SLSBridgedSpaceCreateTileOperation {
	instance := getSLSBridgedSpaceCreateTileOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:values:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceCreateTileOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:values:"), id, values)
	return SLSBridgedSpaceCreateTileOperationFromID(rv)
}

func (s SLSBridgedSpaceCreateTileOperation) MakeResultWithSpaceID(id uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("makeResultWithSpaceID:"), id)
	return objectivec.Object{ID: rv}
}
func (s SLSBridgedSpaceCreateTileOperation) InitWithSpaceIDValues(id uint64, values objectivec.IObject) SLSBridgedSpaceCreateTileOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCreateTileOperation](s.ID, objc.Sel("initWithSpaceID:values:"), id, values)
	return rv
}

func (s SLSBridgedSpaceCreateTileOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
func (s SLSBridgedSpaceCreateTileOperation) Values() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("values"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}
