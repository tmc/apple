// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MPSExternalMatrixMultiplication protocol.
type MPSExternalMatrixMultiplication interface {
	objectivec.IObject

	// EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset protocol.
	EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64

	// EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB protocol.
	EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64, a2 bool, b2 bool) uint64
}

// MPSExternalMatrixMultiplicationObject wraps an existing Objective-C object that conforms to the MPSExternalMatrixMultiplication protocol.
type MPSExternalMatrixMultiplicationObject struct {
	objectivec.Object
}

func (o MPSExternalMatrixMultiplicationObject) BaseObject() objectivec.Object {
	return o.Object
}

// MPSExternalMatrixMultiplicationObjectFromID constructs a [MPSExternalMatrixMultiplicationObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MPSExternalMatrixMultiplicationObjectFromID(id objc.ID) MPSExternalMatrixMultiplicationObject {
	return MPSExternalMatrixMultiplicationObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MPSExternalMatrixMultiplicationObject) EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:resultRows:resultColumns:interiorColumns:alpha:beta:A:aInfo:B:bInfo:C:cInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, size, rows, columns, columns2, alpha, beta, a, info, b, info2, c, info3, buffer2, offset)
	return rv
}
func (o MPSExternalMatrixMultiplicationObject) EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64, a2 bool, b2 bool) uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:resultRows:resultColumns:interiorColumns:alpha:beta:A:aInfo:B:bInfo:C:cInfo:predicationBuffer:predicationOffset:transA:transB:"), buffer, encoder, options, size, rows, columns, columns2, alpha, beta, a, info, b, info2, c, info3, buffer2, offset, a2, b2)
	return rv
}
