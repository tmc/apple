// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedCopyManagedDisplaySpacesOperation] class.
var (
	_SLSBridgedCopyManagedDisplaySpacesOperationClass     SLSBridgedCopyManagedDisplaySpacesOperationClass
	_SLSBridgedCopyManagedDisplaySpacesOperationClassOnce sync.Once
)

func getSLSBridgedCopyManagedDisplaySpacesOperationClass() SLSBridgedCopyManagedDisplaySpacesOperationClass {
	_SLSBridgedCopyManagedDisplaySpacesOperationClassOnce.Do(func() {
		_SLSBridgedCopyManagedDisplaySpacesOperationClass = SLSBridgedCopyManagedDisplaySpacesOperationClass{class: objc.GetClass("SLSBridgedCopyManagedDisplaySpacesOperation")}
	})
	return _SLSBridgedCopyManagedDisplaySpacesOperationClass
}

// GetSLSBridgedCopyManagedDisplaySpacesOperationClass returns the class object for SLSBridgedCopyManagedDisplaySpacesOperation.
func GetSLSBridgedCopyManagedDisplaySpacesOperationClass() SLSBridgedCopyManagedDisplaySpacesOperationClass {
	return getSLSBridgedCopyManagedDisplaySpacesOperationClass()
}

type SLSBridgedCopyManagedDisplaySpacesOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedCopyManagedDisplaySpacesOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedCopyManagedDisplaySpacesOperationClass) Alloc() SLSBridgedCopyManagedDisplaySpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyManagedDisplaySpacesOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedCopyManagedDisplaySpacesOperation.MakeResultWithPropertyListArray]
type SLSBridgedCopyManagedDisplaySpacesOperation struct {
	SLSSynchronousBridgedWindowManagementOperation
}

// SLSBridgedCopyManagedDisplaySpacesOperationFromID constructs a [SLSBridgedCopyManagedDisplaySpacesOperation] from an objc.ID.
func SLSBridgedCopyManagedDisplaySpacesOperationFromID(id objc.ID) SLSBridgedCopyManagedDisplaySpacesOperation {
	return SLSBridgedCopyManagedDisplaySpacesOperation{SLSSynchronousBridgedWindowManagementOperation: SLSSynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedCopyManagedDisplaySpacesOperation implements ISLSBridgedCopyManagedDisplaySpacesOperation.
var _ ISLSBridgedCopyManagedDisplaySpacesOperation = SLSBridgedCopyManagedDisplaySpacesOperation{}

// An interface definition for the [SLSBridgedCopyManagedDisplaySpacesOperation] class.
//
// # Methods
//
//   - [ISLSBridgedCopyManagedDisplaySpacesOperation.MakeResultWithPropertyListArray]
type ISLSBridgedCopyManagedDisplaySpacesOperation interface {
	ISLSSynchronousBridgedWindowManagementOperation

	// Topic: Methods

	MakeResultWithPropertyListArray(array objectivec.IObject) objectivec.IObject
}

// Init initializes the instance.
func (s SLSBridgedCopyManagedDisplaySpacesOperation) Init() SLSBridgedCopyManagedDisplaySpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyManagedDisplaySpacesOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedCopyManagedDisplaySpacesOperation) Autorelease() SLSBridgedCopyManagedDisplaySpacesOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyManagedDisplaySpacesOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedCopyManagedDisplaySpacesOperation creates a new SLSBridgedCopyManagedDisplaySpacesOperation instance.
func NewSLSBridgedCopyManagedDisplaySpacesOperation() SLSBridgedCopyManagedDisplaySpacesOperation {
	class := getSLSBridgedCopyManagedDisplaySpacesOperationClass()
	rv := objc.SendIfResponds[SLSBridgedCopyManagedDisplaySpacesOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedCopyManagedDisplaySpacesOperationWithCoder(coder objectivec.IObject) SLSBridgedCopyManagedDisplaySpacesOperation {
	instance := getSLSBridgedCopyManagedDisplaySpacesOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedCopyManagedDisplaySpacesOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedCopyManagedDisplaySpacesOperationFromID(rv)
}

func (s SLSBridgedCopyManagedDisplaySpacesOperation) MakeResultWithPropertyListArray(array objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("makeResultWithPropertyListArray:"), array)
	return objectivec.Object{ID: rv}
}
