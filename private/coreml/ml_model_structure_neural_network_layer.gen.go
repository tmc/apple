// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureNeuralNetworkLayer extends [publicapi.MLModelStructureNeuralNetworkLayer] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureNeuralNetworkLayer{MLModelStructureNeuralNetworkLayer: x}
//
// # Methods
//
//   - [MLModelStructureNeuralNetworkLayer.InitWithNameTypeInputNamesOutputNamesPath]
//   - [MLModelStructureNeuralNetworkLayer.Path]
type MLModelStructureNeuralNetworkLayer struct {
	publicapi.MLModelStructureNeuralNetworkLayer
}

var _ publicapi.IMLModelStructureNeuralNetworkLayer = MLModelStructureNeuralNetworkLayer{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureNeuralNetworkLayer) InitWithNameTypeInputNamesOutputNamesPath(name objectivec.IObject, type_ objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, path objectivec.IObject) publicapi.MLModelStructureNeuralNetworkLayer {
	rv := objc.SendIfResponds[publicapi.MLModelStructureNeuralNetworkLayer](m.ID, objc.Sel("initWithName:type:inputNames:outputNames:path:"), name, type_, names, names2, path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureNeuralNetworkLayer) Path() IMLModelStructurePath {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("path"))
	return MLModelStructurePathFromID(objc.ID(rv))
}
