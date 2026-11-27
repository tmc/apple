// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MPSGraphOperation] class.
var (
	_MPSGraphOperationClass     MPSGraphOperationClass
	_MPSGraphOperationClassOnce sync.Once
)

func getMPSGraphOperationClass() MPSGraphOperationClass {
	_MPSGraphOperationClassOnce.Do(func() {
		_MPSGraphOperationClass = MPSGraphOperationClass{class: objc.GetClass("_TtCC6CoreML18MetalComputeStream17MPSGraphOperation")}
	})
	return _MPSGraphOperationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMPSGraphOperationClass returns the class object for _TtCC6CoreML18MetalComputeStream17MPSGraphOperation.
func GetMPSGraphOperationClass() MPSGraphOperationClass {
	return getMPSGraphOperationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MPSGraphOperationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MPSGraphOperationClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MPSGraphOperationClass) Alloc() MPSGraphOperation {
	rv := objc.SendIfResponds[MPSGraphOperation](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MPSGraphOperation struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MPSGraphOperationFromID constructs a [MPSGraphOperation] from an objc.ID.
func MPSGraphOperationFromID(id objc.ID) MPSGraphOperation {
	return MPSGraphOperation{objectivec.Object{ID: id}}
}

// Ensure MPSGraphOperation implements IMPSGraphOperation.
var _ IMPSGraphOperation = MPSGraphOperation{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MPSGraphOperation] class.
type IMPSGraphOperation interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MPSGraphOperation) Init() MPSGraphOperation {
	rv := objc.SendIfResponds[MPSGraphOperation](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MPSGraphOperation) Autorelease() MPSGraphOperation {
	rv := objc.SendIfResponds[MPSGraphOperation](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMPSGraphOperation creates a new MPSGraphOperation instance.
func NewMPSGraphOperation() MPSGraphOperation {
	class := getMPSGraphOperationClass()
	rv := objc.SendIfResponds[MPSGraphOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}
