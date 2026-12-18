// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalNDArrayBinary] class.
var (
	_CaptureMPSExternalNDArrayBinaryClass     CaptureMPSExternalNDArrayBinaryClass
	_CaptureMPSExternalNDArrayBinaryClassOnce sync.Once
)

func getCaptureMPSExternalNDArrayBinaryClass() CaptureMPSExternalNDArrayBinaryClass {
	_CaptureMPSExternalNDArrayBinaryClassOnce.Do(func() {
		_CaptureMPSExternalNDArrayBinaryClass = CaptureMPSExternalNDArrayBinaryClass{class: objc.GetClass("CaptureMPSExternalNDArrayBinary")}
	})
	return _CaptureMPSExternalNDArrayBinaryClass
}

// GetCaptureMPSExternalNDArrayBinaryClass returns the class object for CaptureMPSExternalNDArrayBinary.
func GetCaptureMPSExternalNDArrayBinaryClass() CaptureMPSExternalNDArrayBinaryClass {
	return getCaptureMPSExternalNDArrayBinaryClass()
}

type CaptureMPSExternalNDArrayBinaryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalNDArrayBinaryClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalNDArrayBinaryClass) Alloc() CaptureMPSExternalNDArrayBinary {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinary](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalNDArrayBinary.EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset]
type CaptureMPSExternalNDArrayBinary struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalNDArrayBinaryFromID constructs a [CaptureMPSExternalNDArrayBinary] from an objc.ID.
func CaptureMPSExternalNDArrayBinaryFromID(id objc.ID) CaptureMPSExternalNDArrayBinary {
	return CaptureMPSExternalNDArrayBinary{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalNDArrayBinary implements ICaptureMPSExternalNDArrayBinary.
var _ ICaptureMPSExternalNDArrayBinary = CaptureMPSExternalNDArrayBinary{}

// An interface definition for the [CaptureMPSExternalNDArrayBinary] class.
//
// # Methods
//
//   - [ICaptureMPSExternalNDArrayBinary.EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset]
type ICaptureMPSExternalNDArrayBinary interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, buffer5 objectivec.IObject, offset uint64) uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalNDArrayBinary) Init() CaptureMPSExternalNDArrayBinary {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinary](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalNDArrayBinary) Autorelease() CaptureMPSExternalNDArrayBinary {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinary](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalNDArrayBinary creates a new CaptureMPSExternalNDArrayBinary instance.
func NewCaptureMPSExternalNDArrayBinary() CaptureMPSExternalNDArrayBinary {
	class := getCaptureMPSExternalNDArrayBinaryClass()
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayBinary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalNDArrayBinaryWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalNDArrayBinary {
	instance := getCaptureMPSExternalNDArrayBinaryClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalNDArrayBinary{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalNDArrayBinaryFromID(rv)
}

func (c CaptureMPSExternalNDArrayBinary) EncodeToCommandBufferEncoderOptionsPluginOptionsPrimaryBufferPrimaryInfoSecondaryBufferSecondaryInfoDestinationBufferDestinationInfoPredicationBufferPredicationOffset(buffer objectivec.IObject, encoder objectivec.IObject, options uint64, options2 uint64, buffer2 objectivec.IObject, info unsafe.Pointer, buffer3 objectivec.IObject, info2 unsafe.Pointer, buffer4 objectivec.IObject, info3 unsafe.Pointer, buffer5 objectivec.IObject, offset uint64) uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("encodeToCommandBuffer:encoder:options:pluginOptions:primaryBuffer:primaryInfo:secondaryBuffer:secondaryInfo:destinationBuffer:destinationInfo:predicationBuffer:predicationOffset:"), buffer, encoder, options, options2, buffer2, info, buffer3, info2, buffer4, info3, buffer5, offset)
	return rv
}
