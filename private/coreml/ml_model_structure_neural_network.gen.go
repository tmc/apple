// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureNeuralNetwork extends [publicapi.MLModelStructureNeuralNetwork] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureNeuralNetwork{MLModelStructureNeuralNetwork: x}
//
// # Methods
//
//   - [MLModelStructureNeuralNetwork.InitWithLayers]
type MLModelStructureNeuralNetwork struct {
	publicapi.MLModelStructureNeuralNetwork
}

var _ publicapi.IMLModelStructureNeuralNetwork = MLModelStructureNeuralNetwork{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureNeuralNetwork) InitWithLayers(layers objectivec.IObject) publicapi.MLModelStructureNeuralNetwork {
	rv := objc.SendIfResponds[publicapi.MLModelStructureNeuralNetwork](m.ID, objc.Sel("initWithLayers:"), layers)
	return rv
}
