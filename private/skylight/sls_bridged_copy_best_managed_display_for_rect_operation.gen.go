// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedCopyBestManagedDisplayForRectOperation] class.
var (
	_SLSBridgedCopyBestManagedDisplayForRectOperationClass     SLSBridgedCopyBestManagedDisplayForRectOperationClass
	_SLSBridgedCopyBestManagedDisplayForRectOperationClassOnce sync.Once
)

func getSLSBridgedCopyBestManagedDisplayForRectOperationClass() SLSBridgedCopyBestManagedDisplayForRectOperationClass {
	_SLSBridgedCopyBestManagedDisplayForRectOperationClassOnce.Do(func() {
		_SLSBridgedCopyBestManagedDisplayForRectOperationClass = SLSBridgedCopyBestManagedDisplayForRectOperationClass{class: objc.GetClass("SLSBridgedCopyBestManagedDisplayForRectOperation")}
	})
	return _SLSBridgedCopyBestManagedDisplayForRectOperationClass
}

// GetSLSBridgedCopyBestManagedDisplayForRectOperationClass returns the class object for SLSBridgedCopyBestManagedDisplayForRectOperation.
func GetSLSBridgedCopyBestManagedDisplayForRectOperationClass() SLSBridgedCopyBestManagedDisplayForRectOperationClass {
	return getSLSBridgedCopyBestManagedDisplayForRectOperationClass()
}

type SLSBridgedCopyBestManagedDisplayForRectOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedCopyBestManagedDisplayForRectOperationClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedCopyBestManagedDisplayForRectOperationClass) Alloc() SLSBridgedCopyBestManagedDisplayForRectOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyBestManagedDisplayForRectOperation](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedCopyBestManagedDisplayForRectOperation.MakeResultWithString]
//   - [SLSBridgedCopyBestManagedDisplayForRectOperation.Rect]
//   - [SLSBridgedCopyBestManagedDisplayForRectOperation.InitWithRect]
type SLSBridgedCopyBestManagedDisplayForRectOperation struct {
	SLSSynchronousBridgedWindowManagementOperation
}

// SLSBridgedCopyBestManagedDisplayForRectOperationFromID constructs a [SLSBridgedCopyBestManagedDisplayForRectOperation] from an objc.ID.
func SLSBridgedCopyBestManagedDisplayForRectOperationFromID(id objc.ID) SLSBridgedCopyBestManagedDisplayForRectOperation {
	return SLSBridgedCopyBestManagedDisplayForRectOperation{SLSSynchronousBridgedWindowManagementOperation: SLSSynchronousBridgedWindowManagementOperationFromID(id)}
}

// Ensure SLSBridgedCopyBestManagedDisplayForRectOperation implements ISLSBridgedCopyBestManagedDisplayForRectOperation.
var _ ISLSBridgedCopyBestManagedDisplayForRectOperation = SLSBridgedCopyBestManagedDisplayForRectOperation{}

// An interface definition for the [SLSBridgedCopyBestManagedDisplayForRectOperation] class.
//
// # Methods
//
//   - [ISLSBridgedCopyBestManagedDisplayForRectOperation.MakeResultWithString]
//   - [ISLSBridgedCopyBestManagedDisplayForRectOperation.Rect]
//   - [ISLSBridgedCopyBestManagedDisplayForRectOperation.InitWithRect]
type ISLSBridgedCopyBestManagedDisplayForRectOperation interface {
	ISLSSynchronousBridgedWindowManagementOperation

	// Topic: Methods

	MakeResultWithString(string_ objectivec.IObject) objectivec.IObject
	Rect() corefoundation.CGRect
	InitWithRect(rect corefoundation.CGRect) SLSBridgedCopyBestManagedDisplayForRectOperation
}

// Init initializes the instance.
func (s SLSBridgedCopyBestManagedDisplayForRectOperation) Init() SLSBridgedCopyBestManagedDisplayForRectOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyBestManagedDisplayForRectOperation](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedCopyBestManagedDisplayForRectOperation) Autorelease() SLSBridgedCopyBestManagedDisplayForRectOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyBestManagedDisplayForRectOperation](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedCopyBestManagedDisplayForRectOperation creates a new SLSBridgedCopyBestManagedDisplayForRectOperation instance.
func NewSLSBridgedCopyBestManagedDisplayForRectOperation() SLSBridgedCopyBestManagedDisplayForRectOperation {
	class := getSLSBridgedCopyBestManagedDisplayForRectOperationClass()
	rv := objc.SendIfResponds[SLSBridgedCopyBestManagedDisplayForRectOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedCopyBestManagedDisplayForRectOperationWithCoder(coder objectivec.IObject) SLSBridgedCopyBestManagedDisplayForRectOperation {
	instance := getSLSBridgedCopyBestManagedDisplayForRectOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedCopyBestManagedDisplayForRectOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedCopyBestManagedDisplayForRectOperationFromID(rv)
}

func NewSLSBridgedCopyBestManagedDisplayForRectOperationWithRect(rect corefoundation.CGRect) SLSBridgedCopyBestManagedDisplayForRectOperation {
	instance := getSLSBridgedCopyBestManagedDisplayForRectOperationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRect:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedCopyBestManagedDisplayForRectOperation{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRect:"), rect)
	return SLSBridgedCopyBestManagedDisplayForRectOperationFromID(rv)
}

func (s SLSBridgedCopyBestManagedDisplayForRectOperation) MakeResultWithString(string_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](s.ID, objc.Sel("makeResultWithString:"), string_)
	return objectivec.Object{ID: rv}
}
func (s SLSBridgedCopyBestManagedDisplayForRectOperation) InitWithRect(rect corefoundation.CGRect) SLSBridgedCopyBestManagedDisplayForRectOperation {
	rv := objc.SendIfResponds[SLSBridgedCopyBestManagedDisplayForRectOperation](s.ID, objc.Sel("initWithRect:"), rect)
	return rv
}

func (s SLSBridgedCopyBestManagedDisplayForRectOperation) Rect() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](s.ID, objc.Sel("rect"))
	return corefoundation.CGRect(rv)
}
