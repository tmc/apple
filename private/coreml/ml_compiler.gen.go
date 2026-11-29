// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCompiler] class.
var (
	_MLCompilerClass     MLCompilerClass
	_MLCompilerClassOnce sync.Once
)

func getMLCompilerClass() MLCompilerClass {
	_MLCompilerClassOnce.Do(func() {
		_MLCompilerClass = MLCompilerClass{class: objc.GetClass("MLCompiler")}
	})
	return _MLCompilerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCompilerClass returns the class object for MLCompiler.
func GetMLCompilerClass() MLCompilerClass {
	return getMLCompilerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCompilerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCompilerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCompilerClass) Alloc() MLCompiler {
	rv := objc.SendIfResponds[MLCompiler](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCompiler struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCompilerFromID constructs a [MLCompiler] from an objc.ID.
func MLCompilerFromID(id objc.ID) MLCompiler {
	return MLCompiler{objectivec.Object{ID: id}}
}

// Ensure MLCompiler implements IMLCompiler.
var _ IMLCompiler = MLCompiler{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCompiler] class.
type IMLCompiler interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCompiler) Init() MLCompiler {
	rv := objc.SendIfResponds[MLCompiler](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCompiler) Autorelease() MLCompiler {
	rv := objc.SendIfResponds[MLCompiler](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCompiler creates a new MLCompiler instance.
func NewMLCompiler() MLCompiler {
	class := getMLCompilerClass()
	rv := objc.SendIfResponds[MLCompiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_MLCompilerClass MLCompilerClass) _compileSpecificationBlobMappingToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("_compileSpecification:blobMapping:toArchive:options:error:"), specification, mapping, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLCompilerClass MLCompilerClass) _compileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError(url foundation.NSURL, url2 foundation.NSURL, name objectivec.IObject, description objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("_compileSpecificationAtURL:toURL:compiledModelName:overridingModelDescription:options:error:"), url, url2, name, description, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// CompileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError is an exported wrapper for the private method _compileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError.
func (_MLCompilerClass MLCompilerClass) CompileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError(url foundation.NSURL, url2 foundation.NSURL, name objectivec.IObject, description objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_compileSpecificationAtURL:toURL:compiledModelName:overridingModelDescription:options:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_compileSpecificationAtURL:toURL:compiledModelName:overridingModelDescription:options:error:"}
		return nil, err
	}
	return _MLCompilerClass._compileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError(url, url2, name, description, options)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCompileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError reports whether the receiver responds to the private selector _compileSpecificationAtURL:toURL:compiledModelName:overridingModelDescription:options:error:.
func (_MLCompilerClass MLCompilerClass) CanCompileSpecificationAtURLToURLCompiledModelNameOverridingModelDescriptionOptionsError() bool {
	return objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_compileSpecificationAtURL:toURL:compiledModelName:overridingModelDescription:options:error:"))
}
func (_MLCompilerClass MLCompilerClass) _loadSpecificationAtURLToError(url foundation.NSURL, to unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("_loadSpecificationAtURL:to:error:"), url, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_loadSpecificationAtURL:to:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// LoadSpecificationAtURLToError is an exported wrapper for the private method _loadSpecificationAtURLToError.
func (_MLCompilerClass MLCompilerClass) LoadSpecificationAtURLToError(url foundation.NSURL, to unsafe.Pointer) (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_loadSpecificationAtURL:to:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_loadSpecificationAtURL:to:error:"}
		return false, err
	}
	return _MLCompilerClass._loadSpecificationAtURLToError(url, to)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanLoadSpecificationAtURLToError reports whether the receiver responds to the private selector _loadSpecificationAtURL:to:error:.
func (_MLCompilerClass MLCompilerClass) CanLoadSpecificationAtURLToError() bool {
	return objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_loadSpecificationAtURL:to:error:"))
}
func (_MLCompilerClass MLCompilerClass) _updateFeaturesWithFeatures(features unsafe.Pointer, features2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_MLCompilerClass.class), objc.Sel("_updateFeatures:withFeatures:"), features, features2)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UpdateFeaturesWithFeatures is an exported wrapper for the private method _updateFeaturesWithFeatures.
func (_MLCompilerClass MLCompilerClass) UpdateFeaturesWithFeatures(features unsafe.Pointer, features2 objectivec.IObject) error {
	if !objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_updateFeatures:withFeatures:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateFeatures:withFeatures:"}
		return err
	}
	_MLCompilerClass._updateFeaturesWithFeatures(features, features2)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUpdateFeaturesWithFeatures reports whether the receiver responds to the private selector _updateFeatures:withFeatures:.
func (_MLCompilerClass MLCompilerClass) CanUpdateFeaturesWithFeatures() bool {
	return objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_updateFeatures:withFeatures:"))
}
func (_MLCompilerClass MLCompilerClass) _updateMetadataWithMetadata(metadata unsafe.Pointer, metadata2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_MLCompilerClass.class), objc.Sel("_updateMetadata:withMetadata:"), metadata, metadata2)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UpdateMetadataWithMetadata is an exported wrapper for the private method _updateMetadataWithMetadata.
func (_MLCompilerClass MLCompilerClass) UpdateMetadataWithMetadata(metadata unsafe.Pointer, metadata2 objectivec.IObject) error {
	if !objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_updateMetadata:withMetadata:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateMetadata:withMetadata:"}
		return err
	}
	_MLCompilerClass._updateMetadataWithMetadata(metadata, metadata2)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUpdateMetadataWithMetadata reports whether the receiver responds to the private selector _updateMetadata:withMetadata:.
func (_MLCompilerClass MLCompilerClass) CanUpdateMetadataWithMetadata() bool {
	return objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_updateMetadata:withMetadata:"))
}
func (_MLCompilerClass MLCompilerClass) _updateSpecificationWithModelDescription(specification unsafe.Pointer, description objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_MLCompilerClass.class), objc.Sel("_updateSpecification:withModelDescription:"), specification, description)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UpdateSpecificationWithModelDescription is an exported wrapper for the private method _updateSpecificationWithModelDescription.
func (_MLCompilerClass MLCompilerClass) UpdateSpecificationWithModelDescription(specification unsafe.Pointer, description objectivec.IObject) error {
	if !objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_updateSpecification:withModelDescription:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateSpecification:withModelDescription:"}
		return err
	}
	_MLCompilerClass._updateSpecificationWithModelDescription(specification, description)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUpdateSpecificationWithModelDescription reports whether the receiver responds to the private selector _updateSpecification:withModelDescription:.
func (_MLCompilerClass MLCompilerClass) CanUpdateSpecificationWithModelDescription() bool {
	return objc.RespondsToSelector(objc.ID(_MLCompilerClass.class), objc.Sel("_updateSpecification:withModelDescription:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) AddMLProgramToCompiledModelAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("addMLProgramToCompiledModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) AddMLProgramToCompiledModelAtURLWithCompilationModeDryRunOarchiveForModelCompilationCompilerEventError(url foundation.NSURL, mode int32, run bool, compilation unsafe.Pointer, event objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("addMLProgramToCompiledModelAtURL:withCompilationMode:dryRun:oarchiveForModelCompilation:compilerEvent:error:"), url, mode, run, compilation, event, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CanAddMLProgramToCompiledModelAtURL(url foundation.NSURL) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("canAddMLProgramToCompiledModelAtURL:"), url)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompileModelAtURLToURLOptionsError(url foundation.NSURL, url2 foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compileModelAtURL:toURL:options:error:"), url, url2, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompileSpecificationBlobMappingCompilerClassToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, class objc.Class, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compileSpecification:blobMapping:compilerClass:toArchive:options:error:"), specification, mapping, class, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompileSpecificationBlobMappingToArchiveOptionsCompilerEventError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject, event objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compileSpecification:blobMapping:toArchive:options:compilerEvent:error:"), specification, mapping, archive, options, event, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompileSpecificationBlobMappingToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compileSpecification:blobMapping:toArchive:options:error:"), specification, mapping, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompileSpecificationToArchiveOptionsError(specification unsafe.Pointer, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compileSpecification:toArchive:options:error:"), specification, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompileSpecificationAtURLToURLOptionsError(url foundation.NSURL, url2 foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compileSpecificationAtURL:toURL:options:error:"), url, url2, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompiledVersionForModelAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compiledVersionForModelAtURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompiledVersionForSpecificationOptionsError(specification unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compiledVersionForSpecification:options:error:"), specification, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) CompiledVersionForSpecificationAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("compiledVersionForSpecificationAtURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) ContentsOfDirectoryAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("contentsOfDirectoryAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) EncryptCompiledModelAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("encryptCompiledModelAtURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("encryptCompiledModelAtURL:options:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) EncryptFileAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("encryptFileAtURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("encryptFileAtURL:options:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) FillCompilerEventWithMetadataFromModelAtError(event objectivec.IObject, at objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("fillCompilerEvent:withMetadataFromModelAt:error:"), event, at, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("fillCompilerEvent:withMetadataFromModelAt:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) FingerprintSpecificationAtURLToArchiveHashError(url foundation.NSURL, archive unsafe.Pointer, hash objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("fingerprintSpecificationAtURL:toArchive:hash:error:"), url, archive, hash, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("fingerprintSpecificationAtURL:toArchive:hash:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) HashSpecificationAtURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("hashSpecificationAtURL:"), url)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) StoreEncryptionInfoInCompiledArchiveOptionsError(archive unsafe.Pointer, options objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLCompilerClass.class), objc.Sel("storeEncryptionInfoInCompiledArchive:options:error:"), archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("storeEncryptionInfoInCompiledArchive:options:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCompilerClass MLCompilerClass) VersionInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCompilerClass.class), objc.Sel("versionInfo"))
	return objectivec.Object{ID: rv}
}
