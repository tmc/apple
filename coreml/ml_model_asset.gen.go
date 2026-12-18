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

// The class instance for the [MLModelAsset] class.
var (
	_MLModelAssetClass     MLModelAssetClass
	_MLModelAssetClassOnce sync.Once
)

func getMLModelAssetClass() MLModelAssetClass {
	_MLModelAssetClassOnce.Do(func() {
		_MLModelAssetClass = MLModelAssetClass{class: objc.GetClass("MLModelAsset")}
	})
	return _MLModelAssetClass
}

// GetMLModelAssetClass returns the class object for MLModelAsset.
func GetMLModelAssetClass() MLModelAssetClass {
	return getMLModelAssetClass()
}

type MLModelAssetClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLModelAssetClass) Alloc() MLModelAsset {
	rv := objc.Send[MLModelAsset](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// An abstraction of a compiled Core ML model asset.
//
// # Overview
//
// [MLModelAsset] provides a unified interface by abstracting the compiled
// model representations for `XCUIElementTypeMlmodelc` files and in-memory
// representations.
//
// To use an in-memory model, create an [MLModelAsset] with an in-memory model
// specification, then call
// [MLModelClass.LoadModelAssetConfigurationCompletionHandler].
//
// # Getting function names
//
//   - [MLModelAsset.FunctionNamesWithCompletionHandler]: The list of function names in the model asset.
//
// # Getting the model description
//
//   - [MLModelAsset.ModelDescriptionWithCompletionHandler]: The default model descripton.
//   - [MLModelAsset.ModelDescriptionOfFunctionNamedCompletionHandler]: The model descripton for a specified function.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset
type MLModelAsset struct {
	objectivec.Object
}

// MLModelAssetFromID constructs a [MLModelAsset] from an objc.ID.
//
// An abstraction of a compiled Core ML model asset.
func MLModelAssetFromID(id objc.ID) MLModelAsset {
	return MLModelAsset{objectivec.Object{ID: id}}
}

// NOTE: MLModelAsset adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MLModelAsset] class.
//
// # Getting function names
//
//   - [IMLModelAsset.FunctionNamesWithCompletionHandler]: The list of function names in the model asset.
//
// # Getting the model description
//
//   - [IMLModelAsset.ModelDescriptionWithCompletionHandler]: The default model descripton.
//   - [IMLModelAsset.ModelDescriptionOfFunctionNamedCompletionHandler]: The model descripton for a specified function.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset
type IMLModelAsset interface {
	objectivec.IObject

	// Topic: Getting function names

	// The list of function names in the model asset.
	FunctionNamesWithCompletionHandler(handler stringArrayErrorHandler)

	// Topic: Getting the model description

	// The default model descripton.
	ModelDescriptionWithCompletionHandler(handler MLModelDescriptionErrorHandler)
	// The model descripton for a specified function.
	ModelDescriptionOfFunctionNamedCompletionHandler(functionName string, handler MLModelDescriptionErrorHandler)
}

// Init initializes the instance.
func (m MLModelAsset) Init() MLModelAsset {
	rv := objc.Send[MLModelAsset](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelAsset) Autorelease() MLModelAsset {
	rv := objc.Send[MLModelAsset](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLModelAsset creates a new MLModelAsset instance.
func NewMLModelAsset() MLModelAsset {
	class := getMLModelAssetClass()
	rv := objc.Send[MLModelAsset](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMLModelAsset] instead.
//
//go:fix inline
func NewModelAsset() MLModelAsset {
	return NewMLModelAsset()
}

// Construct a model asset from an ML Program specification by replacing blob
// file references with corresponding in-memory blobs.
//
// blobMapping: A dictionary with blob URL as the key and blob data as the value.
//
// # Discussion
//
// An ML Program may use [BlobFileValue] syntax, which stores the blob data in
// external files and refers them by URL. This factory method enables
// in-memory workflow for such models by using the specified in-memory blob
// data in place of the external files.
//
// The format of in-memory blobs must be the same as the external files. The
// dictionary must contain all the reference URLs used in the specification.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset/init(specification:blobMapping:)
func NewMLModelAssetWithSpecificationDataBlobMappingError(specificationData foundation.NSData, blobMapping foundation.INSDictionary) (MLModelAsset, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(getMLModelAssetClass().class), objc.Sel("modelAssetWithSpecificationData:blobMapping:error:"), specificationData, blobMapping, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLModelAsset{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLModelAsset{}, objc.ErrInitFailed
	}
	return MLModelAssetFromID(rv), nil
}

// Deprecated: Use [NewMLModelAssetWithSpecificationDataBlobMappingError] instead.
//
//go:fix inline
func NewModelAssetWithSpecificationDataBlobMappingError(specificationData foundation.NSData, blobMapping foundation.INSDictionary) (MLModelAsset, error) {
	return NewMLModelAssetWithSpecificationDataBlobMappingError(specificationData, blobMapping)
}

// Creates a model asset from an in-memory model specification.
//
// specificationData: The contents of a `XCUIElementTypeMlmodel` as a data blob.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset/init(specification:)
func NewMLModelAssetWithSpecificationDataError(specificationData foundation.NSData) (MLModelAsset, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(getMLModelAssetClass().class), objc.Sel("modelAssetWithSpecificationData:error:"), specificationData, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLModelAsset{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLModelAsset{}, objc.ErrInitFailed
	}
	return MLModelAssetFromID(rv), nil
}

// Deprecated: Use [NewMLModelAssetWithSpecificationDataError] instead.
//
//go:fix inline
func NewModelAssetWithSpecificationDataError(specificationData foundation.NSData) (MLModelAsset, error) {
	return NewMLModelAssetWithSpecificationDataError(specificationData)
}

// Constructs a ModelAsset from a compiled model URL.
//
// compiledModelURL: Location on the disk where the model asset is present.
//
// # Return Value
//
// A model asset or nil if there is an error.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset/init(url:)
func NewMLModelAssetWithURLError(compiledModelURL foundation.NSURL) (MLModelAsset, error) {
	var errorPtr objc.ID
	rv := objc.Send[objc.ID](objc.ID(getMLModelAssetClass().class), objc.Sel("modelAssetWithURL:error:"), compiledModelURL, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLModelAsset{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLModelAsset{}, objc.ErrInitFailed
	}
	return MLModelAssetFromID(rv), nil
}

// Deprecated: Use [NewMLModelAssetWithURLError] instead.
//
//go:fix inline
func NewModelAssetWithURLError(compiledModelURL foundation.NSURL) (MLModelAsset, error) {
	return NewMLModelAssetWithURLError(compiledModelURL)
}

// The list of function names in the model asset.
//
// # Discussion
//
// Some model types (e.g. ML Program) supports multiple functions. Use this
// method to query the function names.
//
// The method vends the empty array when the model doesn’t use the
// multi-function configuration.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset/functionNames(completionHandler:)
func (m MLModelAsset) FunctionNamesWithCompletionHandler(handler stringArrayErrorHandler) {
	_block0, _cleanup0 := NewstringArrayErrorBlock(handler)
	defer _cleanup0()
	objc.Send[struct{}](m.ID, objc.Sel("functionNamesWithCompletionHandler:"), _block0)
}

// The default model descripton.
//
// # Discussion
//
// Use this method to get the description of the model such as the feature
// descriptions, the model author, and other metadata.
//
// For the multi-function model asset, this method vends the description for
// the default function. Use `modelDescription()` to get the model description
// of other functions.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset/modelDescription(completionHandler:)
func (m MLModelAsset) ModelDescriptionWithCompletionHandler(handler MLModelDescriptionErrorHandler) {
	_block0, _cleanup0 := NewMLModelDescriptionErrorBlock(handler)
	defer _cleanup0()
	objc.Send[struct{}](m.ID, objc.Sel("modelDescriptionWithCompletionHandler:"), _block0)
}

// The model descripton for a specified function.
//
// # Discussion
//
// Use this method to get the description of the model such as the feature
// descriptions, the model author, and other metadata.
//
// See: https://developer.apple.com/documentation/CoreML/MLModelAsset/modelDescription(ofFunctionNamed:completionHandler:)
func (m MLModelAsset) ModelDescriptionOfFunctionNamedCompletionHandler(functionName string, handler MLModelDescriptionErrorHandler) {
	_block1, _cleanup1 := NewMLModelDescriptionErrorBlock(handler)
	defer _cleanup1()
	objc.Send[struct{}](m.ID, objc.Sel("modelDescriptionOfFunctionNamed:completionHandler:"), objc.String(functionName), _block1)
}

// FunctionNames is a synchronous wrapper around [MLModelAsset.FunctionNamesWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAsset) FunctionNames(ctx context.Context) ([]string, error) {
	type result struct {
		val []string
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.FunctionNamesWithCompletionHandler(func(val *[]string, err error) {
		var out []string
		if val != nil {
			out = append(out, (*val)...)
		}
		done.Deliver(&result{out, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

// ModelDescription is a synchronous wrapper around [MLModelAsset.ModelDescriptionWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAsset) ModelDescription(ctx context.Context) (*MLModelDescription, error) {
	type result struct {
		val *MLModelDescription
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.val != nil {
			if rel, ok := any(r.val).(interface{ Release() }); ok {
				rel.Release()
			}
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelDescriptionWithCompletionHandler(func(val *MLModelDescription, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}

// ModelDescriptionOfFunctionNamed is a synchronous wrapper around [MLModelAsset.ModelDescriptionOfFunctionNamedCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAsset) ModelDescriptionOfFunctionNamed(ctx context.Context, functionName string) (*MLModelDescription, error) {
	type result struct {
		val *MLModelDescription
		err error
	}
	done := objcresult.New(func(r *result) {
		if r.val != nil {
			if rel, ok := any(r.val).(interface{ Release() }); ok {
				rel.Release()
			}
		}
		if r.err != nil {
			if rel, ok := r.err.(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ModelDescriptionOfFunctionNamedCompletionHandler(functionName, func(val *MLModelDescription, err error) {
		done.Deliver(&result{val, err})
	})
	_res, _err := done.Wait(ctx, nil)
	if _err != nil {
		return nil, _err
	}
	return _res.val, _res.err
}
