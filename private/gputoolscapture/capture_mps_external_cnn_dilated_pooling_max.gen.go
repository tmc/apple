// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNDilatedPoolingMax] class.
var (
	_CaptureMPSExternalCNNDilatedPoolingMaxClass     CaptureMPSExternalCNNDilatedPoolingMaxClass
	_CaptureMPSExternalCNNDilatedPoolingMaxClassOnce sync.Once
)

func getCaptureMPSExternalCNNDilatedPoolingMaxClass() CaptureMPSExternalCNNDilatedPoolingMaxClass {
	_CaptureMPSExternalCNNDilatedPoolingMaxClassOnce.Do(func() {
		_CaptureMPSExternalCNNDilatedPoolingMaxClass = CaptureMPSExternalCNNDilatedPoolingMaxClass{class: objc.GetClass("CaptureMPSExternalCNNDilatedPoolingMax")}
	})
	return _CaptureMPSExternalCNNDilatedPoolingMaxClass
}

// GetCaptureMPSExternalCNNDilatedPoolingMaxClass returns the class object for CaptureMPSExternalCNNDilatedPoolingMax.
func GetCaptureMPSExternalCNNDilatedPoolingMaxClass() CaptureMPSExternalCNNDilatedPoolingMaxClass {
	return getCaptureMPSExternalCNNDilatedPoolingMaxClass()
}

type CaptureMPSExternalCNNDilatedPoolingMaxClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNDilatedPoolingMaxClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNDilatedPoolingMaxClass) Alloc() CaptureMPSExternalCNNDilatedPoolingMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNDilatedPoolingMax](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalCNNDilatedPoolingMax struct {
	CaptureMPSExternalCNNUnary
}

// CaptureMPSExternalCNNDilatedPoolingMaxFromID constructs a [CaptureMPSExternalCNNDilatedPoolingMax] from an objc.ID.
func CaptureMPSExternalCNNDilatedPoolingMaxFromID(id objc.ID) CaptureMPSExternalCNNDilatedPoolingMax {
	return CaptureMPSExternalCNNDilatedPoolingMax{CaptureMPSExternalCNNUnary: CaptureMPSExternalCNNUnaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNDilatedPoolingMax implements ICaptureMPSExternalCNNDilatedPoolingMax.
var _ ICaptureMPSExternalCNNDilatedPoolingMax = CaptureMPSExternalCNNDilatedPoolingMax{}

// An interface definition for the [CaptureMPSExternalCNNDilatedPoolingMax] class.
type ICaptureMPSExternalCNNDilatedPoolingMax interface {
	ICaptureMPSExternalCNNUnary
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNDilatedPoolingMax) Init() CaptureMPSExternalCNNDilatedPoolingMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNDilatedPoolingMax](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNDilatedPoolingMax) Autorelease() CaptureMPSExternalCNNDilatedPoolingMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNDilatedPoolingMax](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNDilatedPoolingMax creates a new CaptureMPSExternalCNNDilatedPoolingMax instance.
func NewCaptureMPSExternalCNNDilatedPoolingMax() CaptureMPSExternalCNNDilatedPoolingMax {
	class := getCaptureMPSExternalCNNDilatedPoolingMaxClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNDilatedPoolingMax](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNDilatedPoolingMaxWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNDilatedPoolingMax {
	instance := getCaptureMPSExternalCNNDilatedPoolingMaxClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNDilatedPoolingMax{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNDilatedPoolingMaxFromID(rv)
}
