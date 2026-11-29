// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructureProgramOperation extends [publicapi.MLModelStructureProgramOperation] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructureProgramOperation{MLModelStructureProgramOperation: x}
//
// # Methods
//
//   - [MLModelStructureProgramOperation.InitWithMILOperationPath]
//   - [MLModelStructureProgramOperation.InitWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId]
//   - [MLModelStructureProgramOperation.MilId]
//   - [MLModelStructureProgramOperation.MilTextLocation]
//   - [MLModelStructureProgramOperation.Path]
type MLModelStructureProgramOperation struct {
	publicapi.MLModelStructureProgramOperation
}

var _ publicapi.IMLModelStructureProgramOperation = MLModelStructureProgramOperation{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramOperation) InitWithMILOperationPath(mILOperation unsafe.Pointer, path unsafe.Pointer) publicapi.MLModelStructureProgramOperation {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramOperation](m.ID, objc.Sel("initWithMILOperation:path:"), mILOperation, path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramOperation) InitWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId(name objectivec.IObject, inputs objectivec.IObject, outputs objectivec.IObject, blocks objectivec.IObject, path objectivec.IObject, location objectivec.IObject, id objectivec.IObject) publicapi.MLModelStructureProgramOperation {
	rv := objc.SendIfResponds[publicapi.MLModelStructureProgramOperation](m.ID, objc.Sel("initWithOperatorName:inputs:outputs:blocks:path:milTextLocation:milId:"), name, inputs, outputs, blocks, path, location, id)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramOperation) MilId() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("milId"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramOperation) MilTextLocation() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("milTextLocation"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructureProgramOperation) Path() IMLModelStructurePath {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("path"))
	return MLModelStructurePathFromID(objc.ID(rv))
}
