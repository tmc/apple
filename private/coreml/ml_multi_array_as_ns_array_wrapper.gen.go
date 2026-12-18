// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMultiArrayAsNSArrayWrapper] class.
var (
	_MLMultiArrayAsNSArrayWrapperClass     MLMultiArrayAsNSArrayWrapperClass
	_MLMultiArrayAsNSArrayWrapperClassOnce sync.Once
)

func getMLMultiArrayAsNSArrayWrapperClass() MLMultiArrayAsNSArrayWrapperClass {
	_MLMultiArrayAsNSArrayWrapperClassOnce.Do(func() {
		_MLMultiArrayAsNSArrayWrapperClass = MLMultiArrayAsNSArrayWrapperClass{class: objc.GetClass("MLMultiArrayAsNSArrayWrapper")}
	})
	return _MLMultiArrayAsNSArrayWrapperClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiArrayAsNSArrayWrapperClass returns the class object for MLMultiArrayAsNSArrayWrapper.
func GetMLMultiArrayAsNSArrayWrapperClass() MLMultiArrayAsNSArrayWrapperClass {
	return getMLMultiArrayAsNSArrayWrapperClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiArrayAsNSArrayWrapperClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiArrayAsNSArrayWrapperClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMultiArrayAsNSArrayWrapperClass) Alloc() MLMultiArrayAsNSArrayWrapper {
	rv := objc.SendIfResponds[MLMultiArrayAsNSArrayWrapper](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLMultiArrayAsNSArrayWrapper.MultiArray]
//   - [MLMultiArrayAsNSArrayWrapper.SetMultiArray]
//   - [MLMultiArrayAsNSArrayWrapper.InitWrappingMultiArray]
type MLMultiArrayAsNSArrayWrapper struct {
	foundation.NSArray
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiArrayAsNSArrayWrapperFromID constructs a [MLMultiArrayAsNSArrayWrapper] from an objc.ID.
func MLMultiArrayAsNSArrayWrapperFromID(id objc.ID) MLMultiArrayAsNSArrayWrapper {
	return MLMultiArrayAsNSArrayWrapper{NSArray: foundation.NSArrayFromID(id)}
}

// Ensure MLMultiArrayAsNSArrayWrapper implements IMLMultiArrayAsNSArrayWrapper.
var _ IMLMultiArrayAsNSArrayWrapper = MLMultiArrayAsNSArrayWrapper{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMultiArrayAsNSArrayWrapper] class.
//
// # Methods
//
//   - [IMLMultiArrayAsNSArrayWrapper.MultiArray]
//   - [IMLMultiArrayAsNSArrayWrapper.SetMultiArray]
//   - [IMLMultiArrayAsNSArrayWrapper.InitWrappingMultiArray]
type IMLMultiArrayAsNSArrayWrapper interface {
	foundation.INSArray

	// Topic: Methods

	MultiArray() publicapi.IMLMultiArray
	SetMultiArray(value publicapi.IMLMultiArray)
	InitWrappingMultiArray(array objectivec.IObject) MLMultiArrayAsNSArrayWrapper
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMultiArrayAsNSArrayWrapper) Init() MLMultiArrayAsNSArrayWrapper {
	rv := objc.SendIfResponds[MLMultiArrayAsNSArrayWrapper](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMultiArrayAsNSArrayWrapper) Autorelease() MLMultiArrayAsNSArrayWrapper {
	rv := objc.SendIfResponds[MLMultiArrayAsNSArrayWrapper](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMultiArrayAsNSArrayWrapper creates a new MLMultiArrayAsNSArrayWrapper instance.
func NewMLMultiArrayAsNSArrayWrapper() MLMultiArrayAsNSArrayWrapper {
	class := getMLMultiArrayAsNSArrayWrapperClass()
	rv := objc.SendIfResponds[MLMultiArrayAsNSArrayWrapper](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiArrayAsNSArrayWrapperWrappingMultiArray(array objectivec.IObject) MLMultiArrayAsNSArrayWrapper {
	instance := getMLMultiArrayAsNSArrayWrapperClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWrappingMultiArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiArrayAsNSArrayWrapper{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWrappingMultiArray:"), array)
	return MLMultiArrayAsNSArrayWrapperFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayAsNSArrayWrapper) InitWrappingMultiArray(array objectivec.IObject) MLMultiArrayAsNSArrayWrapper {
	rv := objc.SendIfResponds[MLMultiArrayAsNSArrayWrapper](m.ID, objc.Sel("initWrappingMultiArray:"), array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayAsNSArrayWrapper) MultiArray() publicapi.IMLMultiArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("multiArray"))
	return publicapi.MLMultiArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiArrayAsNSArrayWrapper) SetMultiArray(value publicapi.IMLMultiArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setMultiArray:"), value)
}
