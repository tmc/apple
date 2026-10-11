// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalMatrixFullyConnected] class.
var (
	_CaptureMPSExternalMatrixFullyConnectedClass     CaptureMPSExternalMatrixFullyConnectedClass
	_CaptureMPSExternalMatrixFullyConnectedClassOnce sync.Once
)

func getCaptureMPSExternalMatrixFullyConnectedClass() CaptureMPSExternalMatrixFullyConnectedClass {
	_CaptureMPSExternalMatrixFullyConnectedClassOnce.Do(func() {
		_CaptureMPSExternalMatrixFullyConnectedClass = CaptureMPSExternalMatrixFullyConnectedClass{class: objc.GetClass("CaptureMPSExternalMatrixFullyConnected")}
	})
	return _CaptureMPSExternalMatrixFullyConnectedClass
}

// GetCaptureMPSExternalMatrixFullyConnectedClass returns the class object for CaptureMPSExternalMatrixFullyConnected.
func GetCaptureMPSExternalMatrixFullyConnectedClass() CaptureMPSExternalMatrixFullyConnectedClass {
	return getCaptureMPSExternalMatrixFullyConnectedClass()
}

type CaptureMPSExternalMatrixFullyConnectedClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalMatrixFullyConnectedClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalMatrixFullyConnectedClass) Alloc() CaptureMPSExternalMatrixFullyConnected {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalMatrixFullyConnected struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalMatrixFullyConnectedFromID constructs a [CaptureMPSExternalMatrixFullyConnected] from an objc.ID.
func CaptureMPSExternalMatrixFullyConnectedFromID(id objc.ID) CaptureMPSExternalMatrixFullyConnected {
	return CaptureMPSExternalMatrixFullyConnected{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalMatrixFullyConnected implements ICaptureMPSExternalMatrixFullyConnected.
var _ ICaptureMPSExternalMatrixFullyConnected = CaptureMPSExternalMatrixFullyConnected{}

// An interface definition for the [CaptureMPSExternalMatrixFullyConnected] class.
type ICaptureMPSExternalMatrixFullyConnected interface {
	ICaptureMPSExternalPluginBase
}

// Init initializes the instance.
func (c CaptureMPSExternalMatrixFullyConnected) Init() CaptureMPSExternalMatrixFullyConnected {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalMatrixFullyConnected) Autorelease() CaptureMPSExternalMatrixFullyConnected {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalMatrixFullyConnected creates a new CaptureMPSExternalMatrixFullyConnected instance.
func NewCaptureMPSExternalMatrixFullyConnected() CaptureMPSExternalMatrixFullyConnected {
	class := getCaptureMPSExternalMatrixFullyConnectedClass()
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixFullyConnected](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalMatrixFullyConnectedWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalMatrixFullyConnected {
	instance := getCaptureMPSExternalMatrixFullyConnectedClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalMatrixFullyConnectedFromID(rv)
}
