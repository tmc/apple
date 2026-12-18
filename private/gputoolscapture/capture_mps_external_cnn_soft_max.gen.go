// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNSoftMax] class.
var (
	_CaptureMPSExternalCNNSoftMaxClass     CaptureMPSExternalCNNSoftMaxClass
	_CaptureMPSExternalCNNSoftMaxClassOnce sync.Once
)

func getCaptureMPSExternalCNNSoftMaxClass() CaptureMPSExternalCNNSoftMaxClass {
	_CaptureMPSExternalCNNSoftMaxClassOnce.Do(func() {
		_CaptureMPSExternalCNNSoftMaxClass = CaptureMPSExternalCNNSoftMaxClass{class: objc.GetClass("CaptureMPSExternalCNNSoftMax")}
	})
	return _CaptureMPSExternalCNNSoftMaxClass
}

// GetCaptureMPSExternalCNNSoftMaxClass returns the class object for CaptureMPSExternalCNNSoftMax.
func GetCaptureMPSExternalCNNSoftMaxClass() CaptureMPSExternalCNNSoftMaxClass {
	return getCaptureMPSExternalCNNSoftMaxClass()
}

type CaptureMPSExternalCNNSoftMaxClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNSoftMaxClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNSoftMaxClass) Alloc() CaptureMPSExternalCNNSoftMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNSoftMax](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalCNNSoftMax struct {
	CaptureMPSExternalCNNUnary
}

// CaptureMPSExternalCNNSoftMaxFromID constructs a [CaptureMPSExternalCNNSoftMax] from an objc.ID.
func CaptureMPSExternalCNNSoftMaxFromID(id objc.ID) CaptureMPSExternalCNNSoftMax {
	return CaptureMPSExternalCNNSoftMax{CaptureMPSExternalCNNUnary: CaptureMPSExternalCNNUnaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNSoftMax implements ICaptureMPSExternalCNNSoftMax.
var _ ICaptureMPSExternalCNNSoftMax = CaptureMPSExternalCNNSoftMax{}

// An interface definition for the [CaptureMPSExternalCNNSoftMax] class.
type ICaptureMPSExternalCNNSoftMax interface {
	ICaptureMPSExternalCNNUnary
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNSoftMax) Init() CaptureMPSExternalCNNSoftMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNSoftMax](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNSoftMax) Autorelease() CaptureMPSExternalCNNSoftMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNSoftMax](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNSoftMax creates a new CaptureMPSExternalCNNSoftMax instance.
func NewCaptureMPSExternalCNNSoftMax() CaptureMPSExternalCNNSoftMax {
	class := getCaptureMPSExternalCNNSoftMaxClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNSoftMax](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNSoftMaxWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNSoftMax {
	instance := getCaptureMPSExternalCNNSoftMaxClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNSoftMax{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNSoftMaxFromID(rv)
}
