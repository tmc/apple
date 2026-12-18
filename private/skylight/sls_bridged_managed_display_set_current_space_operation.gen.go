// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedManagedDisplaySetCurrentSpaceOperation] class.
var (
	_SLSBridgedManagedDisplaySetCurrentSpaceOperationClass     SLSBridgedManagedDisplaySetCurrentSpaceOperationClass
	_SLSBridgedManagedDisplaySetCurrentSpaceOperationClassOnce sync.Once
)

func getSLSBridgedManagedDisplaySetCurrentSpaceOperationClass() SLSBridgedManagedDisplaySetCurrentSpaceOperationClass {
	_SLSBridgedManagedDisplaySetCurrentSpaceOperationClassOnce.Do(func() {
		_SLSBridgedManagedDisplaySetCurrentSpaceOperationClass = SLSBridgedManagedDisplaySetCurrentSpaceOperationClass{class: objc.GetClass("SLSBridgedManagedDisplaySetCurrentSpaceOperation")}
	})
	return _SLSBridgedManagedDisplaySetCurrentSpaceOperationClass
}

// GetSLSBridgedManagedDisplaySetCurrentSpaceOperationClass returns the class object for SLSBridgedManagedDisplaySetCurrentSpaceOperation.
func GetSLSBridgedManagedDisplaySetCurrentSpaceOperationClass() SLSBridgedManagedDisplaySetCurrentSpaceOperationClass {
	return getSLSBridgedManagedDisplaySetCurrentSpaceOperationClass()
}

type SLSBridgedManagedDisplaySetCurrentSpaceOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedManagedDisplaySetCurrentSpaceOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedManagedDisplaySetCurrentSpaceOperationClass) Alloc() SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	rv := objc.SendIfResponds[SLSBridgedManagedDisplaySetCurrentSpaceOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedManagedDisplaySetCurrentSpaceOperation.DisplayIdentifier]
//   - [SLSBridgedManagedDisplaySetCurrentSpaceOperation.SpaceID]
//   - [SLSBridgedManagedDisplaySetCurrentSpaceOperation.InitWithDisplayIdentifierSpaceID]
type SLSBridgedManagedDisplaySetCurrentSpaceOperation struct {
	SLSAsynchronousBridgedWindowManagementOperation
}

// SLSBridgedManagedDisplaySetCurrentSpaceOperationFromID constructs a [SLSBridgedManagedDisplaySetCurrentSpaceOperation] from an objc.ID.
func SLSBridgedManagedDisplaySetCurrentSpaceOperationFromID(id objc.ID) SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	return SLSBridgedManagedDisplaySetCurrentSpaceOperation{SLSAsynchronousBridgedWindowManagementOperation: SLSAsynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedManagedDisplaySetCurrentSpaceOperation implements ISLSBridgedManagedDisplaySetCurrentSpaceOperation.
var _ ISLSBridgedManagedDisplaySetCurrentSpaceOperation = SLSBridgedManagedDisplaySetCurrentSpaceOperation{}

// An interface definition for the [SLSBridgedManagedDisplaySetCurrentSpaceOperation] class.
//
// # Methods
//
//   - [ISLSBridgedManagedDisplaySetCurrentSpaceOperation.DisplayIdentifier]
//   - [ISLSBridgedManagedDisplaySetCurrentSpaceOperation.SpaceID]
//   - [ISLSBridgedManagedDisplaySetCurrentSpaceOperation.InitWithDisplayIdentifierSpaceID]
type ISLSBridgedManagedDisplaySetCurrentSpaceOperation interface {
	ISLSAsynchronousBridgedWindowManagementOperation

	// Topic: Methods

	DisplayIdentifier() string
	SpaceID() uint64
	InitWithDisplayIdentifierSpaceID(identifier objectivec.IObject, id uint64) SLSBridgedManagedDisplaySetCurrentSpaceOperation
}

// Init initializes the instance.
func (s SLSBridgedManagedDisplaySetCurrentSpaceOperation) Init() SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	rv := objc.SendIfResponds[SLSBridgedManagedDisplaySetCurrentSpaceOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedManagedDisplaySetCurrentSpaceOperation) Autorelease() SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	rv := objc.SendIfResponds[SLSBridgedManagedDisplaySetCurrentSpaceOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedManagedDisplaySetCurrentSpaceOperation creates a new SLSBridgedManagedDisplaySetCurrentSpaceOperation instance.
func NewSLSBridgedManagedDisplaySetCurrentSpaceOperation() SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	class := getSLSBridgedManagedDisplaySetCurrentSpaceOperationClass()
	rv := objc.SendIfResponds[SLSBridgedManagedDisplaySetCurrentSpaceOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedManagedDisplaySetCurrentSpaceOperationWithCoder(coder objectivec.IObject) SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	instance := getSLSBridgedManagedDisplaySetCurrentSpaceOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedManagedDisplaySetCurrentSpaceOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedManagedDisplaySetCurrentSpaceOperationFromID(rv)
}

func NewSLSBridgedManagedDisplaySetCurrentSpaceOperationWithDisplayIdentifierSpaceID(identifier objectivec.IObject, id uint64) SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	instance := getSLSBridgedManagedDisplaySetCurrentSpaceOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDisplayIdentifier:spaceID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedManagedDisplaySetCurrentSpaceOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDisplayIdentifier:spaceID:"), identifier, id)
	return SLSBridgedManagedDisplaySetCurrentSpaceOperationFromID(rv)
}

func (s SLSBridgedManagedDisplaySetCurrentSpaceOperation) InitWithDisplayIdentifierSpaceID(identifier objectivec.IObject, id uint64) SLSBridgedManagedDisplaySetCurrentSpaceOperation {
	rv := objc.SendIfResponds[SLSBridgedManagedDisplaySetCurrentSpaceOperation](s.ID, objc.Sel("initWithDisplayIdentifier:spaceID:"), identifier, id)
	return rv
}

func (s SLSBridgedManagedDisplaySetCurrentSpaceOperation) DisplayIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("displayIdentifier"))
	return foundation.NSStringFromID(rv).String()
}
func (s SLSBridgedManagedDisplaySetCurrentSpaceOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
