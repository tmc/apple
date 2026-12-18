// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLGeluActivationBrick] class.
var (
	_MLGeluActivationBrickClass     MLGeluActivationBrickClass
	_MLGeluActivationBrickClassOnce sync.Once
)

func getMLGeluActivationBrickClass() MLGeluActivationBrickClass {
	_MLGeluActivationBrickClassOnce.Do(func() {
		_MLGeluActivationBrickClass = MLGeluActivationBrickClass{class: objc.GetClass("MLGeluActivationBrick")}
	})
	return _MLGeluActivationBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLGeluActivationBrickClass returns the class object for MLGeluActivationBrick.
func GetMLGeluActivationBrickClass() MLGeluActivationBrickClass {
	return getMLGeluActivationBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLGeluActivationBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLGeluActivationBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLGeluActivationBrickClass) Alloc() MLGeluActivationBrick {
	rv := objc.SendIfResponds[MLGeluActivationBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLGeluActivationBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLGeluActivationBrick.HasGPUSupport]
//   - [MLGeluActivationBrick.SetupForInputShapesWithParameters]
//   - [MLGeluActivationBrick.Size]
//   - [MLGeluActivationBrick.InitWithParameters]
//   - [MLGeluActivationBrick.DebugDescription]
//   - [MLGeluActivationBrick.Description]
//   - [MLGeluActivationBrick.Hash]
//   - [MLGeluActivationBrick.Superclass]
type MLGeluActivationBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLGeluActivationBrickFromID constructs a [MLGeluActivationBrick] from an objc.ID.
func MLGeluActivationBrickFromID(id objc.ID) MLGeluActivationBrick {
	return MLGeluActivationBrick{objectivec.Object{ID: id}}
}

// Ensure MLGeluActivationBrick implements IMLGeluActivationBrick.
var _ IMLGeluActivationBrick = MLGeluActivationBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLGeluActivationBrick] class.
//
// # Methods
//
//   - [IMLGeluActivationBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLGeluActivationBrick.HasGPUSupport]
//   - [IMLGeluActivationBrick.SetupForInputShapesWithParameters]
//   - [IMLGeluActivationBrick.Size]
//   - [IMLGeluActivationBrick.InitWithParameters]
//   - [IMLGeluActivationBrick.DebugDescription]
//   - [IMLGeluActivationBrick.Description]
//   - [IMLGeluActivationBrick.Hash]
//   - [IMLGeluActivationBrick.Superclass]
type IMLGeluActivationBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	Size() uint64
	InitWithParameters(parameters objectivec.IObject) MLGeluActivationBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLGeluActivationBrick) Init() MLGeluActivationBrick {
	rv := objc.SendIfResponds[MLGeluActivationBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLGeluActivationBrick) Autorelease() MLGeluActivationBrick {
	rv := objc.SendIfResponds[MLGeluActivationBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLGeluActivationBrick creates a new MLGeluActivationBrick instance.
func NewMLGeluActivationBrick() MLGeluActivationBrick {
	class := getMLGeluActivationBrickClass()
	rv := objc.SendIfResponds[MLGeluActivationBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLGeluActivationBrickWithParameters(parameters objectivec.IObject) MLGeluActivationBrick {
	instance := getMLGeluActivationBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLGeluActivationBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLGeluActivationBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) InitWithParameters(parameters objectivec.IObject) MLGeluActivationBrick {
	rv := objc.SendIfResponds[MLGeluActivationBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) Size() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("size"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGeluActivationBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
