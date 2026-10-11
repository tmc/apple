// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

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
type ICaptureMPSExternalNDArrayBinary interface {
	ICaptureMPSExternalPluginBase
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
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalNDArrayBinaryFromID(rv)
}
