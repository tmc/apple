// Code generated from Apple documentation for MetalPerformanceShaders. DO NOT EDIT.

package metalperformanceshaders

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
)

// The class instance for the [MPSCNNNeuronPower] class.
var (
	_MPSCNNNeuronPowerClass     MPSCNNNeuronPowerClass
	_MPSCNNNeuronPowerClassOnce sync.Once
)

func getMPSCNNNeuronPowerClass() MPSCNNNeuronPowerClass {
	_MPSCNNNeuronPowerClassOnce.Do(func() {
		_MPSCNNNeuronPowerClass = MPSCNNNeuronPowerClass{class: objc.GetClass("MPSCNNNeuronPower")}
	})
	return _MPSCNNNeuronPowerClass
}

// GetMPSCNNNeuronPowerClass returns the class object for MPSCNNNeuronPower.
func GetMPSCNNNeuronPowerClass() MPSCNNNeuronPowerClass {
	return getMPSCNNNeuronPowerClass()
}

type MPSCNNNeuronPowerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MPSCNNNeuronPowerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MPSCNNNeuronPowerClass) Alloc() MPSCNNNeuronPower {
	rv := objc.Send[MPSCNNNeuronPower](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// A power neuron filter.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuronPower
type MPSCNNNeuronPower struct {
	MPSCNNNeuron
}

// MPSCNNNeuronPowerFromID constructs a [MPSCNNNeuronPower] from an objc.ID.
//
// A power neuron filter.
func MPSCNNNeuronPowerFromID(id objc.ID) MPSCNNNeuronPower {
	return MPSCNNNeuronPower{MPSCNNNeuron: MPSCNNNeuronFromID(id)}
}

// NOTE: MPSCNNNeuronPower adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [MPSCNNNeuronPower] class.
//
// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuronPower
type IMPSCNNNeuronPower interface {
	IMPSCNNNeuron
}

// Init initializes the instance.
func (c MPSCNNNeuronPower) Init() MPSCNNNeuronPower {
	rv := objc.Send[MPSCNNNeuronPower](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c MPSCNNNeuronPower) Autorelease() MPSCNNNeuronPower {
	rv := objc.Send[MPSCNNNeuronPower](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewMPSCNNNeuronPower creates a new MPSCNNNeuronPower instance.
func NewMPSCNNNeuronPower() MPSCNNNeuronPower {
	class := getMPSCNNNeuronPowerClass()
	rv := objc.Send[MPSCNNNeuronPower](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: use NewMPSCNNNeuronPower instead.
var NewCNNNeuronPower = NewMPSCNNNeuronPower

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSKernel/init(coder:)
func NewMPSCNNNeuronPowerWithCoder(aDecoder foundation.INSCoder) MPSCNNNeuronPower {
	instance := getMPSCNNNeuronPowerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:"), aDecoder)
	return MPSCNNNeuronPowerFromID(rv)
}

// Deprecated: use NewMPSCNNNeuronPowerWithCoder instead.
var NewCNNNeuronPowerWithCoder = NewMPSCNNNeuronPowerWithCoder

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuron/init(coder:device:)
func NewMPSCNNNeuronPowerWithCoderDevice(aDecoder foundation.INSCoder, device metal.MTLDevice) MPSCNNNeuronPower {
	instance := getMPSCNNNeuronPowerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithCoder:device:"), aDecoder, device)
	return MPSCNNNeuronPowerFromID(rv)
}

// Deprecated: use NewMPSCNNNeuronPowerWithCoderDevice instead.
var NewCNNNeuronPowerWithCoderDevice = NewMPSCNNNeuronPowerWithCoderDevice

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNKernel/init(device:)
func NewMPSCNNNeuronPowerWithDevice(device metal.MTLDevice) MPSCNNNeuronPower {
	instance := getMPSCNNNeuronPowerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:"), device)
	return MPSCNNNeuronPowerFromID(rv)
}

// Deprecated: use NewMPSCNNNeuronPowerWithDevice instead.
var NewCNNNeuronPowerWithDevice = NewMPSCNNNeuronPowerWithDevice

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuronPower/init(device:a:b:c:)
func NewMPSCNNNeuronPowerWithDeviceABC(device metal.MTLDevice, a float32, b float32, c float32) MPSCNNNeuronPower {
	instance := getMPSCNNNeuronPowerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:a:b:c:"), device, a, b, c)
	return MPSCNNNeuronPowerFromID(rv)
}

// Deprecated: use NewMPSCNNNeuronPowerWithDeviceABC instead.
var NewCNNNeuronPowerWithDeviceABC = NewMPSCNNNeuronPowerWithDeviceABC

// See: https://developer.apple.com/documentation/MetalPerformanceShaders/MPSCNNNeuron/init(device:neuronDescriptor:)
func NewMPSCNNNeuronPowerWithDeviceNeuronDescriptor(device metal.MTLDevice, neuronDescriptor IMPSNNNeuronDescriptor) MPSCNNNeuronPower {
	instance := getMPSCNNNeuronPowerClass().Alloc()
	rv := objc.Send[objc.ID](instance.ID, objc.Sel("initWithDevice:neuronDescriptor:"), device, neuronDescriptor)
	return MPSCNNNeuronPowerFromID(rv)
}

// Deprecated: use NewMPSCNNNeuronPowerWithDeviceNeuronDescriptor instead.
var NewCNNNeuronPowerWithDeviceNeuronDescriptor = NewMPSCNNNeuronPowerWithDeviceNeuronDescriptor
