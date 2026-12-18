// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSpecificationCompilerResolvingBlobFileReferences protocol.
type MLSpecificationCompilerResolvingBlobFileReferences interface {
	objectivec.IObject

	// CompileSpecificationBlobMappingToArchiveOptionsError protocol.
	CompileSpecificationBlobMappingToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSpecificationCompilerResolvingBlobFileReferencesObject wraps an existing Objective-C object that conforms to the MLSpecificationCompilerResolvingBlobFileReferences protocol.
type MLSpecificationCompilerResolvingBlobFileReferencesObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLSpecificationCompilerResolvingBlobFileReferencesObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSpecificationCompilerResolvingBlobFileReferencesObjectFromID constructs a [MLSpecificationCompilerResolvingBlobFileReferencesObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MLSpecificationCompilerResolvingBlobFileReferencesObjectFromID(id objc.ID) MLSpecificationCompilerResolvingBlobFileReferencesObject {
	return MLSpecificationCompilerResolvingBlobFileReferencesObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o MLSpecificationCompilerResolvingBlobFileReferencesObject) CompileSpecificationBlobMappingToArchiveOptionsError(specification unsafe.Pointer, mapping objectivec.IObject, archive unsafe.Pointer, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("compileSpecification:blobMapping:toArchive:options:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "compileSpecification:blobMapping:toArchive:options:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("compileSpecification:blobMapping:toArchive:options:error:"), specification, mapping, archive, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
