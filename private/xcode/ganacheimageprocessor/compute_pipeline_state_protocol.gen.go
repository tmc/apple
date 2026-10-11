// Code generated from Apple documentation for ganacheimageprocessor. DO NOT EDIT.

package ganacheimageprocessor

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLComputePipelineState protocol.
type MTLComputePipelineState interface {
	objectivec.IObject

	// FunctionHandleWithName protocol.
	FunctionHandleWithName(name objectivec.IObject) objectivec.IObject

	// FunctionHandleWithBinaryFunction protocol.
	FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject

	// NewComputePipelineStateWithBinaryFunctionsError protocol.
	NewComputePipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)

	// ImageblockMemoryLengthForDimensions protocol.
	ImageblockMemoryLengthForDimensions(dimensions unsafe.Pointer) uint64

	// FunctionHandleWithFunction protocol.
	FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject

	// NewComputePipelineStateWithAdditionalBinaryFunctionsError protocol.
	NewComputePipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error)

	// NewVisibleFunctionTableWithDescriptor protocol.
	NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject

	// NewIntersectionFunctionTableWithDescriptor protocol.
	NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject
}

// MTLComputePipelineStateObject wraps an existing Objective-C object that conforms to the MTLComputePipelineState protocol.
type MTLComputePipelineStateObject struct {
	objectivec.Object
}

func (o MTLComputePipelineStateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLComputePipelineStateObjectFromID constructs a [MTLComputePipelineStateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLComputePipelineStateObjectFromID(id objc.ID) MTLComputePipelineStateObject {
	return MTLComputePipelineStateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLComputePipelineStateObject) FunctionHandleWithName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithName:"), name)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateObject) FunctionHandleWithBinaryFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithBinaryFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateObject) NewComputePipelineStateWithBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithBinaryFunctions:error:"), functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLComputePipelineStateObject) ImageblockMemoryLengthForDimensions(dimensions unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("imageblockMemoryLengthForDimensions:"), dimensions)
	return rv
}
func (o MTLComputePipelineStateObject) FunctionHandleWithFunction(function objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("functionHandleWithFunction:"), function)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateObject) NewComputePipelineStateWithAdditionalBinaryFunctionsError(functions objectivec.IObject) (objectivec.IObject, error) {
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("newComputePipelineStateWithAdditionalBinaryFunctions:error:"), functions)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o MTLComputePipelineStateObject) NewVisibleFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newVisibleFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
func (o MTLComputePipelineStateObject) NewIntersectionFunctionTableWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newIntersectionFunctionTableWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}
