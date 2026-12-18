// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4Compiler protocol.
type MTL4Compiler interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// NewBinaryFunctionWithDescriptorCompilerTaskOptionsError protocol.
	NewBinaryFunctionWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithDescriptorCompilerTaskOptionsError protocol.
	NewComputePipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError protocol.
	NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// NewDynamicLibraryError protocol.
	NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error)

	// NewDynamicLibraryWithURLError protocol.
	NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error)

	// NewLibraryWithDescriptorError protocol.
	NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewMachineLearningPipelineStateWithDescriptorError protocol.
	NewMachineLearningPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateBySpecializationWithDescriptorPipelineError protocol.
	NewRenderPipelineStateBySpecializationWithDescriptorPipelineError(descriptor objectivec.IObject, pipeline objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError protocol.
	NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError protocol.
	NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)

	// PipelineDataSetSerializer protocol.
	PipelineDataSetSerializer() objectivec.IObject
}

// MTL4CompilerObject wraps an existing Objective-C object that conforms to the MTL4Compiler protocol.
type MTL4CompilerObject struct {
	objectivec.Object
}

func (o MTL4CompilerObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4CompilerObjectFromID constructs a [MTL4CompilerObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4CompilerObjectFromID(id objc.ID) MTL4CompilerObject {
	return MTL4CompilerObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4CompilerObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CompilerObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTL4CompilerObject) NewBinaryFunctionWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newBinaryFunctionWithDescriptor:compilerTaskOptions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newBinaryFunctionWithDescriptor:compilerTaskOptions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newBinaryFunctionWithDescriptor:compilerTaskOptions:error:"), descriptor, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewComputePipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithDescriptor:compilerTaskOptions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithDescriptor:compilerTaskOptions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:compilerTaskOptions:error:"), descriptor, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:"), descriptor, descriptor2, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewDynamicLibraryError(library objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibrary:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibrary:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibrary:error:"), library)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewDynamicLibraryWithURLError(url foundation.NSURL) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newDynamicLibraryWithURL:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newDynamicLibraryWithURL:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newDynamicLibraryWithURL:error:"), url)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewLibraryWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newLibraryWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newLibraryWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newLibraryWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewMachineLearningPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newMachineLearningPipelineStateWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newMachineLearningPipelineStateWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newMachineLearningPipelineStateWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewRenderPipelineStateBySpecializationWithDescriptorPipelineError(descriptor objectivec.IObject, pipeline objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateBySpecializationWithDescriptor:pipeline:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateBySpecializationWithDescriptor:pipeline:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateBySpecializationWithDescriptor:pipeline:error:"), descriptor, pipeline)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewRenderPipelineStateWithDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:compilerTaskOptions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithDescriptor:compilerTaskOptions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:compilerTaskOptions:error:"), descriptor, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorCompilerTaskOptionsError(descriptor objectivec.IObject, descriptor2 objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:compilerTaskOptions:error:"), descriptor, descriptor2, options)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4CompilerObject) PipelineDataSetSerializer() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pipelineDataSetSerializer"))
	return objectivec.Object{ID: rv}
}
