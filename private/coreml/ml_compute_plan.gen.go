// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLComputePlan] class.
var (
	_MLComputePlanClass     MLComputePlanClass
	_MLComputePlanClassOnce sync.Once
)

func getMLComputePlanClass() MLComputePlanClass {
	_MLComputePlanClassOnce.Do(func() {
		_MLComputePlanClass = MLComputePlanClass{class: objc.GetClass("MLComputePlan")}
	})
	return _MLComputePlanClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLComputePlanClass returns the class object for MLComputePlan.
func GetMLComputePlanClass() MLComputePlanClass {
	return getMLComputePlanClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLComputePlanClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLComputePlanClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputePlan extends [publicapi.MLComputePlan] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLComputePlan{MLComputePlan: x}
//
// # Methods
//
//   - [MLComputePlan.InitWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration]
//   - [MLComputePlan.ComputeDevicesBySupportedComputeUnits]
//   - [MLComputePlan.Configuration]
//   - [MLComputePlan.ExecutionScheduleByModelStructurePath]
//   - [MLComputePlan.ModelAssetStorageType]
//   - [MLComputePlan.ModelDescription]
type MLComputePlan struct {
	publicapi.MLComputePlan
}

var _ publicapi.IMLComputePlan = MLComputePlan{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlan) InitWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration(structure objectivec.IObject, description objectivec.IObject, type_ int64, schedule objectivec.IObject, configuration objectivec.IObject) publicapi.MLComputePlan {
	rv := objc.SendIfResponds[publicapi.MLComputePlan](m.ID, objc.Sel("initWithModelStructure:modelDescription:modelAssetStorageType:executionSchedule:configuration:"), structure, description, type_, schedule, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLComputePlanClass MLComputePlanClass) ComputePlanOfModelStructureModelAssetConfigurationError(structure objectivec.IObject, asset objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLComputePlanClass.class), objc.Sel("computePlanOfModelStructure:modelAsset:configuration:error:"), structure, asset, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlan) ComputeDevicesBySupportedComputeUnits() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("computeDevicesBySupportedComputeUnits"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlan) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlan) ExecutionScheduleByModelStructurePath() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executionScheduleByModelStructurePath"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlan) ModelAssetStorageType() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("modelAssetStorageType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlan) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}
