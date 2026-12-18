// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLExpBrick] class.
var (
	_MLExpBrickClass     MLExpBrickClass
	_MLExpBrickClassOnce sync.Once
)

func getMLExpBrickClass() MLExpBrickClass {
	_MLExpBrickClassOnce.Do(func() {
		_MLExpBrickClass = MLExpBrickClass{class: objc.GetClass("MLExpBrick")}
	})
	return _MLExpBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLExpBrickClass returns the class object for MLExpBrick.
func GetMLExpBrickClass() MLExpBrickClass {
	return getMLExpBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLExpBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLExpBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLExpBrickClass) Alloc() MLExpBrick {
	rv := objc.SendIfResponds[MLExpBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLExpBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLExpBrick.HasGPUSupport]
//   - [MLExpBrick.InputRanks]
//   - [MLExpBrick.InputShapes]
//   - [MLExpBrick.OutputRanks]
//   - [MLExpBrick.OutputShapes]
//   - [MLExpBrick.SetupForInputShapesWithParameters]
//   - [MLExpBrick.WithBase2]
//   - [MLExpBrick.InitWithParameters]
//   - [MLExpBrick.DebugDescription]
//   - [MLExpBrick.Description]
//   - [MLExpBrick.Hash]
//   - [MLExpBrick.Superclass]
type MLExpBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLExpBrickFromID constructs a [MLExpBrick] from an objc.ID.
func MLExpBrickFromID(id objc.ID) MLExpBrick {
	return MLExpBrick{objectivec.Object{ID: id}}
}

// Ensure MLExpBrick implements IMLExpBrick.
var _ IMLExpBrick = MLExpBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLExpBrick] class.
//
// # Methods
//
//   - [IMLExpBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLExpBrick.HasGPUSupport]
//   - [IMLExpBrick.InputRanks]
//   - [IMLExpBrick.InputShapes]
//   - [IMLExpBrick.OutputRanks]
//   - [IMLExpBrick.OutputShapes]
//   - [IMLExpBrick.SetupForInputShapesWithParameters]
//   - [IMLExpBrick.WithBase2]
//   - [IMLExpBrick.InitWithParameters]
//   - [IMLExpBrick.DebugDescription]
//   - [IMLExpBrick.Description]
//   - [IMLExpBrick.Hash]
//   - [IMLExpBrick.Superclass]
type IMLExpBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	WithBase2() bool
	InitWithParameters(parameters objectivec.IObject) MLExpBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLExpBrick) Init() MLExpBrick {
	rv := objc.SendIfResponds[MLExpBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLExpBrick) Autorelease() MLExpBrick {
	rv := objc.SendIfResponds[MLExpBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLExpBrick creates a new MLExpBrick instance.
func NewMLExpBrick() MLExpBrick {
	class := getMLExpBrickClass()
	rv := objc.SendIfResponds[MLExpBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLExpBrickWithParameters(parameters objectivec.IObject) MLExpBrick {
	instance := getMLExpBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLExpBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLExpBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) InitWithParameters(parameters objectivec.IObject) MLExpBrick {
	rv := objc.SendIfResponds[MLExpBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLExpBrick) WithBase2() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("withBase2"))
	return rv
}
