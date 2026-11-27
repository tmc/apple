// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureProgramBinding extends [publicapi.MLModelStructureProgramBinding] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgramBinding{MLModelStructureProgramBinding: x}
//
// # Methods
//
//   - [MLModelStructureProgramBinding.InitWithName]
//   - [MLModelStructureProgramBinding.InitWithValue]
type MLModelStructureProgramBinding struct {
	publicapi.MLModelStructureProgramBinding
}

var _ publicapi.IMLModelStructureProgramBinding = MLModelStructureProgramBinding{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramBinding) InitWithName(name objectivec.IObject) publicapi.MLModelStructureProgramBinding {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramBinding](m.ID, objc.Sel("initWithName:"), name)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramBinding) InitWithValue(value objectivec.IObject) publicapi.MLModelStructureProgramBinding {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramBinding](m.ID, objc.Sel("initWithValue:"), value)
	return rv
}
