// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCompilerNeuralNetworkOutput] class.
var (
	_MLCompilerNeuralNetworkOutputClass     MLCompilerNeuralNetworkOutputClass
	_MLCompilerNeuralNetworkOutputClassOnce sync.Once
)

func getMLCompilerNeuralNetworkOutputClass() MLCompilerNeuralNetworkOutputClass {
	_MLCompilerNeuralNetworkOutputClassOnce.Do(func() {
		_MLCompilerNeuralNetworkOutputClass = MLCompilerNeuralNetworkOutputClass{class: objc.GetClass("MLCompilerNeuralNetworkOutput")}
	})
	return _MLCompilerNeuralNetworkOutputClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCompilerNeuralNetworkOutputClass returns the class object for MLCompilerNeuralNetworkOutput.
func GetMLCompilerNeuralNetworkOutputClass() MLCompilerNeuralNetworkOutputClass {
	return getMLCompilerNeuralNetworkOutputClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCompilerNeuralNetworkOutputClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCompilerNeuralNetworkOutputClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCompilerNeuralNetworkOutputClass) Alloc() MLCompilerNeuralNetworkOutput {
	rv := objc.SendIfResponds[MLCompilerNeuralNetworkOutput](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCompilerNeuralNetworkOutput struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCompilerNeuralNetworkOutputFromID constructs a [MLCompilerNeuralNetworkOutput] from an objc.ID.
func MLCompilerNeuralNetworkOutputFromID(id objc.ID) MLCompilerNeuralNetworkOutput {
	return MLCompilerNeuralNetworkOutput{objectivec.Object{ID: id}}
}

// Ensure MLCompilerNeuralNetworkOutput implements IMLCompilerNeuralNetworkOutput.
var _ IMLCompilerNeuralNetworkOutput = MLCompilerNeuralNetworkOutput{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCompilerNeuralNetworkOutput] class.
type IMLCompilerNeuralNetworkOutput interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCompilerNeuralNetworkOutput) Init() MLCompilerNeuralNetworkOutput {
	rv := objc.SendIfResponds[MLCompilerNeuralNetworkOutput](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCompilerNeuralNetworkOutput) Autorelease() MLCompilerNeuralNetworkOutput {
	rv := objc.SendIfResponds[MLCompilerNeuralNetworkOutput](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCompilerNeuralNetworkOutput creates a new MLCompilerNeuralNetworkOutput instance.
func NewMLCompilerNeuralNetworkOutput() MLCompilerNeuralNetworkOutput {
	class := getMLCompilerNeuralNetworkOutputClass()
	rv := objc.SendIfResponds[MLCompilerNeuralNetworkOutput](objc.ID(class.class), objc.Sel("new"))
	return rv
}
