// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureProgram extends [publicapi.MLModelStructureProgram] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgram{MLModelStructureProgram: x}
//
// # Methods
//
//   - [MLModelStructureProgram.InitWithFunctions]
//   - [MLModelStructureProgram.MainFunction]
type MLModelStructureProgram struct {
	publicapi.MLModelStructureProgram
}

var _ publicapi.IMLModelStructureProgram = MLModelStructureProgram{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgram) InitWithFunctions(functions objectivec.IObject) publicapi.MLModelStructureProgram {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgram](m.ID, objc.Sel("initWithFunctions:"), functions)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgram) MainFunction() publicapi.IMLModelStructureProgramFunction {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("mainFunction"))
	return publicapi.MLModelStructureProgramFunctionFromID(objc.ID(rv))
}
