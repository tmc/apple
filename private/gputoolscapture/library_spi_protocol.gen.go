// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLLibrarySPI protocol.
type MTLLibrarySPI interface {
	objectivec.IObject

	// BitcodeData protocol.
	BitcodeData() objectivec.IObject

	// ExternFunctionNames protocol.
	ExternFunctionNames() objectivec.IObject

	// LibraryIdentifier protocol.
	LibraryIdentifier() objectivec.IObject

	// NewExternFunctionWithName protocol.
	NewExternFunctionWithName(name objectivec.IObject) objectivec.IObject

	// NewFunctionWithDescriptorDestinationArchiveError protocol.
	NewFunctionWithDescriptorDestinationArchiveError(descriptor objectivec.IObject, archive objectivec.IObject) (objectivec.IObject, error)

	// NewFunctionWithNameConstantValuesFunctionCacheError protocol.
	NewFunctionWithNameConstantValuesFunctionCacheError(name objectivec.IObject, values objectivec.IObject, cache objectivec.IObject) (objectivec.IObject, error)

	// NewFunctionWithNameConstantValuesPipelineLibraryError protocol.
	NewFunctionWithNameConstantValuesPipelineLibraryError(name objectivec.IObject, values objectivec.IObject, library objectivec.IObject) (objectivec.IObject, error)

	// OverrideTriple protocol.
	OverrideTriple() objectivec.IObject

	// SerializeToURLError protocol.
	SerializeToURLError(url foundation.NSURL) (bool, error)

	// SetOverrideTriple protocol.
	SetOverrideTriple(triple objectivec.IObject)

	// SetShaderValidationEnabled protocol.
	SetShaderValidationEnabled(enabled bool)

	// ShaderValidationEnabled protocol.
	ShaderValidationEnabled() bool
}

// MTLLibrarySPIObject wraps an existing Objective-C object that conforms to the MTLLibrarySPI protocol.
type MTLLibrarySPIObject struct {
	objectivec.Object
}

func (o MTLLibrarySPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLLibrarySPIObjectFromID constructs a [MTLLibrarySPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLLibrarySPIObjectFromID(id objc.ID) MTLLibrarySPIObject {
	return MTLLibrarySPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLLibrarySPIObject) BitcodeData() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("bitcodeData"))
	return objectivec.Object{ID: rv}
}
func (o MTLLibrarySPIObject) ExternFunctionNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("externFunctionNames"))
	return objectivec.Object{ID: rv}
}
func (o MTLLibrarySPIObject) LibraryIdentifier() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("libraryIdentifier"))
	return objectivec.Object{ID: rv}
}
func (o MTLLibrarySPIObject) NewExternFunctionWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newExternFunctionWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (o MTLLibrarySPIObject) NewFunctionWithDescriptorDestinationArchiveError(descriptor objectivec.IObject, archive objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newFunctionWithDescriptor:destinationArchive:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newFunctionWithDescriptor:destinationArchive:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newFunctionWithDescriptor:destinationArchive:error:"), descriptor, archive)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLLibrarySPIObject) NewFunctionWithNameConstantValuesFunctionCacheError(name objectivec.IObject, values objectivec.IObject, cache objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newFunctionWithName:constantValues:functionCache:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newFunctionWithName:constantValues:functionCache:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newFunctionWithName:constantValues:functionCache:error:"), name, values, cache)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLLibrarySPIObject) NewFunctionWithNameConstantValuesPipelineLibraryError(name objectivec.IObject, values objectivec.IObject, library objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newFunctionWithName:constantValues:pipelineLibrary:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newFunctionWithName:constantValues:pipelineLibrary:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newFunctionWithName:constantValues:pipelineLibrary:error:"), name, values, library)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLLibrarySPIObject) OverrideTriple() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("overrideTriple"))
	return objectivec.Object{ID: rv}
}
func (o MTLLibrarySPIObject) SerializeToURLError(url foundation.NSURL) (bool, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("serializeToURL:error:")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "serializeToURL:error:"}
	}
	rv, err := objc.SendWithError[bool](o.ID, objc.Sel("serializeToURL:error:"), url)
	if err != nil {
		return false, err
	}
	return rv, nil
}
func (o MTLLibrarySPIObject) SetOverrideTriple(triple objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setOverrideTriple:"), triple)
}
func (o MTLLibrarySPIObject) SetShaderValidationEnabled(enabled bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setShaderValidationEnabled:"), enabled)
}
func (o MTLLibrarySPIObject) ShaderValidationEnabled() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("shaderValidationEnabled"))
	return rv
}
