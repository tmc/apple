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
// MLModelStructureProgramNamedValueType extends [publicapi.MLModelStructureProgramNamedValueType] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgramNamedValueType{MLModelStructureProgramNamedValueType: x}
//
// # Methods
//
//   - [MLModelStructureProgramNamedValueType.InitWithMILNamedValueType]
//   - [MLModelStructureProgramNamedValueType.InitWithNameType]
type MLModelStructureProgramNamedValueType struct {
	publicapi.MLModelStructureProgramNamedValueType
}

var _ publicapi.IMLModelStructureProgramNamedValueType = MLModelStructureProgramNamedValueType{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramNamedValueType) InitWithMILNamedValueType(type_ unsafe.Pointer) publicapi.MLModelStructureProgramNamedValueType {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramNamedValueType](m.ID, objc.Sel("initWithMILNamedValueType:"), type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramNamedValueType) InitWithNameType(name objectivec.IObject, type_ objectivec.IObject) publicapi.MLModelStructureProgramNamedValueType {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramNamedValueType](m.ID, objc.Sel("initWithName:type:"), name, type_)
	return rv
}
