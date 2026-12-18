// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSineBrick] class.
var (
	_MLSineBrickClass     MLSineBrickClass
	_MLSineBrickClassOnce sync.Once
)

func getMLSineBrickClass() MLSineBrickClass {
	_MLSineBrickClassOnce.Do(func() {
		_MLSineBrickClass = MLSineBrickClass{class: objc.GetClass("MLSineBrick")}
	})
	return _MLSineBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSineBrickClass returns the class object for MLSineBrick.
func GetMLSineBrickClass() MLSineBrickClass {
	return getMLSineBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSineBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSineBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSineBrickClass) Alloc() MLSineBrick {
	rv := objc.SendIfResponds[MLSineBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSineBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLSineBrick.HasGPUSupport]
//   - [MLSineBrick.InputRanks]
//   - [MLSineBrick.InputShapes]
//   - [MLSineBrick.OutputRanks]
//   - [MLSineBrick.OutputShapes]
//   - [MLSineBrick.SetupForInputShapesWithParameters]
//   - [MLSineBrick.InitWithParameters]
//   - [MLSineBrick.DebugDescription]
//   - [MLSineBrick.Description]
//   - [MLSineBrick.Hash]
//   - [MLSineBrick.Superclass]
type MLSineBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSineBrickFromID constructs a [MLSineBrick] from an objc.ID.
func MLSineBrickFromID(id objc.ID) MLSineBrick {
	return MLSineBrick{objectivec.Object{ID: id}}
}

// Ensure MLSineBrick implements IMLSineBrick.
var _ IMLSineBrick = MLSineBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSineBrick] class.
//
// # Methods
//
//   - [IMLSineBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLSineBrick.HasGPUSupport]
//   - [IMLSineBrick.InputRanks]
//   - [IMLSineBrick.InputShapes]
//   - [IMLSineBrick.OutputRanks]
//   - [IMLSineBrick.OutputShapes]
//   - [IMLSineBrick.SetupForInputShapesWithParameters]
//   - [IMLSineBrick.InitWithParameters]
//   - [IMLSineBrick.DebugDescription]
//   - [IMLSineBrick.Description]
//   - [IMLSineBrick.Hash]
//   - [IMLSineBrick.Superclass]
type IMLSineBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	InitWithParameters(parameters objectivec.IObject) MLSineBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSineBrick) Init() MLSineBrick {
	rv := objc.SendIfResponds[MLSineBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSineBrick) Autorelease() MLSineBrick {
	rv := objc.SendIfResponds[MLSineBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSineBrick creates a new MLSineBrick instance.
func NewMLSineBrick() MLSineBrick {
	class := getMLSineBrickClass()
	rv := objc.SendIfResponds[MLSineBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSineBrickWithParameters(parameters objectivec.IObject) MLSineBrick {
	instance := getMLSineBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSineBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLSineBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) InitWithParameters(parameters objectivec.IObject) MLSineBrick {
	rv := objc.SendIfResponds[MLSineBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSineBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
