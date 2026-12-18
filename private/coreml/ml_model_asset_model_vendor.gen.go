// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelAssetModelVendor] class.
var (
	_MLModelAssetModelVendorClass     MLModelAssetModelVendorClass
	_MLModelAssetModelVendorClassOnce sync.Once
)

func getMLModelAssetModelVendorClass() MLModelAssetModelVendorClass {
	_MLModelAssetModelVendorClassOnce.Do(func() {
		_MLModelAssetModelVendorClass = MLModelAssetModelVendorClass{class: objc.GetClass("MLModelAssetModelVendor")}
	})
	return _MLModelAssetModelVendorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetModelVendorClass returns the class object for MLModelAssetModelVendor.
func GetMLModelAssetModelVendorClass() MLModelAssetModelVendorClass {
	return getMLModelAssetModelVendorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetModelVendorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetModelVendorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetModelVendorClass) Alloc() MLModelAssetModelVendor {
	rv := objc.SendIfResponds[MLModelAssetModelVendor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelAssetModelVendor.CachedConfiguration]
//   - [MLModelAssetModelVendor.SetCachedConfiguration]
//   - [MLModelAssetModelVendor.CachedModel]
//   - [MLModelAssetModelVendor.SetCachedModel]
//   - [MLModelAssetModelVendor.ModelWithConfigurationCompletionHandler]
//   - [MLModelAssetModelVendor.ModelWithConfigurationError]
//   - [MLModelAssetModelVendor.ResourceFactory]
//   - [MLModelAssetModelVendor.InitWithResourceFactory]
type MLModelAssetModelVendor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetModelVendorFromID constructs a [MLModelAssetModelVendor] from an objc.ID.
func MLModelAssetModelVendorFromID(id objc.ID) MLModelAssetModelVendor {
	return MLModelAssetModelVendor{objectivec.Object{ID: id}}
}

// Ensure MLModelAssetModelVendor implements IMLModelAssetModelVendor.
var _ IMLModelAssetModelVendor = MLModelAssetModelVendor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelAssetModelVendor] class.
//
// # Methods
//
//   - [IMLModelAssetModelVendor.CachedConfiguration]
//   - [IMLModelAssetModelVendor.SetCachedConfiguration]
//   - [IMLModelAssetModelVendor.CachedModel]
//   - [IMLModelAssetModelVendor.SetCachedModel]
//   - [IMLModelAssetModelVendor.ModelWithConfigurationCompletionHandler]
//   - [IMLModelAssetModelVendor.ModelWithConfigurationError]
//   - [IMLModelAssetModelVendor.ResourceFactory]
//   - [IMLModelAssetModelVendor.InitWithResourceFactory]
type IMLModelAssetModelVendor interface {
	objectivec.IObject

	// Topic: Methods

	CachedConfiguration() publicapi.IMLModelConfiguration
	SetCachedConfiguration(value publicapi.IMLModelConfiguration)
	CachedModel() publicapi.IMLModel
	SetCachedModel(value publicapi.IMLModel)
	ModelWithConfigurationCompletionHandler(configuration objectivec.IObject, handler ErrorHandler)
	ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error)
	ResourceFactory() IMLModelAssetResourceFactory
	InitWithResourceFactory(factory objectivec.IObject) MLModelAssetModelVendor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelAssetModelVendor) Init() MLModelAssetModelVendor {
	rv := objc.SendIfResponds[MLModelAssetModelVendor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAssetModelVendor) Autorelease() MLModelAssetModelVendor {
	rv := objc.SendIfResponds[MLModelAssetModelVendor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelAssetModelVendor creates a new MLModelAssetModelVendor instance.
func NewMLModelAssetModelVendor() MLModelAssetModelVendor {
	class := getMLModelAssetModelVendorClass()
	rv := objc.SendIfResponds[MLModelAssetModelVendor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetModelVendorWithResourceFactory(factory objectivec.IObject) MLModelAssetModelVendor {
	instance := getMLModelAssetModelVendorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithResourceFactory:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetModelVendor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithResourceFactory:"), factory)
	return MLModelAssetModelVendorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) ModelWithConfigurationCompletionHandler(configuration objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelWithConfiguration:completionHandler:"), configuration, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) InitWithResourceFactory(factory objectivec.IObject) MLModelAssetModelVendor {
	rv := objc.SendIfResponds[MLModelAssetModelVendor](m.ID, objc.Sel("initWithResourceFactory:"), factory)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) CachedConfiguration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("cachedConfiguration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) SetCachedConfiguration(value publicapi.IMLModelConfiguration) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCachedConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) CachedModel() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("cachedModel"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) SetCachedModel(value publicapi.IMLModel) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCachedModel:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelVendor) ResourceFactory() IMLModelAssetResourceFactory {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resourceFactory"))
	return MLModelAssetResourceFactoryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelWithConfiguration is a synchronous wrapper around [MLModelAssetModelVendor.ModelWithConfigurationCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetModelVendor) ModelWithConfiguration(ctx context.Context, configuration objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelWithConfigurationCompletionHandler(configuration, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
