// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelAssetModelStructureVendor] class.
var (
	_MLModelAssetModelStructureVendorClass     MLModelAssetModelStructureVendorClass
	_MLModelAssetModelStructureVendorClassOnce sync.Once
)

func getMLModelAssetModelStructureVendorClass() MLModelAssetModelStructureVendorClass {
	_MLModelAssetModelStructureVendorClassOnce.Do(func() {
		_MLModelAssetModelStructureVendorClass = MLModelAssetModelStructureVendorClass{class: objc.GetClass("MLModelAssetModelStructureVendor")}
	})
	return _MLModelAssetModelStructureVendorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetModelStructureVendorClass returns the class object for MLModelAssetModelStructureVendor.
func GetMLModelAssetModelStructureVendorClass() MLModelAssetModelStructureVendorClass {
	return getMLModelAssetModelStructureVendorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetModelStructureVendorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetModelStructureVendorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetModelStructureVendorClass) Alloc() MLModelAssetModelStructureVendor {
	rv := objc.SendIfResponds[MLModelAssetModelStructureVendor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelAssetModelStructureVendor._modelStructureWithCompletionHandler]
//   - [MLModelAssetModelStructureVendor.ModelStructure]
//   - [MLModelAssetModelStructureVendor.SetModelStructure]
//   - [MLModelAssetModelStructureVendor.ModelStructureWithCompletionHandler]
//   - [MLModelAssetModelStructureVendor.ResourceFactory]
//   - [MLModelAssetModelStructureVendor.InitWithResourceFactory]
type MLModelAssetModelStructureVendor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetModelStructureVendorFromID constructs a [MLModelAssetModelStructureVendor] from an objc.ID.
func MLModelAssetModelStructureVendorFromID(id objc.ID) MLModelAssetModelStructureVendor {
	return MLModelAssetModelStructureVendor{objectivec.Object{ID: id}}
}

// Ensure MLModelAssetModelStructureVendor implements IMLModelAssetModelStructureVendor.
var _ IMLModelAssetModelStructureVendor = MLModelAssetModelStructureVendor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelAssetModelStructureVendor] class.
//
// # Methods
//
//   - [IMLModelAssetModelStructureVendor._modelStructureWithCompletionHandler]
//   - [IMLModelAssetModelStructureVendor.ModelStructure]
//   - [IMLModelAssetModelStructureVendor.SetModelStructure]
//   - [IMLModelAssetModelStructureVendor.ModelStructureWithCompletionHandler]
//   - [IMLModelAssetModelStructureVendor.ResourceFactory]
//   - [IMLModelAssetModelStructureVendor.InitWithResourceFactory]
type IMLModelAssetModelStructureVendor interface {
	objectivec.IObject

	// Topic: Methods

	_modelStructureWithCompletionHandler(handler ErrorHandler)
	ModelStructure() publicapi.IMLModelStructure
	SetModelStructure(value publicapi.IMLModelStructure)
	ModelStructureWithCompletionHandler(handler ErrorHandler)
	ResourceFactory() IMLModelAssetResourceFactory
	InitWithResourceFactory(factory objectivec.IObject) MLModelAssetModelStructureVendor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelAssetModelStructureVendor) Init() MLModelAssetModelStructureVendor {
	rv := objc.SendIfResponds[MLModelAssetModelStructureVendor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAssetModelStructureVendor) Autorelease() MLModelAssetModelStructureVendor {
	rv := objc.SendIfResponds[MLModelAssetModelStructureVendor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelAssetModelStructureVendor creates a new MLModelAssetModelStructureVendor instance.
func NewMLModelAssetModelStructureVendor() MLModelAssetModelStructureVendor {
	class := getMLModelAssetModelStructureVendorClass()
	rv := objc.SendIfResponds[MLModelAssetModelStructureVendor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetModelStructureVendorWithResourceFactory(factory objectivec.IObject) MLModelAssetModelStructureVendor {
	instance := getMLModelAssetModelStructureVendorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithResourceFactory:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetModelStructureVendor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithResourceFactory:"), factory)
	return MLModelAssetModelStructureVendorFromID(rv)
}

func (m MLModelAssetModelStructureVendor) _modelStructureWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_modelStructureWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelStructureVendor) ModelStructureWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelStructureWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelStructureVendor) InitWithResourceFactory(factory objectivec.IObject) MLModelAssetModelStructureVendor {
	rv := objc.SendIfResponds[MLModelAssetModelStructureVendor](m.ID, objc.Sel("initWithResourceFactory:"), factory)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelStructureVendor) ModelStructure() publicapi.IMLModelStructure {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelStructure"))
	return publicapi.MLModelStructureFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelStructureVendor) SetModelStructure(value publicapi.IMLModelStructure) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelStructure:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetModelStructureVendor) ResourceFactory() IMLModelAssetResourceFactory {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resourceFactory"))
	return MLModelAssetResourceFactoryFromID(objc.ID(rv))
}

// _modelStructure is a synchronous wrapper around [MLModelAssetModelStructureVendor._modelStructureWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetModelStructureVendor) _modelStructure(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m._modelStructureWithCompletionHandler(func(err error) {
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
// ModelStructureSync is a synchronous wrapper around [MLModelAssetModelStructureVendor.ModelStructureWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetModelStructureVendor) ModelStructureSync(ctx context.Context) error {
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
