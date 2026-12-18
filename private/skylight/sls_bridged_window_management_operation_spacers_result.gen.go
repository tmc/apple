// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [SLSBridgedWindowManagementOperationSpacersResult] class.
var (
	_SLSBridgedWindowManagementOperationSpacersResultClass     SLSBridgedWindowManagementOperationSpacersResultClass
	_SLSBridgedWindowManagementOperationSpacersResultClassOnce sync.Once
)

func getSLSBridgedWindowManagementOperationSpacersResultClass() SLSBridgedWindowManagementOperationSpacersResultClass {
	_SLSBridgedWindowManagementOperationSpacersResultClassOnce.Do(func() {
		_SLSBridgedWindowManagementOperationSpacersResultClass = SLSBridgedWindowManagementOperationSpacersResultClass{class: objc.GetClass("SLSBridgedWindowManagementOperationSpacersResult")}
	})
	return _SLSBridgedWindowManagementOperationSpacersResultClass
}

// GetSLSBridgedWindowManagementOperationSpacersResultClass returns the class object for SLSBridgedWindowManagementOperationSpacersResult.
func GetSLSBridgedWindowManagementOperationSpacersResultClass() SLSBridgedWindowManagementOperationSpacersResultClass {
	return getSLSBridgedWindowManagementOperationSpacersResultClass()
}

type SLSBridgedWindowManagementOperationSpacersResultClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (sc SLSBridgedWindowManagementOperationSpacersResultClass) Class() objc.Class {
	return sc.class
}

// Alloc allocates memory for a new instance of the class.
func (sc SLSBridgedWindowManagementOperationSpacersResultClass) Alloc() SLSBridgedWindowManagementOperationSpacersResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationSpacersResult](objc.ID(sc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [SLSBridgedWindowManagementOperationSpacersResult.HorizontalIndex]
//   - [SLSBridgedWindowManagementOperationSpacersResult.Rect]
//   - [SLSBridgedWindowManagementOperationSpacersResult.VerticalIndex]
//   - [SLSBridgedWindowManagementOperationSpacersResult.InitWithVerticalIndexHorizontalIndexRect]
type SLSBridgedWindowManagementOperationSpacersResult struct {
	SLSBridgedWindowManagementOperationResult
}

// SLSBridgedWindowManagementOperationSpacersResultFromID constructs a [SLSBridgedWindowManagementOperationSpacersResult] from an objc.ID.
func SLSBridgedWindowManagementOperationSpacersResultFromID(id objc.ID) SLSBridgedWindowManagementOperationSpacersResult {
	return SLSBridgedWindowManagementOperationSpacersResult{SLSBridgedWindowManagementOperationResult: SLSBridgedWindowManagementOperationResultFromID(id)}
}

// Ensure SLSBridgedWindowManagementOperationSpacersResult implements ISLSBridgedWindowManagementOperationSpacersResult.
var _ ISLSBridgedWindowManagementOperationSpacersResult = SLSBridgedWindowManagementOperationSpacersResult{}

// An interface definition for the [SLSBridgedWindowManagementOperationSpacersResult] class.
//
// # Methods
//
//   - [ISLSBridgedWindowManagementOperationSpacersResult.HorizontalIndex]
//   - [ISLSBridgedWindowManagementOperationSpacersResult.Rect]
//   - [ISLSBridgedWindowManagementOperationSpacersResult.VerticalIndex]
//   - [ISLSBridgedWindowManagementOperationSpacersResult.InitWithVerticalIndexHorizontalIndexRect]
type ISLSBridgedWindowManagementOperationSpacersResult interface {
	ISLSBridgedWindowManagementOperationResult

	// Topic: Methods

	HorizontalIndex() uint64
	Rect() corefoundation.CGRect
	VerticalIndex() uint64
	InitWithVerticalIndexHorizontalIndexRect(index uint64, index2 uint64, rect corefoundation.CGRect) SLSBridgedWindowManagementOperationSpacersResult
}

// Init initializes the instance.
func (s SLSBridgedWindowManagementOperationSpacersResult) Init() SLSBridgedWindowManagementOperationSpacersResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationSpacersResult](s.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (s SLSBridgedWindowManagementOperationSpacersResult) Autorelease() SLSBridgedWindowManagementOperationSpacersResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationSpacersResult](s.ID, objc.Sel("autorelease"))
	return rv
}

// NewSLSBridgedWindowManagementOperationSpacersResult creates a new SLSBridgedWindowManagementOperationSpacersResult instance.
func NewSLSBridgedWindowManagementOperationSpacersResult() SLSBridgedWindowManagementOperationSpacersResult {
	class := getSLSBridgedWindowManagementOperationSpacersResultClass()
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationSpacersResult](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewSLSBridgedWindowManagementOperationSpacersResultWithCoder(coder objectivec.IObject) SLSBridgedWindowManagementOperationSpacersResult {
	instance := getSLSBridgedWindowManagementOperationSpacersResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationSpacersResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return SLSBridgedWindowManagementOperationSpacersResultFromID(rv)
}

func NewSLSBridgedWindowManagementOperationSpacersResultWithVerticalIndexHorizontalIndexRect(index uint64, index2 uint64, rect corefoundation.CGRect) SLSBridgedWindowManagementOperationSpacersResult {
	instance := getSLSBridgedWindowManagementOperationSpacersResultClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithVerticalIndex:horizontalIndex:rect:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return SLSBridgedWindowManagementOperationSpacersResult{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithVerticalIndex:horizontalIndex:rect:"), index, index2, rect)
	return SLSBridgedWindowManagementOperationSpacersResultFromID(rv)
}

func (s SLSBridgedWindowManagementOperationSpacersResult) InitWithVerticalIndexHorizontalIndexRect(index uint64, index2 uint64, rect corefoundation.CGRect) SLSBridgedWindowManagementOperationSpacersResult {
	rv := objc.SendIfResponds[SLSBridgedWindowManagementOperationSpacersResult](s.ID, objc.Sel("initWithVerticalIndex:horizontalIndex:rect:"), index, index2, rect)
	return rv
}

func (s SLSBridgedWindowManagementOperationSpacersResult) HorizontalIndex() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("horizontalIndex"))
	return rv
}
func (s SLSBridgedWindowManagementOperationSpacersResult) Rect() corefoundation.CGRect {
	rv := objc.SendIfResponds[corefoundation.CGRect](s.ID, objc.Sel("rect"))
	return corefoundation.CGRect(rv)
}
func (s SLSBridgedWindowManagementOperationSpacersResult) VerticalIndex() uint64 {
	rv := objc.SendIfResponds[uint64](s.ID, objc.Sel("verticalIndex"))
	return rv
}
