// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLLazyUnionFeatureProvider] class.
var (
	_MLLazyUnionFeatureProviderClass     MLLazyUnionFeatureProviderClass
	_MLLazyUnionFeatureProviderClassOnce sync.Once
)

func getMLLazyUnionFeatureProviderClass() MLLazyUnionFeatureProviderClass {
	_MLLazyUnionFeatureProviderClassOnce.Do(func() {
		_MLLazyUnionFeatureProviderClass = MLLazyUnionFeatureProviderClass{class: objc.GetClass("MLLazyUnionFeatureProvider")}
	})
	return _MLLazyUnionFeatureProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLLazyUnionFeatureProviderClass returns the class object for MLLazyUnionFeatureProvider.
func GetMLLazyUnionFeatureProviderClass() MLLazyUnionFeatureProviderClass {
	return getMLLazyUnionFeatureProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLLazyUnionFeatureProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLLazyUnionFeatureProviderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLLazyUnionFeatureProviderClass) Alloc() MLLazyUnionFeatureProvider {
	rv := objc.SendIfResponds[MLLazyUnionFeatureProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLLazyUnionFeatureProvider.FeatureNames]
//   - [MLLazyUnionFeatureProvider.FeatureValueForName]
//   - [MLLazyUnionFeatureProvider.First]
//   - [MLLazyUnionFeatureProvider.SetFirst]
//   - [MLLazyUnionFeatureProvider.Second]
//   - [MLLazyUnionFeatureProvider.SetSecond]
//   - [MLLazyUnionFeatureProvider.UnionFeatureProvider]
//   - [MLLazyUnionFeatureProvider.InitWithFeaturesFromAddedToFeaturesFrom]
type MLLazyUnionFeatureProvider struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLLazyUnionFeatureProviderFromID constructs a [MLLazyUnionFeatureProvider] from an objc.ID.
func MLLazyUnionFeatureProviderFromID(id objc.ID) MLLazyUnionFeatureProvider {
	return MLLazyUnionFeatureProvider{objectivec.Object{ID: id}}
}

// Ensure MLLazyUnionFeatureProvider implements IMLLazyUnionFeatureProvider.
var _ IMLLazyUnionFeatureProvider = MLLazyUnionFeatureProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLLazyUnionFeatureProvider] class.
//
// # Methods
//
//   - [IMLLazyUnionFeatureProvider.FeatureNames]
//   - [IMLLazyUnionFeatureProvider.FeatureValueForName]
//   - [IMLLazyUnionFeatureProvider.First]
//   - [IMLLazyUnionFeatureProvider.SetFirst]
//   - [IMLLazyUnionFeatureProvider.Second]
//   - [IMLLazyUnionFeatureProvider.SetSecond]
//   - [IMLLazyUnionFeatureProvider.UnionFeatureProvider]
//   - [IMLLazyUnionFeatureProvider.InitWithFeaturesFromAddedToFeaturesFrom]
type IMLLazyUnionFeatureProvider interface {
	objectivec.IObject

	// Topic: Methods

	FeatureNames() foundation.INSSet
	FeatureValueForName(name objectivec.IObject) objectivec.IObject
	First() unsafe.Pointer
	SetFirst(value unsafe.Pointer)
	Second() unsafe.Pointer
	SetSecond(value unsafe.Pointer)
	UnionFeatureProvider() objectivec.IObject
	InitWithFeaturesFromAddedToFeaturesFrom(from objectivec.IObject, from2 objectivec.IObject) MLLazyUnionFeatureProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLLazyUnionFeatureProvider) Init() MLLazyUnionFeatureProvider {
	rv := objc.SendIfResponds[MLLazyUnionFeatureProvider](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLLazyUnionFeatureProvider) Autorelease() MLLazyUnionFeatureProvider {
	rv := objc.SendIfResponds[MLLazyUnionFeatureProvider](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLLazyUnionFeatureProvider creates a new MLLazyUnionFeatureProvider instance.
func NewMLLazyUnionFeatureProvider() MLLazyUnionFeatureProvider {
	class := getMLLazyUnionFeatureProviderClass()
	rv := objc.SendIfResponds[MLLazyUnionFeatureProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLLazyUnionFeatureProviderWithFeaturesFromAddedToFeaturesFrom(from objectivec.IObject, from2 objectivec.IObject) MLLazyUnionFeatureProvider {
	instance := getMLLazyUnionFeatureProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeaturesFrom:addedToFeaturesFrom:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLLazyUnionFeatureProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeaturesFrom:addedToFeaturesFrom:"), from, from2)
	return MLLazyUnionFeatureProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) FeatureValueForName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValueForName:"), name)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) UnionFeatureProvider() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("unionFeatureProvider"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) InitWithFeaturesFromAddedToFeaturesFrom(from objectivec.IObject, from2 objectivec.IObject) MLLazyUnionFeatureProvider {
	rv := objc.SendIfResponds[MLLazyUnionFeatureProvider](m.ID, objc.Sel("initWithFeaturesFrom:addedToFeaturesFrom:"), from, from2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) FeatureNames() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureNames"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) First() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("first"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) SetFirst(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFirst:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) Second() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("second"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLLazyUnionFeatureProvider) SetSecond(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSecond:"), value)
}
