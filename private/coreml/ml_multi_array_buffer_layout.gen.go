// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMultiArrayBufferLayout] class.
var (
	_MLMultiArrayBufferLayoutClass     MLMultiArrayBufferLayoutClass
	_MLMultiArrayBufferLayoutClassOnce sync.Once
)

func getMLMultiArrayBufferLayoutClass() MLMultiArrayBufferLayoutClass {
	_MLMultiArrayBufferLayoutClassOnce.Do(func() {
		_MLMultiArrayBufferLayoutClass = MLMultiArrayBufferLayoutClass{class: objc.GetClass("MLMultiArrayBufferLayout")}
	})
	return _MLMultiArrayBufferLayoutClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiArrayBufferLayoutClass returns the class object for MLMultiArrayBufferLayout.
func GetMLMultiArrayBufferLayoutClass() MLMultiArrayBufferLayoutClass {
	return getMLMultiArrayBufferLayoutClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayBufferLayoutClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayBufferLayoutClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMultiArrayBufferLayoutClass) Alloc() MLMultiArrayBufferLayout {
	rv := objc.SendIfResponds[MLMultiArrayBufferLayout](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLMultiArrayBufferLayout.Count]
//   - [MLMultiArrayBufferLayout.IsSubspaceOfBufferLayout]
//   - [MLMultiArrayBufferLayout.OffsetOfScalarAtIndexContiguousScalars]
//   - [MLMultiArrayBufferLayout.Shape]
//   - [MLMultiArrayBufferLayout.Strides]
//   - [MLMultiArrayBufferLayout.InitWithShapeStrides]
type MLMultiArrayBufferLayout struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiArrayBufferLayoutFromID constructs a [MLMultiArrayBufferLayout] from an objc.ID.
func MLMultiArrayBufferLayoutFromID(id objc.ID) MLMultiArrayBufferLayout {
	return MLMultiArrayBufferLayout{objectivec.Object{ID: id}}
}

// Ensure MLMultiArrayBufferLayout implements IMLMultiArrayBufferLayout.
var _ IMLMultiArrayBufferLayout = MLMultiArrayBufferLayout{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMultiArrayBufferLayout] class.
//
// # Methods
//
//   - [IMLMultiArrayBufferLayout.Count]
//   - [IMLMultiArrayBufferLayout.IsSubspaceOfBufferLayout]
//   - [IMLMultiArrayBufferLayout.OffsetOfScalarAtIndexContiguousScalars]
//   - [IMLMultiArrayBufferLayout.Shape]
//   - [IMLMultiArrayBufferLayout.Strides]
//   - [IMLMultiArrayBufferLayout.InitWithShapeStrides]
type IMLMultiArrayBufferLayout interface {
	objectivec.IObject

	// Topic: Methods

	Count() int64
	IsSubspaceOfBufferLayout(layout objectivec.IObject) bool
	OffsetOfScalarAtIndexContiguousScalars(index int64, scalars *int64) int64
	Shape() foundation.INSArray
	Strides() foundation.INSArray
	InitWithShapeStrides(shape objectivec.IObject, strides objectivec.IObject) MLMultiArrayBufferLayout
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMultiArrayBufferLayout) Init() MLMultiArrayBufferLayout {
	rv := objc.SendIfResponds[MLMultiArrayBufferLayout](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMultiArrayBufferLayout) Autorelease() MLMultiArrayBufferLayout {
	rv := objc.SendIfResponds[MLMultiArrayBufferLayout](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMultiArrayBufferLayout creates a new MLMultiArrayBufferLayout instance.
func NewMLMultiArrayBufferLayout() MLMultiArrayBufferLayout {
	class := getMLMultiArrayBufferLayoutClass()
	rv := objc.SendIfResponds[MLMultiArrayBufferLayout](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiArrayBufferLayoutWithShapeStrides(shape objectivec.IObject, strides objectivec.IObject) MLMultiArrayBufferLayout {
	instance := getMLMultiArrayBufferLayoutClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithShape:strides:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiArrayBufferLayout{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShape:strides:"), shape, strides)
	return MLMultiArrayBufferLayoutFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayBufferLayout) IsSubspaceOfBufferLayout(layout objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isSubspaceOfBufferLayout:"), layout)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayBufferLayout) OffsetOfScalarAtIndexContiguousScalars(index int64, scalars *int64) int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("offsetOfScalarAtIndex:contiguousScalars:"), index, scalars)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayBufferLayout) InitWithShapeStrides(shape objectivec.IObject, strides objectivec.IObject) MLMultiArrayBufferLayout {
	rv := objc.SendIfResponds[MLMultiArrayBufferLayout](m.ID, objc.Sel("initWithShape:strides:"), shape, strides)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayBufferLayout) Count() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("count"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayBufferLayout) Shape() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shape"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayBufferLayout) Strides() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("strides"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
