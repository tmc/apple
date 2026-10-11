// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CaptureMPSExternalCNNBinary] class.
var (
	_CaptureMPSExternalCNNBinaryClass     CaptureMPSExternalCNNBinaryClass
	_CaptureMPSExternalCNNBinaryClassOnce sync.Once
)

func getCaptureMPSExternalCNNBinaryClass() CaptureMPSExternalCNNBinaryClass {
	_CaptureMPSExternalCNNBinaryClassOnce.Do(func() {
		_CaptureMPSExternalCNNBinaryClass = CaptureMPSExternalCNNBinaryClass{class: objc.GetClass("CaptureMPSExternalCNNBinary")}
	})
	return _CaptureMPSExternalCNNBinaryClass
}

// GetCaptureMPSExternalCNNBinaryClass returns the class object for CaptureMPSExternalCNNBinary.
func GetCaptureMPSExternalCNNBinaryClass() CaptureMPSExternalCNNBinaryClass {
	return getCaptureMPSExternalCNNBinaryClass()
}

type CaptureMPSExternalCNNBinaryClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (cc CaptureMPSExternalCNNBinaryClass) Class() objc.Class {
	return cc.class
}

// Alloc allocates memory for a new instance of the class.
func (cc CaptureMPSExternalCNNBinaryClass) Alloc() CaptureMPSExternalCNNBinary {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNBinary](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [CaptureMPSExternalCNNBinary.MaxBatchSize]
type CaptureMPSExternalCNNBinary struct {
	CaptureMPSExternalPluginBase
}

// CaptureMPSExternalCNNBinaryFromID constructs a [CaptureMPSExternalCNNBinary] from an objc.ID.
func CaptureMPSExternalCNNBinaryFromID(id objc.ID) CaptureMPSExternalCNNBinary {
	return CaptureMPSExternalCNNBinary{CaptureMPSExternalPluginBase: CaptureMPSExternalPluginBaseFromID(id)}
}

// Ensure CaptureMPSExternalCNNBinary implements ICaptureMPSExternalCNNBinary.
var _ ICaptureMPSExternalCNNBinary = CaptureMPSExternalCNNBinary{}

// An interface definition for the [CaptureMPSExternalCNNBinary] class.
//
// # Methods
//
//   - [ICaptureMPSExternalCNNBinary.MaxBatchSize]
type ICaptureMPSExternalCNNBinary interface {
	ICaptureMPSExternalPluginBase

	// Topic: Methods

	MaxBatchSize() uint64
}

// Init initializes the instance.
func (c CaptureMPSExternalCNNBinary) Init() CaptureMPSExternalCNNBinary {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNBinary](c.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (c CaptureMPSExternalCNNBinary) Autorelease() CaptureMPSExternalCNNBinary {
	rv := objc.SendIfResponds[CaptureMPSExternalCNNBinary](c.ID, objc.Sel("autorelease"))
	return rv
}

// NewCaptureMPSExternalCNNBinary creates a new CaptureMPSExternalCNNBinary instance.
func NewCaptureMPSExternalCNNBinary() CaptureMPSExternalCNNBinary {
	class := getCaptureMPSExternalCNNBinaryClass()
	rv := objc.SendIfResponds[CaptureMPSExternalCNNBinary](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewCaptureMPSExternalCNNBinaryWithBaseObjectCaptureDevice(object objectivec.IObject, device objectivec.IObject) CaptureMPSExternalCNNBinary {
	instance := getCaptureMPSExternalCNNBinaryClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithBaseObject:captureDevice:"), object, device)
	return CaptureMPSExternalCNNBinaryFromID(rv)
}

func (c CaptureMPSExternalCNNBinary) MaxBatchSize() uint64 {
	rv := objc.SendIfResponds[uint64](c.ID, objc.Sel("maxBatchSize"))
	return rv
}
