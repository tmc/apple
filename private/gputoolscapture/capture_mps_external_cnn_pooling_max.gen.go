// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNPoolingMax] class.
var (
	_CaptureMPSExternalCNNPoolingMaxClass     CaptureMPSExternalCNNPoolingMaxClass
	_CaptureMPSExternalCNNPoolingMaxClassOnce sync.Once
)

func getCaptureMPSExternalCNNPoolingMaxClass() CaptureMPSExternalCNNPoolingMaxClass {
	_CaptureMPSExternalCNNPoolingMaxClassOnce.Do(func() {
		_CaptureMPSExternalCNNPoolingMaxClass = CaptureMPSExternalCNNPoolingMaxClass{class: objc.GetClass("CaptureMPSExternalCNNPoolingMax")}
	})
	return _CaptureMPSExternalCNNPoolingMaxClass
}

// GetCaptureMPSExternalCNNPoolingMaxClass returns the class object for CaptureMPSExternalCNNPoolingMax.
func GetCaptureMPSExternalCNNPoolingMaxClass() CaptureMPSExternalCNNPoolingMaxClass {
	return getCaptureMPSExternalCNNPoolingMaxClass()
}

type CaptureMPSExternalCNNPoolingMaxClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNPoolingMaxClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNPoolingMaxClass) Alloc() CaptureMPSExternalCNNPoolingMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingMax](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalCNNPoolingMax struct {
	CaptureMPSExternalCNNUnary
}

// CaptureMPSExternalCNNPoolingMaxFromID constructs a [CaptureMPSExternalCNNPoolingMax] from an objc.ID.
func CaptureMPSExternalCNNPoolingMaxFromID(id objc.ID) CaptureMPSExternalCNNPoolingMax {
	return CaptureMPSExternalCNNPoolingMax{CaptureMPSExternalCNNUnary: CaptureMPSExternalCNNUnaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNPoolingMax implements ICaptureMPSExternalCNNPoolingMax.
var _ ICaptureMPSExternalCNNPoolingMax = CaptureMPSExternalCNNPoolingMax{}

// An interface definition for the [CaptureMPSExternalCNNPoolingMax] class.
type ICaptureMPSExternalCNNPoolingMax interface {
	ICaptureMPSExternalCNNUnary
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNPoolingMax) Init() CaptureMPSExternalCNNPoolingMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingMax](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNPoolingMax) Autorelease() CaptureMPSExternalCNNPoolingMax {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingMax](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNPoolingMax creates a new CaptureMPSExternalCNNPoolingMax instance.
func NewCaptureMPSExternalCNNPoolingMax() CaptureMPSExternalCNNPoolingMax {
	class := getCaptureMPSExternalCNNPoolingMaxClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingMax](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNPoolingMaxWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNPoolingMax {
	instance := getCaptureMPSExternalCNNPoolingMaxClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalCNNPoolingMax{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNPoolingMaxFromID(rv)
}
