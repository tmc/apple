// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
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

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelAssetClass returns the class object for MLModelAsset.
func GetMLModelAssetClass() MLModelAssetClass {
	return getMLModelAssetClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelAssetClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelAssetClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelAsset extends [publicapi.MLModelAsset] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelAsset{MLModelAsset: x}
//
// # Methods
//
//   - [MLModelAsset.ClassifierWithError]
//   - [MLModelAsset.Load]
//   - [MLModelAsset.ModelStructureWithCompletionHandler]
//   - [MLModelAsset.ModelWithConfigurationError]
//   - [MLModelAsset.ModelWithError]
//   - [MLModelAsset.RegressorWithError]
//   - [MLModelAsset.StorageType]
//   - [MLModelAsset.InitWithArchiveData]
//   - [MLModelAsset.InitWithResourceFactoryConfiguration]
//   - [MLModelAsset.InitWithURLConfigurationError]
//   - [MLModelAsset.InitWithURLError]
//   - [MLModelAsset.ArchiveData]
//   - [MLModelAsset.SetArchiveData]
//   - [MLModelAsset.Classifier]
//   - [MLModelAsset.CompiledModelURL]
//   - [MLModelAsset.CompiledURL]
//   - [MLModelAsset.DescriptionVendor]
//   - [MLModelAsset.LastConfiguration]
//   - [MLModelAsset.SetLastConfiguration]
//   - [MLModelAsset.Model]
//   - [MLModelAsset.ModelVendor]
//   - [MLModelAsset.Regressor]
//   - [MLModelAsset.ResourceFactory]
//   - [MLModelAsset.StructureVendor]
//   - [MLModelAsset.ModelStructure]
type MLModelAsset struct {
	publicapi.MLModelAsset
}

var _ publicapi.IMLModelAsset = MLModelAsset{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ClassifierWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classifierWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) Load(load *objc.ID) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("load:"), unsafe.Pointer(load))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ModelStructureWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("modelStructureWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ModelWithConfigurationError(configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ModelWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) RegressorWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regressorWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) StorageType() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("storageType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) InitWithArchiveData(data objectivec.IObject) publicapi.MLModelAsset {
	rv := objc.SendIfResponds[publicapi.MLModelAsset](m.ID, objc.Sel("initWithArchiveData:"), data)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) InitWithResourceFactoryConfiguration(factory objectivec.IObject, configuration objectivec.IObject) publicapi.MLModelAsset {
	rv := objc.SendIfResponds[publicapi.MLModelAsset](m.ID, objc.Sel("initWithResourceFactory:configuration:"), factory, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) InitWithURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (publicapi.MLModelAsset, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithURL:configuration:error:"), url, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModelAsset{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelAssetFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) InitWithURLError(url foundation.NSURL) (publicapi.MLModelAsset, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModelAsset{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelAssetFromID(rv), nil

}

func (_MLModelAssetClass MLModelAssetClass) _modelAssetWithSpecificationDataBlobMappingError(data objectivec.IObject, mapping objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("_modelAssetWithSpecificationData:blobMapping:error:"), data, mapping, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) FetchNetworkURLFromCompiledModelAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("fetchNetworkURLFromCompiledModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) IsANESupported() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelAssetClass.class), objc.Sel("isANESupported"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetDataByLoadingBlobFileReferencesInModelSpecificationAtURLBlobMappingError(url foundation.NSURL, mapping *objc.ID) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetDataByLoadingBlobFileReferencesInModelSpecificationAtURL:blobMapping:error:"), url, unsafe.Pointer(mapping), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetDataByResolvingBlobFileReferencesIntoInMemoryValuesInModelSpecificationAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetDataByResolvingBlobFileReferencesIntoInMemoryValuesInModelSpecificationAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithSpecificationCompilerOptionsError(specification unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithSpecification:compilerOptions:error:"), specification, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithSpecificationError(specification unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithSpecification:error:"), specification, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithSpecificationDataBlobMappingError(data objectivec.IObject, mapping objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithSpecificationData:blobMapping:error:"), data, mapping, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithSpecificationDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithSpecificationData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithSpecificationURLCompilerOptionsError(url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithSpecificationURL:compilerOptions:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithSpecificationURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithSpecificationURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithURL:configuration:error:"), url, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) ModelAssetWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelAssetClass.class), objc.Sel("modelAssetWithURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) NeedsANECompilationForModelAtURLResultError(url foundation.NSURL) (bool, error) {
	var result bool
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelAssetClass.class), objc.Sel("needsANECompilationForModelAtURL:result:error:"), url, unsafe.Pointer(&result), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("needsANECompilationForModelAtURL:result:error: returned NO with nil NSError")
	}
	return result, nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) PurgeANEBinaryForModelAtURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelAssetClass.class), objc.Sel("purgeANEBinaryForModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("purgeANEBinaryForModelAtURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelAssetClass MLModelAssetClass) PurgeANEIRForModelAtURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelAssetClass.class), objc.Sel("purgeANEIRForModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("purgeANEIRForModelAtURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ArchiveData() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("archiveData"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) SetArchiveData(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setArchiveData:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) Classifier() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("classifier"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) CompiledModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compiledModelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) CompiledURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compiledURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) DescriptionVendor() IMLModelAssetDescriptionVendor {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("descriptionVendor"))
	return MLModelAssetDescriptionVendorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) LastConfiguration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("lastConfiguration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) SetLastConfiguration(value publicapi.IMLModelConfiguration) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLastConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) Model() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("model"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ModelVendor() IMLModelAssetModelVendor {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelVendor"))
	return MLModelAssetModelVendorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) Regressor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("regressor"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) ResourceFactory() IMLModelAssetResourceFactory {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("resourceFactory"))
	return MLModelAssetResourceFactoryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelAsset) StructureVendor() IMLModelAssetModelStructureVendor {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("structureVendor"))
	return MLModelAssetModelStructureVendorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ModelStructure is a synchronous wrapper around [MLModelAsset.ModelStructureWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModelAsset) ModelStructure(ctx context.Context) error {
	done := make(chan error, 1)
	m.ModelStructureWithCompletionHandler(func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
