// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// EspressoBrick protocol.
type EspressoBrick interface {
	objectivec.IObject

	// ComputeDynamicOutputShape protocol.
	ComputeDynamicOutputShape(shape objectivec.IObject) objectivec.IObject

	// ComputeOnCPUWithInputTensorsOutputTensors protocol.
	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)

	// EncodeToMetalCommandBufferInputTensorsOutputTensors protocol.
	EncodeToMetalCommandBufferInputTensorsOutputTensors(buffer objectivec.IObject, tensors objectivec.IObject, tensors2 objectivec.IObject)

	// HasDynamicOutputShape protocol.
	HasDynamicOutputShape(shape uint64) bool

	// HasGPUSupport protocol.
	HasGPUSupport() bool

	// SetMappedWeightsSizeInBytes protocol.
	SetMappedWeightsSizeInBytes(weights unsafe.Pointer, bytes uint64)

	// SetupForInputShapesWithParameters protocol.
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EspressoBrickObject wraps an existing Objective-C object that conforms to the EspressoBrick protocol.
type EspressoBrickObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// EspressoBrickObjectFromID constructs a [EspressoBrickObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func EspressoBrickObjectFromID(id objc.ID) EspressoBrickObject {
	return EspressoBrickObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) ComputeDynamicOutputShape(shape objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("computeDynamicOutputShape:"), shape)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) EncodeToMetalCommandBufferInputTensorsOutputTensors(buffer objectivec.IObject, tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeToMetalCommandBuffer:inputTensors:outputTensors:"), buffer, tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) HasDynamicOutputShape(shape uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasDynamicOutputShape:"), shape)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) SetMappedWeightsSizeInBytes(weights unsafe.Pointer, bytes uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setMappedWeights:sizeInBytes:"), weights, bytes)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o EspressoBrickObject) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}
