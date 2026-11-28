// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalMatrixVectorMultiplication protocol.
type MPSExternalMatrixVectorMultiplication interface {
	objectivec.IObject

	// EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset protocol.
	EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, structure unsafe.Pointer, vector objectivec.IObject, structure2 unsafe.Pointer, result objectivec.IObject, structure3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64
}

// MPSExternalMatrixVectorMultiplicationObject wraps an existing Objective-C object that conforms to the MPSExternalMatrixVectorMultiplication protocol.
type MPSExternalMatrixVectorMultiplicationObject struct {
	objectivec.Object
}

func (o MPSExternalMatrixVectorMultiplicationObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalMatrixVectorMultiplicationObjectFromID constructs a [MPSExternalMatrixVectorMultiplicationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalMatrixVectorMultiplicationObjectFromID(id objc.ID) MPSExternalMatrixVectorMultiplicationObject {
	return MPSExternalMatrixVectorMultiplicationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalMatrixVectorMultiplicationObject) EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, structure unsafe.Pointer, vector objectivec.IObject, structure2 unsafe.Pointer, result objectivec.IObject, structure3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:matrix:matrixStructure:vector:vectorStructure:result:resultStructure:predicationBuffer:predicationOffset:"), buffer, encoder, options, size, matrix, structure, vector, structure2, result, structure3, buffer2, offset)
	return rv
}
