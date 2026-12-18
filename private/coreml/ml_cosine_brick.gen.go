// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCosineBrick] class.
var (
	_MLCosineBrickClass     MLCosineBrickClass
	_MLCosineBrickClassOnce sync.Once
)

func getMLCosineBrickClass() MLCosineBrickClass {
	_MLCosineBrickClassOnce.Do(func() {
		_MLCosineBrickClass = MLCosineBrickClass{class: objc.GetClass("MLCosineBrick")}
	})
	return _MLCosineBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCosineBrickClass returns the class object for MLCosineBrick.
func GetMLCosineBrickClass() MLCosineBrickClass {
	return getMLCosineBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCosineBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCosineBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCosineBrickClass) Alloc() MLCosineBrick {
	rv := objc.SendIfResponds[MLCosineBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCosineBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLCosineBrick.HasGPUSupport]
//   - [MLCosineBrick.InputRanks]
//   - [MLCosineBrick.InputShapes]
//   - [MLCosineBrick.OutputRanks]
//   - [MLCosineBrick.OutputShapes]
//   - [MLCosineBrick.SetupForInputShapesWithParameters]
//   - [MLCosineBrick.InitWithParameters]
//   - [MLCosineBrick.DebugDescription]
//   - [MLCosineBrick.Description]
//   - [MLCosineBrick.Hash]
//   - [MLCosineBrick.Superclass]
type MLCosineBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCosineBrickFromID constructs a [MLCosineBrick] from an objc.ID.
func MLCosineBrickFromID(id objc.ID) MLCosineBrick {
	return MLCosineBrick{objectivec.Object{ID: id}}
}

// Ensure MLCosineBrick implements IMLCosineBrick.
var _ IMLCosineBrick = MLCosineBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCosineBrick] class.
//
// # Methods
//
//   - [IMLCosineBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLCosineBrick.HasGPUSupport]
//   - [IMLCosineBrick.InputRanks]
//   - [IMLCosineBrick.InputShapes]
//   - [IMLCosineBrick.OutputRanks]
//   - [IMLCosineBrick.OutputShapes]
//   - [IMLCosineBrick.SetupForInputShapesWithParameters]
//   - [IMLCosineBrick.InitWithParameters]
//   - [IMLCosineBrick.DebugDescription]
//   - [IMLCosineBrick.Description]
//   - [IMLCosineBrick.Hash]
//   - [IMLCosineBrick.Superclass]
type IMLCosineBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	InputRanks() foundation.INSArray
	InputShapes() foundation.INSArray
	OutputRanks() foundation.INSArray
	OutputShapes() foundation.INSArray
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	InitWithParameters(parameters objectivec.IObject) MLCosineBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCosineBrick) Init() MLCosineBrick {
	rv := objc.SendIfResponds[MLCosineBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCosineBrick) Autorelease() MLCosineBrick {
	rv := objc.SendIfResponds[MLCosineBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCosineBrick creates a new MLCosineBrick instance.
func NewMLCosineBrick() MLCosineBrick {
	class := getMLCosineBrickClass()
	rv := objc.SendIfResponds[MLCosineBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCosineBrickWithParameters(parameters objectivec.IObject) MLCosineBrick {
	instance := getMLCosineBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCosineBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLCosineBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) InitWithParameters(parameters objectivec.IObject) MLCosineBrick {
	rv := objc.SendIfResponds[MLCosineBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) InputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) InputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) OutputRanks() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputRanks"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) OutputShapes() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputShapes"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCosineBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
