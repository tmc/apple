// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSubtractBroadcastableBrick] class.
var (
	_MLSubtractBroadcastableBrickClass     MLSubtractBroadcastableBrickClass
	_MLSubtractBroadcastableBrickClassOnce sync.Once
)

func getMLSubtractBroadcastableBrickClass() MLSubtractBroadcastableBrickClass {
	_MLSubtractBroadcastableBrickClassOnce.Do(func() {
		_MLSubtractBroadcastableBrickClass = MLSubtractBroadcastableBrickClass{class: objc.GetClass("MLSubtractBroadcastableBrick")}
	})
	return _MLSubtractBroadcastableBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSubtractBroadcastableBrickClass returns the class object for MLSubtractBroadcastableBrick.
func GetMLSubtractBroadcastableBrickClass() MLSubtractBroadcastableBrickClass {
	return getMLSubtractBroadcastableBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSubtractBroadcastableBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSubtractBroadcastableBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSubtractBroadcastableBrickClass) Alloc() MLSubtractBroadcastableBrick {
	rv := objc.SendIfResponds[MLSubtractBroadcastableBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSubtractBroadcastableBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLSubtractBroadcastableBrick.HasGPUSupport]
//   - [MLSubtractBroadcastableBrick.InputRanks]
//   - [MLSubtractBroadcastableBrick.InputShapes]
//   - [MLSubtractBroadcastableBrick.OutputRanks]
//   - [MLSubtractBroadcastableBrick.OutputShapes]
//   - [MLSubtractBroadcastableBrick.SetupForInputShapesWithParameters]
//   - [MLSubtractBroadcastableBrick.ShapeInfoNeeded]
//   - [MLSubtractBroadcastableBrick.InitWithParameters]
//   - [MLSubtractBroadcastableBrick.DebugDescription]
//   - [MLSubtractBroadcastableBrick.Description]
//   - [MLSubtractBroadcastableBrick.Hash]
//   - [MLSubtractBroadcastableBrick.Superclass]
type MLSubtractBroadcastableBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSubtractBroadcastableBrickFromID constructs a [MLSubtractBroadcastableBrick] from an objc.ID.
func MLSubtractBroadcastableBrickFromID(id objc.ID) MLSubtractBroadcastableBrick {
	return MLSubtractBroadcastableBrick{objectivec.Object{ID: id}}
}

// Ensure MLSubtractBroadcastableBrick implements IMLSubtractBroadcastableBrick.
var _ IMLSubtractBroadcastableBrick = MLSubtractBroadcastableBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSubtractBroadcastableBrick] class.
//
// # Methods
//
//   - [IMLSubtractBroadcastableBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLSubtractBroadcastableBrick.HasGPUSupport]
//   - [IMLSubtractBroadcastableBrick.InputRanks]
//   - [IMLSubtractBroadcastableBrick.InputShapes]
//   - [IMLSubtractBroadcastableBrick.OutputRanks]
//   - [IMLSubtractBroadcastableBrick.OutputShapes]
//   - [IMLSubtractBroadcastableBrick.SetupForInputShapesWithParameters]
//   - [IMLSubtractBroadcastableBrick.ShapeInfoNeeded]
//   - [IMLSubtractBroadcastableBrick.InitWithParameters]
//   - [IMLSubtractBroadcastableBrick.DebugDescription]
//   - [IMLSubtractBroadcastableBrick.Description]
//   - [IMLSubtractBroadcastableBrick.Hash]
//   - [IMLSubtractBroadcastableBrick.Superclass]
type IMLSubtractBroadcastableBrick interface {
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
	InitWithParameters(parameters objectivec.IObject) MLSubtractBroadcastableBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSubtractBroadcastableBrick) Init() MLSubtractBroadcastableBrick {
	rv := objc.SendIfResponds[MLSubtractBroadcastableBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSubtractBroadcastableBrick) Autorelease() MLSubtractBroadcastableBrick {
	rv := objc.SendIfResponds[MLSubtractBroadcastableBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSubtractBroadcastableBrick creates a new MLSubtractBroadcastableBrick instance.
func NewMLSubtractBroadcastableBrick() MLSubtractBroadcastableBrick {
	class := getMLSubtractBroadcastableBrickClass()
	rv := objc.SendIfResponds[MLSubtractBroadcastableBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSubtractBroadcastableBrickWithParameters(parameters objectivec.IObject) MLSubtractBroadcastableBrick {
	instance := getMLSubtractBroadcastableBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSubtractBroadcastableBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLSubtractBroadcastableBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) InitWithParameters(parameters objectivec.IObject) MLSubtractBroadcastableBrick {
	rv := objc.SendIfResponds[MLSubtractBroadcastableBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSubtractBroadcastableBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
