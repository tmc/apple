// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSoftmaxNDBrick] class.
var (
	_MLSoftmaxNDBrickClass     MLSoftmaxNDBrickClass
	_MLSoftmaxNDBrickClassOnce sync.Once
)

func getMLSoftmaxNDBrickClass() MLSoftmaxNDBrickClass {
	_MLSoftmaxNDBrickClassOnce.Do(func() {
		_MLSoftmaxNDBrickClass = MLSoftmaxNDBrickClass{class: objc.GetClass("MLSoftmaxNDBrick")}
	})
	return _MLSoftmaxNDBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSoftmaxNDBrickClass returns the class object for MLSoftmaxNDBrick.
func GetMLSoftmaxNDBrickClass() MLSoftmaxNDBrickClass {
	return getMLSoftmaxNDBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSoftmaxNDBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSoftmaxNDBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSoftmaxNDBrickClass) Alloc() MLSoftmaxNDBrick {
	rv := objc.SendIfResponds[MLSoftmaxNDBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSoftmaxNDBrick.Axis]
//   - [MLSoftmaxNDBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLSoftmaxNDBrick.HasGPUSupport]
//   - [MLSoftmaxNDBrick.InputRanks]
//   - [MLSoftmaxNDBrick.InputShapes]
//   - [MLSoftmaxNDBrick.OutputRanks]
//   - [MLSoftmaxNDBrick.OutputShapes]
//   - [MLSoftmaxNDBrick.SetupForInputShapesWithParameters]
//   - [MLSoftmaxNDBrick.ShapeInfoNeeded]
//   - [MLSoftmaxNDBrick.InitWithParameters]
//   - [MLSoftmaxNDBrick.DebugDescription]
//   - [MLSoftmaxNDBrick.Description]
//   - [MLSoftmaxNDBrick.Hash]
//   - [MLSoftmaxNDBrick.Superclass]
type MLSoftmaxNDBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSoftmaxNDBrickFromID constructs a [MLSoftmaxNDBrick] from an objc.ID.
func MLSoftmaxNDBrickFromID(id objc.ID) MLSoftmaxNDBrick {
	return MLSoftmaxNDBrick{objectivec.Object{ID: id}}
}

// Ensure MLSoftmaxNDBrick implements IMLSoftmaxNDBrick.
var _ IMLSoftmaxNDBrick = MLSoftmaxNDBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSoftmaxNDBrick] class.
//
// # Methods
//
//   - [IMLSoftmaxNDBrick.Axis]
//   - [IMLSoftmaxNDBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLSoftmaxNDBrick.HasGPUSupport]
//   - [IMLSoftmaxNDBrick.InputRanks]
//   - [IMLSoftmaxNDBrick.InputShapes]
//   - [IMLSoftmaxNDBrick.OutputRanks]
//   - [IMLSoftmaxNDBrick.OutputShapes]
//   - [IMLSoftmaxNDBrick.SetupForInputShapesWithParameters]
//   - [IMLSoftmaxNDBrick.ShapeInfoNeeded]
//   - [IMLSoftmaxNDBrick.InitWithParameters]
//   - [IMLSoftmaxNDBrick.DebugDescription]
//   - [IMLSoftmaxNDBrick.Description]
//   - [IMLSoftmaxNDBrick.Hash]
//   - [IMLSoftmaxNDBrick.Superclass]
type IMLSoftmaxNDBrick interface {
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
	InitWithParameters(parameters objectivec.IObject) MLSoftmaxNDBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSoftmaxNDBrick) Init() MLSoftmaxNDBrick {
	rv := objc.SendIfResponds[MLSoftmaxNDBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSoftmaxNDBrick) Autorelease() MLSoftmaxNDBrick {
	rv := objc.SendIfResponds[MLSoftmaxNDBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSoftmaxNDBrick creates a new MLSoftmaxNDBrick instance.
func NewMLSoftmaxNDBrick() MLSoftmaxNDBrick {
	class := getMLSoftmaxNDBrickClass()
	rv := objc.SendIfResponds[MLSoftmaxNDBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSoftmaxNDBrickWithParameters(parameters objectivec.IObject) MLSoftmaxNDBrick {
	instance := getMLSoftmaxNDBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSoftmaxNDBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLSoftmaxNDBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) InitWithParameters(parameters objectivec.IObject) MLSoftmaxNDBrick {
	rv := objc.SendIfResponds[MLSoftmaxNDBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) Axis() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("axis"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSoftmaxNDBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
