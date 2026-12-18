// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalMatrixVectorMultiplication] class.
var (
	_CaptureMPSExternalMatrixVectorMultiplicationClass     CaptureMPSExternalMatrixVectorMultiplicationClass
	_CaptureMPSExternalMatrixVectorMultiplicationClassOnce sync.Once
)

func getCaptureMPSExternalMatrixVectorMultiplicationClass() CaptureMPSExternalMatrixVectorMultiplicationClass {
	_CaptureMPSExternalMatrixVectorMultiplicationClassOnce.Do(func() {
		_CaptureMPSExternalMatrixVectorMultiplicationClass = CaptureMPSExternalMatrixVectorMultiplicationClass{class: objc.GetClass("CaptureMPSExternalMatrixVectorMultiplication")}
	})
	return _CaptureMPSExternalMatrixVectorMultiplicationClass
}

// GetCaptureMPSExternalMatrixVectorMultiplicationClass returns the class object for CaptureMPSExternalMatrixVectorMultiplication.
func GetCaptureMPSExternalMatrixVectorMultiplicationClass() CaptureMPSExternalMatrixVectorMultiplicationClass {
	return getCaptureMPSExternalMatrixVectorMultiplicationClass()
}

type CaptureMPSExternalMatrixVectorMultiplicationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalMatrixVectorMultiplicationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalMatrixVectorMultiplicationClass) Alloc() CaptureMPSExternalMatrixVectorMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalMatrixVectorMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructure]
//   - [CaptureMPSExternalMatrixVectorMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset]
type CaptureMPSExternalMatrixVectorMultiplication struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalMatrixVectorMultiplicationFromID constructs a [CaptureMPSExternalMatrixVectorMultiplication] from an objc.ID.
func CaptureMPSExternalMatrixVectorMultiplicationFromID(id objc.ID) CaptureMPSExternalMatrixVectorMultiplication {
	return CaptureMPSExternalMatrixVectorMultiplication{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalMatrixVectorMultiplication implements ICaptureMPSExternalMatrixVectorMultiplication.
var _ ICaptureMPSExternalMatrixVectorMultiplication = CaptureMPSExternalMatrixVectorMultiplication{}

// An interface definition for the [CaptureMPSExternalMatrixVectorMultiplication] class.
//
// # Methods
//
//   - [ICaptureMPSExternalMatrixVectorMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructure]
//   - [ICaptureMPSExternalMatrixVectorMultiplication.EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset]
type ICaptureMPSExternalMatrixVectorMultiplication interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructure(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, structure unsafe.Pointer, vector objectivec.IObject, structure2 unsafe.Pointer, result objectivec.IObject, structure3 unsafe.Pointer) uint64
	EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, structure unsafe.Pointer, vector objectivec.IObject, structure2 unsafe.Pointer, result objectivec.IObject, structure3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalMatrixVectorMultiplication) Init() CaptureMPSExternalMatrixVectorMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalMatrixVectorMultiplication) Autorelease() CaptureMPSExternalMatrixVectorMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalMatrixVectorMultiplication creates a new CaptureMPSExternalMatrixVectorMultiplication instance.
func NewCaptureMPSExternalMatrixVectorMultiplication() CaptureMPSExternalMatrixVectorMultiplication {
	class := getCaptureMPSExternalMatrixVectorMultiplicationClass()
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalMatrixVectorMultiplicationWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalMatrixVectorMultiplication {
	instance := getCaptureMPSExternalMatrixVectorMultiplicationClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalMatrixVectorMultiplication{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalMatrixVectorMultiplicationFromID(rv)
}

func (c CaptureMPSExternalMatrixVectorMultiplication) EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructure(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, structure unsafe.Pointer, vector objectivec.IObject, structure2 unsafe.Pointer, result objectivec.IObject, structure3 unsafe.Pointer) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:matrix:matrixStructure:vector:vectorStructure:result:resultStructure:"), buffer, encoder, options, size, matrix, structure, vector, structure2, result, structure3)
	return rv
}
func (c CaptureMPSExternalMatrixVectorMultiplication) EncodeToCommandBufferEncoderOptionsBatchSizeMatrixMatrixStructureVectorVectorStructureResultResultStructurePredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, size uint64, matrix objectivec.IObject, structure unsafe.Pointer, vector objectivec.IObject, structure2 unsafe.Pointer, result objectivec.IObject, structure3 unsafe.Pointer, buffer2 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeToCommandBuffer:encoder:options:batchSize:matrix:matrixStructure:vector:vectorStructure:result:resultStructure:predicationBuffer:predicationOffset:"), buffer, encoder, options, size, matrix, structure, vector, structure2, result, structure3, buffer2, offset)
	return rv
}
