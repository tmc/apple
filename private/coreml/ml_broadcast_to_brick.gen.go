// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLBroadcastToBrick] class.
var (
	_MLBroadcastToBrickClass     MLBroadcastToBrickClass
	_MLBroadcastToBrickClassOnce sync.Once
)

func getMLBroadcastToBrickClass() MLBroadcastToBrickClass {
	_MLBroadcastToBrickClassOnce.Do(func() {
		_MLBroadcastToBrickClass = MLBroadcastToBrickClass{class: objc.GetClass("MLBroadcastToBrick")}
	})
	return _MLBroadcastToBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLBroadcastToBrickClass returns the class object for MLBroadcastToBrick.
func GetMLBroadcastToBrickClass() MLBroadcastToBrickClass {
	return getMLBroadcastToBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLBroadcastToBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLBroadcastToBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLBroadcastToBrickClass) Alloc() MLBroadcastToBrick {
	rv := objc.SendIfResponds[MLBroadcastToBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLBroadcastToBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLBroadcastToBrick.HasGPUSupport]
//   - [MLBroadcastToBrick.InputRanks]
//   - [MLBroadcastToBrick.InputShapes]
//   - [MLBroadcastToBrick.OutputRanks]
//   - [MLBroadcastToBrick.OutputShapes]
//   - [MLBroadcastToBrick.SetupForInputShapesWithParameters]
//   - [MLBroadcastToBrick.ShapeInfoNeeded]
//   - [MLBroadcastToBrick.TargetShape]
//   - [MLBroadcastToBrick.InitWithParameters]
//   - [MLBroadcastToBrick.DebugDescription]
//   - [MLBroadcastToBrick.Description]
//   - [MLBroadcastToBrick.Hash]
//   - [MLBroadcastToBrick.Superclass]
type MLBroadcastToBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLBroadcastToBrickFromID constructs a [MLBroadcastToBrick] from an objc.ID.
func MLBroadcastToBrickFromID(id objc.ID) MLBroadcastToBrick {
	return MLBroadcastToBrick{objectivec.Object{ID: id}}
}

// Ensure MLBroadcastToBrick implements IMLBroadcastToBrick.
var _ IMLBroadcastToBrick = MLBroadcastToBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLBroadcastToBrick] class.
//
// # Methods
//
//   - [IMLBroadcastToBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLBroadcastToBrick.HasGPUSupport]
//   - [IMLBroadcastToBrick.InputRanks]
//   - [IMLBroadcastToBrick.InputShapes]
//   - [IMLBroadcastToBrick.OutputRanks]
//   - [IMLBroadcastToBrick.OutputShapes]
//   - [IMLBroadcastToBrick.SetupForInputShapesWithParameters]
//   - [IMLBroadcastToBrick.ShapeInfoNeeded]
//   - [IMLBroadcastToBrick.TargetShape]
//   - [IMLBroadcastToBrick.InitWithParameters]
//   - [IMLBroadcastToBrick.DebugDescription]
//   - [IMLBroadcastToBrick.Description]
//   - [IMLBroadcastToBrick.Hash]
//   - [IMLBroadcastToBrick.Superclass]
type IMLBroadcastToBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	ShapeInfoNeeded() bool
	TargetShape() foundation.INSArray
	InitWithParameters(parameters objectivec.IObject) MLBroadcastToBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLBroadcastToBrick) Init() MLBroadcastToBrick {
	rv := objc.SendIfResponds[MLBroadcastToBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLBroadcastToBrick) Autorelease() MLBroadcastToBrick {
	rv := objc.SendIfResponds[MLBroadcastToBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLBroadcastToBrick creates a new MLBroadcastToBrick instance.
func NewMLBroadcastToBrick() MLBroadcastToBrick {
	class := getMLBroadcastToBrickClass()
	rv := objc.SendIfResponds[MLBroadcastToBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLBroadcastToBrickWithParameters(parameters objectivec.IObject) MLBroadcastToBrick {
	instance := getMLBroadcastToBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLBroadcastToBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLBroadcastToBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) InitWithParameters(parameters objectivec.IObject) MLBroadcastToBrick {
	rv := objc.SendIfResponds[MLBroadcastToBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLBroadcastToBrick) TargetShape() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("targetShape"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
