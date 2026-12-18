// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLErfActivationBrick] class.
var (
	_MLErfActivationBrickClass     MLErfActivationBrickClass
	_MLErfActivationBrickClassOnce sync.Once
)

func getMLErfActivationBrickClass() MLErfActivationBrickClass {
	_MLErfActivationBrickClassOnce.Do(func() {
		_MLErfActivationBrickClass = MLErfActivationBrickClass{class: objc.GetClass("MLErfActivationBrick")}
	})
	return _MLErfActivationBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLErfActivationBrickClass returns the class object for MLErfActivationBrick.
func GetMLErfActivationBrickClass() MLErfActivationBrickClass {
	return getMLErfActivationBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLErfActivationBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLErfActivationBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLErfActivationBrickClass) Alloc() MLErfActivationBrick {
	rv := objc.SendIfResponds[MLErfActivationBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLErfActivationBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLErfActivationBrick.HasGPUSupport]
//   - [MLErfActivationBrick.SetupForInputShapesWithParameters]
//   - [MLErfActivationBrick.Size]
//   - [MLErfActivationBrick.InitWithParameters]
//   - [MLErfActivationBrick.DebugDescription]
//   - [MLErfActivationBrick.Description]
//   - [MLErfActivationBrick.Hash]
//   - [MLErfActivationBrick.Superclass]
type MLErfActivationBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLErfActivationBrickFromID constructs a [MLErfActivationBrick] from an objc.ID.
func MLErfActivationBrickFromID(id objc.ID) MLErfActivationBrick {
	return MLErfActivationBrick{objectivec.Object{ID: id}}
}

// Ensure MLErfActivationBrick implements IMLErfActivationBrick.
var _ IMLErfActivationBrick = MLErfActivationBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLErfActivationBrick] class.
//
// # Methods
//
//   - [IMLErfActivationBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLErfActivationBrick.HasGPUSupport]
//   - [IMLErfActivationBrick.SetupForInputShapesWithParameters]
//   - [IMLErfActivationBrick.Size]
//   - [IMLErfActivationBrick.InitWithParameters]
//   - [IMLErfActivationBrick.DebugDescription]
//   - [IMLErfActivationBrick.Description]
//   - [IMLErfActivationBrick.Hash]
//   - [IMLErfActivationBrick.Superclass]
type IMLErfActivationBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	HasGPUSupport() bool
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	Size() uint64
	InitWithParameters(parameters objectivec.IObject) MLErfActivationBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLErfActivationBrick) Init() MLErfActivationBrick {
	rv := objc.SendIfResponds[MLErfActivationBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLErfActivationBrick) Autorelease() MLErfActivationBrick {
	rv := objc.SendIfResponds[MLErfActivationBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLErfActivationBrick creates a new MLErfActivationBrick instance.
func NewMLErfActivationBrick() MLErfActivationBrick {
	class := getMLErfActivationBrickClass()
	rv := objc.SendIfResponds[MLErfActivationBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLErfActivationBrickWithParameters(parameters objectivec.IObject) MLErfActivationBrick {
	instance := getMLErfActivationBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLErfActivationBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLErfActivationBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) InitWithParameters(parameters objectivec.IObject) MLErfActivationBrick {
	rv := objc.SendIfResponds[MLErfActivationBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) Size() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("size"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLErfActivationBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
