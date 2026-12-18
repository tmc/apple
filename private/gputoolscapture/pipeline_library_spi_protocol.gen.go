// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLPipelineLibrarySPI protocol.
type MTLPipelineLibrarySPI interface {
	objectivec.IObject

	// Device protocol.
	Device() objectivec.IObject

	// DisableRunTimeCompilation protocol.
	DisableRunTimeCompilation() bool

	// FunctionCache protocol.
	FunctionCache() objectivec.IObject

	// Label protocol.
	Label() objectivec.IObject

	// MetallibPaths protocol.
	MetallibPaths() objectivec.IObject

	// NewComputePipelineDescriptorWithNameError protocol.
	NewComputePipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error)

	// NewComputePipelineStateWithNameOptionsReflectionError protocol.
	NewComputePipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)

	// NewRenderPipelineDescriptorWithNameError protocol.
	NewRenderPipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineStateWithNameOptionsReflectionError protocol.
	NewRenderPipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error)

	// PipelineCache protocol.
	PipelineCache() objectivec.IObject

	// PipelineNames protocol.
	PipelineNames() objectivec.IObject

	// SetDisableRunTimeCompilation protocol.
	SetDisableRunTimeCompilation(compilation bool)

	// SetLabel protocol.
	SetLabel(label objectivec.IObject)
}

// MTLPipelineLibrarySPIObject wraps an existing Objective-C object that conforms to the MTLPipelineLibrarySPI protocol.
type MTLPipelineLibrarySPIObject struct {
	objectivec.Object
}

func (o MTLPipelineLibrarySPIObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLPipelineLibrarySPIObjectFromID constructs a [MTLPipelineLibrarySPIObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLPipelineLibrarySPIObjectFromID(id objc.ID) MTLPipelineLibrarySPIObject {
	return MTLPipelineLibrarySPIObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLPipelineLibrarySPIObject) Device() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("device"))
	return objectivec.Object{ID: rv}
}
func (o MTLPipelineLibrarySPIObject) DisableRunTimeCompilation() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("disableRunTimeCompilation"))
	return rv
}
func (o MTLPipelineLibrarySPIObject) FunctionCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionCache"))
	return objectivec.Object{ID: rv}
}
func (o MTLPipelineLibrarySPIObject) Label() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("label"))
	return objectivec.Object{ID: rv}
}
func (o MTLPipelineLibrarySPIObject) MetallibPaths() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("metallibPaths"))
	return objectivec.Object{ID: rv}
}
func (o MTLPipelineLibrarySPIObject) NewComputePipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineDescriptorWithName:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineDescriptorWithName:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineDescriptorWithName:error:"), name)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLPipelineLibrarySPIObject) NewComputePipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newComputePipelineStateWithName:options:reflection:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newComputePipelineStateWithName:options:reflection:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithName:options:reflection:error:"), name, options, unsafe.Pointer(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLPipelineLibrarySPIObject) NewRenderPipelineDescriptorWithNameError(name objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineDescriptorWithName:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineDescriptorWithName:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineDescriptorWithName:error:"), name)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLPipelineLibrarySPIObject) NewRenderPipelineStateWithNameOptionsReflectionError(name objectivec.IObject, options uint64, reflection *objc.ID) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("newRenderPipelineStateWithName:options:reflection:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "newRenderPipelineStateWithName:options:reflection:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithName:options:reflection:error:"), name, options, unsafe.Pointer(reflection))
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLPipelineLibrarySPIObject) PipelineCache() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pipelineCache"))
	return objectivec.Object{ID: rv}
}
func (o MTLPipelineLibrarySPIObject) PipelineNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("pipelineNames"))
	return objectivec.Object{ID: rv}
}
func (o MTLPipelineLibrarySPIObject) SetDisableRunTimeCompilation(compilation bool) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setDisableRunTimeCompilation:"), compilation)
}
func (o MTLPipelineLibrarySPIObject) SetLabel(label objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setLabel:"), label)
}
