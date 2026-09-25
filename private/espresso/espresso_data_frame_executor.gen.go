// Code generated from Apple documentation for espresso. DO NOT EDIT.

package espresso

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [EspressoDataFrameExecutor] class.
var (
	_EspressoDataFrameExecutorClass     EspressoDataFrameExecutorClass
	_EspressoDataFrameExecutorClassOnce sync.Once
)

func getEspressoDataFrameExecutorClass() EspressoDataFrameExecutorClass {
	_EspressoDataFrameExecutorClassOnce.Do(func() {
		_EspressoDataFrameExecutorClass = EspressoDataFrameExecutorClass{class: objc.GetClass("EspressoDataFrameExecutor")}
	})
	return _EspressoDataFrameExecutorClass
}

// GetEspressoDataFrameExecutorClass returns the class object for EspressoDataFrameExecutor.
func GetEspressoDataFrameExecutorClass() EspressoDataFrameExecutorClass {
	return getEspressoDataFrameExecutorClass()
}

type EspressoDataFrameExecutorClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (ec EspressoDataFrameExecutorClass) Class() objc.Class {
	return ec.class
}

// Alloc allocates memory for a new instance of the class.
func (ec EspressoDataFrameExecutorClass) Alloc() EspressoDataFrameExecutor {
	rv := objc.SendIfResponds[EspressoDataFrameExecutor](objc.ID(ec.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [EspressoDataFrameExecutor.FreeTemporaryResources]
//   - [EspressoDataFrameExecutor.OutputMatchingBuffers]
//   - [EspressoDataFrameExecutor.SetOutputMatchingBuffers]
//   - [EspressoDataFrameExecutor.UseCVPixelBuffers]
//   - [EspressoDataFrameExecutor.UseCVPixelBuffersForOutputs]
//   - [EspressoDataFrameExecutor.Use_cvpixelbuffer]
//   - [EspressoDataFrameExecutor.SetUse_cvpixelbuffer]
type EspressoDataFrameExecutor struct {
	objectivec.Object
}

// EspressoDataFrameExecutorFromID constructs a [EspressoDataFrameExecutor] from an objc.ID.
func EspressoDataFrameExecutorFromID(id objc.ID) EspressoDataFrameExecutor {
	return EspressoDataFrameExecutor{objectivec.Object{ID: id}}
}

// Ensure EspressoDataFrameExecutor implements IEspressoDataFrameExecutor.
var _ IEspressoDataFrameExecutor = EspressoDataFrameExecutor{}

// An interface definition for the [EspressoDataFrameExecutor] class.
//
// # Methods
//
//   - [IEspressoDataFrameExecutor.FreeTemporaryResources]
//   - [IEspressoDataFrameExecutor.OutputMatchingBuffers]
//   - [IEspressoDataFrameExecutor.SetOutputMatchingBuffers]
//   - [IEspressoDataFrameExecutor.UseCVPixelBuffers]
//   - [IEspressoDataFrameExecutor.UseCVPixelBuffersForOutputs]
//   - [IEspressoDataFrameExecutor.Use_cvpixelbuffer]
//   - [IEspressoDataFrameExecutor.SetUse_cvpixelbuffer]
type IEspressoDataFrameExecutor interface {
	objectivec.IObject

	// Topic: Methods

	FreeTemporaryResources()
	OutputMatchingBuffers() foundation.INSArray
	SetOutputMatchingBuffers(value foundation.INSArray)
	UseCVPixelBuffers() bool
	UseCVPixelBuffersForOutputs(outputs bool) bool
	Use_cvpixelbuffer() int32
	SetUse_cvpixelbuffer(value int32)
}

// Init initializes the instance.
func (e EspressoDataFrameExecutor) Init() EspressoDataFrameExecutor {
	rv := objc.SendIfResponds[EspressoDataFrameExecutor](e.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (e EspressoDataFrameExecutor) Autorelease() EspressoDataFrameExecutor {
	rv := objc.SendIfResponds[EspressoDataFrameExecutor](e.ID, objc.Sel("autorelease"))
	return rv
}

// NewEspressoDataFrameExecutor creates a new EspressoDataFrameExecutor instance.
func NewEspressoDataFrameExecutor() EspressoDataFrameExecutor {
	class := getEspressoDataFrameExecutorClass()
	rv := objc.SendIfResponds[EspressoDataFrameExecutor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (e EspressoDataFrameExecutor) FreeTemporaryResources() {
	objc.SendIfResponds[objc.ID](e.ID, objc.Sel("freeTemporaryResources"))
}
func (e EspressoDataFrameExecutor) UseCVPixelBuffers() bool {
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("useCVPixelBuffers"))
	return rv
}
func (e EspressoDataFrameExecutor) UseCVPixelBuffersForOutputs(outputs bool) bool {
	rv := objc.SendIfResponds[bool](e.ID, objc.Sel("useCVPixelBuffersForOutputs:"), outputs)
	return rv
}

func (e EspressoDataFrameExecutor) OutputMatchingBuffers() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](e.ID, objc.Sel("outputMatchingBuffers"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
func (e EspressoDataFrameExecutor) SetOutputMatchingBuffers(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setOutputMatchingBuffers:"), value)
}
func (e EspressoDataFrameExecutor) Use_cvpixelbuffer() int32 {
	rv := objc.SendIfResponds[int32](e.ID, objc.Sel("use_cvpixelbuffer"))
	return rv
}
func (e EspressoDataFrameExecutor) SetUse_cvpixelbuffer(value int32) {
	objc.SendIfResponds[struct{}](e.ID, objc.Sel("setUse_cvpixelbuffer:"), value)
}
