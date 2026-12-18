// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceSetAbsoluteLevelOperation] class.
var (
	_SLSBridgedSpaceSetAbsoluteLevelOperationClass     SLSBridgedSpaceSetAbsoluteLevelOperationClass
	_SLSBridgedSpaceSetAbsoluteLevelOperationClassOnce sync.Once
)

func getSLSBridgedSpaceSetAbsoluteLevelOperationClass() SLSBridgedSpaceSetAbsoluteLevelOperationClass {
	_SLSBridgedSpaceSetAbsoluteLevelOperationClassOnce.Do(func() {
		_SLSBridgedSpaceSetAbsoluteLevelOperationClass = SLSBridgedSpaceSetAbsoluteLevelOperationClass{class: objc.GetClass("SLSBridgedSpaceSetAbsoluteLevelOperation")}
	})
	return _SLSBridgedSpaceSetAbsoluteLevelOperationClass
}

// GetSLSBridgedSpaceSetAbsoluteLevelOperationClass returns the class object for SLSBridgedSpaceSetAbsoluteLevelOperation.
func GetSLSBridgedSpaceSetAbsoluteLevelOperationClass() SLSBridgedSpaceSetAbsoluteLevelOperationClass {
	return getSLSBridgedSpaceSetAbsoluteLevelOperationClass()
}

type SLSBridgedSpaceSetAbsoluteLevelOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceSetAbsoluteLevelOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceSetAbsoluteLevelOperationClass) Alloc() SLSBridgedSpaceSetAbsoluteLevelOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAbsoluteLevelOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceSetAbsoluteLevelOperation.Level]
//   - [SLSBridgedSpaceSetAbsoluteLevelOperation.SpaceID]
//   - [SLSBridgedSpaceSetAbsoluteLevelOperation.InitWithSpaceIDLevel]
type SLSBridgedSpaceSetAbsoluteLevelOperation struct {
	SLSAsynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceSetAbsoluteLevelOperationFromID constructs a [SLSBridgedSpaceSetAbsoluteLevelOperation] from an objc.ID.
func SLSBridgedSpaceSetAbsoluteLevelOperationFromID(id objc.ID) SLSBridgedSpaceSetAbsoluteLevelOperation {
	return SLSBridgedSpaceSetAbsoluteLevelOperation{SLSAsynchronousBridgedWindowManagementOperation: SLSAsynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceSetAbsoluteLevelOperation implements ISLSBridgedSpaceSetAbsoluteLevelOperation.
var _ ISLSBridgedSpaceSetAbsoluteLevelOperation = SLSBridgedSpaceSetAbsoluteLevelOperation{}

// An interface definition for the [SLSBridgedSpaceSetAbsoluteLevelOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceSetAbsoluteLevelOperation.Level]
//   - [ISLSBridgedSpaceSetAbsoluteLevelOperation.SpaceID]
//   - [ISLSBridgedSpaceSetAbsoluteLevelOperation.InitWithSpaceIDLevel]
type ISLSBridgedSpaceSetAbsoluteLevelOperation interface {
	ISLSAsynchronousBridgedWindowManagementOperation

	// Topic: Methods

	Level() int32
	SpaceID() uint64
	InitWithSpaceIDLevel(id uint64, level int32) SLSBridgedSpaceSetAbsoluteLevelOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceSetAbsoluteLevelOperation) Init() SLSBridgedSpaceSetAbsoluteLevelOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAbsoluteLevelOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceSetAbsoluteLevelOperation) Autorelease() SLSBridgedSpaceSetAbsoluteLevelOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAbsoluteLevelOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceSetAbsoluteLevelOperation creates a new SLSBridgedSpaceSetAbsoluteLevelOperation instance.
func NewSLSBridgedSpaceSetAbsoluteLevelOperation() SLSBridgedSpaceSetAbsoluteLevelOperation {
	class := getSLSBridgedSpaceSetAbsoluteLevelOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAbsoluteLevelOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceSetAbsoluteLevelOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceSetAbsoluteLevelOperation {
	instance := getSLSBridgedSpaceSetAbsoluteLevelOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceSetAbsoluteLevelOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceSetAbsoluteLevelOperationFromID(rv)
}

func NewSLSBridgedSpaceSetAbsoluteLevelOperationWithSpaceIDLevel(id uint64, level int32) SLSBridgedSpaceSetAbsoluteLevelOperation {
	instance := getSLSBridgedSpaceSetAbsoluteLevelOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:level:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceSetAbsoluteLevelOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:level:"), id, level)
	return SLSBridgedSpaceSetAbsoluteLevelOperationFromID(rv)
}

func (s SLSBridgedSpaceSetAbsoluteLevelOperation) InitWithSpaceIDLevel(id uint64, level int32) SLSBridgedSpaceSetAbsoluteLevelOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAbsoluteLevelOperation](s.ID, objc.Sel("initWithSpaceID:level:"), id, level)
	return rv
}

func (s SLSBridgedSpaceSetAbsoluteLevelOperation) Level() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("level"))
	return rv
}
func (s SLSBridgedSpaceSetAbsoluteLevelOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
