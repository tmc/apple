// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLRangeBrick] class.
var (
	_MLRangeBrickClass     MLRangeBrickClass
	_MLRangeBrickClassOnce sync.Once
)

func getMLRangeBrickClass() MLRangeBrickClass {
	_MLRangeBrickClassOnce.Do(func() {
		_MLRangeBrickClass = MLRangeBrickClass{class: objc.GetClass("MLRangeBrick")}
	})
	return _MLRangeBrickClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLRangeBrickClass returns the class object for MLRangeBrick.
func GetMLRangeBrickClass() MLRangeBrickClass {
	return getMLRangeBrickClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLRangeBrickClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLRangeBrickClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLRangeBrickClass) Alloc() MLRangeBrick {
	rv := objc.SendIfResponds[MLRangeBrick](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLRangeBrick.ComputeDynamicOutputShape]
//   - [MLRangeBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [MLRangeBrick.EndValueParameter]
//   - [MLRangeBrick.HasDynamicOutputShape]
//   - [MLRangeBrick.HasGPUSupport]
//   - [MLRangeBrick.SetupForInputShapesWithParameters]
//   - [MLRangeBrick.Size]
//   - [MLRangeBrick.Start]
//   - [MLRangeBrick.StartValueParameter]
//   - [MLRangeBrick.StepSize]
//   - [MLRangeBrick.StepSizeValueParameter]
//   - [MLRangeBrick.InitWithParameters]
//   - [MLRangeBrick.DebugDescription]
//   - [MLRangeBrick.Description]
//   - [MLRangeBrick.Hash]
//   - [MLRangeBrick.Superclass]
type MLRangeBrick struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLRangeBrickFromID constructs a [MLRangeBrick] from an objc.ID.
func MLRangeBrickFromID(id objc.ID) MLRangeBrick {
	return MLRangeBrick{objectivec.Object{ID: id}}
}

// Ensure MLRangeBrick implements IMLRangeBrick.
var _ IMLRangeBrick = MLRangeBrick{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLRangeBrick] class.
//
// # Methods
//
//   - [IMLRangeBrick.ComputeDynamicOutputShape]
//   - [IMLRangeBrick.ComputeOnCPUWithInputTensorsOutputTensors]
//   - [IMLRangeBrick.EndValueParameter]
//   - [IMLRangeBrick.HasDynamicOutputShape]
//   - [IMLRangeBrick.HasGPUSupport]
//   - [IMLRangeBrick.SetupForInputShapesWithParameters]
//   - [IMLRangeBrick.Size]
//   - [IMLRangeBrick.Start]
//   - [IMLRangeBrick.StartValueParameter]
//   - [IMLRangeBrick.StepSize]
//   - [IMLRangeBrick.StepSizeValueParameter]
//   - [IMLRangeBrick.InitWithParameters]
//   - [IMLRangeBrick.DebugDescription]
//   - [IMLRangeBrick.Description]
//   - [IMLRangeBrick.Hash]
//   - [IMLRangeBrick.Superclass]
type IMLRangeBrick interface {
	objectivec.IObject

	// Topic: Methods

	ComputeDynamicOutputShape(shape objectivec.IObject) objectivec.IObject
	ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject)
	EndValueParameter() float32
	HasDynamicOutputShape(shape uint64) bool
	HasGPUSupport() bool
	SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject
	Size() int32
	Start() float32
	StartValueParameter() float32
	StepSize() float32
	StepSizeValueParameter() float32
	InitWithParameters(parameters objectivec.IObject) MLRangeBrick
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLRangeBrick) Init() MLRangeBrick {
	rv := objc.SendIfResponds[MLRangeBrick](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLRangeBrick) Autorelease() MLRangeBrick {
	rv := objc.SendIfResponds[MLRangeBrick](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLRangeBrick creates a new MLRangeBrick instance.
func NewMLRangeBrick() MLRangeBrick {
	class := getMLRangeBrickClass()
	rv := objc.SendIfResponds[MLRangeBrick](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLRangeBrickWithParameters(parameters objectivec.IObject) MLRangeBrick {
	instance := getMLRangeBrickClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLRangeBrick{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:"), parameters)
	return MLRangeBrickFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) ComputeDynamicOutputShape(shape objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("computeDynamicOutputShape:"), shape)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) ComputeOnCPUWithInputTensorsOutputTensors(tensors objectivec.IObject, tensors2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("computeOnCPUWithInputTensors:outputTensors:"), tensors, tensors2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) HasDynamicOutputShape(shape uint64) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasDynamicOutputShape:"), shape)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) HasGPUSupport() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasGPUSupport"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) SetupForInputShapesWithParameters(shapes objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("setupForInputShapes:withParameters:"), shapes, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) InitWithParameters(parameters objectivec.IObject) MLRangeBrick {
	rv := objc.SendIfResponds[MLRangeBrick](m.ID, objc.Sel("initWithParameters:"), parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) EndValueParameter() float32 {
	rv := objc.SendIfResponds[float32](m.ID, objc.Sel("endValueParameter"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) Size() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("size"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) Start() float32 {
	rv := objc.SendIfResponds[float32](m.ID, objc.Sel("start"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) StartValueParameter() float32 {
	rv := objc.SendIfResponds[float32](m.ID, objc.Sel("startValueParameter"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) StepSize() float32 {
	rv := objc.SendIfResponds[float32](m.ID, objc.Sel("stepSize"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) StepSizeValueParameter() float32 {
	rv := objc.SendIfResponds[float32](m.ID, objc.Sel("stepSizeValueParameter"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLRangeBrick) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
