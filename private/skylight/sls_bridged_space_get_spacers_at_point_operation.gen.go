// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedSpaceGetSpacersAtPointOperation] class.
var (
	_SLSBridgedSpaceGetSpacersAtPointOperationClass     SLSBridgedSpaceGetSpacersAtPointOperationClass
	_SLSBridgedSpaceGetSpacersAtPointOperationClassOnce sync.Once
)

func getSLSBridgedSpaceGetSpacersAtPointOperationClass() SLSBridgedSpaceGetSpacersAtPointOperationClass {
	_SLSBridgedSpaceGetSpacersAtPointOperationClassOnce.Do(func() {
		_SLSBridgedSpaceGetSpacersAtPointOperationClass = SLSBridgedSpaceGetSpacersAtPointOperationClass{class: objc.GetClass("SLSBridgedSpaceGetSpacersAtPointOperation")}
	})
	return _SLSBridgedSpaceGetSpacersAtPointOperationClass
}

// GetSLSBridgedSpaceGetSpacersAtPointOperationClass returns the class object for SLSBridgedSpaceGetSpacersAtPointOperation.
func GetSLSBridgedSpaceGetSpacersAtPointOperationClass() SLSBridgedSpaceGetSpacersAtPointOperationClass {
	return getSLSBridgedSpaceGetSpacersAtPointOperationClass()
}

type SLSBridgedSpaceGetSpacersAtPointOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedSpaceGetSpacersAtPointOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedSpaceGetSpacersAtPointOperationClass) Alloc() SLSBridgedSpaceGetSpacersAtPointOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceGetSpacersAtPointOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedSpaceGetSpacersAtPointOperation.MakeResultWithVerticalIndexHorizontalIndexRect]
//   - [SLSBridgedSpaceGetSpacersAtPointOperation.Point]
//   - [SLSBridgedSpaceGetSpacersAtPointOperation.SpaceID]
//   - [SLSBridgedSpaceGetSpacersAtPointOperation.InitWithSpaceIDPoint]
type SLSBridgedSpaceGetSpacersAtPointOperation struct {
	SLSSynchronousBridgedWindowManagementOperation
}

// SLSBridgedSpaceGetSpacersAtPointOperationFromID constructs a [SLSBridgedSpaceGetSpacersAtPointOperation] from an objc.ID.
func SLSBridgedSpaceGetSpacersAtPointOperationFromID(id objc.ID) SLSBridgedSpaceGetSpacersAtPointOperation {
	return SLSBridgedSpaceGetSpacersAtPointOperation{SLSSynchronousBridgedWindowManagementOperation: SLSSynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedSpaceGetSpacersAtPointOperation implements ISLSBridgedSpaceGetSpacersAtPointOperation.
var _ ISLSBridgedSpaceGetSpacersAtPointOperation = SLSBridgedSpaceGetSpacersAtPointOperation{}

// An interface definition for the [SLSBridgedSpaceGetSpacersAtPointOperation] class.
//
// # Methods
//
//   - [ISLSBridgedSpaceGetSpacersAtPointOperation.MakeResultWithVerticalIndexHorizontalIndexRect]
//   - [ISLSBridgedSpaceGetSpacersAtPointOperation.Point]
//   - [ISLSBridgedSpaceGetSpacersAtPointOperation.SpaceID]
//   - [ISLSBridgedSpaceGetSpacersAtPointOperation.InitWithSpaceIDPoint]
type ISLSBridgedSpaceGetSpacersAtPointOperation interface {
	ISLSSynchronousBridgedWindowManagementOperation

	// Topic: Methods

	MakeResultWithVerticalIndexHorizontalIndexRect(index uint64, index2 uint64, rect corefoundation.CGRect) objectivec.IObject
	Point() corefoundation.CGPoint
	SpaceID() uint64
	InitWithSpaceIDPoint(id uint64, point corefoundation.CGPoint) SLSBridgedSpaceGetSpacersAtPointOperation
}

// Init initializes the instance.
func (s SLSBridgedSpaceGetSpacersAtPointOperation) Init() SLSBridgedSpaceGetSpacersAtPointOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceGetSpacersAtPointOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedSpaceGetSpacersAtPointOperation) Autorelease() SLSBridgedSpaceGetSpacersAtPointOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceGetSpacersAtPointOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedSpaceGetSpacersAtPointOperation creates a new SLSBridgedSpaceGetSpacersAtPointOperation instance.
func NewSLSBridgedSpaceGetSpacersAtPointOperation() SLSBridgedSpaceGetSpacersAtPointOperation {
	class := getSLSBridgedSpaceGetSpacersAtPointOperationClass()
	rv := objc.SendIfResponds[SLSBridgedSpaceGetSpacersAtPointOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedSpaceGetSpacersAtPointOperationWithCoder(coder objectivec.IObject) SLSBridgedSpaceGetSpacersAtPointOperation {
	instance := getSLSBridgedSpaceGetSpacersAtPointOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceGetSpacersAtPointOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedSpaceGetSpacersAtPointOperationFromID(rv)
}

func NewSLSBridgedSpaceGetSpacersAtPointOperationWithSpaceIDPoint(id uint64, point corefoundation.CGPoint) SLSBridgedSpaceGetSpacersAtPointOperation {
	instance := getSLSBridgedSpaceGetSpacersAtPointOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSpaceID:point:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedSpaceGetSpacersAtPointOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSpaceID:point:"), id, point)
	return SLSBridgedSpaceGetSpacersAtPointOperationFromID(rv)
}

func (s SLSBridgedSpaceGetSpacersAtPointOperation) MakeResultWithVerticalIndexHorizontalIndexRect(index uint64, index2 uint64, rect corefoundation.CGRect) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("makeResultWithVerticalIndex:horizontalIndex:rect:"), index, index2, rect)
	return objectivec.Object{ID: rv}
}
func (s SLSBridgedSpaceGetSpacersAtPointOperation) InitWithSpaceIDPoint(id uint64, point corefoundation.CGPoint) SLSBridgedSpaceGetSpacersAtPointOperation {
	rv := objc.SendIfResponds[SLSBridgedSpaceGetSpacersAtPointOperation](s.ID, objc.Sel("initWithSpaceID:point:"), id, point)
	return rv
}

func (s SLSBridgedSpaceGetSpacersAtPointOperation) Point() corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](s.ID, objc.Sel("point"))
	return corefoundation.CGPoint(rv)
}
func (s SLSBridgedSpaceGetSpacersAtPointOperation) SpaceID() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("spaceID"))
	return rv
}
