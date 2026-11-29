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

// The class instance for the [MLPipelineCompiler] class.
var (
	_MLPipelineCompilerClass     MLPipelineCompilerClass
	_MLPipelineCompilerClassOnce sync.Once
)

func getMLPipelineCompilerClass() MLPipelineCompilerClass {
	_MLPipelineCompilerClassOnce.Do(func() {
		_MLPipelineCompilerClass = MLPipelineCompilerClass{class: objc.GetClass("MLPipelineCompiler")}
	})
	return _MLPipelineCompilerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPipelineCompilerClass returns the class object for MLPipelineCompiler.
func GetMLPipelineCompilerClass() MLPipelineCompilerClass {
	return getMLPipelineCompilerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineCompilerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPipelineCompilerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPipelineCompilerClass) Alloc() MLPipelineCompiler {
	rv := objc.SendIfResponds[MLPipelineCompiler](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineCompiler struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineCompilerFromID constructs a [MLPipelineCompiler] from an objc.ID.
func MLPipelineCompilerFromID(id objc.ID) MLPipelineCompiler {
	return MLPipelineCompiler{objectivec.Object{ID: id}}
}

// Ensure MLPipelineCompiler implements IMLPipelineCompiler.
var _ IMLPipelineCompiler = MLPipelineCompiler{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPipelineCompiler] class.
type IMLPipelineCompiler interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPipelineCompiler) Init() MLPipelineCompiler {
	rv := objc.SendIfResponds[MLPipelineCompiler](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPipelineCompiler) Autorelease() MLPipelineCompiler {
	rv := objc.SendIfResponds[MLPipelineCompiler](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPipelineCompiler creates a new MLPipelineCompiler instance.
func NewMLPipelineCompiler() MLPipelineCompiler {
	class := getMLPipelineCompilerClass()
	rv := objc.SendIfResponds[MLPipelineCompiler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (_MLPipelineCompilerClass MLPipelineCompilerClass) _archiveCustomModelNamesTo(names unsafe.Pointer, to unsafe.Pointer) {
	objc.SendIfResponds[struct{}](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archiveCustomModelNames:to:"), names, to)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ArchiveCustomModelNamesTo is an exported wrapper for the private method _archiveCustomModelNamesTo.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) ArchiveCustomModelNamesTo(names unsafe.Pointer, to unsafe.Pointer) error {
	if !objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archiveCustomModelNames:to:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archiveCustomModelNames:to:"}
		return err
	}
	_MLPipelineCompilerClass._archiveCustomModelNamesTo(names, to)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanArchiveCustomModelNamesTo reports whether the receiver responds to the private selector _archiveCustomModelNames:to:.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CanArchiveCustomModelNamesTo() bool {
	return objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archiveCustomModelNames:to:"))
}
func (_MLPipelineCompilerClass MLPipelineCompilerClass) _archivePipelineModelDetailsFromToArchiveError(from unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archivePipelineModelDetailsFrom:toArchive:error:"), from, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_archivePipelineModelDetailsFrom:toArchive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// ArchivePipelineModelDetailsFromToArchiveError is an exported wrapper for the private method _archivePipelineModelDetailsFromToArchiveError.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) ArchivePipelineModelDetailsFromToArchiveError(from unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archivePipelineModelDetailsFrom:toArchive:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archivePipelineModelDetailsFrom:toArchive:error:"}
		return false, err
	}
	return _MLPipelineCompilerClass._archivePipelineModelDetailsFromToArchiveError(from, archive)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanArchivePipelineModelDetailsFromToArchiveError reports whether the receiver responds to the private selector _archivePipelineModelDetailsFrom:toArchive:error:.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CanArchivePipelineModelDetailsFromToArchiveError() bool {
	return objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archivePipelineModelDetailsFrom:toArchive:error:"))
}
func (_MLPipelineCompilerClass MLPipelineCompilerClass) _archivePipelineUpdateParameterForModelsToUpdatable(models unsafe.Pointer, to unsafe.Pointer, updatable bool) {
	objc.SendIfResponds[struct{}](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archivePipelineUpdateParameterForModels:to:updatable:"), models, to, updatable)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ArchivePipelineUpdateParameterForModelsToUpdatable is an exported wrapper for the private method _archivePipelineUpdateParameterForModelsToUpdatable.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) ArchivePipelineUpdateParameterForModelsToUpdatable(models unsafe.Pointer, to unsafe.Pointer, updatable bool) error {
	if !objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archivePipelineUpdateParameterForModels:to:updatable:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_archivePipelineUpdateParameterForModels:to:updatable:"}
		return err
	}
	_MLPipelineCompilerClass._archivePipelineUpdateParameterForModelsToUpdatable(models, to, updatable)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanArchivePipelineUpdateParameterForModelsToUpdatable reports whether the receiver responds to the private selector _archivePipelineUpdateParameterForModels:to:updatable:.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CanArchivePipelineUpdateParameterForModelsToUpdatable() bool {
	return objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_archivePipelineUpdateParameterForModels:to:updatable:"))
}
func (_MLPipelineCompilerClass MLPipelineCompilerClass) _compileSpecificationBlobMappingToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_compileSpecification:blobMapping:toArchive:options:error:"), specification, mapping, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (_MLPipelineCompilerClass MLPipelineCompilerClass) _compileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError(pipeline unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject, updatable bool, tracking objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_compileWithModelsInPipeline:blobMapping:toArchive:options:updatable:osSizeTracking:error:"), pipeline, mapping, archive, options, updatable, tracking, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// CompileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError is an exported wrapper for the private method _compileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CompileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError(pipeline unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject, updatable bool, tracking objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_compileWithModelsInPipeline:blobMapping:toArchive:options:updatable:osSizeTracking:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_compileWithModelsInPipeline:blobMapping:toArchive:options:updatable:osSizeTracking:error:"}
		return nil, err
	}
	return _MLPipelineCompilerClass._compileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError(pipeline, mapping, archive, options, updatable, tracking)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCompileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError reports whether the receiver responds to the private selector _compileWithModelsInPipeline:blobMapping:toArchive:options:updatable:osSizeTracking:error:.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CanCompileWithModelsInPipelineBlobMappingToArchiveOptionsUpdatableOsSizeTrackingError() bool {
	return objc.RespondsToSelector(objc.ID(_MLPipelineCompilerClass.class), objc.Sel("_compileWithModelsInPipeline:blobMapping:toArchive:options:updatable:osSizeTracking:error:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CompileSpecificationBlobMappingToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("compileSpecification:blobMapping:toArchive:options:error:"), specification, mapping, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CompileSpecificationToArchiveOptionsError(specification unsafe.Pointer, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("compileSpecification:toArchive:options:error:"), specification, archive, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineCompilerClass MLPipelineCompilerClass) CompiledVersionForSpecificationOptionsError(specification unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineCompilerClass.class), objc.Sel("compiledVersionForSpecification:options:error:"), specification, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
