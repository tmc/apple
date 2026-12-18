// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedWindowManagementOperationRegionResult] class.
var (
	_SLSBridgedWindowManagementOperationRegionResultClass     SLSBridgedWindowManagementOperationRegionResultClass
	_SLSBridgedWindowManagementOperationRegionResultClassOnce sync.Once
)

func getSLSBridgedWindowManagementOperationRegionResultClass() SLSBridgedWindowManagementOperationRegionResultClass {
	_SLSBridgedWindowManagementOperationRegionResultClassOnce.Do(func() {
		_SLSBridgedWindowManagementOperationRegionResultClass = SLSBridgedWindowManagementOperationRegionResultClass{class: objc.GetClass("SLSBridgedWindowManagementOperationRegionResult")}
	})
	return _SLSBridgedWindowManagementOperationRegionResultClass
}

// GetSLSBridgedWindowManagementOperationRegionResultClass returns the class object for SLSBridgedWindowManagementOperationRegionResult.
func GetSLSBridgedWindowManagementOperationRegionResultClass() SLSBridgedWindowManagementOperationRegionResultClass {
	return getSLSBridgedWindowManagementOperationRegionResultClass()
}

type SLSBridgedWindowManagementOperationRegionResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedWindowManagementOperationRegionResultClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedWindowManagementOperationRegionResultClass) Alloc() SLSBridgedWindowManagementOperationRegionResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationRegionResult](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedWindowManagementOperationRegionResult.CopyRegion]
//   - [SLSBridgedWindowManagementOperationRegionResult.InitWithRegion]
type SLSBridgedWindowManagementOperationRegionResult struct {
	SLSBridgedWindowManagementOperationResult
}

// SLSBridgedWindowManagementOperationRegionResultFromID constructs a [SLSBridgedWindowManagementOperationRegionResult] from an objc.ID.
func SLSBridgedWindowManagementOperationRegionResultFromID(id objc.ID) SLSBridgedWindowManagementOperationRegionResult {
	return SLSBridgedWindowManagementOperationRegionResult{SLSBridgedWindowManagementOperationResult: SLSBridgedWindowManagementOperationResultFromID(id)}
}

// Ensure SLSBridgedWindowManagementOperationRegionResult implements ISLSBridgedWindowManagementOperationRegionResult.
var _ ISLSBridgedWindowManagementOperationRegionResult = SLSBridgedWindowManagementOperationRegionResult{}

// An interface definition for the [SLSBridgedWindowManagementOperationRegionResult] class.
//
// # Methods
//
//   - [ISLSBridgedWindowManagementOperationRegionResult.CopyRegion]
//   - [ISLSBridgedWindowManagementOperationRegionResult.InitWithRegion]
type ISLSBridgedWindowManagementOperationRegionResult interface {
	ISLSBridgedWindowManagementOperationResult

	// Topic: Methods

	CopyRegion() CGSRegionObjectRef
	InitWithRegion(region CGSRegionObjectRef) SLSBridgedWindowManagementOperationRegionResult
}

// Init initializes the instance.
func (s SLSBridgedWindowManagementOperationRegionResult) Init() SLSBridgedWindowManagementOperationRegionResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationRegionResult](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedWindowManagementOperationRegionResult) Autorelease() SLSBridgedWindowManagementOperationRegionResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationRegionResult](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedWindowManagementOperationRegionResult creates a new SLSBridgedWindowManagementOperationRegionResult instance.
func NewSLSBridgedWindowManagementOperationRegionResult() SLSBridgedWindowManagementOperationRegionResult {
	class := getSLSBridgedWindowManagementOperationRegionResultClass()
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationRegionResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedWindowManagementOperationRegionResultWithCoder(coder objectivec.IObject) SLSBridgedWindowManagementOperationRegionResult {
	instance := getSLSBridgedWindowManagementOperationRegionResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationRegionResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedWindowManagementOperationRegionResultFromID(rv)
}

func NewSLSBridgedWindowManagementOperationRegionResultWithRegion(region CGSRegionObjectRef) SLSBridgedWindowManagementOperationRegionResult {
	instance := getSLSBridgedWindowManagementOperationRegionResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithRegion:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationRegionResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithRegion:"), region)
	return SLSBridgedWindowManagementOperationRegionResultFromID(rv)
}

func (s SLSBridgedWindowManagementOperationRegionResult) CopyRegion() CGSRegionObjectRef {
	rv := objc.SendIfResponds[CGSRegionObjectRef](s.ID, objc.Sel("copyRegion"))
	return CGSRegionObjectRef(rv)
}
func (s SLSBridgedWindowManagementOperationRegionResult) InitWithRegion(region CGSRegionObjectRef) SLSBridgedWindowManagementOperationRegionResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationRegionResult](s.ID, objc.Sel("initWithRegion:"), region)
	return rv
}
