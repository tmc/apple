// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedWindowManagementOperationWorkspaceTypeResult] class.
var (
	_SLSBridgedWindowManagementOperationWorkspaceTypeResultClass     SLSBridgedWindowManagementOperationWorkspaceTypeResultClass
	_SLSBridgedWindowManagementOperationWorkspaceTypeResultClassOnce sync.Once
)

func getSLSBridgedWindowManagementOperationWorkspaceTypeResultClass() SLSBridgedWindowManagementOperationWorkspaceTypeResultClass {
	_SLSBridgedWindowManagementOperationWorkspaceTypeResultClassOnce.Do(func() {
		_SLSBridgedWindowManagementOperationWorkspaceTypeResultClass = SLSBridgedWindowManagementOperationWorkspaceTypeResultClass{class: objc.GetClass("SLSBridgedWindowManagementOperationWorkspaceTypeResult")}
	})
	return _SLSBridgedWindowManagementOperationWorkspaceTypeResultClass
}

// GetSLSBridgedWindowManagementOperationWorkspaceTypeResultClass returns the class object for SLSBridgedWindowManagementOperationWorkspaceTypeResult.
func GetSLSBridgedWindowManagementOperationWorkspaceTypeResultClass() SLSBridgedWindowManagementOperationWorkspaceTypeResultClass {
	return getSLSBridgedWindowManagementOperationWorkspaceTypeResultClass()
}

type SLSBridgedWindowManagementOperationWorkspaceTypeResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedWindowManagementOperationWorkspaceTypeResultClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedWindowManagementOperationWorkspaceTypeResultClass) Alloc() SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationWorkspaceTypeResult](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedWindowManagementOperationWorkspaceTypeResult.WorkspaceType]
//   - [SLSBridgedWindowManagementOperationWorkspaceTypeResult.InitWithWorkspaceType]
type SLSBridgedWindowManagementOperationWorkspaceTypeResult struct {
	SLSBridgedWindowManagementOperationResult
}

// SLSBridgedWindowManagementOperationWorkspaceTypeResultFromID constructs a [SLSBridgedWindowManagementOperationWorkspaceTypeResult] from an objc.ID.
func SLSBridgedWindowManagementOperationWorkspaceTypeResultFromID(id objc.ID) SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	return SLSBridgedWindowManagementOperationWorkspaceTypeResult{SLSBridgedWindowManagementOperationResult: SLSBridgedWindowManagementOperationResultFromID(id)}
}

// Ensure SLSBridgedWindowManagementOperationWorkspaceTypeResult implements ISLSBridgedWindowManagementOperationWorkspaceTypeResult.
var _ ISLSBridgedWindowManagementOperationWorkspaceTypeResult = SLSBridgedWindowManagementOperationWorkspaceTypeResult{}

// An interface definition for the [SLSBridgedWindowManagementOperationWorkspaceTypeResult] class.
//
// # Methods
//
//   - [ISLSBridgedWindowManagementOperationWorkspaceTypeResult.WorkspaceType]
//   - [ISLSBridgedWindowManagementOperationWorkspaceTypeResult.InitWithWorkspaceType]
type ISLSBridgedWindowManagementOperationWorkspaceTypeResult interface {
	ISLSBridgedWindowManagementOperationResult

	// Topic: Methods

	WorkspaceType() int32
	InitWithWorkspaceType(type_ int32) SLSBridgedWindowManagementOperationWorkspaceTypeResult
}

// Init initializes the instance.
func (s SLSBridgedWindowManagementOperationWorkspaceTypeResult) Init() SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationWorkspaceTypeResult](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedWindowManagementOperationWorkspaceTypeResult) Autorelease() SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationWorkspaceTypeResult](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedWindowManagementOperationWorkspaceTypeResult creates a new SLSBridgedWindowManagementOperationWorkspaceTypeResult instance.
func NewSLSBridgedWindowManagementOperationWorkspaceTypeResult() SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	class := getSLSBridgedWindowManagementOperationWorkspaceTypeResultClass()
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationWorkspaceTypeResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedWindowManagementOperationWorkspaceTypeResultWithCoder(coder objectivec.IObject) SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	instance := getSLSBridgedWindowManagementOperationWorkspaceTypeResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationWorkspaceTypeResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedWindowManagementOperationWorkspaceTypeResultFromID(rv)
}

func NewSLSBridgedWindowManagementOperationWorkspaceTypeResultWithWorkspaceType(type_ int32) SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	instance := getSLSBridgedWindowManagementOperationWorkspaceTypeResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithWorkspaceType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationWorkspaceTypeResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithWorkspaceType:"), type_)
	return SLSBridgedWindowManagementOperationWorkspaceTypeResultFromID(rv)
}

func (s SLSBridgedWindowManagementOperationWorkspaceTypeResult) InitWithWorkspaceType(type_ int32) SLSBridgedWindowManagementOperationWorkspaceTypeResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationWorkspaceTypeResult](s.ID, objc.Sel("initWithWorkspaceType:"), type_)
	return rv
}

func (s SLSBridgedWindowManagementOperationWorkspaceTypeResult) WorkspaceType() int32 {
	rv := objc.SendIfResponds[int32](s.ID, objc.Sel("workspaceType"))
	return rv
}
