// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNNeuron] class.
var (
	_CaptureMPSExternalCNNNeuronClass     CaptureMPSExternalCNNNeuronClass
	_CaptureMPSExternalCNNNeuronClassOnce sync.Once
)

func getCaptureMPSExternalCNNNeuronClass() CaptureMPSExternalCNNNeuronClass {
	_CaptureMPSExternalCNNNeuronClassOnce.Do(func() {
		_CaptureMPSExternalCNNNeuronClass = CaptureMPSExternalCNNNeuronClass{class: objc.GetClass("CaptureMPSExternalCNNNeuron")}
	})
	return _CaptureMPSExternalCNNNeuronClass
}

// GetCaptureMPSExternalCNNNeuronClass returns the class object for CaptureMPSExternalCNNNeuron.
func GetCaptureMPSExternalCNNNeuronClass() CaptureMPSExternalCNNNeuronClass {
	return getCaptureMPSExternalCNNNeuronClass()
}

type CaptureMPSExternalCNNNeuronClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNNeuronClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNNeuronClass) Alloc() CaptureMPSExternalCNNNeuron {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNNeuron](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalCNNNeuron struct {
	CaptureMPSExternalCNNUnary
}

// CaptureMPSExternalCNNNeuronFromID constructs a [CaptureMPSExternalCNNNeuron] from an objc.ID.
func CaptureMPSExternalCNNNeuronFromID(id objc.ID) CaptureMPSExternalCNNNeuron {
	return CaptureMPSExternalCNNNeuron{CaptureMPSExternalCNNUnary: CaptureMPSExternalCNNUnaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNNeuron implements ICaptureMPSExternalCNNNeuron.
var _ ICaptureMPSExternalCNNNeuron = CaptureMPSExternalCNNNeuron{}

// An interface definition for the [CaptureMPSExternalCNNNeuron] class.
type ICaptureMPSExternalCNNNeuron interface {
	ICaptureMPSExternalCNNUnary
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNNeuron) Init() CaptureMPSExternalCNNNeuron {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNNeuron](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNNeuron) Autorelease() CaptureMPSExternalCNNNeuron {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNNeuron](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNNeuron creates a new CaptureMPSExternalCNNNeuron instance.
func NewCaptureMPSExternalCNNNeuron() CaptureMPSExternalCNNNeuron {
	class := getCaptureMPSExternalCNNNeuronClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNNeuron](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNNeuronWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNNeuron {
	instance := getCaptureMPSExternalCNNNeuronClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNNeuron{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNNeuronFromID(rv)
}
