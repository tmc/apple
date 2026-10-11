// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNPoolingAverage] class.
var (
	_CaptureMPSExternalCNNPoolingAverageClass     CaptureMPSExternalCNNPoolingAverageClass
	_CaptureMPSExternalCNNPoolingAverageClassOnce sync.Once
)

func getCaptureMPSExternalCNNPoolingAverageClass() CaptureMPSExternalCNNPoolingAverageClass {
	_CaptureMPSExternalCNNPoolingAverageClassOnce.Do(func() {
		_CaptureMPSExternalCNNPoolingAverageClass = CaptureMPSExternalCNNPoolingAverageClass{class: objc.GetClass("CaptureMPSExternalCNNPoolingAverage")}
	})
	return _CaptureMPSExternalCNNPoolingAverageClass
}

// GetCaptureMPSExternalCNNPoolingAverageClass returns the class object for CaptureMPSExternalCNNPoolingAverage.
func GetCaptureMPSExternalCNNPoolingAverageClass() CaptureMPSExternalCNNPoolingAverageClass {
	return getCaptureMPSExternalCNNPoolingAverageClass()
}

type CaptureMPSExternalCNNPoolingAverageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNPoolingAverageClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNPoolingAverageClass) Alloc() CaptureMPSExternalCNNPoolingAverage {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingAverage](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalCNNPoolingAverage struct {
	CaptureMPSExternalCNNUnary
}

// CaptureMPSExternalCNNPoolingAverageFromID constructs a [CaptureMPSExternalCNNPoolingAverage] from an objc.ID.
func CaptureMPSExternalCNNPoolingAverageFromID(id objc.ID) CaptureMPSExternalCNNPoolingAverage {
	return CaptureMPSExternalCNNPoolingAverage{CaptureMPSExternalCNNUnary: CaptureMPSExternalCNNUnaryFromID(id)}
}

// Ensure CaptureMPSExternalCNNPoolingAverage implements ICaptureMPSExternalCNNPoolingAverage.
var _ ICaptureMPSExternalCNNPoolingAverage = CaptureMPSExternalCNNPoolingAverage{}

// An interface definition for the [CaptureMPSExternalCNNPoolingAverage] class.
type ICaptureMPSExternalCNNPoolingAverage interface {
	ICaptureMPSExternalCNNUnary
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNPoolingAverage) Init() CaptureMPSExternalCNNPoolingAverage {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingAverage](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNPoolingAverage) Autorelease() CaptureMPSExternalCNNPoolingAverage {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingAverage](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNPoolingAverage creates a new CaptureMPSExternalCNNPoolingAverage instance.
func NewCaptureMPSExternalCNNPoolingAverage() CaptureMPSExternalCNNPoolingAverage {
	class := getCaptureMPSExternalCNNPoolingAverageClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNPoolingAverage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNPoolingAverageWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNPoolingAverage {
	instance := getCaptureMPSExternalCNNPoolingAverageClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNPoolingAverageFromID(rv)
}
