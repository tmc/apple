// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureProgramBlock extends [publicapi.MLModelStructureProgramBlock] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgramBlock{MLModelStructureProgramBlock: x}
//
// # Methods
//
//   - [MLModelStructureProgramBlock.InitWithInputsOutputNamesOperations]
type MLModelStructureProgramBlock struct {
	publicapi.MLModelStructureProgramBlock
}

var _ publicapi.IMLModelStructureProgramBlock = MLModelStructureProgramBlock{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramBlock) InitWithInputsOutputNamesOperations(inputs objectivec.IObject, names objectivec.IObject, operations objectivec.IObject) publicapi.MLModelStructureProgramBlock {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramBlock](m.ID, objc.Sel("initWithInputs:outputNames:operations:"), inputs, names, operations)
	return rv
}
