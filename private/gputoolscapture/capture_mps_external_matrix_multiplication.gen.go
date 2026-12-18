// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalMatrixMultiplication] class.
var (
	_CaptureMPSExternalMatrixMultiplicationClass     CaptureMPSExternalMatrixMultiplicationClass
	_CaptureMPSExternalMatrixMultiplicationClassOnce sync.Once
)

func getCaptureMPSExternalMatrixMultiplicationClass() CaptureMPSExternalMatrixMultiplicationClass {
	_CaptureMPSExternalMatrixMultiplicationClassOnce.Do(func() {
		_CaptureMPSExternalMatrixMultiplicationClass = CaptureMPSExternalMatrixMultiplicationClass{class: objc.GetClass("CaptureMPSExternalMatrixMultiplication")}
	})
	return _CaptureMPSExternalMatrixMultiplicationClass
}

// GetCaptureMPSExternalMatrixMultiplicationClass returns the class object for CaptureMPSExternalMatrixMultiplication.
func GetCaptureMPSExternalMatrixMultiplicationClass() CaptureMPSExternalMatrixMultiplicationClass {
	return getCaptureMPSExternalMatrixMultiplicationClass()
}

type CaptureMPSExternalMatrixMultiplicationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalMatrixMultiplicationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalMatrixMultiplicationClass) Alloc() CaptureMPSExternalMatrixMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixMultiplication](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeAAInfoBBInfoCCInfo]
//   - [CaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfo]
//   - [CaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset]
//   - [CaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB]
type CaptureMPSExternalMatrixMultiplication struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalMatrixMultiplicationFromID constructs a [CaptureMPSExternalMatrixMultiplication] from an objc.ID.
func CaptureMPSExternalMatrixMultiplicationFromID(id objc.ID) CaptureMPSExternalMatrixMultiplication {
	return CaptureMPSExternalMatrixMultiplication{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalMatrixMultiplication implements ICaptureMPSExternalMatrixMultiplication.
var _ ICaptureMPSExternalMatrixMultiplication = CaptureMPSExternalMatrixMultiplication{}

// An interface definition for the [CaptureMPSExternalMatrixMultiplication] class.
//
// # Methods
//
//   - [ICaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeAAInfoBBInfoCCInfo]
//   - [ICaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfo]
//   - [ICaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset]
//   - [ICaptureMPSExternalMatrixMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB]
type ICaptureMPSExternalMatrixMultiplication interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	EncodeToCommandBufferEncoderOptionsBatchSizeAAInfoBBInfoCCInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer) uint64
	EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer) uint64
	EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64
	EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64, a2 bool, b2 bool) uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalMatrixMultiplication) Init() CaptureMPSExternalMatrixMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixMultiplication](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalMatrixMultiplication) Autorelease() CaptureMPSExternalMatrixMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixMultiplication](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalMatrixMultiplication creates a new CaptureMPSExternalMatrixMultiplication instance.
func NewCaptureMPSExternalMatrixMultiplication() CaptureMPSExternalMatrixMultiplication {
	class := getCaptureMPSExternalMatrixMultiplicationClass()
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixMultiplication](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalMatrixMultiplicationWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalMatrixMultiplication {
	instance := getCaptureMPSExternalMatrixMultiplicationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalMatrixMultiplication{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalMatrixMultiplicationFromID(rv)
}

func (c_ CaptureMPSExternalMatrixMultiplication) EncodeToCommandBufferEncoderOptionsBatchSizeAAInfoBBInfoCCInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](c_.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:A:aInfo:B:bInfo:C:cInfo:"), buffer, encoder, options, size, a, info, b, info2, c, info3)
	return rv
}
func (c_ CaptureMPSExternalMatrixMultiplication) EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfo(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](c_.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:resultRows:resultColumns:interiorColumns:alpha:beta:A:aInfo:B:bInfo:C:cInfo:"), buffer, encoder, options, size, rows, columns, columns2, alpha, beta, a, info, b, info2, c, info3)
	return rv
}
func (c_ CaptureMPSExternalMatrixMultiplication) EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c_.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:resultRows:resultColumns:interiorColumns:alpha:beta:A:aInfo:B:bInfo:C:cInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, size, rows, columns, columns2, alpha, beta, a, info, b, info2, c, info3, buffer2, offset)
	return rv
}
func (c_ CaptureMPSExternalMatrixMultiplication) EncodeToCommandBufferEncoderOptionsBatchSizeResultRowsResultColumnsInteriorColumnsAlphaBetaAAInfoBBInfoCCInfoPredicationBufferPredicationOffsetTransATransB(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, rows uint64, columns uint64, columns2 uint64, alpha float64, beta float64, a objectivec.IObject, info unsafe.Pointer, b objectivec.IObject, info2 unsafe.Pointer, c objectivec.IObject, info3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64, a2 bool, b2 bool) uint64 {
	rv := objc.SendIfResponds[uint64](c_.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:resultRows:resultColumns:interiorColumns:alpha:beta:A:aInfo:B:bInfo:C:cInfo:predicationBuffer:predicationOffset:transA:transB:"), buffer, encoder, options, size, rows, columns, columns2, alpha, beta, a, info, b, info2, c, info3, buffer2, offset, a2, b2)
	return rv
}
