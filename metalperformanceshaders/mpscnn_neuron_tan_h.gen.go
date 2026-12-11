// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
)

// The class instance for the [MPSCNNNeuronTanH] class.
var (
	_MPSCNNNeuronTanHClass     MPSCNNNeuronTanHClass
	_MPSCNNNeuronTanHClassOnce sync.Once
)

func getMPSCNNNeuronTanHClass() MPSCNNNeuronTanHClass {
	_MPSCNNNeuronTanHClassOnce.Do(func() {
		_MPSCNNNeuronTanHClass = MPSCNNNeuronTanHClass{class: objc.GetClass("MPSCNNNeuronTanH")}
	})
	return _MPSCNNNeuronTanHClass
}

// GetMPSCNNNeuronTanHClass returns the class object for MPSCNNNeuronTanH.
func GetMPSCNNNeuronTanHClass() MPSCNNNeuronTanHClass {
	return getMPSCNNNeuronTanHClass()
}

type MPSCNNNeuronTanHClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MPSCNNNeuronTanHClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MPSCNNNeuronTanHClass) Alloc() MPSCNNNeuronTanH {
	rv := objc.Send[MPSCNNNeuronTanH](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// A hyperbolic tangent neuron filter.
//
// # Overview
//
// For each pixel in an image, the filter applies the following function:
//
// [media-2903548]
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuronTanH
type MPSCNNNeuronTanH struct {
	MPSCNNNeuron
}

// MPSCNNNeuronTanHFromID constructs a [MPSCNNNeuronTanH] from an objc.ID.
//
// A hyperbolic tangent neuron filter.
func MPSCNNNeuronTanHFromID(id objc.ID) MPSCNNNeuronTanH {
	return MPSCNNNeuronTanH{MPSCNNNeuron: MPSCNNNeuronFromID(id)}
}

// NOTE: MPSCNNNeuronTanH adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MPSCNNNeuronTanH] class.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuronTanH
type IMPSCNNNeuronTanH interface {
	IMPSCNNNeuron
}

// Init initializes the instance.
func (c MPSCNNNeuronTanH) Init() MPSCNNNeuronTanH {
	rv := objc.Send[MPSCNNNeuronTanH](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c MPSCNNNeuronTanH) Autorelease() MPSCNNNeuronTanH {
	rv := objc.Send[MPSCNNNeuronTanH](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewMPSCNNNeuronTanH creates a new MPSCNNNeuronTanH instance.
func NewMPSCNNNeuronTanH() MPSCNNNeuronTanH {
	class := getMPSCNNNeuronTanHClass()
	rv := objc.Send[MPSCNNNeuronTanH](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewMPSCNNNeuronTanH] instead.
//
//go:fix inline
func NewCNNNeuronTanH() MPSCNNNeuronTanH {
	return NewMPSCNNNeuronTanH()
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSKernel/init(coder:)
func NewMPSCNNNeuronTanHWithCoder(aDecoder foundation.INSCoder) MPSCNNNeuronTanH {
	instance := getMPSCNNNeuronTanHClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), aDecoder)
	return MPSCNNNeuronTanHFromID(rv)
}

// Deprecated: Use [NewMPSCNNNeuronTanHWithCoder] instead.
//
//go:fix inline
func NewCNNNeuronTanHWithCoder(aDecoder foundation.INSCoder) MPSCNNNeuronTanH {
	return NewMPSCNNNeuronTanHWithCoder(aDecoder)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuron/init(coder:device:)
func NewMPSCNNNeuronTanHWithCoderDevice(aDecoder foundation.INSCoder, device metal.MTLDevice) MPSCNNNeuronTanH {
	instance := getMPSCNNNeuronTanHClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:device:"), aDecoder, device)
	return MPSCNNNeuronTanHFromID(rv)
}

// Deprecated: Use [NewMPSCNNNeuronTanHWithCoderDevice] instead.
//
//go:fix inline
func NewCNNNeuronTanHWithCoderDevice(aDecoder foundation.INSCoder, device metal.MTLDevice) MPSCNNNeuronTanH {
	return NewMPSCNNNeuronTanHWithCoderDevice(aDecoder, device)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNKernel/init(device:)
func NewMPSCNNNeuronTanHWithDevice(device metal.MTLDevice) MPSCNNNeuronTanH {
	instance := getMPSCNNNeuronTanHClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return MPSCNNNeuronTanHFromID(rv)
}

// Deprecated: Use [NewMPSCNNNeuronTanHWithDevice] instead.
//
//go:fix inline
func NewCNNNeuronTanHWithDevice(device metal.MTLDevice) MPSCNNNeuronTanH {
	return NewMPSCNNNeuronTanHWithDevice(device)
}

// Initializes a hyperbolic tangent neuron filter.
//
// device: The device the filter will run on.
//
// a: The “a” variable of the filter function.
//
// b: The “b” variable of the filter function.
//
// # Return Value
//
// A valid [MPSCNNNeuronTanH] object or `nil`, if failure.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuronTanH/init(device:a:b:)
func NewMPSCNNNeuronTanHWithDeviceAB(device metal.MTLDevice, a float32, b float32) MPSCNNNeuronTanH {
	instance := getMPSCNNNeuronTanHClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:a:b:"), device, a, b)
	return MPSCNNNeuronTanHFromID(rv)
}

// Deprecated: Use [NewMPSCNNNeuronTanHWithDeviceAB] instead.
//
//go:fix inline
func NewCNNNeuronTanHWithDeviceAB(device metal.MTLDevice, a float32, b float32) MPSCNNNeuronTanH {
	return NewMPSCNNNeuronTanHWithDeviceAB(device, a, b)
}

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuron/init(device:neuronDescriptor:)
func NewMPSCNNNeuronTanHWithDeviceNeuronDescriptor(device metal.MTLDevice, neuronDescriptor IMPSNNNeuronDescriptor) MPSCNNNeuronTanH {
	instance := getMPSCNNNeuronTanHClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:neuronDescriptor:"), device, neuronDescriptor)
	return MPSCNNNeuronTanHFromID(rv)
}

// Deprecated: Use [NewMPSCNNNeuronTanHWithDeviceNeuronDescriptor] instead.
//
//go:fix inline
func NewCNNNeuronTanHWithDeviceNeuronDescriptor(device metal.MTLDevice, neuronDescriptor IMPSNNNeuronDescriptor) MPSCNNNeuronTanH {
	return NewMPSCNNNeuronTanHWithDeviceNeuronDescriptor(device, neuronDescriptor)
}
