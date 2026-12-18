// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLConcatNDBrick] class.
var (
	_MLConcatNDBrickClass     MLConcatNDBrickClass
	_MLConcatNDBrickClassOnce sync.Once
)

func getMLConcatNDBrickClass() MLConcatNDBrickClass {
	_MLConcatNDBrickClassOnce.Do(func() {
		_MLConcatNDBrickClass = MLConcatNDBrickClass{class: objc.GetClass("MLConcatNDBrick")}
	})
	return _MLConcatNDBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLConcatNDBrickClass returns the class object for MLConcatNDBrick.
func GetMLConcatNDBrickClass() MLConcatNDBrickClass {
	return getMLConcatNDBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLConcatNDBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLConcatNDBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLConcatNDBrickClass) Alloc() MLConcatNDBrick {
	rv := objc.SendIfResponds[MLConcatNDBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLConcatNDBrick.Axis]
//   - [MLConcatNDBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLConcatNDBrick.HasGPUSupport]
//   - [MLConcatNDBrick.InputRanks]
//   - [MLConcatNDBrick.InputShapes]
//   - [MLConcatNDBrick.OutputRanks]
//   - [MLConcatNDBrick.OutputShapes]
//   - [MLConcatNDBrick.SetupForInputShapesWithParameters]
//   - [MLConcatNDBrick.ShapeInfoNeeded]
//   - [MLConcatNDBrick.InitWithParameters]
//   - [MLConcatNDBrick.DebugDescription]
//   - [MLConcatNDBrick.Description]
//   - [MLConcatNDBrick.Hash]
//   - [MLConcatNDBrick.Superclass]
type MLConcatNDBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLConcatNDBrickFromID constructs a [MLConcatNDBrick] from an objc.ID.
func MLConcatNDBrickFromID(id objc.ID) MLConcatNDBrick {
	return MLConcatNDBrick{objectivec.Object{ID: id}}
}

// Ensure MLConcatNDBrick implements IMLConcatNDBrick.
var _ IMLConcatNDBrick = MLConcatNDBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLConcatNDBrick] class.
//
// # Methods
//
//   - [IMLConcatNDBrick.Axis]
//   - [IMLConcatNDBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLConcatNDBrick.HasGPUSupport]
//   - [IMLConcatNDBrick.InputRanks]
//   - [IMLConcatNDBrick.InputShapes]
//   - [IMLConcatNDBrick.OutputRanks]
//   - [IMLConcatNDBrick.OutputShapes]
//   - [IMLConcatNDBrick.SetupForInputShapesWithParameters]
//   - [IMLConcatNDBrick.ShapeInfoNeeded]
//   - [IMLConcatNDBrick.InitWithParameters]
//   - [IMLConcatNDBrick.DebugDescription]
//   - [IMLConcatNDBrick.Description]
//   - [IMLConcatNDBrick.Hash]
//   - [IMLConcatNDBrick.Superclass]
type IMLConcatNDBrick interface {
	objectivec.IObject

	// Topic: Methods

	Axis() foundation.NSNumber
	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	ShapeInfoNeeded() bool
	InitWithParameters(parameters objectivec.IObject) MLConcatNDBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLConcatNDBrick) Init() MLConcatNDBrick {
	rv := objc.SendIfResponds[MLConcatNDBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLConcatNDBrick) Autorelease() MLConcatNDBrick {
	rv := objc.SendIfResponds[MLConcatNDBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLConcatNDBrick creates a new MLConcatNDBrick instance.
func NewMLConcatNDBrick() MLConcatNDBrick {
	class := getMLConcatNDBrickClass()
	rv := objc.SendIfResponds[MLConcatNDBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLConcatNDBrickWithParameters(parameters objectivec.IObject) MLConcatNDBrick {
	instance := getMLConcatNDBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLConcatNDBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLConcatNDBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) InitWithParameters(parameters objectivec.IObject) MLConcatNDBrick {
	rv := objc.SendIfResponds[MLConcatNDBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) Axis() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("axis"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLConcatNDBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
