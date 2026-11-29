// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructure extends [publicapi.MLModelStructure] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructure{MLModelStructure: x}
//
// # Methods
//
//   - [MLModelStructure.InitWithNeuralNetwork]
//   - [MLModelStructure.InitWithNeuralNetworkProgramPipeline]
//   - [MLModelStructure.InitWithPipeline]
//   - [MLModelStructure.InitWithProgram]
type MLModelStructure struct {
	publicapi.MLModelStructure
}

var _ publicapi.IMLModelStructure = MLModelStructure{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructure) InitWithNeuralNetwork(network objectivec.IObject) publicapi.MLModelStructure {
	rv := objc.SendIfResponds[publicapi.MLModelStructure](m.ID, objc.Sel("initWithNeuralNetwork:"), network)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructure) InitWithNeuralNetworkProgramPipeline(network objectivec.IObject, program objectivec.IObject, pipeline objectivec.IObject) publicapi.MLModelStructure {
	rv := objc.SendIfResponds[publicapi.MLModelStructure](m.ID, objc.Sel("initWithNeuralNetwork:program:pipeline:"), network, program, pipeline)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructure) InitWithPipeline(pipeline objectivec.IObject) publicapi.MLModelStructure {
	rv := objc.SendIfResponds[publicapi.MLModelStructure](m.ID, objc.Sel("initWithPipeline:"), pipeline)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructure) InitWithProgram(program objectivec.IObject) publicapi.MLModelStructure {
	rv := objc.SendIfResponds[publicapi.MLModelStructure](m.ID, objc.Sel("initWithProgram:"), program)
	return rv
}
