// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedWindowManagementOperationInt32Result] class.
var (
	_SLSBridgedWindowManagementOperationInt32ResultClass     SLSBridgedWindowManagementOperationInt32ResultClass
	_SLSBridgedWindowManagementOperationInt32ResultClassOnce sync.Once
)

func getSLSBridgedWindowManagementOperationInt32ResultClass() SLSBridgedWindowManagementOperationInt32ResultClass {
	_SLSBridgedWindowManagementOperationInt32ResultClassOnce.Do(func() {
		_SLSBridgedWindowManagementOperationInt32ResultClass = SLSBridgedWindowManagementOperationInt32ResultClass{class: objc.GetClass("SLSBridgedWindowManagementOperationInt32Result")}
	})
	return _SLSBridgedWindowManagementOperationInt32ResultClass
}

// GetSLSBridgedWindowManagementOperationInt32ResultClass returns the class object for SLSBridgedWindowManagementOperationInt32Result.
func GetSLSBridgedWindowManagementOperationInt32ResultClass() SLSBridgedWindowManagementOperationInt32ResultClass {
	return getSLSBridgedWindowManagementOperationInt32ResultClass()
}

type SLSBridgedWindowManagementOperationInt32ResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedWindowManagementOperationInt32ResultClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedWindowManagementOperationInt32ResultClass) Alloc() SLSBridgedWindowManagementOperationInt32Result {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationInt32Result](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedWindowManagementOperationInt32Result.Int32Value]
//   - [SLSBridgedWindowManagementOperationInt32Result.InitWithInt32Value]
type SLSBridgedWindowManagementOperationInt32Result struct {
	SLSBridgedWindowManagementOperationResult
}

// SLSBridgedWindowManagementOperationInt32ResultFromID constructs a [SLSBridgedWindowManagementOperationInt32Result] from an objc.ID.
func SLSBridgedWindowManagementOperationInt32ResultFromID(id objc.ID) SLSBridgedWindowManagementOperationInt32Result {
	return SLSBridgedWindowManagementOperationInt32Result{SLSBridgedWindowManagementOperationResult: SLSBridgedWindowManagementOperationResultFromID(id)}
}

// Ensure SLSBridgedWindowManagementOperationInt32Result implements ISLSBridgedWindowManagementOperationInt32Result.
var _ ISLSBridgedWindowManagementOperationInt32Result = SLSBridgedWindowManagementOperationInt32Result{}

// An interface definition for the [SLSBridgedWindowManagementOperationInt32Result] class.
//
// # Methods
//
//   - [ISLSBridgedWindowManagementOperationInt32Result.Int32Value]
//   - [ISLSBridgedWindowManagementOperationInt32Result.InitWithInt32Value]
type ISLSBridgedWindowManagementOperationInt32Result interface {
	ISLSBridgedWindowManagementOperationResult

	// Topic: Methods

	Int32Value() int32
	InitWithInt32Value(int32Value int32) SLSBridgedWindowManagementOperationInt32Result
}

// Init initializes the instance.
func (s SLSBridgedWindowManagementOperationInt32Result) Init() SLSBridgedWindowManagementOperationInt32Result {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationInt32Result](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedWindowManagementOperationInt32Result) Autorelease() SLSBridgedWindowManagementOperationInt32Result {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationInt32Result](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedWindowManagementOperationInt32Result creates a new SLSBridgedWindowManagementOperationInt32Result instance.
func NewSLSBridgedWindowManagementOperationInt32Result() SLSBridgedWindowManagementOperationInt32Result {
	class := getSLSBridgedWindowManagementOperationInt32ResultClass()
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationInt32Result](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedWindowManagementOperationInt32ResultWithCoder(coder objectivec.IObject) SLSBridgedWindowManagementOperationInt32Result {
	instance := getSLSBridgedWindowManagementOperationInt32ResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationInt32Result{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedWindowManagementOperationInt32ResultFromID(rv)
}

func NewSLSBridgedWindowManagementOperationInt32ResultWithInt32Value(int32Value int32) SLSBridgedWindowManagementOperationInt32Result {
	instance := getSLSBridgedWindowManagementOperationInt32ResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithInt32Value:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationInt32Result{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithInt32Value:"), int32Value)
	return SLSBridgedWindowManagementOperationInt32ResultFromID(rv)
}

func (s SLSBridgedWindowManagementOperationInt32Result) InitWithInt32Value(int32Value int32) SLSBridgedWindowManagementOperationInt32Result {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationInt32Result](s.ID, objc.Sel("initWithInt32Value:"), int32Value)
	return rv
}

func (s SLSBridgedWindowManagementOperationInt32Result) Int32Value() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("int32Value"))
	return rv
}
