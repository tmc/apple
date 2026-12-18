// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalNDArrayConvolution2D] class.
var (
	_CaptureMPSExternalNDArrayConvolution2DClass     CaptureMPSExternalNDArrayConvolution2DClass
	_CaptureMPSExternalNDArrayConvolution2DClassOnce sync.Once
)

func getCaptureMPSExternalNDArrayConvolution2DClass() CaptureMPSExternalNDArrayConvolution2DClass {
	_CaptureMPSExternalNDArrayConvolution2DClassOnce.Do(func() {
		_CaptureMPSExternalNDArrayConvolution2DClass = CaptureMPSExternalNDArrayConvolution2DClass{class: objc.GetClass("CaptureMPSExternalNDArrayConvolution2D")}
	})
	return _CaptureMPSExternalNDArrayConvolution2DClass
}

// GetCaptureMPSExternalNDArrayConvolution2DClass returns the class object for CaptureMPSExternalNDArrayConvolution2D.
func GetCaptureMPSExternalNDArrayConvolution2DClass() CaptureMPSExternalNDArrayConvolution2DClass {
	return getCaptureMPSExternalNDArrayConvolution2DClass()
}

type CaptureMPSExternalNDArrayConvolution2DClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalNDArrayConvolution2DClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalNDArrayConvolution2DClass) Alloc() CaptureMPSExternalNDArrayConvolution2D {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2D](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalNDArrayConvolution2D struct {
	CaptureMPSExternalNDArrayBinary
}

// CaptureMPSExternalNDArrayConvolution2DFromID constructs a [CaptureMPSExternalNDArrayConvolution2D] from an objc.ID.
func CaptureMPSExternalNDArrayConvolution2DFromID(id objc.ID) CaptureMPSExternalNDArrayConvolution2D {
	return CaptureMPSExternalNDArrayConvolution2D{CaptureMPSExternalNDArrayBinary: CaptureMPSExternalNDArrayBinaryFromID(id)}
}

// Ensure CaptureMPSExternalNDArrayConvolution2D implements ICaptureMPSExternalNDArrayConvolution2D.
var _ ICaptureMPSExternalNDArrayConvolution2D = CaptureMPSExternalNDArrayConvolution2D{}

// An interface definition for the [CaptureMPSExternalNDArrayConvolution2D] class.
type ICaptureMPSExternalNDArrayConvolution2D interface {
	ICaptureMPSExternalNDArrayBinary
}

// Init initializes the instance.
func (c CaptureMPSExternalNDArrayConvolution2D) Init() CaptureMPSExternalNDArrayConvolution2D {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2D](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalNDArrayConvolution2D) Autorelease() CaptureMPSExternalNDArrayConvolution2D {
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2D](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalNDArrayConvolution2D creates a new CaptureMPSExternalNDArrayConvolution2D instance.
func NewCaptureMPSExternalNDArrayConvolution2D() CaptureMPSExternalNDArrayConvolution2D {
	class := getCaptureMPSExternalNDArrayConvolution2DClass()
	rv := objc.SendIfResponds[CaptureMPSExternalNDArrayConvolution2D](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalNDArrayConvolution2DWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalNDArrayConvolution2D {
	instance := getCaptureMPSExternalNDArrayConvolution2DClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithBaseObject:captureDevice:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CaptureMPSExternalNDArrayConvolution2D{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalNDArrayConvolution2DFromID(rv)
}
