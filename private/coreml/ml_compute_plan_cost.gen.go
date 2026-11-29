// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputePlanCost extends [publicapi.MLComputePlanCost] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLComputePlanCost{MLComputePlanCost: x}
//
// # Methods
//
//   - [MLComputePlanCost.InitWithWeight]
type MLComputePlanCost struct {
	publicapi.MLComputePlanCost
}

var _ publicapi.IMLComputePlanCost = MLComputePlanCost{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanCost) InitWithWeight(weight float64) publicapi.MLComputePlanCost {
	rv := objc.SendIfResponds[publicapi.MLComputePlanCost](m.ID, objc.Sel("initWithWeight:"), weight)
	return rv
}
