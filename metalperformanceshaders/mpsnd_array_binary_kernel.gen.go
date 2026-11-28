// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
)

// The class instance for the [MPSNDArrayBinaryKernel] class.
var (
	_MPSNDArrayBinaryKernelClass     MPSNDArrayBinaryKernelClass
	_MPSNDArrayBinaryKernelClassOnce sync.Once
)

func getMPSNDArrayBinaryKernelClass() MPSNDArrayBinaryKernelClass {
	_MPSNDArrayBinaryKernelClassOnce.Do(func() {
		_MPSNDArrayBinaryKernelClass = MPSNDArrayBinaryKernelClass{class: objc.GetClass("MPSNDArrayBinaryKernel")}
	})
	return _MPSNDArrayBinaryKernelClass
}

// GetMPSNDArrayBinaryKernelClass returns the class object for MPSNDArrayBinaryKernel.
func GetMPSNDArrayBinaryKernelClass() MPSNDArrayBinaryKernelClass {
	return getMPSNDArrayBinaryKernelClass()
}

type MPSNDArrayBinaryKernelClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MPSNDArrayBinaryKernelClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MPSNDArrayBinaryKernelClass) Alloc() MPSNDArrayBinaryKernel {
	rv := objc.Send[MPSNDArrayBinaryKernel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Instance Properties
//
//   - [MPSNDArrayBinaryKernel.PrimaryDilationRates]
//   - [MPSNDArrayBinaryKernel.PrimaryEdgeMode]
//   - [MPSNDArrayBinaryKernel.PrimaryKernelSizes]
//   - [MPSNDArrayBinaryKernel.PrimaryOffsets]
//   - [MPSNDArrayBinaryKernel.PrimaryStrides]
//   - [MPSNDArrayBinaryKernel.SecondaryDilationRates]
//   - [MPSNDArrayBinaryKernel.SecondaryEdgeMode]
//   - [MPSNDArrayBinaryKernel.SecondaryKernelSizes]
//   - [MPSNDArrayBinaryKernel.SecondaryOffsets]
//   - [MPSNDArrayBinaryKernel.SecondaryStrides]
//
// # Instance Methods
//
//   - [MPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArray]
//   - [MPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayDestinationArray]
//   - [MPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateDestinationArray]
//   - [MPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateOutputStateIsTemporary]
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel
type MPSNDArrayBinaryKernel struct {
	MPSNDArrayMultiaryKernel
}

// MPSNDArrayBinaryKernelFromID constructs a [MPSNDArrayBinaryKernel] from an objc.ID.
func MPSNDArrayBinaryKernelFromID(id objc.ID) MPSNDArrayBinaryKernel {
	return MPSNDArrayBinaryKernel{MPSNDArrayMultiaryKernel: MPSNDArrayMultiaryKernelFromID(id)}
}

// NOTE: MPSNDArrayBinaryKernel adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MPSNDArrayBinaryKernel] class.
//
// # Instance Properties
//
//   - [IMPSNDArrayBinaryKernel.PrimaryDilationRates]
//   - [IMPSNDArrayBinaryKernel.PrimaryEdgeMode]
//   - [IMPSNDArrayBinaryKernel.PrimaryKernelSizes]
//   - [IMPSNDArrayBinaryKernel.PrimaryOffsets]
//   - [IMPSNDArrayBinaryKernel.PrimaryStrides]
//   - [IMPSNDArrayBinaryKernel.SecondaryDilationRates]
//   - [IMPSNDArrayBinaryKernel.SecondaryEdgeMode]
//   - [IMPSNDArrayBinaryKernel.SecondaryKernelSizes]
//   - [IMPSNDArrayBinaryKernel.SecondaryOffsets]
//   - [IMPSNDArrayBinaryKernel.SecondaryStrides]
//
// # Instance Methods
//
//   - [IMPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArray]
//   - [IMPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayDestinationArray]
//   - [IMPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateDestinationArray]
//   - [IMPSNDArrayBinaryKernel.EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateOutputStateIsTemporary]
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel
type IMPSNDArrayBinaryKernel interface {
	IMPSNDArrayMultiaryKernel

	// Topic: Instance Properties

	PrimaryDilationRates() MPSNDArraySizes
	PrimaryEdgeMode() MPSImageEdgeMode
	PrimaryKernelSizes() MPSNDArraySizes
	PrimaryOffsets() MPSNDArrayOffsets
	PrimaryStrides() MPSNDArrayOffsets
	SecondaryDilationRates() MPSNDArraySizes
	SecondaryEdgeMode() MPSImageEdgeMode
	SecondaryKernelSizes() MPSNDArraySizes
	SecondaryOffsets() MPSNDArrayOffsets
	SecondaryStrides() MPSNDArrayOffsets

	// Topic: Instance Methods

	EncodeToCommandBufferPrimarySourceArraySecondarySourceArray(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray) IMPSNDArray
	EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayDestinationArray(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray, destination IMPSNDArray)
	EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateDestinationArray(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray, outGradientState IMPSState, destination IMPSNDArray)
	EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateOutputStateIsTemporary(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray, outGradientState *objc.ID, outputStateIsTemporary bool) IMPSNDArray
}

// Init initializes the instance.
func (n MPSNDArrayBinaryKernel) Init() MPSNDArrayBinaryKernel {
	rv := objc.Send[MPSNDArrayBinaryKernel](n.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (n MPSNDArrayBinaryKernel) Autorelease() MPSNDArrayBinaryKernel {
	rv := objc.Send[MPSNDArrayBinaryKernel](n.ID, objc.Sel("autorelease"))
	return rv
}

// NewMPSNDArrayBinaryKernel creates a new MPSNDArrayBinaryKernel instance.
func NewMPSNDArrayBinaryKernel() MPSNDArrayBinaryKernel {
	class := getMPSNDArrayBinaryKernelClass()
	rv := objc.Send[MPSNDArrayBinaryKernel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMPSNDArrayBinaryKernel] instead.
//
//go:fix inline
func NewNDArrayBinaryKernel() MPSNDArrayBinaryKernel {
	return NewMPSNDArrayBinaryKernel()
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSKernel/init(coder:)
func NewMPSNDArrayBinaryKernelWithCoder(aDecoder foundation.INSCoder) MPSNDArrayBinaryKernel {
	instance := getMPSNDArrayBinaryKernelClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), aDecoder)
	return MPSNDArrayBinaryKernelFromID(rv)
}

// Deprecated: Use [NewMPSNDArrayBinaryKernelWithCoder] instead.
//
//go:fix inline
func NewNDArrayBinaryKernelWithCoder(aDecoder foundation.INSCoder) MPSNDArrayBinaryKernel {
	return NewMPSNDArrayBinaryKernelWithCoder(aDecoder)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/init(coder:device:)
func NewMPSNDArrayBinaryKernelWithCoderDevice(coder foundation.INSCoder, device metal.MTLDevice) MPSNDArrayBinaryKernel {
	instance := getMPSNDArrayBinaryKernelClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:device:"), coder, device)
	return MPSNDArrayBinaryKernelFromID(rv)
}

// Deprecated: Use [NewMPSNDArrayBinaryKernelWithCoderDevice] instead.
//
//go:fix inline
func NewNDArrayBinaryKernelWithCoderDevice(coder foundation.INSCoder, device metal.MTLDevice) MPSNDArrayBinaryKernel {
	return NewMPSNDArrayBinaryKernelWithCoderDevice(coder, device)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/init(device:)
func NewMPSNDArrayBinaryKernelWithDevice(device metal.MTLDevice) MPSNDArrayBinaryKernel {
	instance := getMPSNDArrayBinaryKernelClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return MPSNDArrayBinaryKernelFromID(rv)
}

// Deprecated: Use [NewMPSNDArrayBinaryKernelWithDevice] instead.
//
//go:fix inline
func NewNDArrayBinaryKernelWithDevice(device metal.MTLDevice) MPSNDArrayBinaryKernel {
	return NewMPSNDArrayBinaryKernelWithDevice(device)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayMultiaryKernel/init(device:sourceCount:)
func NewMPSNDArrayBinaryKernelWithDeviceSourceCount(device metal.MTLDevice, count uint) MPSNDArrayBinaryKernel {
	instance := getMPSNDArrayBinaryKernelClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:sourceCount:"), device, count)
	return MPSNDArrayBinaryKernelFromID(rv)
}

// Deprecated: Use [NewMPSNDArrayBinaryKernelWithDeviceSourceCount] instead.
//
//go:fix inline
func NewNDArrayBinaryKernelWithDeviceSourceCount(device metal.MTLDevice, count uint) MPSNDArrayBinaryKernel {
	return NewMPSNDArrayBinaryKernelWithDeviceSourceCount(device, count)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/encode(to:primarySourceArray:secondarySourceArray:)
func (n MPSNDArrayBinaryKernel) EncodeToCommandBufferPrimarySourceArraySecondarySourceArray(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray) IMPSNDArray {
	rv := objc.Send[objc.ID](n.ID, objc.Sel("encodeToCommandBuffer:primarySourceArray:secondarySourceArray:"), cmdBuf, primarySourceArray, secondarySourceArray)
	return MPSNDArrayFromID(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/encode(to:primarySourceArray:secondarySourceArray:destinationArray:)
func (n MPSNDArrayBinaryKernel) EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayDestinationArray(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray, destination IMPSNDArray) {
	objc.Send[struct{}](n.ID, objc.Sel("encodeToCommandBuffer:primarySourceArray:secondarySourceArray:destinationArray:"), cmdBuf, primarySourceArray, secondarySourceArray, destination)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/encode(to:primarySourceArray:secondarySourceArray:resultState:destinationArray:)
func (n MPSNDArrayBinaryKernel) EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateDestinationArray(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray, outGradientState IMPSState, destination IMPSNDArray) {
	objc.Send[struct{}](n.ID, objc.Sel("encodeToCommandBuffer:primarySourceArray:secondarySourceArray:resultState:destinationArray:"), cmdBuf, primarySourceArray, secondarySourceArray, outGradientState, destination)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/encode(to:primarySourceArray:secondarySourceArray:resultState:outputStateIsTemporary:)
func (n MPSNDArrayBinaryKernel) EncodeToCommandBufferPrimarySourceArraySecondarySourceArrayResultStateOutputStateIsTemporary(cmdBuf metal.MTLCommandBuffer, primarySourceArray IMPSNDArray, secondarySourceArray IMPSNDArray, outGradientState *objc.ID, outputStateIsTemporary bool) IMPSNDArray {
	rv := objc.Send[objc.ID](n.ID, objc.Sel("encodeToCommandBuffer:primarySourceArray:secondarySourceArray:resultState:outputStateIsTemporary:"), cmdBuf, primarySourceArray, secondarySourceArray, unsafe.Pointer(outGradientState), outputStateIsTemporary)
	return MPSNDArrayFromID(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/primaryDilationRates
func (n MPSNDArrayBinaryKernel) PrimaryDilationRates() MPSNDArraySizes {
	rv := objc.Send[MPSNDArraySizes](n.ID, objc.Sel("primaryDilationRates"))
	return MPSNDArraySizes(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/primaryEdgeMode
func (n MPSNDArrayBinaryKernel) PrimaryEdgeMode() MPSImageEdgeMode {
	rv := objc.Send[MPSImageEdgeMode](n.ID, objc.Sel("primaryEdgeMode"))
	return MPSImageEdgeMode(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/primaryKernelSizes
func (n MPSNDArrayBinaryKernel) PrimaryKernelSizes() MPSNDArraySizes {
	rv := objc.Send[MPSNDArraySizes](n.ID, objc.Sel("primaryKernelSizes"))
	return MPSNDArraySizes(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/primaryOffsets
func (n MPSNDArrayBinaryKernel) PrimaryOffsets() MPSNDArrayOffsets {
	rv := objc.Send[MPSNDArrayOffsets](n.ID, objc.Sel("primaryOffsets"))
	return MPSNDArrayOffsets(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/primaryStrides
func (n MPSNDArrayBinaryKernel) PrimaryStrides() MPSNDArrayOffsets {
	rv := objc.Send[MPSNDArrayOffsets](n.ID, objc.Sel("primaryStrides"))
	return MPSNDArrayOffsets(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/secondaryDilationRates
func (n MPSNDArrayBinaryKernel) SecondaryDilationRates() MPSNDArraySizes {
	rv := objc.Send[MPSNDArraySizes](n.ID, objc.Sel("secondaryDilationRates"))
	return MPSNDArraySizes(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/secondaryEdgeMode
func (n MPSNDArrayBinaryKernel) SecondaryEdgeMode() MPSImageEdgeMode {
	rv := objc.Send[MPSImageEdgeMode](n.ID, objc.Sel("secondaryEdgeMode"))
	return MPSImageEdgeMode(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/secondaryKernelSizes
func (n MPSNDArrayBinaryKernel) SecondaryKernelSizes() MPSNDArraySizes {
	rv := objc.Send[MPSNDArraySizes](n.ID, objc.Sel("secondaryKernelSizes"))
	return MPSNDArraySizes(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/secondaryOffsets
func (n MPSNDArrayBinaryKernel) SecondaryOffsets() MPSNDArrayOffsets {
	rv := objc.Send[MPSNDArrayOffsets](n.ID, objc.Sel("secondaryOffsets"))
	return MPSNDArrayOffsets(rv)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSNDArrayBinaryKernel/secondaryStrides
func (n MPSNDArrayBinaryKernel) SecondaryStrides() MPSNDArrayOffsets {
	rv := objc.Send[MPSNDArrayOffsets](n.ID, objc.Sel("secondaryStrides"))
	return MPSNDArrayOffsets(rv)
}
