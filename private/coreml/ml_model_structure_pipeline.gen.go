// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelStructurePipeline extends [publicapi.MLModelStructurePipeline] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelStructurePipeline{MLModelStructurePipeline: x}
//
// # Methods
//
//   - [MLModelStructurePipeline.InitWithSubModelNamesSubModels]
type MLModelStructurePipeline struct {
	publicapi.MLModelStructurePipeline
}

var _ publicapi.IMLModelStructurePipeline = MLModelStructurePipeline{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelStructurePipeline) InitWithSubModelNamesSubModels(names objectivec.IObject, models objectivec.IObject) publicapi.MLModelStructurePipeline {
	rv := objc.SendIfResponds[publicapi.MLModelStructurePipeline](m.ID, objc.Sel("initWithSubModelNames:subModels:"), names, models)
	return rv
}
