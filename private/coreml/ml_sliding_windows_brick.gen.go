// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSlidingWindowsBrick] class.
var (
	_MLSlidingWindowsBrickClass     MLSlidingWindowsBrickClass
	_MLSlidingWindowsBrickClassOnce sync.Once
)

func getMLSlidingWindowsBrickClass() MLSlidingWindowsBrickClass {
	_MLSlidingWindowsBrickClassOnce.Do(func() {
		_MLSlidingWindowsBrickClass = MLSlidingWindowsBrickClass{class: objc.GetClass("MLSlidingWindowsBrick")}
	})
	return _MLSlidingWindowsBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSlidingWindowsBrickClass returns the class object for MLSlidingWindowsBrick.
func GetMLSlidingWindowsBrickClass() MLSlidingWindowsBrickClass {
	return getMLSlidingWindowsBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSlidingWindowsBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSlidingWindowsBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSlidingWindowsBrickClass) Alloc() MLSlidingWindowsBrick {
	rv := objc.SendIfResponds[MLSlidingWindowsBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSlidingWindowsBrick.Axis]
//   - [MLSlidingWindowsBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLSlidingWindowsBrick.HasGPUSupport]
//   - [MLSlidingWindowsBrick.InputRanks]
//   - [MLSlidingWindowsBrick.InputShapes]
//   - [MLSlidingWindowsBrick.OutputRanks]
//   - [MLSlidingWindowsBrick.OutputShapes]
//   - [MLSlidingWindowsBrick.SetupForInputShapesWithParameters]
//   - [MLSlidingWindowsBrick.ShapeInfoNeeded]
//   - [MLSlidingWindowsBrick.Size]
//   - [MLSlidingWindowsBrick.Step]
//   - [MLSlidingWindowsBrick.InitWithParameters]
//   - [MLSlidingWindowsBrick.DebugDescription]
//   - [MLSlidingWindowsBrick.Description]
//   - [MLSlidingWindowsBrick.Hash]
//   - [MLSlidingWindowsBrick.Superclass]
type MLSlidingWindowsBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSlidingWindowsBrickFromID constructs a [MLSlidingWindowsBrick] from an objc.ID.
func MLSlidingWindowsBrickFromID(id objc.ID) MLSlidingWindowsBrick {
	return MLSlidingWindowsBrick{objectivec.Object{ID: id}}
}

// Ensure MLSlidingWindowsBrick implements IMLSlidingWindowsBrick.
var _ IMLSlidingWindowsBrick = MLSlidingWindowsBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSlidingWindowsBrick] class.
//
// # Methods
//
//   - [IMLSlidingWindowsBrick.Axis]
//   - [IMLSlidingWindowsBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLSlidingWindowsBrick.HasGPUSupport]
//   - [IMLSlidingWindowsBrick.InputRanks]
//   - [IMLSlidingWindowsBrick.InputShapes]
//   - [IMLSlidingWindowsBrick.OutputRanks]
//   - [IMLSlidingWindowsBrick.OutputShapes]
//   - [IMLSlidingWindowsBrick.SetupForInputShapesWithParameters]
//   - [IMLSlidingWindowsBrick.ShapeInfoNeeded]
//   - [IMLSlidingWindowsBrick.Size]
//   - [IMLSlidingWindowsBrick.Step]
//   - [IMLSlidingWindowsBrick.InitWithParameters]
//   - [IMLSlidingWindowsBrick.DebugDescription]
//   - [IMLSlidingWindowsBrick.Description]
//   - [IMLSlidingWindowsBrick.Hash]
//   - [IMLSlidingWindowsBrick.Superclass]
type IMLSlidingWindowsBrick interface {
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
	Size() foundation.NSNumber
	Step() foundation.NSNumber
	InitWithParameters(parameters objectivec.IObject) MLSlidingWindowsBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSlidingWindowsBrick) Init() MLSlidingWindowsBrick {
	rv := objc.SendIfResponds[MLSlidingWindowsBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSlidingWindowsBrick) Autorelease() MLSlidingWindowsBrick {
	rv := objc.SendIfResponds[MLSlidingWindowsBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSlidingWindowsBrick creates a new MLSlidingWindowsBrick instance.
func NewMLSlidingWindowsBrick() MLSlidingWindowsBrick {
	class := getMLSlidingWindowsBrickClass()
	rv := objc.SendIfResponds[MLSlidingWindowsBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSlidingWindowsBrickWithParameters(parameters objectivec.IObject) MLSlidingWindowsBrick {
	instance := getMLSlidingWindowsBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSlidingWindowsBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLSlidingWindowsBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) InitWithParameters(parameters objectivec.IObject) MLSlidingWindowsBrick {
	rv := objc.SendIfResponds[MLSlidingWindowsBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) Axis() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("axis"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) Size() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("size"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) Step() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("step"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSlidingWindowsBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
