// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPowBroadcastableBrick] class.
var (
	_MLPowBroadcastableBrickClass     MLPowBroadcastableBrickClass
	_MLPowBroadcastableBrickClassOnce sync.Once
)

func getMLPowBroadcastableBrickClass() MLPowBroadcastableBrickClass {
	_MLPowBroadcastableBrickClassOnce.Do(func() {
		_MLPowBroadcastableBrickClass = MLPowBroadcastableBrickClass{class: objc.GetClass("MLPowBroadcastableBrick")}
	})
	return _MLPowBroadcastableBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPowBroadcastableBrickClass returns the class object for MLPowBroadcastableBrick.
func GetMLPowBroadcastableBrickClass() MLPowBroadcastableBrickClass {
	return getMLPowBroadcastableBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPowBroadcastableBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPowBroadcastableBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPowBroadcastableBrickClass) Alloc() MLPowBroadcastableBrick {
	rv := objc.SendIfResponds[MLPowBroadcastableBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPowBroadcastableBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLPowBroadcastableBrick.HasGPUSupport]
//   - [MLPowBroadcastableBrick.InputRanks]
//   - [MLPowBroadcastableBrick.InputShapes]
//   - [MLPowBroadcastableBrick.OutputRanks]
//   - [MLPowBroadcastableBrick.OutputShapes]
//   - [MLPowBroadcastableBrick.SetupForInputShapesWithParameters]
//   - [MLPowBroadcastableBrick.ShapeInfoNeeded]
//   - [MLPowBroadcastableBrick.InitWithParameters]
//   - [MLPowBroadcastableBrick.DebugDescription]
//   - [MLPowBroadcastableBrick.Description]
//   - [MLPowBroadcastableBrick.Hash]
//   - [MLPowBroadcastableBrick.Superclass]
type MLPowBroadcastableBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPowBroadcastableBrickFromID constructs a [MLPowBroadcastableBrick] from an objc.ID.
func MLPowBroadcastableBrickFromID(id objc.ID) MLPowBroadcastableBrick {
	return MLPowBroadcastableBrick{objectivec.Object{ID: id}}
}

// Ensure MLPowBroadcastableBrick implements IMLPowBroadcastableBrick.
var _ IMLPowBroadcastableBrick = MLPowBroadcastableBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPowBroadcastableBrick] class.
//
// # Methods
//
//   - [IMLPowBroadcastableBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLPowBroadcastableBrick.HasGPUSupport]
//   - [IMLPowBroadcastableBrick.InputRanks]
//   - [IMLPowBroadcastableBrick.InputShapes]
//   - [IMLPowBroadcastableBrick.OutputRanks]
//   - [IMLPowBroadcastableBrick.OutputShapes]
//   - [IMLPowBroadcastableBrick.SetupForInputShapesWithParameters]
//   - [IMLPowBroadcastableBrick.ShapeInfoNeeded]
//   - [IMLPowBroadcastableBrick.InitWithParameters]
//   - [IMLPowBroadcastableBrick.DebugDescription]
//   - [IMLPowBroadcastableBrick.Description]
//   - [IMLPowBroadcastableBrick.Hash]
//   - [IMLPowBroadcastableBrick.Superclass]
type IMLPowBroadcastableBrick interface {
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
	InitWithParameters(parameters objectivec.IObject) MLPowBroadcastableBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPowBroadcastableBrick) Init() MLPowBroadcastableBrick {
	rv := objc.SendIfResponds[MLPowBroadcastableBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPowBroadcastableBrick) Autorelease() MLPowBroadcastableBrick {
	rv := objc.SendIfResponds[MLPowBroadcastableBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPowBroadcastableBrick creates a new MLPowBroadcastableBrick instance.
func NewMLPowBroadcastableBrick() MLPowBroadcastableBrick {
	class := getMLPowBroadcastableBrickClass()
	rv := objc.SendIfResponds[MLPowBroadcastableBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPowBroadcastableBrickWithParameters(parameters objectivec.IObject) MLPowBroadcastableBrick {
	instance := getMLPowBroadcastableBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPowBroadcastableBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLPowBroadcastableBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) InitWithParameters(parameters objectivec.IObject) MLPowBroadcastableBrick {
	rv := objc.SendIfResponds[MLPowBroadcastableBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPowBroadcastableBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
