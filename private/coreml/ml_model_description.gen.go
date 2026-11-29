// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelDescription] class.
var (
	_MLModelDescriptionClass     MLModelDescriptionClass
	_MLModelDescriptionClassOnce sync.Once
)

func getMLModelDescriptionClass() MLModelDescriptionClass {
	_MLModelDescriptionClassOnce.Do(func() {
		_MLModelDescriptionClass = MLModelDescriptionClass{class: objc.GetClass("MLModelDescription")}
	})
	return _MLModelDescriptionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelDescriptionClass returns the class object for MLModelDescription.
func GetMLModelDescriptionClass() MLModelDescriptionClass {
	return getMLModelDescriptionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelDescriptionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelDescriptionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelDescription extends [publicapi.MLModelDescription] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelDescription{MLModelDescription: x}
//
// # Methods
//
//   - [MLModelDescription.DebugQuickLookObject]
//   - [MLModelDescription.DefaultFunctionName]
//   - [MLModelDescription.FunctionDescriptions]
//   - [MLModelDescription.HasEnumeratedShapeInputs]
//   - [MLModelDescription.HasRangeShapeInputs]
//   - [MLModelDescription.IsEqualToDescription]
//   - [MLModelDescription.ModelDescriptionBySettingMetadata]
//   - [MLModelDescription.ValidateAsClassifierDescriptionAndReturnError]
//   - [MLModelDescription.ValidateAsRegressorDescriptionAndReturnError]
//   - [MLModelDescription.VerifyInputError]
//   - [MLModelDescription.InitFromModelDescriptionSpecification]
//   - [MLModelDescription.InitFromRawCompiledModelArchiveError]
//   - [MLModelDescription.InitFromRawModelDescriptionSpecification]
//   - [MLModelDescription.InitFromRawModelSpecification]
//   - [MLModelDescription.InitFromSingleFunctionCompiledModelArchiveError]
//   - [MLModelDescription.InitFromSingleFunctionModelDescriptionSpecification]
//   - [MLModelDescription.InitFromSingleFunctionModelSpecification]
//   - [MLModelDescription.InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath]
//   - [MLModelDescription.InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata]
//   - [MLModelDescription.InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata]
//   - [MLModelDescription.InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata]
//   - [MLModelDescription.InitWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath]
//   - [MLModelDescription.InitWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName]
//   - [MLModelDescription.InitWithModelDescriptionSpecificationError]
//   - [MLModelDescription.InitWithModelSpecificationError]
//   - [MLModelDescription.SetClassLabels]
//   - [MLModelDescription.ClassProbabilityFeatureDescription]
//   - [MLModelDescription.FunctionName]
//   - [MLModelDescription.InputFeatureNames]
//   - [MLModelDescription.SetIsUpdatable]
//   - [MLModelDescription.ModelPath]
//   - [MLModelDescription.SetModelPath]
//   - [MLModelDescription.ModelURL]
//   - [MLModelDescription.SetModelURL]
//   - [MLModelDescription.OutputFeatureNames]
//   - [MLModelDescription.SetParameterDescriptionsByKey]
//   - [MLModelDescription.PredictedClassFeatureDescription]
//   - [MLModelDescription.PredictedValueFeatureDescription]
//   - [MLModelDescription.StateFeatureNames]
//   - [MLModelDescription.SetTrainingInputDescriptionsByName]
type MLModelDescription struct {
	publicapi.MLModelDescription
}

var _ publicapi.IMLModelDescription = MLModelDescription{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) DebugQuickLookObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugQuickLookObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) DefaultFunctionName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultFunctionName"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) FunctionDescriptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionDescriptions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) HasEnumeratedShapeInputs() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasEnumeratedShapeInputs"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) HasRangeShapeInputs() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasRangeShapeInputs"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) IsEqualToDescription(description objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isEqualToDescription:"), description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) ModelDescriptionBySettingMetadata(metadata objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescriptionBySettingMetadata:"), metadata)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) ValidateAsClassifierDescriptionAndReturnError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("validateAsClassifierDescriptionAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateAsClassifierDescriptionAndReturnError: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) ValidateAsRegressorDescriptionAndReturnError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("validateAsRegressorDescriptionAndReturnError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateAsRegressorDescriptionAndReturnError: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) VerifyInputError(input objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("verifyInput:error:"), input, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("verifyInput:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromModelDescriptionSpecification(specification unsafe.Pointer) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initFromModelDescriptionSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromRawCompiledModelArchiveError(archive MLModelInputArchiverRef) (publicapi.MLModelDescription, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initFromRawCompiledModelArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModelDescription{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelDescriptionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromRawModelDescriptionSpecification(specification unsafe.Pointer) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initFromRawModelDescriptionSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromRawModelSpecification(specification unsafe.Pointer) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initFromRawModelSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromSingleFunctionCompiledModelArchiveError(archive MLModelInputArchiverRef) (publicapi.MLModelDescription, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initFromSingleFunctionCompiledModelArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModelDescription{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelDescriptionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromSingleFunctionModelDescriptionSpecification(specification unsafe.Pointer) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initFromSingleFunctionModelDescriptionSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitFromSingleFunctionModelSpecification(specification unsafe.Pointer) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initFromSingleFunctionModelSpecification:"), specification)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions3 objectivec.IObject, updatable bool, descriptions4 objectivec.IObject, descriptions5 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, metadata objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, labels objectivec.IObject, url foundation.NSURL, path objectivec.IObject) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initWithInputDescriptions:outputDescriptions:predictedFeatureName:predictedProbabilitiesName:functionDescriptions:isUpdatable:trainingInputDescriptions:parameterDescriptions:orderedInputFeatureNames:orderedOutputFeatureNames:metadata:defaultFunctionName:functionName:classLabels:modelURL:modelPath:"), descriptions, descriptions2, name, name2, descriptions3, updatable, descriptions4, descriptions5, names, names2, metadata, name3, name4, labels, url, path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, metadata objectivec.IObject) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initWithInputDescriptions:outputDescriptions:predictedFeatureName:predictedProbabilitiesName:metadata:"), descriptions, descriptions2, name, name2, metadata)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions3 objectivec.IObject, metadata objectivec.IObject) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initWithInputDescriptions:outputDescriptions:predictedFeatureName:predictedProbabilitiesName:trainingInputDescriptions:metadata:"), descriptions, descriptions2, name, name2, descriptions3, metadata)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions3 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, metadata objectivec.IObject) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initWithInputDescriptions:outputDescriptions:predictedFeatureName:predictedProbabilitiesName:trainingInputDescriptions:orderedInputFeatureNames:orderedOutputFeatureNames:metadata:"), descriptions, descriptions2, name, name2, descriptions3, names, names2, metadata)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath(descriptions objectivec.IObject, descriptions2 objectivec.IObject, descriptions3 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions4 objectivec.IObject, updatable bool, descriptions5 objectivec.IObject, descriptions6 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, names3 objectivec.IObject, metadata objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, labels objectivec.IObject, url foundation.NSURL, path objectivec.IObject) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initWithInputDescriptions:outputDescriptions:stateDescriptions:predictedFeatureName:predictedProbabilitiesName:functionDescriptions:isUpdatable:trainingInputDescriptions:parameterDescriptions:orderedInputFeatureNames:orderedOutputFeatureNames:orderedStateFeatureNames:metadata:defaultFunctionName:functionName:classLabels:modelURL:modelPath:"), descriptions, descriptions2, descriptions3, name, name2, descriptions4, updatable, descriptions5, descriptions6, names, names2, names3, metadata, name3, name4, labels, url, path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName(descriptions objectivec.IObject, descriptions2 objectivec.IObject, descriptions3 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject) publicapi.MLModelDescription {
	rv := objc.SendIfResponds[publicapi.MLModelDescription](m.ID, objc.Sel("initWithInputDescriptions:outputDescriptions:stateDescriptions:predictedFeatureName:predictedProbabilitiesName:functionName:"), descriptions, descriptions2, descriptions3, name, name2, name3)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithModelDescriptionSpecificationError(specification unsafe.Pointer) (publicapi.MLModelDescription, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelDescriptionSpecification:error:"), specification, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModelDescription{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelDescriptionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InitWithModelSpecificationError(specification unsafe.Pointer) (publicapi.MLModelDescription, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithModelSpecification:error:"), specification, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModelDescription{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelDescriptionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelDescriptionClass MLModelDescriptionClass) MetadataWithFormat(format unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelDescriptionClass.class), objc.Sel("metadataWithFormat:"), format)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelDescriptionClass MLModelDescriptionClass) MetadataWithSpecification(specification unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelDescriptionClass.class), objc.Sel("metadataWithSpecification:"), specification)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelDescriptionClass MLModelDescriptionClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelDescriptionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) SetClassLabels(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setClassLabels:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) ClassProbabilityFeatureDescription() publicapi.IMLFeatureDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classProbabilityFeatureDescription"))
	return publicapi.MLFeatureDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) FunctionName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) InputFeatureNames() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputFeatureNames"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) SetIsUpdatable(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setIsUpdatable:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) ModelPath() IMLLayerPath {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelPath"))
	return MLLayerPathFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) SetModelPath(value IMLLayerPath) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelPath:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) ModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) SetModelURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) OutputFeatureNames() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputFeatureNames"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) SetParameterDescriptionsByKey(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParameterDescriptionsByKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) PredictedClassFeatureDescription() publicapi.IMLFeatureDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictedClassFeatureDescription"))
	return publicapi.MLFeatureDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) PredictedValueFeatureDescription() publicapi.IMLFeatureDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictedValueFeatureDescription"))
	return publicapi.MLFeatureDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) StateFeatureNames() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("stateFeatureNames"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelDescription) SetTrainingInputDescriptionsByName(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTrainingInputDescriptionsByName:"), value)
}
