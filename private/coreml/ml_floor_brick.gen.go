// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFloorBrick] class.
var (
	_MLFloorBrickClass     MLFloorBrickClass
	_MLFloorBrickClassOnce sync.Once
)

func getMLFloorBrickClass() MLFloorBrickClass {
	_MLFloorBrickClassOnce.Do(func() {
		_MLFloorBrickClass = MLFloorBrickClass{class: objc.GetClass("MLFloorBrick")}
	})
	return _MLFloorBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFloorBrickClass returns the class object for MLFloorBrick.
func GetMLFloorBrickClass() MLFloorBrickClass {
	return getMLFloorBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFloorBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFloorBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFloorBrickClass) Alloc() MLFloorBrick {
	rv := objc.SendIfResponds[MLFloorBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLFloorBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLFloorBrick.HasGPUSupport]
//   - [MLFloorBrick.InputRanks]
//   - [MLFloorBrick.InputShapes]
//   - [MLFloorBrick.OutputRanks]
//   - [MLFloorBrick.OutputShapes]
//   - [MLFloorBrick.SetupForInputShapesWithParameters]
//   - [MLFloorBrick.InitWithParameters]
//   - [MLFloorBrick.DebugDescription]
//   - [MLFloorBrick.Description]
//   - [MLFloorBrick.Hash]
//   - [MLFloorBrick.Superclass]
type MLFloorBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFloorBrickFromID constructs a [MLFloorBrick] from an objc.ID.
func MLFloorBrickFromID(id objc.ID) MLFloorBrick {
	return MLFloorBrick{objectivec.Object{ID: id}}
}

// Ensure MLFloorBrick implements IMLFloorBrick.
var _ IMLFloorBrick = MLFloorBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFloorBrick] class.
//
// # Methods
//
//   - [IMLFloorBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLFloorBrick.HasGPUSupport]
//   - [IMLFloorBrick.InputRanks]
//   - [IMLFloorBrick.InputShapes]
//   - [IMLFloorBrick.OutputRanks]
//   - [IMLFloorBrick.OutputShapes]
//   - [IMLFloorBrick.SetupForInputShapesWithParameters]
//   - [IMLFloorBrick.InitWithParameters]
//   - [IMLFloorBrick.DebugDescription]
//   - [IMLFloorBrick.Description]
//   - [IMLFloorBrick.Hash]
//   - [IMLFloorBrick.Superclass]
type IMLFloorBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	InitWithParameters(parameters objectivec.IObject) MLFloorBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFloorBrick) Init() MLFloorBrick {
	rv := objc.SendIfResponds[MLFloorBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFloorBrick) Autorelease() MLFloorBrick {
	rv := objc.SendIfResponds[MLFloorBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFloorBrick creates a new MLFloorBrick instance.
func NewMLFloorBrick() MLFloorBrick {
	class := getMLFloorBrickClass()
	rv := objc.SendIfResponds[MLFloorBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLFloorBrickWithParameters(parameters objectivec.IObject) MLFloorBrick {
	instance := getMLFloorBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLFloorBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLFloorBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) InitWithParameters(parameters objectivec.IObject) MLFloorBrick {
	rv := objc.SendIfResponds[MLFloorBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFloorBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
