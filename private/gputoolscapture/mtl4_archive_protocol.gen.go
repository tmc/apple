// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTL4Archive protocol.
type MTL4Archive interface {
	objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// NewBinaryFunctionWithDescriptorError protocol.
	NewBinaryFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError protocol.
	NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithDescriptorError protocol.
	NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError protocol.
	NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithDescriptorError protocol.
	NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)
}

// MTL4ArchiveObject wraps an existing Objective-C object that conforms to the MTL4Archive protocol.
type MTL4ArchiveObject struct {
	objectivec.Object
}

func (o MTL4ArchiveObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTL4ArchiveObjectFromID constructs a [MTL4ArchiveObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTL4ArchiveObjectFromID(id objc.ID) MTL4ArchiveObject {
	return MTL4ArchiveObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTL4ArchiveObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTL4ArchiveObject) NewBinaryFunctionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newBinaryFunctionWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newBinaryFunctionWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newBinaryFunctionWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4ArchiveObject) NewComputePipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:dynamicLinkingDescriptor:error:"), descriptor, descriptor2)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4ArchiveObject) NewComputePipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4ArchiveObject) NewRenderPipelineStateWithDescriptorDynamicLinkingDescriptorError(descriptor objectivec.IObject, descriptor2 objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:dynamicLinkingDescriptor:error:"), descriptor, descriptor2)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4ArchiveObject) NewRenderPipelineStateWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithDescriptor:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithDescriptor:error:"), descriptor)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTL4ArchiveObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}
