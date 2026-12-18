// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCeilBrick] class.
var (
	_MLCeilBrickClass     MLCeilBrickClass
	_MLCeilBrickClassOnce sync.Once
)

func getMLCeilBrickClass() MLCeilBrickClass {
	_MLCeilBrickClassOnce.Do(func() {
		_MLCeilBrickClass = MLCeilBrickClass{class: objc.GetClass("MLCeilBrick")}
	})
	return _MLCeilBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCeilBrickClass returns the class object for MLCeilBrick.
func GetMLCeilBrickClass() MLCeilBrickClass {
	return getMLCeilBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCeilBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCeilBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCeilBrickClass) Alloc() MLCeilBrick {
	rv := objc.SendIfResponds[MLCeilBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCeilBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLCeilBrick.HasGPUSupport]
//   - [MLCeilBrick.InputRanks]
//   - [MLCeilBrick.InputShapes]
//   - [MLCeilBrick.OutputRanks]
//   - [MLCeilBrick.OutputShapes]
//   - [MLCeilBrick.SetupForInputShapesWithParameters]
//   - [MLCeilBrick.InitWithParameters]
//   - [MLCeilBrick.DebugDescription]
//   - [MLCeilBrick.Description]
//   - [MLCeilBrick.Hash]
//   - [MLCeilBrick.Superclass]
type MLCeilBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCeilBrickFromID constructs a [MLCeilBrick] from an objc.ID.
func MLCeilBrickFromID(id objc.ID) MLCeilBrick {
	return MLCeilBrick{objectivec.Object{ID: id}}
}

// Ensure MLCeilBrick implements IMLCeilBrick.
var _ IMLCeilBrick = MLCeilBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCeilBrick] class.
//
// # Methods
//
//   - [IMLCeilBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLCeilBrick.HasGPUSupport]
//   - [IMLCeilBrick.InputRanks]
//   - [IMLCeilBrick.InputShapes]
//   - [IMLCeilBrick.OutputRanks]
//   - [IMLCeilBrick.OutputShapes]
//   - [IMLCeilBrick.SetupForInputShapesWithParameters]
//   - [IMLCeilBrick.InitWithParameters]
//   - [IMLCeilBrick.DebugDescription]
//   - [IMLCeilBrick.Description]
//   - [IMLCeilBrick.Hash]
//   - [IMLCeilBrick.Superclass]
type IMLCeilBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	InitWithParameters(parameters objectivec.IObject) MLCeilBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCeilBrick) Init() MLCeilBrick {
	rv := objc.SendIfResponds[MLCeilBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCeilBrick) Autorelease() MLCeilBrick {
	rv := objc.SendIfResponds[MLCeilBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCeilBrick creates a new MLCeilBrick instance.
func NewMLCeilBrick() MLCeilBrick {
	class := getMLCeilBrickClass()
	rv := objc.SendIfResponds[MLCeilBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCeilBrickWithParameters(parameters objectivec.IObject) MLCeilBrick {
	instance := getMLCeilBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCeilBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLCeilBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) InitWithParameters(parameters objectivec.IObject) MLCeilBrick {
	rv := objc.SendIfResponds[MLCeilBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCeilBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
