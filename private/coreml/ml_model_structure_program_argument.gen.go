// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureProgramArgument extends [publicapi.MLModelStructureProgramArgument] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgramArgument{MLModelStructureProgramArgument: x}
//
// # Methods
//
//   - [MLModelStructureProgramArgument.InitWithBindings]
//   - [MLModelStructureProgramArgument.InitWithMILArguments]
type MLModelStructureProgramArgument struct {
	publicapi.MLModelStructureProgramArgument
}

var _ publicapi.IMLModelStructureProgramArgument = MLModelStructureProgramArgument{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramArgument) InitWithBindings(bindings objectivec.IObject) publicapi.MLModelStructureProgramArgument {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramArgument](m.ID, objc.Sel("initWithBindings:"), bindings)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramArgument) InitWithMILArguments(mILArguments unsafe.Pointer) publicapi.MLModelStructureProgramArgument {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramArgument](m.ID, objc.Sel("initWithMILArguments:"), mILArguments)
	return rv
}
