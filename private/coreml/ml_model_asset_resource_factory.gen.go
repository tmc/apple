// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelAssetResourceFactory] class.
var (
	_MLModelAssetResourceFactoryClass     MLModelAssetResourceFactoryClass
	_MLModelAssetResourceFactoryClassOnce sync.Once
)

func getMLModelAssetResourceFactoryClass() MLModelAssetResourceFactoryClass {
	_MLModelAssetResourceFactoryClassOnce.Do(func() {
		_MLModelAssetResourceFactoryClass = MLModelAssetResourceFactoryClass{class: objc.GetClass("MLModelAssetResourceFactory")}
	})
	return _MLModelAssetResourceFactoryClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetResourceFactoryClass returns the class object for MLModelAssetResourceFactory.
func GetMLModelAssetResourceFactoryClass() MLModelAssetResourceFactoryClass {
	return getMLModelAssetResourceFactoryClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetResourceFactoryClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetResourceFactoryClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetResourceFactoryClass) Alloc() MLModelAssetResourceFactory {
	rv := objc.SendIfResponds[MLModelAssetResourceFactory](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelAssetResourceFactory.CompiledModelURL]
//   - [MLModelAssetResourceFactory.DescriptionLoadQueue]
//   - [MLModelAssetResourceFactory.Impl]
//   - [MLModelAssetResourceFactory.ModelAssetDescriptionWithCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelLoadQueue]
//   - [MLModelAssetResourceFactory.ModelStructureWithCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelWithConfigurationCompletionHandler]
//   - [MLModelAssetResourceFactory.ModelWithConfigurationError]
//   - [MLModelAssetResourceFactory.StructureLoadQueue]
//   - [MLModelAssetResourceFactory.InitWithImpl]
type MLModelAssetResourceFactory struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetResourceFactoryFromID constructs a [MLModelAssetResourceFactory] from an objc.ID.
func MLModelAssetResourceFactoryFromID(id objc.ID) MLModelAssetResourceFactory {
	return MLModelAssetResourceFactory{objectivec.Object{ID: id}}
}

// Ensure MLModelAssetResourceFactory implements IMLModelAssetResourceFactory.
var _ IMLModelAssetResourceFactory = MLModelAssetResourceFactory{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelAssetResourceFactory] class.
//
// # Methods
//
//   - [IMLModelAssetResourceFactory.CompiledModelURL]
//   - [IMLModelAssetResourceFactory.DescriptionLoadQueue]
//   - [IMLModelAssetResourceFactory.Impl]
//   - [IMLModelAssetResourceFactory.ModelAssetDescriptionWithCompletionHandler]
//   - [IMLModelAssetResourceFactory.ModelLoadQueue]
//   - [IMLModelAssetResourceFactory.ModelStructureWithCompletionHandler]
//   - [IMLModelAssetResourceFactory.ModelWithConfigurationCompletionHandler]
//   - [IMLModelAssetResourceFactory.ModelWithConfigurationError]
//   - [IMLModelAssetResourceFactory.StructureLoadQueue]
//   - [IMLModelAssetResourceFactory.InitWithImpl]
type IMLModelAssetResourceFactory interface {
	objectivec.IObject

	// Topic: Methods

	CompiledModelURL() foundation.NSURL
	DescriptionLoadQueue() objectivec.Object
	Impl() unsafe.Pointer
	ModelAssetDescriptionWithCompletionHandler(handler ErrorHandler)
	ModelLoadQueue() objectivec.Object
	ModelStructureWithCompletionHandler(handler ErrorHandler)
	ModelWithConfigurationCompletionHandler(configuration objectivec.IObject, handler ErrorHandler)
	ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error)
	StructureLoadQueue() objectivec.Object
	InitWithImpl(impl objectivec.IObject) MLModelAssetResourceFactory
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelAssetResourceFactory) Init() MLModelAssetResourceFactory {
	rv := objc.SendIfResponds[MLModelAssetResourceFactory](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAssetResourceFactory) Autorelease() MLModelAssetResourceFactory {
	rv := objc.SendIfResponds[MLModelAssetResourceFactory](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelAssetResourceFactory creates a new MLModelAssetResourceFactory instance.
func NewMLModelAssetResourceFactory() MLModelAssetResourceFactory {
	class := getMLModelAssetResourceFactoryClass()
	rv := objc.SendIfResponds[MLModelAssetResourceFactory](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetResourceFactoryWithImpl(impl objectivec.IObject) MLModelAssetResourceFactory {
	instance := getMLModelAssetResourceFactoryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithImpl:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetResourceFactory{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithImpl:"), impl)
	return MLModelAssetResourceFactoryFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) ModelAssetDescriptionWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelAssetDescriptionWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) ModelStructureWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelStructureWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) ModelWithConfigurationCompletionHandler(configuration objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelWithConfiguration:completionHandler:"), configuration, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) InitWithImpl(impl objectivec.IObject) MLModelAssetResourceFactory {
	rv := objc.SendIfResponds[MLModelAssetResourceFactory](m.ID, objc.Sel("initWithImpl:"), impl)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetResourceFactoryClass MLModelAssetResourceFactoryClass) ResourceFactoryWithArchiveData(data objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetResourceFactoryClass.class), objc.Sel("resourceFactoryWithArchiveData:"), data)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetResourceFactoryClass MLModelAssetResourceFactoryClass) ResourceFactoryWithModelURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetResourceFactoryClass.class), objc.Sel("resourceFactoryWithModelURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) CompiledModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compiledModelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) DescriptionLoadQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("descriptionLoadQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) Impl() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("impl"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) ModelLoadQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelLoadQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetResourceFactory) StructureLoadQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("structureLoadQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelAssetDescription is a synchronous wrapper around [MLModelAssetResourceFactory.ModelAssetDescriptionWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetResourceFactory) ModelAssetDescription(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelAssetDescriptionWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelStructure is a synchronous wrapper around [MLModelAssetResourceFactory.ModelStructureWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetResourceFactory) ModelStructure(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelStructureWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelWithConfiguration is a synchronous wrapper around [MLModelAssetResourceFactory.ModelWithConfigurationCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetResourceFactory) ModelWithConfiguration(ctx context.Context, configuration objectivec.IObject) error {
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
