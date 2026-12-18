// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAddBroadcastableBrick] class.
var (
	_MLAddBroadcastableBrickClass     MLAddBroadcastableBrickClass
	_MLAddBroadcastableBrickClassOnce sync.Once
)

func getMLAddBroadcastableBrickClass() MLAddBroadcastableBrickClass {
	_MLAddBroadcastableBrickClassOnce.Do(func() {
		_MLAddBroadcastableBrickClass = MLAddBroadcastableBrickClass{class: objc.GetClass("MLAddBroadcastableBrick")}
	})
	return _MLAddBroadcastableBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAddBroadcastableBrickClass returns the class object for MLAddBroadcastableBrick.
func GetMLAddBroadcastableBrickClass() MLAddBroadcastableBrickClass {
	return getMLAddBroadcastableBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAddBroadcastableBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAddBroadcastableBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAddBroadcastableBrickClass) Alloc() MLAddBroadcastableBrick {
	rv := objc.SendIfResponds[MLAddBroadcastableBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAddBroadcastableBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLAddBroadcastableBrick.HasGPUSupport]
//   - [MLAddBroadcastableBrick.InputRanks]
//   - [MLAddBroadcastableBrick.InputShapes]
//   - [MLAddBroadcastableBrick.OutputRanks]
//   - [MLAddBroadcastableBrick.OutputShapes]
//   - [MLAddBroadcastableBrick.SetupForInputShapesWithParameters]
//   - [MLAddBroadcastableBrick.ShapeInfoNeeded]
//   - [MLAddBroadcastableBrick.InitWithParameters]
//   - [MLAddBroadcastableBrick.DebugDescription]
//   - [MLAddBroadcastableBrick.Description]
//   - [MLAddBroadcastableBrick.Hash]
//   - [MLAddBroadcastableBrick.Superclass]
type MLAddBroadcastableBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAddBroadcastableBrickFromID constructs a [MLAddBroadcastableBrick] from an objc.ID.
func MLAddBroadcastableBrickFromID(id objc.ID) MLAddBroadcastableBrick {
	return MLAddBroadcastableBrick{objectivec.Object{ID: id}}
}

// Ensure MLAddBroadcastableBrick implements IMLAddBroadcastableBrick.
var _ IMLAddBroadcastableBrick = MLAddBroadcastableBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAddBroadcastableBrick] class.
//
// # Methods
//
//   - [IMLAddBroadcastableBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLAddBroadcastableBrick.HasGPUSupport]
//   - [IMLAddBroadcastableBrick.InputRanks]
//   - [IMLAddBroadcastableBrick.InputShapes]
//   - [IMLAddBroadcastableBrick.OutputRanks]
//   - [IMLAddBroadcastableBrick.OutputShapes]
//   - [IMLAddBroadcastableBrick.SetupForInputShapesWithParameters]
//   - [IMLAddBroadcastableBrick.ShapeInfoNeeded]
//   - [IMLAddBroadcastableBrick.InitWithParameters]
//   - [IMLAddBroadcastableBrick.DebugDescription]
//   - [IMLAddBroadcastableBrick.Description]
//   - [IMLAddBroadcastableBrick.Hash]
//   - [IMLAddBroadcastableBrick.Superclass]
type IMLAddBroadcastableBrick interface {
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
	InitWithParameters(parameters objectivec.IObject) MLAddBroadcastableBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAddBroadcastableBrick) Init() MLAddBroadcastableBrick {
	rv := objc.SendIfResponds[MLAddBroadcastableBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAddBroadcastableBrick) Autorelease() MLAddBroadcastableBrick {
	rv := objc.SendIfResponds[MLAddBroadcastableBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAddBroadcastableBrick creates a new MLAddBroadcastableBrick instance.
func NewMLAddBroadcastableBrick() MLAddBroadcastableBrick {
	class := getMLAddBroadcastableBrickClass()
	rv := objc.SendIfResponds[MLAddBroadcastableBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAddBroadcastableBrickWithParameters(parameters objectivec.IObject) MLAddBroadcastableBrick {
	instance := getMLAddBroadcastableBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAddBroadcastableBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLAddBroadcastableBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) InitWithParameters(parameters objectivec.IObject) MLAddBroadcastableBrick {
	rv := objc.SendIfResponds[MLAddBroadcastableBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAddBroadcastableBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
