// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLDictionaryFeatureProvider] class.
var (
	_MLDictionaryFeatureProviderClass     MLDictionaryFeatureProviderClass
	_MLDictionaryFeatureProviderClassOnce sync.Once
)

func getMLDictionaryFeatureProviderClass() MLDictionaryFeatureProviderClass {
	_MLDictionaryFeatureProviderClassOnce.Do(func() {
		_MLDictionaryFeatureProviderClass = MLDictionaryFeatureProviderClass{class: objc.GetClass("MLDictionaryFeatureProvider")}
	})
	return _MLDictionaryFeatureProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDictionaryFeatureProviderClass returns the class object for MLDictionaryFeatureProvider.
func GetMLDictionaryFeatureProviderClass() MLDictionaryFeatureProviderClass {
	return getMLDictionaryFeatureProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDictionaryFeatureProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDictionaryFeatureProviderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDictionaryFeatureProvider extends [publicapi.MLDictionaryFeatureProvider] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLDictionaryFeatureProvider{MLDictionaryFeatureProvider: x}
//
// # Methods
//
//   - [MLDictionaryFeatureProvider.CountByEnumeratingWithStateObjectsCount]
//   - [MLDictionaryFeatureProvider.InitWithFeatureProvider]
//   - [MLDictionaryFeatureProvider.InitWithFeatureProviderFeatureNames]
//   - [MLDictionaryFeatureProvider.InitWithFeatureValueDictionary]
//   - [MLDictionaryFeatureProvider.CachedFeatureNames]
//   - [MLDictionaryFeatureProvider.SetDictionary]
type MLDictionaryFeatureProvider struct {
	publicapi.MLDictionaryFeatureProvider
}

var _ publicapi.IMLDictionaryFeatureProvider = MLDictionaryFeatureProvider{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryFeatureProvider) CountByEnumeratingWithStateObjectsCount(state unsafe.Pointer, objects []objectivec.IObject, count uint64) uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("countByEnumeratingWithState:objects:count:"), objc.CArray(state), objc.CArray(objects), count)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryFeatureProvider) InitWithFeatureProvider(provider objectivec.IObject) publicapi.MLDictionaryFeatureProvider {
	rv := objc.SendIfResponds[publicapi.MLDictionaryFeatureProvider](m.ID, objc.Sel("initWithFeatureProvider:"), provider)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryFeatureProvider) InitWithFeatureProviderFeatureNames(provider objectivec.IObject, names objectivec.IObject) publicapi.MLDictionaryFeatureProvider {
	rv := objc.SendIfResponds[publicapi.MLDictionaryFeatureProvider](m.ID, objc.Sel("initWithFeatureProvider:featureNames:"), provider, names)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryFeatureProvider) InitWithFeatureValueDictionary(dictionary objectivec.IObject) publicapi.MLDictionaryFeatureProvider {
	rv := objc.SendIfResponds[publicapi.MLDictionaryFeatureProvider](m.ID, objc.Sel("initWithFeatureValueDictionary:"), dictionary)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictionaryFeatureProviderClass MLDictionaryFeatureProviderClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLDictionaryFeatureProviderClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryFeatureProvider) CachedFeatureNames() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("cachedFeatureNames"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictionaryFeatureProvider) SetDictionary(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDictionary:"), value)
}
