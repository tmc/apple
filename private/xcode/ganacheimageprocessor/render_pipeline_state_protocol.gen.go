// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLRenderPipelineState protocol.
type MTLRenderPipelineState interface {
	objectivec.IObject

	// FunctionHandleWithNameStage protocol.
	FunctionHandleWithNameStage(name objectivec.IObject, stage uint64) objectivec.IObject

	// FunctionHandleWithBinaryFunctionStage protocol.
	FunctionHandleWithBinaryFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject

	// NewRenderPipelineStateWithBinaryFunctionsError protocol.
	NewRenderPipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)

	// NewRenderPipelineDescriptorForSpecialization protocol.
	NewRenderPipelineDescriptorForSpecialization() objectivec.IObject

	// ImageblockMemoryLengthForDimensions protocol.
	ImageblockMemoryLengthForDimensions(dimensions unsafe.Pointer) uint64

	// FunctionHandleWithFunctionStage protocol.
	FunctionHandleWithFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject

	// NewVisibleFunctionTableWithDescriptorStage protocol.
	NewVisibleFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject

	// NewIntersectionFunctionTableWithDescriptorStage protocol.
	NewIntersectionFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject

	// NewRenderPipelineStateWithAdditionalBinaryFunctionsError protocol.
	NewRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)
}

// MTLRenderPipelineStateObject wraps an existing Objective-C object that conforms to the MTLRenderPipelineState protocol.
type MTLRenderPipelineStateObject struct {
	objectivec.Object
}

func (o MTLRenderPipelineStateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLRenderPipelineStateObjectFromID constructs a [MTLRenderPipelineStateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLRenderPipelineStateObjectFromID(id objc.ID) MTLRenderPipelineStateObject {
	return MTLRenderPipelineStateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLRenderPipelineStateObject) FunctionHandleWithNameStage(name objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithName:stage:"), name, stage)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateObject) FunctionHandleWithBinaryFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithBinaryFunction:stage:"), function, stage)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateObject) NewRenderPipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithBinaryFunctions:error:"), functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLRenderPipelineStateObject) NewRenderPipelineDescriptorForSpecialization() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newRenderPipelineDescriptorForSpecialization"))
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateObject) ImageblockMemoryLengthForDimensions(dimensions unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("imageblockMemoryLengthForDimensions:"), dimensions)
	return rv
}
func (o MTLRenderPipelineStateObject) FunctionHandleWithFunctionStage(function objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithFunction:stage:"), function, stage)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateObject) NewVisibleFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableWithDescriptor:stage:"), descriptor, stage)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateObject) NewIntersectionFunctionTableWithDescriptorStage(descriptor objectivec.IObject, stage uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIntersectionFunctionTableWithDescriptor:stage:"), descriptor, stage)
	return objectivec.Object{ID: rv}
}
func (o MTLRenderPipelineStateObject) NewRenderPipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newRenderPipelineStateWithAdditionalBinaryFunctions:error:"), functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
