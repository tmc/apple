// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureProgramFunction extends [publicapi.MLModelStructureProgramFunction] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgramFunction{MLModelStructureProgramFunction: x}
//
// # Methods
//
//   - [MLModelStructureProgramFunction.InitWithInputsBlock]
type MLModelStructureProgramFunction struct {
	publicapi.MLModelStructureProgramFunction
}

var _ publicapi.IMLModelStructureProgramFunction = MLModelStructureProgramFunction{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramFunction) InitWithInputsBlock(inputs objectivec.IObject, block objectivec.IObject) publicapi.MLModelStructureProgramFunction {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramFunction](m.ID, objc.Sel("initWithInputs:block:"), inputs, block)
	return rv
}
