// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLShufflingBatchProvider] class.
var (
	_MLShufflingBatchProviderClass     MLShufflingBatchProviderClass
	_MLShufflingBatchProviderClassOnce sync.Once
)

func getMLShufflingBatchProviderClass() MLShufflingBatchProviderClass {
	_MLShufflingBatchProviderClassOnce.Do(func() {
		_MLShufflingBatchProviderClass = MLShufflingBatchProviderClass{class: objc.GetClass("MLShufflingBatchProvider")}
	})
	return _MLShufflingBatchProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLShufflingBatchProviderClass returns the class object for MLShufflingBatchProvider.
func GetMLShufflingBatchProviderClass() MLShufflingBatchProviderClass {
	return getMLShufflingBatchProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLShufflingBatchProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLShufflingBatchProviderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLShufflingBatchProviderClass) Alloc() MLShufflingBatchProvider {
	rv := objc.SendIfResponds[MLShufflingBatchProvider](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLShufflingBatchProvider.BatchProvider]
//   - [MLShufflingBatchProvider.SetBatchProvider]
//   - [MLShufflingBatchProvider.Count]
//   - [MLShufflingBatchProvider.FeaturesAtIndex]
//   - [MLShufflingBatchProvider.Shuffle]
//   - [MLShufflingBatchProvider.InitWithBatchProviderSeed]
type MLShufflingBatchProvider struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLShufflingBatchProviderFromID constructs a [MLShufflingBatchProvider] from an objc.ID.
func MLShufflingBatchProviderFromID(id objc.ID) MLShufflingBatchProvider {
	return MLShufflingBatchProvider{objectivec.Object{ID: id}}
}

// Ensure MLShufflingBatchProvider implements IMLShufflingBatchProvider.
var _ IMLShufflingBatchProvider = MLShufflingBatchProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLShufflingBatchProvider] class.
//
// # Methods
//
//   - [IMLShufflingBatchProvider.BatchProvider]
//   - [IMLShufflingBatchProvider.SetBatchProvider]
//   - [IMLShufflingBatchProvider.Count]
//   - [IMLShufflingBatchProvider.FeaturesAtIndex]
//   - [IMLShufflingBatchProvider.Shuffle]
//   - [IMLShufflingBatchProvider.InitWithBatchProviderSeed]
type IMLShufflingBatchProvider interface {
	objectivec.IObject

	// Topic: Methods

	BatchProvider() unsafe.Pointer
	SetBatchProvider(value unsafe.Pointer)
	Count() int64
	FeaturesAtIndex(index int64) objectivec.IObject
	Shuffle()
	InitWithBatchProviderSeed(provider objectivec.IObject, seed objectivec.IObject) MLShufflingBatchProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLShufflingBatchProvider) Init() MLShufflingBatchProvider {
	rv := objc.SendIfResponds[MLShufflingBatchProvider](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLShufflingBatchProvider) Autorelease() MLShufflingBatchProvider {
	rv := objc.SendIfResponds[MLShufflingBatchProvider](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLShufflingBatchProvider creates a new MLShufflingBatchProvider instance.
func NewMLShufflingBatchProvider() MLShufflingBatchProvider {
	class := getMLShufflingBatchProviderClass()
	rv := objc.SendIfResponds[MLShufflingBatchProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLShufflingBatchProviderWithBatchProviderSeed(provider objectivec.IObject, seed objectivec.IObject) MLShufflingBatchProvider {
	instance := getMLShufflingBatchProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBatchProvider:seed:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLShufflingBatchProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBatchProvider:seed:"), provider, seed)
	return MLShufflingBatchProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLShufflingBatchProvider) FeaturesAtIndex(index int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featuresAtIndex:"), index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLShufflingBatchProvider) Shuffle() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("shuffle"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLShufflingBatchProvider) InitWithBatchProviderSeed(provider objectivec.IObject, seed objectivec.IObject) MLShufflingBatchProvider {
	rv := objc.SendIfResponds[MLShufflingBatchProvider](m.ID, objc.Sel("initWithBatchProvider:seed:"), provider, seed)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLShufflingBatchProvider) BatchProvider() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("batchProvider"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLShufflingBatchProvider) SetBatchProvider(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBatchProvider:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLShufflingBatchProvider) Count() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("count"))
	return rv
}
