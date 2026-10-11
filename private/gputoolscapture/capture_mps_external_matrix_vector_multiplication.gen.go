// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalMatrixVectorMultiplication] class.
var (
	_CaptureMPSExternalMatrixVectorMultiplicationClass     CaptureMPSExternalMatrixVectorMultiplicationClass
	_CaptureMPSExternalMatrixVectorMultiplicationClassOnce sync.Once
)

func getCaptureMPSExternalMatrixVectorMultiplicationClass() CaptureMPSExternalMatrixVectorMultiplicationClass {
	_CaptureMPSExternalMatrixVectorMultiplicationClassOnce.Do(func() {
		_CaptureMPSExternalMatrixVectorMultiplicationClass = CaptureMPSExternalMatrixVectorMultiplicationClass{class: objc.GetClass("CaptureMPSExternalMatrixVectorMultiplication")}
	})
	return _CaptureMPSExternalMatrixVectorMultiplicationClass
}

// GetCaptureMPSExternalMatrixVectorMultiplicationClass returns the class object for CaptureMPSExternalMatrixVectorMultiplication.
func GetCaptureMPSExternalMatrixVectorMultiplicationClass() CaptureMPSExternalMatrixVectorMultiplicationClass {
	return getCaptureMPSExternalMatrixVectorMultiplicationClass()
}

type CaptureMPSExternalMatrixVectorMultiplicationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalMatrixVectorMultiplicationClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalMatrixVectorMultiplicationClass) Alloc() CaptureMPSExternalMatrixVectorMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

type CaptureMPSExternalMatrixVectorMultiplication struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalMatrixVectorMultiplicationFromID constructs a [CaptureMPSExternalMatrixVectorMultiplication] from an objc.ID.
func CaptureMPSExternalMatrixVectorMultiplicationFromID(id objc.ID) CaptureMPSExternalMatrixVectorMultiplication {
	return CaptureMPSExternalMatrixVectorMultiplication{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalMatrixVectorMultiplication implements ICaptureMPSExternalMatrixVectorMultiplication.
var _ ICaptureMPSExternalMatrixVectorMultiplication = CaptureMPSExternalMatrixVectorMultiplication{}

// An interface definition for the [CaptureMPSExternalMatrixVectorMultiplication] class.
type ICaptureMPSExternalMatrixVectorMultiplication interface {
	ICaptureMPSExternalPluginBase
}

// Init initializes the instance.
func (c CaptureMPSExternalMatrixVectorMultiplication) Init() CaptureMPSExternalMatrixVectorMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalMatrixVectorMultiplication) Autorelease() CaptureMPSExternalMatrixVectorMultiplication {
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalMatrixVectorMultiplication creates a new CaptureMPSExternalMatrixVectorMultiplication instance.
func NewCaptureMPSExternalMatrixVectorMultiplication() CaptureMPSExternalMatrixVectorMultiplication {
	class := getCaptureMPSExternalMatrixVectorMultiplicationClass()
	rv := objc.SendIfResponds[CaptureMPSExternalMatrixVectorMultiplication](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalMatrixVectorMultiplicationWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalMatrixVectorMultiplication {
	instance := getCaptureMPSExternalMatrixVectorMultiplicationClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalMatrixVectorMultiplicationFromID(rv)
}
