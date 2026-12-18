// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLTileBrick] class.
var (
	_MLTileBrickClass     MLTileBrickClass
	_MLTileBrickClassOnce sync.Once
)

func getMLTileBrickClass() MLTileBrickClass {
	_MLTileBrickClassOnce.Do(func() {
		_MLTileBrickClass = MLTileBrickClass{class: objc.GetClass("MLTileBrick")}
	})
	return _MLTileBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLTileBrickClass returns the class object for MLTileBrick.
func GetMLTileBrickClass() MLTileBrickClass {
	return getMLTileBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLTileBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLTileBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLTileBrickClass) Alloc() MLTileBrick {
	rv := objc.SendIfResponds[MLTileBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLTileBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLTileBrick.HasGPUSupport]
//   - [MLTileBrick.InputRanks]
//   - [MLTileBrick.InputShapes]
//   - [MLTileBrick.OutputRanks]
//   - [MLTileBrick.OutputShapes]
//   - [MLTileBrick.Reps]
//   - [MLTileBrick.SetupForInputShapesWithParameters]
//   - [MLTileBrick.ShapeInfoNeeded]
//   - [MLTileBrick.InitWithParameters]
//   - [MLTileBrick.DebugDescription]
//   - [MLTileBrick.Description]
//   - [MLTileBrick.Hash]
//   - [MLTileBrick.Superclass]
type MLTileBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTileBrickFromID constructs a [MLTileBrick] from an objc.ID.
func MLTileBrickFromID(id objc.ID) MLTileBrick {
	return MLTileBrick{objectivec.Object{ID: id}}
}

// Ensure MLTileBrick implements IMLTileBrick.
var _ IMLTileBrick = MLTileBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLTileBrick] class.
//
// # Methods
//
//   - [IMLTileBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLTileBrick.HasGPUSupport]
//   - [IMLTileBrick.InputRanks]
//   - [IMLTileBrick.InputShapes]
//   - [IMLTileBrick.OutputRanks]
//   - [IMLTileBrick.OutputShapes]
//   - [IMLTileBrick.Reps]
//   - [IMLTileBrick.SetupForInputShapesWithParameters]
//   - [IMLTileBrick.ShapeInfoNeeded]
//   - [IMLTileBrick.InitWithParameters]
//   - [IMLTileBrick.DebugDescription]
//   - [IMLTileBrick.Description]
//   - [IMLTileBrick.Hash]
//   - [IMLTileBrick.Superclass]
type IMLTileBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	Reps() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	ShapeInfoNeeded() bool
	InitWithParameters(parameters objectivec.IObject) MLTileBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLTileBrick) Init() MLTileBrick {
	rv := objc.SendIfResponds[MLTileBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLTileBrick) Autorelease() MLTileBrick {
	rv := objc.SendIfResponds[MLTileBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLTileBrick creates a new MLTileBrick instance.
func NewMLTileBrick() MLTileBrick {
	class := getMLTileBrickClass()
	rv := objc.SendIfResponds[MLTileBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLTileBrickWithParameters(parameters objectivec.IObject) MLTileBrick {
	instance := getMLTileBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLTileBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLTileBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) InitWithParameters(parameters objectivec.IObject) MLTileBrick {
	rv := objc.SendIfResponds[MLTileBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) Reps() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("reps"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) ShapeInfoNeeded() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("shapeInfoNeeded"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTileBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
