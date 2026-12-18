// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLArrayDictionaryFeatureProvider] class.
var (
	_MLArrayDictionaryFeatureProviderClass     MLArrayDictionaryFeatureProviderClass
	_MLArrayDictionaryFeatureProviderClassOnce sync.Once
)

func getMLArrayDictionaryFeatureProviderClass() MLArrayDictionaryFeatureProviderClass {
	_MLArrayDictionaryFeatureProviderClassOnce.Do(func() {
		_MLArrayDictionaryFeatureProviderClass = MLArrayDictionaryFeatureProviderClass{class: objc.GetClass("MLArrayDictionaryFeatureProvider")}
	})
	return _MLArrayDictionaryFeatureProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLArrayDictionaryFeatureProviderClass returns the class object for MLArrayDictionaryFeatureProvider.
func GetMLArrayDictionaryFeatureProviderClass() MLArrayDictionaryFeatureProviderClass {
	return getMLArrayDictionaryFeatureProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLArrayDictionaryFeatureProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLArrayDictionaryFeatureProviderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLArrayDictionaryFeatureProviderClass) Alloc() MLArrayDictionaryFeatureProvider {
	rv := objc.SendIfResponds[MLArrayDictionaryFeatureProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLArrayDictionaryFeatureProvider.Array]
//   - [MLArrayDictionaryFeatureProvider.Count]
//   - [MLArrayDictionaryFeatureProvider.EncodeWithCoder]
//   - [MLArrayDictionaryFeatureProvider.FeaturesAtIndex]
//   - [MLArrayDictionaryFeatureProvider.InitWithCoder]
//   - [MLArrayDictionaryFeatureProvider.InitWithDictionaryFeatureProviderArray]
type MLArrayDictionaryFeatureProvider struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLArrayDictionaryFeatureProviderFromID constructs a [MLArrayDictionaryFeatureProvider] from an objc.ID.
func MLArrayDictionaryFeatureProviderFromID(id objc.ID) MLArrayDictionaryFeatureProvider {
	return MLArrayDictionaryFeatureProvider{objectivec.Object{ID: id}}
}

// Ensure MLArrayDictionaryFeatureProvider implements IMLArrayDictionaryFeatureProvider.
var _ IMLArrayDictionaryFeatureProvider = MLArrayDictionaryFeatureProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLArrayDictionaryFeatureProvider] class.
//
// # Methods
//
//   - [IMLArrayDictionaryFeatureProvider.Array]
//   - [IMLArrayDictionaryFeatureProvider.Count]
//   - [IMLArrayDictionaryFeatureProvider.EncodeWithCoder]
//   - [IMLArrayDictionaryFeatureProvider.FeaturesAtIndex]
//   - [IMLArrayDictionaryFeatureProvider.InitWithCoder]
//   - [IMLArrayDictionaryFeatureProvider.InitWithDictionaryFeatureProviderArray]
type IMLArrayDictionaryFeatureProvider interface {
	objectivec.IObject

	// Topic: Methods

	Array() foundation.INSArray
	Count() int64
	EncodeWithCoder(coder foundation.INSCoder)
	FeaturesAtIndex(index int64) objectivec.IObject
	InitWithCoder(coder foundation.INSCoder) MLArrayDictionaryFeatureProvider
	InitWithDictionaryFeatureProviderArray(array objectivec.IObject) MLArrayDictionaryFeatureProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLArrayDictionaryFeatureProvider) Init() MLArrayDictionaryFeatureProvider {
	rv := objc.SendIfResponds[MLArrayDictionaryFeatureProvider](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLArrayDictionaryFeatureProvider) Autorelease() MLArrayDictionaryFeatureProvider {
	rv := objc.SendIfResponds[MLArrayDictionaryFeatureProvider](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLArrayDictionaryFeatureProvider creates a new MLArrayDictionaryFeatureProvider instance.
func NewMLArrayDictionaryFeatureProvider() MLArrayDictionaryFeatureProvider {
	class := getMLArrayDictionaryFeatureProviderClass()
	rv := objc.SendIfResponds[MLArrayDictionaryFeatureProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayDictionaryFeatureProviderWithCoder(coder objectivec.IObject) MLArrayDictionaryFeatureProvider {
	instance := getMLArrayDictionaryFeatureProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayDictionaryFeatureProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLArrayDictionaryFeatureProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayDictionaryFeatureProviderWithDictionaryFeatureProviderArray(array objectivec.IObject) MLArrayDictionaryFeatureProvider {
	instance := getMLArrayDictionaryFeatureProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDictionaryFeatureProviderArray:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayDictionaryFeatureProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDictionaryFeatureProviderArray:"), array)
	return MLArrayDictionaryFeatureProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayDictionaryFeatureProvider) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayDictionaryFeatureProvider) FeaturesAtIndex(index int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featuresAtIndex:"), index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayDictionaryFeatureProvider) InitWithCoder(coder foundation.INSCoder) MLArrayDictionaryFeatureProvider {
	rv := objc.SendIfResponds[MLArrayDictionaryFeatureProvider](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayDictionaryFeatureProvider) InitWithDictionaryFeatureProviderArray(array objectivec.IObject) MLArrayDictionaryFeatureProvider {
	rv := objc.SendIfResponds[MLArrayDictionaryFeatureProvider](m.ID, objc.Sel("initWithDictionaryFeatureProviderArray:"), array)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArrayDictionaryFeatureProviderClass MLArrayDictionaryFeatureProviderClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLArrayDictionaryFeatureProviderClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayDictionaryFeatureProvider) Array() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("array"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayDictionaryFeatureProvider) Count() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("count"))
	return rv
}
