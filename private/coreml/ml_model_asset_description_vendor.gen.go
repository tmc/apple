// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelAssetDescriptionVendor] class.
var (
	_MLModelAssetDescriptionVendorClass     MLModelAssetDescriptionVendorClass
	_MLModelAssetDescriptionVendorClassOnce sync.Once
)

func getMLModelAssetDescriptionVendorClass() MLModelAssetDescriptionVendorClass {
	_MLModelAssetDescriptionVendorClassOnce.Do(func() {
		_MLModelAssetDescriptionVendorClass = MLModelAssetDescriptionVendorClass{class: objc.GetClass("MLModelAssetDescriptionVendor")}
	})
	return _MLModelAssetDescriptionVendorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetDescriptionVendorClass returns the class object for MLModelAssetDescriptionVendor.
func GetMLModelAssetDescriptionVendorClass() MLModelAssetDescriptionVendorClass {
	return getMLModelAssetDescriptionVendorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetDescriptionVendorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetDescriptionVendorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetDescriptionVendorClass) Alloc() MLModelAssetDescriptionVendor {
	rv := objc.SendIfResponds[MLModelAssetDescriptionVendor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLModelAssetDescriptionVendor._modelAssetDescriptionWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.FunctionNamesWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ModelAssetDescription]
//   - [MLModelAssetDescriptionVendor.SetModelAssetDescription]
//   - [MLModelAssetDescriptionVendor.ModelDescriptionOfFunctionNamedCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ModelDescriptionWithCompletionHandler]
//   - [MLModelAssetDescriptionVendor.ResourceFactory]
//   - [MLModelAssetDescriptionVendor.InitWithResourceFactory]
type MLModelAssetDescriptionVendor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAssetDescriptionVendorFromID constructs a [MLModelAssetDescriptionVendor] from an objc.ID.
func MLModelAssetDescriptionVendorFromID(id objc.ID) MLModelAssetDescriptionVendor {
	return MLModelAssetDescriptionVendor{objectivec.Object{ID: id}}
}

// Ensure MLModelAssetDescriptionVendor implements IMLModelAssetDescriptionVendor.
var _ IMLModelAssetDescriptionVendor = MLModelAssetDescriptionVendor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelAssetDescriptionVendor] class.
//
// # Methods
//
//   - [IMLModelAssetDescriptionVendor._modelAssetDescriptionWithCompletionHandler]
//   - [IMLModelAssetDescriptionVendor.FunctionNamesWithCompletionHandler]
//   - [IMLModelAssetDescriptionVendor.ModelAssetDescription]
//   - [IMLModelAssetDescriptionVendor.SetModelAssetDescription]
//   - [IMLModelAssetDescriptionVendor.ModelDescriptionOfFunctionNamedCompletionHandler]
//   - [IMLModelAssetDescriptionVendor.ModelDescriptionWithCompletionHandler]
//   - [IMLModelAssetDescriptionVendor.ResourceFactory]
//   - [IMLModelAssetDescriptionVendor.InitWithResourceFactory]
type IMLModelAssetDescriptionVendor interface {
	objectivec.IObject

	// Topic: Methods

	_modelAssetDescriptionWithCompletionHandler(handler ErrorHandler)
	FunctionNamesWithCompletionHandler(handler ErrorHandler)
	ModelAssetDescription() IMLModelAssetDescription
	SetModelAssetDescription(value IMLModelAssetDescription)
	ModelDescriptionOfFunctionNamedCompletionHandler(named objectivec.IObject, handler ErrorHandler)
	ModelDescriptionWithCompletionHandler(handler ErrorHandler)
	ResourceFactory() IMLModelAssetResourceFactory
	InitWithResourceFactory(factory objectivec.IObject) MLModelAssetDescriptionVendor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelAssetDescriptionVendor) Init() MLModelAssetDescriptionVendor {
	rv := objc.SendIfResponds[MLModelAssetDescriptionVendor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAssetDescriptionVendor) Autorelease() MLModelAssetDescriptionVendor {
	rv := objc.SendIfResponds[MLModelAssetDescriptionVendor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelAssetDescriptionVendor creates a new MLModelAssetDescriptionVendor instance.
func NewMLModelAssetDescriptionVendor() MLModelAssetDescriptionVendor {
	class := getMLModelAssetDescriptionVendorClass()
	rv := objc.SendIfResponds[MLModelAssetDescriptionVendor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelAssetDescriptionVendorWithResourceFactory(factory objectivec.IObject) MLModelAssetDescriptionVendor {
	instance := getMLModelAssetDescriptionVendorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithResourceFactory:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelAssetDescriptionVendor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithResourceFactory:"), factory)
	return MLModelAssetDescriptionVendorFromID(rv)
}

func (m MLModelAssetDescriptionVendor) _modelAssetDescriptionWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_modelAssetDescriptionWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelAssetDescriptionWithCompletionHandler is an exported wrapper for the private method _modelAssetDescriptionWithCompletionHandler.
func (m MLModelAssetDescriptionVendor) ModelAssetDescriptionWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_modelAssetDescriptionWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_modelAssetDescriptionWithCompletionHandler:"}
		return err
	}
	m._modelAssetDescriptionWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanModelAssetDescriptionWithCompletionHandler reports whether the receiver responds to the private selector _modelAssetDescriptionWithCompletionHandler:.
func (m MLModelAssetDescriptionVendor) CanModelAssetDescriptionWithCompletionHandler() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_modelAssetDescriptionWithCompletionHandler:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) FunctionNamesWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("functionNamesWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) ModelDescriptionOfFunctionNamedCompletionHandler(named objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelDescriptionOfFunctionNamed:completionHandler:"), named, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) ModelDescriptionWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelDescriptionWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) InitWithResourceFactory(factory objectivec.IObject) MLModelAssetDescriptionVendor {
	rv := objc.SendIfResponds[MLModelAssetDescriptionVendor](m.ID, objc.Sel("initWithResourceFactory:"), factory)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) ModelAssetDescription() IMLModelAssetDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelAssetDescription"))
	return MLModelAssetDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) SetModelAssetDescription(value IMLModelAssetDescription) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelAssetDescription:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAssetDescriptionVendor) ResourceFactory() IMLModelAssetResourceFactory {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resourceFactory"))
	return MLModelAssetResourceFactoryFromID(objc.ID(rv))
}

// _modelAssetDescription is a synchronous wrapper around [MLModelAssetDescriptionVendor._modelAssetDescriptionWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetDescriptionVendor) _modelAssetDescription(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m._modelAssetDescriptionWithCompletionHandler(func(err error) {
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
// FunctionNames is a synchronous wrapper around [MLModelAssetDescriptionVendor.FunctionNamesWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetDescriptionVendor) FunctionNames(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.FunctionNamesWithCompletionHandler(func(err error) {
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
// ModelDescriptionOfFunctionNamed is a synchronous wrapper around [MLModelAssetDescriptionVendor.ModelDescriptionOfFunctionNamedCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetDescriptionVendor) ModelDescriptionOfFunctionNamed(ctx context.Context, named objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelDescriptionOfFunctionNamedCompletionHandler(named, func(err error) {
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
// ModelDescription is a synchronous wrapper around [MLModelAssetDescriptionVendor.ModelDescriptionWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAssetDescriptionVendor) ModelDescription(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelDescriptionWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
