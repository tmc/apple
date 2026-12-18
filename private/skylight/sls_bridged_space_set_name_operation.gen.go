// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceSetNameOperation] class.
var (
	_SLSBridgedSpaceSetNameOperationClass     SLSBridgedSpaceSetNameOperationClass
	_SLSBridgedSpaceSetNameOperationClassOnce sync.Once
)

func getSLSBridgedSpaceSetNameOperationClass() SLSBridgedSpaceSetNameOperationClass {
	_SLSBridgedSpaceSetNameOperationClassOnce.Do(func() {
		_SLSBridgedSpaceSetNameOperationClass = SLSBridgedSpaceSetNameOperationClass{class: objc.GetClass("SLSBridgedSpaceSetNameOperation")}
	})
	return _SLSBridgedSpaceSetNameOperationClass
}

// GetSLSBridgedSpaceSetNameOperationClass returns the class object for SLSBridgedSpaceSetNameOperation.
func GetSLSBridgedSpaceSetNameOperationClass() SLSBridgedSpaceSetNameOperationClass {
	return getSLSBridgedSpaceSetNameOperationClass()
}

type SLSBridgedSpaceSetNameOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceSetNameOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceSetNameOperationClass) Alloc() SLSBridgedSpaceSetNameOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetNameOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceSetNameOperation.Name]
//   - [SLSBridgedSpaceSetNameOperation.SpaceID]
//   - [SLSBridgedSpaceSetNameOperation.InitWithSpaceIDName]
type SLSBridgedSpaceSetNameOperation struct {
	SLSAsynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceSetNameOperationFromID constructs a [SLSBridgedSpaceSetNameOperation] from an objc.ID.
func SLSBridgedSpaceSetNameOperationFromID(id objc.ID) SLSBridgedSpaceSetNameOperation {
	return SLSBridgedSpaceSetNameOperation{SLSAsynchronousBridgedWindowManagementOperation: SLSAsynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceSetNameOperation implements ISLSBridgedSpaceSetNameOperation.
var _ ISLSBridgedSpaceSetNameOperation = SLSBridgedSpaceSetNameOperation{}

// An interface definition for the [SLSBridgedSpaceSetNameOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceSetNameOperation.Name]
//   - [ISLSBridgedSpaceSetNameOperation.SpaceID]
//   - [ISLSBridgedSpaceSetNameOperation.InitWithSpaceIDName]
type ISLSBridgedSpaceSetNameOperation interface {
	ISLSAsynchronousBridgedWindowManagementOperation

	// Topic: Methods

	Name() string
	SpaceID() uint64
	InitWithSpaceIDName(id uint64, name objectivec.IObject) SLSBridgedSpaceSetNameOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceSetNameOperation) Init() SLSBridgedSpaceSetNameOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetNameOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceSetNameOperation) Autorelease() SLSBridgedSpaceSetNameOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetNameOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceSetNameOperation creates a new SLSBridgedSpaceSetNameOperation instance.
func NewSLSBridgedSpaceSetNameOperation() SLSBridgedSpaceSetNameOperation {
	class := getSLSBridgedSpaceSetNameOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceSetNameOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceSetNameOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceSetNameOperation {
	instance := getSLSBridgedSpaceSetNameOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceSetNameOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceSetNameOperationFromID(rv)
}

func NewSLSBridgedSpaceSetNameOperationWithSpaceIDName(id uint64, name objectivec.IObject) SLSBridgedSpaceSetNameOperation {
	instance := getSLSBridgedSpaceSetNameOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:name:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceSetNameOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:name:"), id, name)
	return SLSBridgedSpaceSetNameOperationFromID(rv)
}

func (s SLSBridgedSpaceSetNameOperation) InitWithSpaceIDName(id uint64, name objectivec.IObject) SLSBridgedSpaceSetNameOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetNameOperation](s.ID, objc.Sel("initWithSpaceID:name:"), id, name)
	return rv
}

func (s SLSBridgedSpaceSetNameOperation) Name() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}
func (s SLSBridgedSpaceSetNameOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
