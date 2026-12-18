// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedProcessAssignToAllSpacesOperation] class.
var (
	_SLSBridgedProcessAssignToAllSpacesOperationClass     SLSBridgedProcessAssignToAllSpacesOperationClass
	_SLSBridgedProcessAssignToAllSpacesOperationClassOnce sync.Once
)

func getSLSBridgedProcessAssignToAllSpacesOperationClass() SLSBridgedProcessAssignToAllSpacesOperationClass {
	_SLSBridgedProcessAssignToAllSpacesOperationClassOnce.Do(func() {
		_SLSBridgedProcessAssignToAllSpacesOperationClass = SLSBridgedProcessAssignToAllSpacesOperationClass{class: objc.GetClass("SLSBridgedProcessAssignToAllSpacesOperation")}
	})
	return _SLSBridgedProcessAssignToAllSpacesOperationClass
}

// GetSLSBridgedProcessAssignToAllSpacesOperationClass returns the class object for SLSBridgedProcessAssignToAllSpacesOperation.
func GetSLSBridgedProcessAssignToAllSpacesOperationClass() SLSBridgedProcessAssignToAllSpacesOperationClass {
	return getSLSBridgedProcessAssignToAllSpacesOperationClass()
}

type SLSBridgedProcessAssignToAllSpacesOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedProcessAssignToAllSpacesOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedProcessAssignToAllSpacesOperationClass) Alloc() SLSBridgedProcessAssignToAllSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedProcessAssignToAllSpacesOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedProcessAssignToAllSpacesOperation.Process]
//   - [SLSBridgedProcessAssignToAllSpacesOperation.InitWithProcess]
type SLSBridgedProcessAssignToAllSpacesOperation struct {
	SLSAsynchronousBridgedWindowManagementOperation
}

// SLSBridgedProcessAssignToAllSpacesOperationFromID constructs a [SLSBridgedProcessAssignToAllSpacesOperation] from an objc.ID.
func SLSBridgedProcessAssignToAllSpacesOperationFromID(id objc.ID) SLSBridgedProcessAssignToAllSpacesOperation {
	return SLSBridgedProcessAssignToAllSpacesOperation{SLSAsynchronousBridgedWindowManagementOperation: SLSAsynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedProcessAssignToAllSpacesOperation implements ISLSBridgedProcessAssignToAllSpacesOperation.
var _ ISLSBridgedProcessAssignToAllSpacesOperation = SLSBridgedProcessAssignToAllSpacesOperation{}

// An interface definition for the [SLSBridgedProcessAssignToAllSpacesOperation] class.
//
// # Methods
//
//   - [ISLSBridgedProcessAssignToAllSpacesOperation.Process]
//   - [ISLSBridgedProcessAssignToAllSpacesOperation.InitWithProcess]
type ISLSBridgedProcessAssignToAllSpacesOperation interface {
	ISLSAsynchronousBridgedWindowManagementOperation

	// Topic: Methods

	Process() int32
	InitWithProcess(process int32) SLSBridgedProcessAssignToAllSpacesOperation
}

// Init initializes the instance.
func (s SLSBridgedProcessAssignToAllSpacesOperation) Init() SLSBridgedProcessAssignToAllSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedProcessAssignToAllSpacesOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedProcessAssignToAllSpacesOperation) Autorelease() SLSBridgedProcessAssignToAllSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedProcessAssignToAllSpacesOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedProcessAssignToAllSpacesOperation creates a new SLSBridgedProcessAssignToAllSpacesOperation instance.
func NewSLSBridgedProcessAssignToAllSpacesOperation() SLSBridgedProcessAssignToAllSpacesOperation {
	class := getSLSBridgedProcessAssignToAllSpacesOperationClass()
	rv := objc.SendIfResponds[SLSBridgedProcessAssignToAllSpacesOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedProcessAssignToAllSpacesOperationWithCoder(coder objectivec.IObject) SLSBridgedProcessAssignToAllSpacesOperation {
	instance := getSLSBridgedProcessAssignToAllSpacesOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedProcessAssignToAllSpacesOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedProcessAssignToAllSpacesOperationFromID(rv)
}

func NewSLSBridgedProcessAssignToAllSpacesOperationWithProcess(process int32) SLSBridgedProcessAssignToAllSpacesOperation {
	instance := getSLSBridgedProcessAssignToAllSpacesOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProcess:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedProcessAssignToAllSpacesOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProcess:"), process)
	return SLSBridgedProcessAssignToAllSpacesOperationFromID(rv)
}

func (s SLSBridgedProcessAssignToAllSpacesOperation) InitWithProcess(process int32) SLSBridgedProcessAssignToAllSpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedProcessAssignToAllSpacesOperation](s.ID, objc.Sel("initWithProcess:"), process)
	return rv
}

func (s SLSBridgedProcessAssignToAllSpacesOperation) Process() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("process"))
	return rv
}
