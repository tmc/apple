// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceCopyTileSpacesOperation] class.
var (
	_SLSBridgedSpaceCopyTileSpacesOperationClass     SLSBridgedSpaceCopyTileSpacesOperationClass
	_SLSBridgedSpaceCopyTileSpacesOperationClassOnce sync.Once
)

func getSLSBridgedSpaceCopyTileSpacesOperationClass() SLSBridgedSpaceCopyTileSpacesOperationClass {
	_SLSBridgedSpaceCopyTileSpacesOperationClassOnce.Do(func() {
		_SLSBridgedSpaceCopyTileSpacesOperationClass = SLSBridgedSpaceCopyTileSpacesOperationClass{class: objc.GetClass("SLSBridgedSpaceCopyTileSpacesOperation")}
	})
	return _SLSBridgedSpaceCopyTileSpacesOperationClass
}

// GetSLSBridgedSpaceCopyTileSpacesOperationClass returns the class object for SLSBridgedSpaceCopyTileSpacesOperation.
func GetSLSBridgedSpaceCopyTileSpacesOperationClass() SLSBridgedSpaceCopyTileSpacesOperationClass {
	return getSLSBridgedSpaceCopyTileSpacesOperationClass()
}

type SLSBridgedSpaceCopyTileSpacesOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceCopyTileSpacesOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceCopyTileSpacesOperationClass) Alloc() SLSBridgedSpaceCopyTileSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCopyTileSpacesOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceCopyTileSpacesOperation.MakeResultWithNumbers]
//   - [SLSBridgedSpaceCopyTileSpacesOperation.SpaceID]
//   - [SLSBridgedSpaceCopyTileSpacesOperation.InitWithSpaceID]
type SLSBridgedSpaceCopyTileSpacesOperation struct {
	SLSSynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceCopyTileSpacesOperationFromID constructs a [SLSBridgedSpaceCopyTileSpacesOperation] from an objc.ID.
func SLSBridgedSpaceCopyTileSpacesOperationFromID(id objc.ID) SLSBridgedSpaceCopyTileSpacesOperation {
	return SLSBridgedSpaceCopyTileSpacesOperation{SLSSynchronousBridgedWindowManagementOperation: SLSSynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceCopyTileSpacesOperation implements ISLSBridgedSpaceCopyTileSpacesOperation.
var _ ISLSBridgedSpaceCopyTileSpacesOperation = SLSBridgedSpaceCopyTileSpacesOperation{}

// An interface definition for the [SLSBridgedSpaceCopyTileSpacesOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceCopyTileSpacesOperation.MakeResultWithNumbers]
//   - [ISLSBridgedSpaceCopyTileSpacesOperation.SpaceID]
//   - [ISLSBridgedSpaceCopyTileSpacesOperation.InitWithSpaceID]
type ISLSBridgedSpaceCopyTileSpacesOperation interface {
	ISLSSynchronousBridgedWindowManagementOperation

	// Topic: Methods

	MakeResultWithNumbers(numbers objectivec.IObject) objectivec.IObject
	SpaceID() uint64
	InitWithSpaceID(id uint64) SLSBridgedSpaceCopyTileSpacesOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceCopyTileSpacesOperation) Init() SLSBridgedSpaceCopyTileSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCopyTileSpacesOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceCopyTileSpacesOperation) Autorelease() SLSBridgedSpaceCopyTileSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCopyTileSpacesOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceCopyTileSpacesOperation creates a new SLSBridgedSpaceCopyTileSpacesOperation instance.
func NewSLSBridgedSpaceCopyTileSpacesOperation() SLSBridgedSpaceCopyTileSpacesOperation {
	class := getSLSBridgedSpaceCopyTileSpacesOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceCopyTileSpacesOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceCopyTileSpacesOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceCopyTileSpacesOperation {
	instance := getSLSBridgedSpaceCopyTileSpacesOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceCopyTileSpacesOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceCopyTileSpacesOperationFromID(rv)
}

func NewSLSBridgedSpaceCopyTileSpacesOperationWithSpaceID(id uint64) SLSBridgedSpaceCopyTileSpacesOperation {
	instance := getSLSBridgedSpaceCopyTileSpacesOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceCopyTileSpacesOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:"), id)
	return SLSBridgedSpaceCopyTileSpacesOperationFromID(rv)
}

func (s SLSBridgedSpaceCopyTileSpacesOperation) MakeResultWithNumbers(numbers objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("makeResultWithNumbers:"), numbers)
	return objectivec.Object{ID: rv}
}
func (s SLSBridgedSpaceCopyTileSpacesOperation) InitWithSpaceID(id uint64) SLSBridgedSpaceCopyTileSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceCopyTileSpacesOperation](s.ID, objc.Sel("initWithSpaceID:"), id)
	return rv
}

func (s SLSBridgedSpaceCopyTileSpacesOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
