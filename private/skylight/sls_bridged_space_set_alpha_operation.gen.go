// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceSetAlphaOperation] class.
var (
	_SLSBridgedSpaceSetAlphaOperationClass     SLSBridgedSpaceSetAlphaOperationClass
	_SLSBridgedSpaceSetAlphaOperationClassOnce sync.Once
)

func getSLSBridgedSpaceSetAlphaOperationClass() SLSBridgedSpaceSetAlphaOperationClass {
	_SLSBridgedSpaceSetAlphaOperationClassOnce.Do(func() {
		_SLSBridgedSpaceSetAlphaOperationClass = SLSBridgedSpaceSetAlphaOperationClass{class: objc.GetClass("SLSBridgedSpaceSetAlphaOperation")}
	})
	return _SLSBridgedSpaceSetAlphaOperationClass
}

// GetSLSBridgedSpaceSetAlphaOperationClass returns the class object for SLSBridgedSpaceSetAlphaOperation.
func GetSLSBridgedSpaceSetAlphaOperationClass() SLSBridgedSpaceSetAlphaOperationClass {
	return getSLSBridgedSpaceSetAlphaOperationClass()
}

type SLSBridgedSpaceSetAlphaOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceSetAlphaOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceSetAlphaOperationClass) Alloc() SLSBridgedSpaceSetAlphaOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAlphaOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceSetAlphaOperation.Alpha]
//   - [SLSBridgedSpaceSetAlphaOperation.SpaceID]
//   - [SLSBridgedSpaceSetAlphaOperation.InitWithSpaceIDAlpha]
type SLSBridgedSpaceSetAlphaOperation struct {
	SLSAsynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceSetAlphaOperationFromID constructs a [SLSBridgedSpaceSetAlphaOperation] from an objc.ID.
func SLSBridgedSpaceSetAlphaOperationFromID(id objc.ID) SLSBridgedSpaceSetAlphaOperation {
	return SLSBridgedSpaceSetAlphaOperation{SLSAsynchronousBridgedWindowManagementOperation: SLSAsynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceSetAlphaOperation implements ISLSBridgedSpaceSetAlphaOperation.
var _ ISLSBridgedSpaceSetAlphaOperation = SLSBridgedSpaceSetAlphaOperation{}

// An interface definition for the [SLSBridgedSpaceSetAlphaOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceSetAlphaOperation.Alpha]
//   - [ISLSBridgedSpaceSetAlphaOperation.SpaceID]
//   - [ISLSBridgedSpaceSetAlphaOperation.InitWithSpaceIDAlpha]
type ISLSBridgedSpaceSetAlphaOperation interface {
	ISLSAsynchronousBridgedWindowManagementOperation

	// Topic: Methods

	Alpha() float32
	SpaceID() uint64
	InitWithSpaceIDAlpha(id uint64, alpha float32) SLSBridgedSpaceSetAlphaOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceSetAlphaOperation) Init() SLSBridgedSpaceSetAlphaOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAlphaOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceSetAlphaOperation) Autorelease() SLSBridgedSpaceSetAlphaOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAlphaOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceSetAlphaOperation creates a new SLSBridgedSpaceSetAlphaOperation instance.
func NewSLSBridgedSpaceSetAlphaOperation() SLSBridgedSpaceSetAlphaOperation {
	class := getSLSBridgedSpaceSetAlphaOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAlphaOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceSetAlphaOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceSetAlphaOperation {
	instance := getSLSBridgedSpaceSetAlphaOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceSetAlphaOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceSetAlphaOperationFromID(rv)
}

func NewSLSBridgedSpaceSetAlphaOperationWithSpaceIDAlpha(id uint64, alpha float32) SLSBridgedSpaceSetAlphaOperation {
	instance := getSLSBridgedSpaceSetAlphaOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:alpha:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceSetAlphaOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:alpha:"), id, alpha)
	return SLSBridgedSpaceSetAlphaOperationFromID(rv)
}

func (s SLSBridgedSpaceSetAlphaOperation) InitWithSpaceIDAlpha(id uint64, alpha float32) SLSBridgedSpaceSetAlphaOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceSetAlphaOperation](s.ID, objc.Sel("initWithSpaceID:alpha:"), id, alpha)
	return rv
}

func (s SLSBridgedSpaceSetAlphaOperation) Alpha() float32 {
	rv := objc.SendIfResponds[float32](s.ID, objc.Sel("alpha"))
	return rv
}
func (s SLSBridgedSpaceSetAlphaOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
