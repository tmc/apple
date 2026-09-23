// Copyright 2026 The apple Authors. All rights reserved.

// Deprecated constructor names retained for compatibility with v0.6.18 and
// earlier. Run "go fix ./..." to rewrite callers to the current names.
// These wrappers are removed in v0.7.0.

package coreml

import (
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objectivec"
	"unsafe"
)

// NewAddBroadcastableBrickWithParameters is the pre-v0.6.19 name of NewMLAddBroadcastableBrickWithParameters.
//
// Deprecated: use NewMLAddBroadcastableBrickWithParameters.
//
//go:fix inline
func NewAddBroadcastableBrickWithParameters(parameters objectivec.IObject) MLAddBroadcastableBrick {
	return NewMLAddBroadcastableBrickWithParameters(parameters)
}

// NewAllComputeDeviceRegistryWithDeviceRegistries is the pre-v0.6.19 name of NewMLAllComputeDeviceRegistryWithDeviceRegistries.
//
// Deprecated: use NewMLAllComputeDeviceRegistryWithDeviceRegistries.
//
//go:fix inline
func NewAllComputeDeviceRegistryWithDeviceRegistries(registries objectivec.IObject) MLAllComputeDeviceRegistry {
	return NewMLAllComputeDeviceRegistryWithDeviceRegistries(registries)
}

// NewAppleAudioFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleAudioFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleAudioFeatureExtractor, error) {
	return NewMLAppleAudioFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleAudioFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleAudioFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleAudioFeatureExtractor, error) {
	return NewMLAppleAudioFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleAudioFeatureExtractorParametersWithSoundPrintParameters is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorParametersWithSoundPrintParameters.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorParametersWithSoundPrintParameters.
//
//go:fix inline
func NewAppleAudioFeatureExtractorParametersWithSoundPrintParameters(parameters objectivec.IObject) MLAppleAudioFeatureExtractorParameters {
	return NewMLAppleAudioFeatureExtractorParametersWithSoundPrintParameters(parameters)
}

// NewAppleAudioFeatureExtractorSoundPrintParametersSoundPrintParameters is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorSoundPrintParametersSoundPrintParameters.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorSoundPrintParametersSoundPrintParameters.
//
//go:fix inline
func NewAppleAudioFeatureExtractorSoundPrintParametersSoundPrintParameters(parameters int64) MLAppleAudioFeatureExtractorSoundPrintParameters {
	return NewMLAppleAudioFeatureExtractorSoundPrintParametersSoundPrintParameters(parameters)
}

// NewAppleAudioFeatureExtractorWithConfiguration is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorWithConfiguration.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorWithConfiguration.
//
//go:fix inline
func NewAppleAudioFeatureExtractorWithConfiguration(configuration objectivec.IObject) MLAppleAudioFeatureExtractor {
	return NewMLAppleAudioFeatureExtractorWithConfiguration(configuration)
}

// NewAppleAudioFeatureExtractorWithDescription is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorWithDescription.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorWithDescription.
//
//go:fix inline
func NewAppleAudioFeatureExtractorWithDescription(description objectivec.IObject) MLAppleAudioFeatureExtractor {
	return NewMLAppleAudioFeatureExtractorWithDescription(description)
}

// NewAppleAudioFeatureExtractorWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleAudioFeatureExtractorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleAudioFeatureExtractor {
	return NewMLAppleAudioFeatureExtractorWithDescriptionConfiguration(description, configuration)
}

// NewAppleAudioFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleAudioFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleAudioFeatureExtractor {
	return NewMLAppleAudioFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleAudioFeatureExtractorWithParametersModelDescriptionConfigurationError is the pre-v0.6.19 name of NewMLAppleAudioFeatureExtractorWithParametersModelDescriptionConfigurationError.
//
// Deprecated: use NewMLAppleAudioFeatureExtractorWithParametersModelDescriptionConfigurationError.
//
//go:fix inline
func NewAppleAudioFeatureExtractorWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLAppleAudioFeatureExtractor, error) {
	return NewMLAppleAudioFeatureExtractorWithParametersModelDescriptionConfigurationError(parameters, description, configuration)
}

// NewAppleGazetteerDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleGazetteerDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleGazetteerDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleGazetteerDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleGazetteer, error) {
	return NewMLAppleGazetteerDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleGazetteerInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleGazetteerInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleGazetteerInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleGazetteerInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleGazetteer, error) {
	return NewMLAppleGazetteerInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleGazetteerParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError is the pre-v0.6.19 name of NewMLAppleGazetteerParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError.
//
// Deprecated: use NewMLAppleGazetteerParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError.
//
//go:fix inline
func NewAppleGazetteerParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleGazetteerParameters, error) {
	return NewMLAppleGazetteerParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data, language, name, name2, data2, names, metadata)
}

// NewAppleGazetteerWithConfiguration is the pre-v0.6.19 name of NewMLAppleGazetteerWithConfiguration.
//
// Deprecated: use NewMLAppleGazetteerWithConfiguration.
//
//go:fix inline
func NewAppleGazetteerWithConfiguration(configuration objectivec.IObject) MLAppleGazetteer {
	return NewMLAppleGazetteerWithConfiguration(configuration)
}

// NewAppleGazetteerWithDescription is the pre-v0.6.19 name of NewMLAppleGazetteerWithDescription.
//
// Deprecated: use NewMLAppleGazetteerWithDescription.
//
//go:fix inline
func NewAppleGazetteerWithDescription(description objectivec.IObject) MLAppleGazetteer {
	return NewMLAppleGazetteerWithDescription(description)
}

// NewAppleGazetteerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleGazetteerWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleGazetteerWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleGazetteerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleGazetteer {
	return NewMLAppleGazetteerWithDescriptionConfiguration(description, configuration)
}

// NewAppleGazetteerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleGazetteerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleGazetteerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleGazetteerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleGazetteer {
	return NewMLAppleGazetteerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleGazetteerWithParametersModelDescriptionNlpHandleConfigurationError is the pre-v0.6.19 name of NewMLAppleGazetteerWithParametersModelDescriptionNlpHandleConfigurationError.
//
// Deprecated: use NewMLAppleGazetteerWithParametersModelDescriptionNlpHandleConfigurationError.
//
//go:fix inline
func NewAppleGazetteerWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleGazetteer, error) {
	return NewMLAppleGazetteerWithParametersModelDescriptionNlpHandleConfigurationError(parameters, description, handle, configuration)
}

// NewAppleImageFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleImageFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleImageFeatureExtractor, error) {
	return NewMLAppleImageFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleImageFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleImageFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleImageFeatureExtractor, error) {
	return NewMLAppleImageFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleImageFeatureExtractorObjectPrintParametersObjectPrintParametersExpectedShapesExpectedKeysError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorObjectPrintParametersObjectPrintParametersExpectedShapesExpectedKeysError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorObjectPrintParametersObjectPrintParametersExpectedShapesExpectedKeysError.
//
//go:fix inline
func NewAppleImageFeatureExtractorObjectPrintParametersObjectPrintParametersExpectedShapesExpectedKeysError(parameters uint64, shapes objectivec.IObject, keys objectivec.IObject) (MLAppleImageFeatureExtractorObjectPrintParameters, error) {
	return NewMLAppleImageFeatureExtractorObjectPrintParametersObjectPrintParametersExpectedShapesExpectedKeysError(parameters, shapes, keys)
}

// NewAppleImageFeatureExtractorParametersWithObjectPrintParametersError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorParametersWithObjectPrintParametersError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorParametersWithObjectPrintParametersError.
//
//go:fix inline
func NewAppleImageFeatureExtractorParametersWithObjectPrintParametersError(parameters objectivec.IObject) (MLAppleImageFeatureExtractorParameters, error) {
	return NewMLAppleImageFeatureExtractorParametersWithObjectPrintParametersError(parameters)
}

// NewAppleImageFeatureExtractorParametersWithScenePrintParametersError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorParametersWithScenePrintParametersError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorParametersWithScenePrintParametersError.
//
//go:fix inline
func NewAppleImageFeatureExtractorParametersWithScenePrintParametersError(parameters objectivec.IObject) (MLAppleImageFeatureExtractorParameters, error) {
	return NewMLAppleImageFeatureExtractorParametersWithScenePrintParametersError(parameters)
}

// NewAppleImageFeatureExtractorScenePrintParametersScenePrintParametersRequestClassError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorScenePrintParametersScenePrintParametersRequestClassError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorScenePrintParametersScenePrintParametersRequestClassError.
//
//go:fix inline
func NewAppleImageFeatureExtractorScenePrintParametersScenePrintParametersRequestClassError(parameters uint64, class objectivec.IObject) (MLAppleImageFeatureExtractorScenePrintParameters, error) {
	return NewMLAppleImageFeatureExtractorScenePrintParametersScenePrintParametersRequestClassError(parameters, class)
}

// NewAppleImageFeatureExtractorWithConfiguration is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorWithConfiguration.
//
// Deprecated: use NewMLAppleImageFeatureExtractorWithConfiguration.
//
//go:fix inline
func NewAppleImageFeatureExtractorWithConfiguration(configuration objectivec.IObject) MLAppleImageFeatureExtractor {
	return NewMLAppleImageFeatureExtractorWithConfiguration(configuration)
}

// NewAppleImageFeatureExtractorWithDescription is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorWithDescription.
//
// Deprecated: use NewMLAppleImageFeatureExtractorWithDescription.
//
//go:fix inline
func NewAppleImageFeatureExtractorWithDescription(description objectivec.IObject) MLAppleImageFeatureExtractor {
	return NewMLAppleImageFeatureExtractorWithDescription(description)
}

// NewAppleImageFeatureExtractorWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleImageFeatureExtractorWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleImageFeatureExtractorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleImageFeatureExtractor {
	return NewMLAppleImageFeatureExtractorWithDescriptionConfiguration(description, configuration)
}

// NewAppleImageFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleImageFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleImageFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleImageFeatureExtractor {
	return NewMLAppleImageFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleImageFeatureExtractorWithParametersModelDescriptionFeatureExtractorTypeConfigurationError is the pre-v0.6.19 name of NewMLAppleImageFeatureExtractorWithParametersModelDescriptionFeatureExtractorTypeConfigurationError.
//
// Deprecated: use NewMLAppleImageFeatureExtractorWithParametersModelDescriptionFeatureExtractorTypeConfigurationError.
//
//go:fix inline
func NewAppleImageFeatureExtractorWithParametersModelDescriptionFeatureExtractorTypeConfigurationError(parameters objectivec.IObject, description objectivec.IObject, type_ int, configuration objectivec.IObject) (MLAppleImageFeatureExtractor, error) {
	return NewMLAppleImageFeatureExtractorWithParametersModelDescriptionFeatureExtractorTypeConfigurationError(parameters, description, type_, configuration)
}

// NewAppleSoundAnalysisPreprocessingDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleSoundAnalysisPreprocessing, error) {
	return NewMLAppleSoundAnalysisPreprocessingDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleSoundAnalysisPreprocessingInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleSoundAnalysisPreprocessing, error) {
	return NewMLAppleSoundAnalysisPreprocessingInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleSoundAnalysisPreprocessingWithConfiguration is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingWithConfiguration.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingWithConfiguration.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingWithConfiguration(configuration objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	return NewMLAppleSoundAnalysisPreprocessingWithConfiguration(configuration)
}

// NewAppleSoundAnalysisPreprocessingWithDescription is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingWithDescription.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingWithDescription.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingWithDescription(description objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	return NewMLAppleSoundAnalysisPreprocessingWithDescription(description)
}

// NewAppleSoundAnalysisPreprocessingWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	return NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfiguration(description, configuration)
}

// NewAppleSoundAnalysisPreprocessingWithDescriptionConfigurationError is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfigurationError.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfigurationError.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingWithDescriptionConfigurationError(description objectivec.IObject, configuration objectivec.IObject) (MLAppleSoundAnalysisPreprocessing, error) {
	return NewMLAppleSoundAnalysisPreprocessingWithDescriptionConfigurationError(description, configuration)
}

// NewAppleSoundAnalysisPreprocessingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleSoundAnalysisPreprocessingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleSoundAnalysisPreprocessingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleSoundAnalysisPreprocessingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleSoundAnalysisPreprocessing {
	return NewMLAppleSoundAnalysisPreprocessingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleTextClassifierDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleTextClassifierDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleTextClassifierDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleTextClassifierDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleTextClassifier, error) {
	return NewMLAppleTextClassifierDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleTextClassifierInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleTextClassifierInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleTextClassifierInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleTextClassifierInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleTextClassifier, error) {
	return NewMLAppleTextClassifierInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesError is the pre-v0.6.19 name of NewMLAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesError.
//
// Deprecated: use NewMLAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesError.
//
//go:fix inline
func NewAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject) (MLAppleTextClassifierParameters, error) {
	return NewMLAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesError(data, language, name, name2, data2, names)
}

// NewAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError is the pre-v0.6.19 name of NewMLAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError.
//
// Deprecated: use NewMLAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError.
//
//go:fix inline
func NewAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleTextClassifierParameters, error) {
	return NewMLAppleTextClassifierParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataLabelNamesMetadataError(data, language, name, name2, data2, names, metadata)
}

// NewAppleTextClassifierWithConfiguration is the pre-v0.6.19 name of NewMLAppleTextClassifierWithConfiguration.
//
// Deprecated: use NewMLAppleTextClassifierWithConfiguration.
//
//go:fix inline
func NewAppleTextClassifierWithConfiguration(configuration objectivec.IObject) MLAppleTextClassifier {
	return NewMLAppleTextClassifierWithConfiguration(configuration)
}

// NewAppleTextClassifierWithDescription is the pre-v0.6.19 name of NewMLAppleTextClassifierWithDescription.
//
// Deprecated: use NewMLAppleTextClassifierWithDescription.
//
//go:fix inline
func NewAppleTextClassifierWithDescription(description objectivec.IObject) MLAppleTextClassifier {
	return NewMLAppleTextClassifierWithDescription(description)
}

// NewAppleTextClassifierWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleTextClassifierWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleTextClassifierWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleTextClassifierWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleTextClassifier {
	return NewMLAppleTextClassifierWithDescriptionConfiguration(description, configuration)
}

// NewAppleTextClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleTextClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleTextClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleTextClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleTextClassifier {
	return NewMLAppleTextClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleTextClassifierWithParametersModelDescriptionNlpHandleConfigurationError is the pre-v0.6.19 name of NewMLAppleTextClassifierWithParametersModelDescriptionNlpHandleConfigurationError.
//
// Deprecated: use NewMLAppleTextClassifierWithParametersModelDescriptionNlpHandleConfigurationError.
//
//go:fix inline
func NewAppleTextClassifierWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleTextClassifier, error) {
	return NewMLAppleTextClassifierWithParametersModelDescriptionNlpHandleConfigurationError(parameters, description, handle, configuration)
}

// NewAppleWordEmbeddingDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleWordEmbeddingDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleWordEmbeddingDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleWordEmbeddingDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleWordEmbedding, error) {
	return NewMLAppleWordEmbeddingDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleWordEmbeddingInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleWordEmbeddingInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleWordEmbeddingInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleWordEmbeddingInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleWordEmbedding, error) {
	return NewMLAppleWordEmbeddingInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataError is the pre-v0.6.19 name of NewMLAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataError.
//
// Deprecated: use NewMLAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataError.
//
//go:fix inline
func NewAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject) (MLAppleWordEmbeddingParameters, error) {
	return NewMLAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataError(data, language, name, name2, data2)
}

// NewAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataMetadataError is the pre-v0.6.19 name of NewMLAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataMetadataError.
//
// Deprecated: use NewMLAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataMetadataError.
//
//go:fix inline
func NewAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, data2 objectivec.IObject, metadata objectivec.IObject) (MLAppleWordEmbeddingParameters, error) {
	return NewMLAppleWordEmbeddingParametersWithDataLanguageInputFeatureNameOutputFeatureNameModelDataMetadataError(data, language, name, name2, data2, metadata)
}

// NewAppleWordEmbeddingWithConfiguration is the pre-v0.6.19 name of NewMLAppleWordEmbeddingWithConfiguration.
//
// Deprecated: use NewMLAppleWordEmbeddingWithConfiguration.
//
//go:fix inline
func NewAppleWordEmbeddingWithConfiguration(configuration objectivec.IObject) MLAppleWordEmbedding {
	return NewMLAppleWordEmbeddingWithConfiguration(configuration)
}

// NewAppleWordEmbeddingWithDescription is the pre-v0.6.19 name of NewMLAppleWordEmbeddingWithDescription.
//
// Deprecated: use NewMLAppleWordEmbeddingWithDescription.
//
//go:fix inline
func NewAppleWordEmbeddingWithDescription(description objectivec.IObject) MLAppleWordEmbedding {
	return NewMLAppleWordEmbeddingWithDescription(description)
}

// NewAppleWordEmbeddingWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleWordEmbeddingWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleWordEmbeddingWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleWordEmbeddingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleWordEmbedding {
	return NewMLAppleWordEmbeddingWithDescriptionConfiguration(description, configuration)
}

// NewAppleWordEmbeddingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleWordEmbeddingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleWordEmbeddingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleWordEmbeddingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleWordEmbedding {
	return NewMLAppleWordEmbeddingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleWordEmbeddingWithParametersModelDescriptionNlpHandleConfigurationError is the pre-v0.6.19 name of NewMLAppleWordEmbeddingWithParametersModelDescriptionNlpHandleConfigurationError.
//
// Deprecated: use NewMLAppleWordEmbeddingWithParametersModelDescriptionNlpHandleConfigurationError.
//
//go:fix inline
func NewAppleWordEmbeddingWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordEmbedding, error) {
	return NewMLAppleWordEmbeddingWithParametersModelDescriptionNlpHandleConfigurationError(parameters, description, handle, configuration)
}

// NewAppleWordTaggerDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLAppleWordTaggerDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLAppleWordTaggerDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewAppleWordTaggerDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleWordTagger, error) {
	return NewMLAppleWordTaggerDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewAppleWordTaggerInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLAppleWordTaggerInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLAppleWordTaggerInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewAppleWordTaggerInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleWordTagger, error) {
	return NewMLAppleWordTaggerInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError is the pre-v0.6.19 name of NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError.
//
// Deprecated: use NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError.
//
//go:fix inline
func NewAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject) (MLAppleWordTaggerParameters, error) {
	return NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesError(data, language, name, name2, name3, name4, name5, data2, names)
}

// NewAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError is the pre-v0.6.19 name of NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError.
//
// Deprecated: use NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError.
//
//go:fix inline
func NewAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError(data uint64, language objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, data2 objectivec.IObject, names objectivec.IObject, metadata objectivec.IObject) (MLAppleWordTaggerParameters, error) {
	return NewMLAppleWordTaggerParametersWithDataLanguageInputFeatureNameTokensFeatureNameTokenTagsFeatureNameTokenLocationsFeatureNameTokenLengthsFeatureNameModelDataTagNamesMetadataError(data, language, name, name2, name3, name4, name5, data2, names, metadata)
}

// NewAppleWordTaggerWithConfiguration is the pre-v0.6.19 name of NewMLAppleWordTaggerWithConfiguration.
//
// Deprecated: use NewMLAppleWordTaggerWithConfiguration.
//
//go:fix inline
func NewAppleWordTaggerWithConfiguration(configuration objectivec.IObject) MLAppleWordTagger {
	return NewMLAppleWordTaggerWithConfiguration(configuration)
}

// NewAppleWordTaggerWithDescription is the pre-v0.6.19 name of NewMLAppleWordTaggerWithDescription.
//
// Deprecated: use NewMLAppleWordTaggerWithDescription.
//
//go:fix inline
func NewAppleWordTaggerWithDescription(description objectivec.IObject) MLAppleWordTagger {
	return NewMLAppleWordTaggerWithDescription(description)
}

// NewAppleWordTaggerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLAppleWordTaggerWithDescriptionConfiguration.
//
// Deprecated: use NewMLAppleWordTaggerWithDescriptionConfiguration.
//
//go:fix inline
func NewAppleWordTaggerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleWordTagger {
	return NewMLAppleWordTaggerWithDescriptionConfiguration(description, configuration)
}

// NewAppleWordTaggerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLAppleWordTaggerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLAppleWordTaggerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewAppleWordTaggerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleWordTagger {
	return NewMLAppleWordTaggerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewAppleWordTaggerWithParametersModelDescriptionNlpHandleConfigurationError is the pre-v0.6.19 name of NewMLAppleWordTaggerWithParametersModelDescriptionNlpHandleConfigurationError.
//
// Deprecated: use NewMLAppleWordTaggerWithParametersModelDescriptionNlpHandleConfigurationError.
//
//go:fix inline
func NewAppleWordTaggerWithParametersModelDescriptionNlpHandleConfigurationError(parameters objectivec.IObject, description objectivec.IObject, handle objectivec.IObject, configuration objectivec.IObject) (MLAppleWordTagger, error) {
	return NewMLAppleWordTaggerWithParametersModelDescriptionNlpHandleConfigurationError(parameters, description, handle, configuration)
}

// NewArrayDictionaryFeatureProviderWithCoder is the pre-v0.6.19 name of NewMLArrayDictionaryFeatureProviderWithCoder.
//
// Deprecated: use NewMLArrayDictionaryFeatureProviderWithCoder.
//
//go:fix inline
func NewArrayDictionaryFeatureProviderWithCoder(coder objectivec.IObject) MLArrayDictionaryFeatureProvider {
	return NewMLArrayDictionaryFeatureProviderWithCoder(coder)
}

// NewArrayDictionaryFeatureProviderWithDictionaryFeatureProviderArray is the pre-v0.6.19 name of NewMLArrayDictionaryFeatureProviderWithDictionaryFeatureProviderArray.
//
// Deprecated: use NewMLArrayDictionaryFeatureProviderWithDictionaryFeatureProviderArray.
//
//go:fix inline
func NewArrayDictionaryFeatureProviderWithDictionaryFeatureProviderArray(array objectivec.IObject) MLArrayDictionaryFeatureProvider {
	return NewMLArrayDictionaryFeatureProviderWithDictionaryFeatureProviderArray(array)
}

// NewArrayFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLArrayFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLArrayFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewArrayFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLArrayFeatureExtractor, error) {
	return NewMLArrayFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewArrayFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLArrayFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLArrayFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewArrayFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLArrayFeatureExtractor, error) {
	return NewMLArrayFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewArrayFeatureExtractorWithConfiguration is the pre-v0.6.19 name of NewMLArrayFeatureExtractorWithConfiguration.
//
// Deprecated: use NewMLArrayFeatureExtractorWithConfiguration.
//
//go:fix inline
func NewArrayFeatureExtractorWithConfiguration(configuration objectivec.IObject) MLArrayFeatureExtractor {
	return NewMLArrayFeatureExtractorWithConfiguration(configuration)
}

// NewArrayFeatureExtractorWithDescription is the pre-v0.6.19 name of NewMLArrayFeatureExtractorWithDescription.
//
// Deprecated: use NewMLArrayFeatureExtractorWithDescription.
//
//go:fix inline
func NewArrayFeatureExtractorWithDescription(description objectivec.IObject) MLArrayFeatureExtractor {
	return NewMLArrayFeatureExtractorWithDescription(description)
}

// NewArrayFeatureExtractorWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLArrayFeatureExtractorWithDescriptionConfiguration.
//
// Deprecated: use NewMLArrayFeatureExtractorWithDescriptionConfiguration.
//
//go:fix inline
func NewArrayFeatureExtractorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	return NewMLArrayFeatureExtractorWithDescriptionConfiguration(description, configuration)
}

// NewArrayFeatureExtractorWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLArrayFeatureExtractorWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLArrayFeatureExtractorWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewArrayFeatureExtractorWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, indices objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	return NewMLArrayFeatureExtractorWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with, indices, name, description, description2, names, names2, configuration)
}

// NewArrayFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLArrayFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLArrayFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewArrayFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	return NewMLArrayFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewBackgroundPredictionTaskWithCoder is the pre-v0.6.19 name of NewMLBackgroundPredictionTaskWithCoder.
//
// Deprecated: use NewMLBackgroundPredictionTaskWithCoder.
//
//go:fix inline
func NewBackgroundPredictionTaskWithCoder(coder objectivec.IObject) MLBackgroundPredictionTask {
	return NewMLBackgroundPredictionTaskWithCoder(coder)
}

// NewBackgroundTaskWithCoder is the pre-v0.6.19 name of NewMLBackgroundTaskWithCoder.
//
// Deprecated: use NewMLBackgroundTaskWithCoder.
//
//go:fix inline
func NewBackgroundTaskWithCoder(coder objectivec.IObject) MLBackgroundTask {
	return NewMLBackgroundTaskWithCoder(coder)
}

// NewBatchedMatMulBrickWithParameters is the pre-v0.6.19 name of NewMLBatchedMatMulBrickWithParameters.
//
// Deprecated: use NewMLBatchedMatMulBrickWithParameters.
//
//go:fix inline
func NewBatchedMatMulBrickWithParameters(parameters objectivec.IObject) MLBatchedMatMulBrick {
	return NewMLBatchedMatMulBrickWithParameters(parameters)
}

// NewBatchedTensorsHolderWithBatchedTensorsNumberOfTensors is the pre-v0.6.19 name of NewMLBatchedTensorsHolderWithBatchedTensorsNumberOfTensors.
//
// Deprecated: use NewMLBatchedTensorsHolderWithBatchedTensorsNumberOfTensors.
//
//go:fix inline
func NewBatchedTensorsHolderWithBatchedTensorsNumberOfTensors(tensors objectivec.IObject, tensors2 uint64) MLBatchedTensorsHolder {
	return NewMLBatchedTensorsHolderWithBatchedTensorsNumberOfTensors(tensors, tensors2)
}

// NewBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMean is the pre-v0.6.19 name of NewMLBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMean.
//
// Deprecated: use NewMLBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMean.
//
//go:fix inline
func NewBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMean(description objectivec.IObject, features int64, mean objectivec.IObject) MLBayesianProbitRegression {
	return NewMLBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMean(description, features, mean)
}

// NewBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMeanRegressionInputNameOptimismInputNameSamplingScaleInputNameSamplingTruncationInputNameMeanOutputNameVarianceOutputNamePessimisticProbabilityOutputNameSampledProbabilityOutputName is the pre-v0.6.19 name of NewMLBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMeanRegressionInputNameOptimismInputNameSamplingScaleInputNameSamplingTruncationInputNameMeanOutputNameVarianceOutputNamePessimisticProbabilityOutputNameSampledProbabilityOutputName.
//
// Deprecated: use NewMLBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMeanRegressionInputNameOptimismInputNameSamplingScaleInputNameSamplingTruncationInputNameMeanOutputNameVarianceOutputNamePessimisticProbabilityOutputNameSampledProbabilityOutputName.
//
//go:fix inline
func NewBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMeanRegressionInputNameOptimismInputNameSamplingScaleInputNameSamplingTruncationInputNameMeanOutputNameVarianceOutputNamePessimisticProbabilityOutputNameSampledProbabilityOutputName(description objectivec.IObject, features int64, mean objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, name5 objectivec.IObject, name6 objectivec.IObject, name7 objectivec.IObject, name8 objectivec.IObject) MLBayesianProbitRegression {
	return NewMLBayesianProbitRegressionWithDescriptionNumberOfFeaturesPriorMeanRegressionInputNameOptimismInputNameSamplingScaleInputNameSamplingTruncationInputNameMeanOutputNameVarianceOutputNamePessimisticProbabilityOutputNameSampledProbabilityOutputName(description, features, mean, name, name2, name3, name4, name5, name6, name7, name8)
}

// NewBayesianProbitRegressionWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLBayesianProbitRegressionWithSpecificationConfigurationError.
//
// Deprecated: use NewMLBayesianProbitRegressionWithSpecificationConfigurationError.
//
//go:fix inline
func NewBayesianProbitRegressionWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLBayesianProbitRegression, error) {
	return NewMLBayesianProbitRegressionWithSpecificationConfigurationError(specification, configuration)
}

// NewBroadcastToBrickWithParameters is the pre-v0.6.19 name of NewMLBroadcastToBrickWithParameters.
//
// Deprecated: use NewMLBroadcastToBrickWithParameters.
//
//go:fix inline
func NewBroadcastToBrickWithParameters(parameters objectivec.IObject) MLBroadcastToBrick {
	return NewMLBroadcastToBrickWithParameters(parameters)
}

// NewCPUComputeDeviceRegistryWithCpuDevice is the pre-v0.6.19 name of NewMLCPUComputeDeviceRegistryWithCpuDevice.
//
// Deprecated: use NewMLCPUComputeDeviceRegistryWithCpuDevice.
//
//go:fix inline
func NewCPUComputeDeviceRegistryWithCpuDevice(device objectivec.IObject) MLCPUComputeDeviceRegistry {
	return NewMLCPUComputeDeviceRegistryWithCpuDevice(device)
}

// NewCategoricalMappingWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLCategoricalMappingWithDescriptionConfiguration.
//
// Deprecated: use NewMLCategoricalMappingWithDescriptionConfiguration.
//
//go:fix inline
func NewCategoricalMappingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	return NewMLCategoricalMappingWithDescriptionConfiguration(description, configuration)
}

// NewCategoricalMappingWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLCategoricalMappingWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLCategoricalMappingWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewCategoricalMappingWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(mapping objectivec.IObject, unknown objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	return NewMLCategoricalMappingWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(mapping, unknown, name, description, description2, names, names2, configuration)
}

// NewCategoricalMappingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLCategoricalMappingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLCategoricalMappingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewCategoricalMappingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	return NewMLCategoricalMappingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewCeilBrickWithParameters is the pre-v0.6.19 name of NewMLCeilBrickWithParameters.
//
// Deprecated: use NewMLCeilBrickWithParameters.
//
//go:fix inline
func NewCeilBrickWithParameters(parameters objectivec.IObject) MLCeilBrick {
	return NewMLCeilBrickWithParameters(parameters)
}

// NewClassConfidenceThresholdingDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLClassConfidenceThresholdingDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewClassConfidenceThresholdingDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLClassConfidenceThresholding, error) {
	return NewMLClassConfidenceThresholdingDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewClassConfidenceThresholdingInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLClassConfidenceThresholdingInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewClassConfidenceThresholdingInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLClassConfidenceThresholding, error) {
	return NewMLClassConfidenceThresholdingInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewClassConfidenceThresholdingWithConfiguration is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingWithConfiguration.
//
// Deprecated: use NewMLClassConfidenceThresholdingWithConfiguration.
//
//go:fix inline
func NewClassConfidenceThresholdingWithConfiguration(configuration objectivec.IObject) MLClassConfidenceThresholding {
	return NewMLClassConfidenceThresholdingWithConfiguration(configuration)
}

// NewClassConfidenceThresholdingWithDescription is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingWithDescription.
//
// Deprecated: use NewMLClassConfidenceThresholdingWithDescription.
//
//go:fix inline
func NewClassConfidenceThresholdingWithDescription(description objectivec.IObject) MLClassConfidenceThresholding {
	return NewMLClassConfidenceThresholdingWithDescription(description)
}

// NewClassConfidenceThresholdingWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingWithDescriptionConfiguration.
//
// Deprecated: use NewMLClassConfidenceThresholdingWithDescriptionConfiguration.
//
//go:fix inline
func NewClassConfidenceThresholdingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLClassConfidenceThresholding {
	return NewMLClassConfidenceThresholdingWithDescriptionConfiguration(description, configuration)
}

// NewClassConfidenceThresholdingWithDescriptionConfigurationPrecisionRecallCurvesError is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingWithDescriptionConfigurationPrecisionRecallCurvesError.
//
// Deprecated: use NewMLClassConfidenceThresholdingWithDescriptionConfigurationPrecisionRecallCurvesError.
//
//go:fix inline
func NewClassConfidenceThresholdingWithDescriptionConfigurationPrecisionRecallCurvesError(description objectivec.IObject, configuration objectivec.IObject, curves objectivec.IObject) (MLClassConfidenceThresholding, error) {
	return NewMLClassConfidenceThresholdingWithDescriptionConfigurationPrecisionRecallCurvesError(description, configuration, curves)
}

// NewClassConfidenceThresholdingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLClassConfidenceThresholdingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLClassConfidenceThresholdingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewClassConfidenceThresholdingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLClassConfidenceThresholding {
	return NewMLClassConfidenceThresholdingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewClassifierResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability is the pre-v0.6.19 name of NewMLClassifierResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability.
//
// Deprecated: use NewMLClassifierResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability.
//
//go:fix inline
func NewClassifierResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability(probability objectivec.IObject, features objectivec.IObject, probability2 objectivec.IObject) MLClassifierResult {
	return NewMLClassifierResultWithClassProbabilityAdditionalFeaturesClassLabelOfMaxProbability(probability, features, probability2)
}

// NewClassifierResultWithIntClassProbabilityClassFeatureTypeAdditionalFeatures is the pre-v0.6.19 name of NewMLClassifierResultWithIntClassProbabilityClassFeatureTypeAdditionalFeatures.
//
// Deprecated: use NewMLClassifierResultWithIntClassProbabilityClassFeatureTypeAdditionalFeatures.
//
//go:fix inline
func NewClassifierResultWithIntClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult {
	return NewMLClassifierResultWithIntClassProbabilityClassFeatureTypeAdditionalFeatures(probability, type_, features)
}

// NewClassifierResultWithStringClassProbabilityClassFeatureTypeAdditionalFeatures is the pre-v0.6.19 name of NewMLClassifierResultWithStringClassProbabilityClassFeatureTypeAdditionalFeatures.
//
// Deprecated: use NewMLClassifierResultWithStringClassProbabilityClassFeatureTypeAdditionalFeatures.
//
//go:fix inline
func NewClassifierResultWithStringClassProbabilityClassFeatureTypeAdditionalFeatures(probability objectivec.IObject, type_ int64, features objectivec.IObject) MLClassifierResult {
	return NewMLClassifierResultWithStringClassProbabilityClassFeatureTypeAdditionalFeatures(probability, type_, features)
}

// NewClipBrickWithParameters is the pre-v0.6.19 name of NewMLClipBrickWithParameters.
//
// Deprecated: use NewMLClipBrickWithParameters.
//
//go:fix inline
func NewClipBrickWithParameters(parameters objectivec.IObject) MLClipBrick {
	return NewMLClipBrickWithParameters(parameters)
}

// NewCompilerNeuralNetworkOutputWithEspressoNetwork is the pre-v0.6.19 name of NewMLCompilerNeuralNetworkOutputWithEspressoNetwork.
//
// Deprecated: use NewMLCompilerNeuralNetworkOutputWithEspressoNetwork.
//
//go:fix inline
func NewCompilerNeuralNetworkOutputWithEspressoNetwork(network unsafe.Pointer) MLCompilerNeuralNetworkOutput {
	return NewMLCompilerNeuralNetworkOutputWithEspressoNetwork(network)
}

// NewCompilerNeuralNetworkOutputWithMILProgram is the pre-v0.6.19 name of NewMLCompilerNeuralNetworkOutputWithMILProgram.
//
// Deprecated: use NewMLCompilerNeuralNetworkOutputWithMILProgram.
//
//go:fix inline
func NewCompilerNeuralNetworkOutputWithMILProgram(mILProgram unsafe.Pointer) MLCompilerNeuralNetworkOutput {
	return NewMLCompilerNeuralNetworkOutputWithMILProgram(mILProgram)
}

// NewComputeBatchDataSourceWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError is the pre-v0.6.19 name of NewMLComputeBatchDataSourceWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError.
//
// Deprecated: use NewMLComputeBatchDataSourceWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError.
//
//go:fix inline
func NewComputeBatchDataSourceWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError(provider objectivec.IObject, size uint64, prediction bool, engine objectivec.IObject) (MLComputeBatchDataSource, error) {
	return NewMLComputeBatchDataSourceWithBatchProviderBatchSizeForPredictionNeuralNetworkEngineError(provider, size, prediction, engine)
}

// NewComputeDataSourceWithFeatureProviderForPredictionNeuralNetworkEngineError is the pre-v0.6.19 name of NewMLComputeDataSourceWithFeatureProviderForPredictionNeuralNetworkEngineError.
//
// Deprecated: use NewMLComputeDataSourceWithFeatureProviderForPredictionNeuralNetworkEngineError.
//
//go:fix inline
func NewComputeDataSourceWithFeatureProviderForPredictionNeuralNetworkEngineError(provider objectivec.IObject, prediction bool, engine objectivec.IObject) (MLComputeDataSource, error) {
	return NewMLComputeDataSourceWithFeatureProviderForPredictionNeuralNetworkEngineError(provider, prediction, engine)
}

// NewComputePlanCostWithWeight is the pre-v0.6.19 name of NewMLComputePlanCostWithWeight.
//
// Deprecated: use NewMLComputePlanCostWithWeight.
//
//go:fix inline
func NewComputePlanCostWithWeight(weight float64) MLComputePlanCost {
	return NewMLComputePlanCostWithWeight(weight)
}

// NewComputePlanDeviceUsageSupportInfoWithComputeDeviceSupportState is the pre-v0.6.19 name of NewMLComputePlanDeviceUsageSupportInfoWithComputeDeviceSupportState.
//
// Deprecated: use NewMLComputePlanDeviceUsageSupportInfoWithComputeDeviceSupportState.
//
//go:fix inline
func NewComputePlanDeviceUsageSupportInfoWithComputeDeviceSupportState(device objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportInfo {
	return NewMLComputePlanDeviceUsageSupportInfoWithComputeDeviceSupportState(device, state)
}

// NewComputePlanDeviceUsageSupportStatePatternWithPatternSupportState is the pre-v0.6.19 name of NewMLComputePlanDeviceUsageSupportStatePatternWithPatternSupportState.
//
// Deprecated: use NewMLComputePlanDeviceUsageSupportStatePatternWithPatternSupportState.
//
//go:fix inline
func NewComputePlanDeviceUsageSupportStatePatternWithPatternSupportState(pattern objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportStatePattern {
	return NewMLComputePlanDeviceUsageSupportStatePatternWithPatternSupportState(pattern, state)
}

// NewComputePlanDeviceUsageWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray is the pre-v0.6.19 name of NewMLComputePlanDeviceUsageWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray.
//
// Deprecated: use NewMLComputePlanDeviceUsageWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray.
//
//go:fix inline
func NewComputePlanDeviceUsageWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray(devices objectivec.IObject, device objectivec.IObject, array objectivec.IObject) MLComputePlanDeviceUsage {
	return NewMLComputePlanDeviceUsageWithSupportedComputeDevicesPreferredComputeDeviceDeviceSupportInfoArray(devices, device, array)
}

// NewComputePlanWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration is the pre-v0.6.19 name of NewMLComputePlanWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration.
//
// Deprecated: use NewMLComputePlanWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration.
//
//go:fix inline
func NewComputePlanWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration(structure objectivec.IObject, description objectivec.IObject, type_ int64, schedule objectivec.IObject, configuration objectivec.IObject) MLComputePlan {
	return NewMLComputePlanWithModelStructureModelDescriptionModelAssetStorageTypeExecutionScheduleConfiguration(structure, description, type_, schedule, configuration)
}

// NewConcatNDBrickWithParameters is the pre-v0.6.19 name of NewMLConcatNDBrickWithParameters.
//
// Deprecated: use NewMLConcatNDBrickWithParameters.
//
//go:fix inline
func NewConcatNDBrickWithParameters(parameters objectivec.IObject) MLConcatNDBrick {
	return NewMLConcatNDBrickWithParameters(parameters)
}

// NewCosineBrickWithParameters is the pre-v0.6.19 name of NewMLCosineBrickWithParameters.
//
// Deprecated: use NewMLCosineBrickWithParameters.
//
//go:fix inline
func NewCosineBrickWithParameters(parameters objectivec.IObject) MLCosineBrick {
	return NewMLCosineBrickWithParameters(parameters)
}

// NewCustomLayerWrapperWithParameters is the pre-v0.6.19 name of NewMLCustomLayerWrapperWithParameters.
//
// Deprecated: use NewMLCustomLayerWrapperWithParameters.
//
//go:fix inline
func NewCustomLayerWrapperWithParameters(parameters objectivec.IObject) MLCustomLayerWrapper {
	return NewMLCustomLayerWrapperWithParameters(parameters)
}

// NewCustomModelWrapperDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLCustomModelWrapperDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLCustomModelWrapperDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewCustomModelWrapperDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLCustomModelWrapper, error) {
	return NewMLCustomModelWrapperDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewCustomModelWrapperInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLCustomModelWrapperInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLCustomModelWrapperInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewCustomModelWrapperInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLCustomModelWrapper, error) {
	return NewMLCustomModelWrapperInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewCustomModelWrapperWithConfiguration is the pre-v0.6.19 name of NewMLCustomModelWrapperWithConfiguration.
//
// Deprecated: use NewMLCustomModelWrapperWithConfiguration.
//
//go:fix inline
func NewCustomModelWrapperWithConfiguration(configuration objectivec.IObject) MLCustomModelWrapper {
	return NewMLCustomModelWrapperWithConfiguration(configuration)
}

// NewCustomModelWrapperWithDescription is the pre-v0.6.19 name of NewMLCustomModelWrapperWithDescription.
//
// Deprecated: use NewMLCustomModelWrapperWithDescription.
//
//go:fix inline
func NewCustomModelWrapperWithDescription(description objectivec.IObject) MLCustomModelWrapper {
	return NewMLCustomModelWrapperWithDescription(description)
}

// NewCustomModelWrapperWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLCustomModelWrapperWithDescriptionConfiguration.
//
// Deprecated: use NewMLCustomModelWrapperWithDescriptionConfiguration.
//
//go:fix inline
func NewCustomModelWrapperWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	return NewMLCustomModelWrapperWithDescriptionConfiguration(description, configuration)
}

// NewCustomModelWrapperWithModelDescriptionCustomModelConfiguration is the pre-v0.6.19 name of NewMLCustomModelWrapperWithModelDescriptionCustomModelConfiguration.
//
// Deprecated: use NewMLCustomModelWrapperWithModelDescriptionCustomModelConfiguration.
//
//go:fix inline
func NewCustomModelWrapperWithModelDescriptionCustomModelConfiguration(description objectivec.IObject, model objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	return NewMLCustomModelWrapperWithModelDescriptionCustomModelConfiguration(description, model, configuration)
}

// NewCustomModelWrapperWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLCustomModelWrapperWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLCustomModelWrapperWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewCustomModelWrapperWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCustomModelWrapper {
	return NewMLCustomModelWrapperWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewDelegateModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLDelegateModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLDelegateModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewDelegateModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLDelegateModel, error) {
	return NewMLDelegateModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewDelegateModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLDelegateModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLDelegateModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewDelegateModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLDelegateModel, error) {
	return NewMLDelegateModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewDelegateModelWithConfiguration is the pre-v0.6.19 name of NewMLDelegateModelWithConfiguration.
//
// Deprecated: use NewMLDelegateModelWithConfiguration.
//
//go:fix inline
func NewDelegateModelWithConfiguration(configuration objectivec.IObject) MLDelegateModel {
	return NewMLDelegateModelWithConfiguration(configuration)
}

// NewDelegateModelWithDescription is the pre-v0.6.19 name of NewMLDelegateModelWithDescription.
//
// Deprecated: use NewMLDelegateModelWithDescription.
//
//go:fix inline
func NewDelegateModelWithDescription(description objectivec.IObject) MLDelegateModel {
	return NewMLDelegateModelWithDescription(description)
}

// NewDelegateModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLDelegateModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLDelegateModelWithDescriptionConfiguration.
//
//go:fix inline
func NewDelegateModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLDelegateModel {
	return NewMLDelegateModelWithDescriptionConfiguration(description, configuration)
}

// NewDelegateModelWithEngineError is the pre-v0.6.19 name of NewMLDelegateModelWithEngineError.
//
// Deprecated: use NewMLDelegateModelWithEngineError.
//
//go:fix inline
func NewDelegateModelWithEngineError(engine objectivec.IObject) (MLDelegateModel, error) {
	return NewMLDelegateModelWithEngineError(engine)
}

// NewDelegateModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLDelegateModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLDelegateModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewDelegateModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLDelegateModel {
	return NewMLDelegateModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewDelegateUpdatableModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLDelegateUpdatableModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLDelegateUpdatableModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewDelegateUpdatableModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLDelegateUpdatableModel, error) {
	return NewMLDelegateUpdatableModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewDelegateUpdatableModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLDelegateUpdatableModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLDelegateUpdatableModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewDelegateUpdatableModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLDelegateUpdatableModel, error) {
	return NewMLDelegateUpdatableModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewDelegateUpdatableModelWithConfiguration is the pre-v0.6.19 name of NewMLDelegateUpdatableModelWithConfiguration.
//
// Deprecated: use NewMLDelegateUpdatableModelWithConfiguration.
//
//go:fix inline
func NewDelegateUpdatableModelWithConfiguration(configuration objectivec.IObject) MLDelegateUpdatableModel {
	return NewMLDelegateUpdatableModelWithConfiguration(configuration)
}

// NewDelegateUpdatableModelWithDescription is the pre-v0.6.19 name of NewMLDelegateUpdatableModelWithDescription.
//
// Deprecated: use NewMLDelegateUpdatableModelWithDescription.
//
//go:fix inline
func NewDelegateUpdatableModelWithDescription(description objectivec.IObject) MLDelegateUpdatableModel {
	return NewMLDelegateUpdatableModelWithDescription(description)
}

// NewDelegateUpdatableModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLDelegateUpdatableModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLDelegateUpdatableModelWithDescriptionConfiguration.
//
//go:fix inline
func NewDelegateUpdatableModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLDelegateUpdatableModel {
	return NewMLDelegateUpdatableModelWithDescriptionConfiguration(description, configuration)
}

// NewDelegateUpdatableModelWithEngineError is the pre-v0.6.19 name of NewMLDelegateUpdatableModelWithEngineError.
//
// Deprecated: use NewMLDelegateUpdatableModelWithEngineError.
//
//go:fix inline
func NewDelegateUpdatableModelWithEngineError(engine objectivec.IObject) (MLDelegateUpdatableModel, error) {
	return NewMLDelegateUpdatableModelWithEngineError(engine)
}

// NewDelegateUpdatableModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLDelegateUpdatableModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLDelegateUpdatableModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewDelegateUpdatableModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLDelegateUpdatableModel {
	return NewMLDelegateUpdatableModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewDictVectorizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError is the pre-v0.6.19 name of NewMLDictVectorizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError.
//
// Deprecated: use NewMLDictVectorizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError.
//
//go:fix inline
func NewDictVectorizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLDictVectorizer, error) {
	return NewMLDictVectorizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with, name, description, description2, names, names2, configuration)
}

// NewDictVectorizerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLDictVectorizerWithDescriptionConfiguration.
//
// Deprecated: use NewMLDictVectorizerWithDescriptionConfiguration.
//
//go:fix inline
func NewDictVectorizerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLDictVectorizer {
	return NewMLDictVectorizerWithDescriptionConfiguration(description, configuration)
}

// NewDictVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLDictVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLDictVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewDictVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLDictVectorizer {
	return NewMLDictVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewDictionaryConstraintWithKeyType is the pre-v0.6.19 name of NewMLDictionaryConstraintWithKeyType.
//
// Deprecated: use NewMLDictionaryConstraintWithKeyType.
//
//go:fix inline
func NewDictionaryConstraintWithKeyType(type_ int64) MLDictionaryConstraint {
	return NewMLDictionaryConstraintWithKeyType(type_)
}

// NewDictionaryFeatureProviderWithFeatureProvider is the pre-v0.6.19 name of NewMLDictionaryFeatureProviderWithFeatureProvider.
//
// Deprecated: use NewMLDictionaryFeatureProviderWithFeatureProvider.
//
//go:fix inline
func NewDictionaryFeatureProviderWithFeatureProvider(provider objectivec.IObject) MLDictionaryFeatureProvider {
	return NewMLDictionaryFeatureProviderWithFeatureProvider(provider)
}

// NewDictionaryFeatureProviderWithFeatureProviderFeatureNames is the pre-v0.6.19 name of NewMLDictionaryFeatureProviderWithFeatureProviderFeatureNames.
//
// Deprecated: use NewMLDictionaryFeatureProviderWithFeatureProviderFeatureNames.
//
//go:fix inline
func NewDictionaryFeatureProviderWithFeatureProviderFeatureNames(provider objectivec.IObject, names objectivec.IObject) MLDictionaryFeatureProvider {
	return NewMLDictionaryFeatureProviderWithFeatureProviderFeatureNames(provider, names)
}

// NewDictionaryFeatureProviderWithFeatureValueDictionary is the pre-v0.6.19 name of NewMLDictionaryFeatureProviderWithFeatureValueDictionary.
//
// Deprecated: use NewMLDictionaryFeatureProviderWithFeatureValueDictionary.
//
//go:fix inline
func NewDictionaryFeatureProviderWithFeatureValueDictionary(dictionary objectivec.IObject) MLDictionaryFeatureProvider {
	return NewMLDictionaryFeatureProviderWithFeatureValueDictionary(dictionary)
}

// NewDivideBroadcastableBrickWithParameters is the pre-v0.6.19 name of NewMLDivideBroadcastableBrickWithParameters.
//
// Deprecated: use NewMLDivideBroadcastableBrickWithParameters.
//
//go:fix inline
func NewDivideBroadcastableBrickWithParameters(parameters objectivec.IObject) MLDivideBroadcastableBrick {
	return NewMLDivideBroadcastableBrickWithParameters(parameters)
}

// NewE5EngineWithContainerConfigurationError is the pre-v0.6.19 name of NewMLE5EngineWithContainerConfigurationError.
//
// Deprecated: use NewMLE5EngineWithContainerConfigurationError.
//
//go:fix inline
func NewE5EngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLE5Engine, error) {
	return NewMLE5EngineWithContainerConfigurationError(container, configuration)
}

// NewE5EngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLE5EngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLE5EngineWithDescriptionConfiguration.
//
//go:fix inline
func NewE5EngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLE5Engine {
	return NewMLE5EngineWithDescriptionConfiguration(description, configuration)
}

// NewE5EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLE5EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLE5EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewE5EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLE5Engine {
	return NewMLE5EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewE5EngineWithProgramLibraryModelDescriptionConfigurationFunctionNameClassProbabilitiesFeatureNameOptionalInputDefaultValuesCompilerVersionInfo is the pre-v0.6.19 name of NewMLE5EngineWithProgramLibraryModelDescriptionConfigurationFunctionNameClassProbabilitiesFeatureNameOptionalInputDefaultValuesCompilerVersionInfo.
//
// Deprecated: use NewMLE5EngineWithProgramLibraryModelDescriptionConfigurationFunctionNameClassProbabilitiesFeatureNameOptionalInputDefaultValuesCompilerVersionInfo.
//
//go:fix inline
func NewE5EngineWithProgramLibraryModelDescriptionConfigurationFunctionNameClassProbabilitiesFeatureNameOptionalInputDefaultValuesCompilerVersionInfo(library objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, values objectivec.IObject, info objectivec.IObject) MLE5Engine {
	return NewMLE5EngineWithProgramLibraryModelDescriptionConfigurationFunctionNameClassProbabilitiesFeatureNameOptionalInputDefaultValuesCompilerVersionInfo(library, description, configuration, name, name2, values, info)
}

// NewE5EnumeratedShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo is the pre-v0.6.19 name of NewMLE5EnumeratedShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo.
//
// Deprecated: use NewMLE5EnumeratedShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo.
//
//go:fix inline
func NewE5EnumeratedShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5EnumeratedShapeExecutionStreamOperationPool {
	return NewMLE5EnumeratedShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library, name, description, configuration, id, info)
}

// NewE5ExecutionStreamOperationWithProgramLibraryFunctionNameModelDescriptionConfigurationDebugLabelModelSignpostId is the pre-v0.6.19 name of NewMLE5ExecutionStreamOperationWithProgramLibraryFunctionNameModelDescriptionConfigurationDebugLabelModelSignpostId.
//
// Deprecated: use NewMLE5ExecutionStreamOperationWithProgramLibraryFunctionNameModelDescriptionConfigurationDebugLabelModelSignpostId.
//
//go:fix inline
func NewE5ExecutionStreamOperationWithProgramLibraryFunctionNameModelDescriptionConfigurationDebugLabelModelSignpostId(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, label objectivec.IObject, id uint64) MLE5ExecutionStreamOperation {
	return NewMLE5ExecutionStreamOperationWithProgramLibraryFunctionNameModelDescriptionConfigurationDebugLabelModelSignpostId(library, name, description, configuration, label, id)
}

// NewE5ExecutionStreamPoolWithModelConfigurationModelSignpostId is the pre-v0.6.19 name of NewMLE5ExecutionStreamPoolWithModelConfigurationModelSignpostId.
//
// Deprecated: use NewMLE5ExecutionStreamPoolWithModelConfigurationModelSignpostId.
//
//go:fix inline
func NewE5ExecutionStreamPoolWithModelConfigurationModelSignpostId(configuration objectivec.IObject, id uint64) MLE5ExecutionStreamPool {
	return NewMLE5ExecutionStreamPoolWithModelConfigurationModelSignpostId(configuration, id)
}

// NewE5InputPortBinderWithPortFeatureDescription is the pre-v0.6.19 name of NewMLE5InputPortBinderWithPortFeatureDescription.
//
// Deprecated: use NewMLE5InputPortBinderWithPortFeatureDescription.
//
//go:fix inline
func NewE5InputPortBinderWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5InputPortBinder {
	return NewMLE5InputPortBinderWithPortFeatureDescription(port, description)
}

// NewE5InputPortWithPortHandleNameFeatureDescription is the pre-v0.6.19 name of NewMLE5InputPortWithPortHandleNameFeatureDescription.
//
// Deprecated: use NewMLE5InputPortWithPortHandleNameFeatureDescription.
//
//go:fix inline
func NewE5InputPortWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5InputPort {
	return NewMLE5InputPortWithPortHandleNameFeatureDescription(handle, name, description)
}

// NewE5OutputPortBinderWithPortFeatureDescription is the pre-v0.6.19 name of NewMLE5OutputPortBinderWithPortFeatureDescription.
//
// Deprecated: use NewMLE5OutputPortBinderWithPortFeatureDescription.
//
//go:fix inline
func NewE5OutputPortBinderWithPortFeatureDescription(port E5rtIOPortRef, description objectivec.IObject) MLE5OutputPortBinder {
	return NewMLE5OutputPortBinderWithPortFeatureDescription(port, description)
}

// NewE5OutputPortWithPortHandleNameFeatureDescription is the pre-v0.6.19 name of NewMLE5OutputPortWithPortHandleNameFeatureDescription.
//
// Deprecated: use NewMLE5OutputPortWithPortHandleNameFeatureDescription.
//
//go:fix inline
func NewE5OutputPortWithPortHandleNameFeatureDescription(handle E5rtIOPortRef, name objectivec.IObject, description objectivec.IObject) MLE5OutputPort {
	return NewMLE5OutputPortWithPortHandleNameFeatureDescription(handle, name, description)
}

// NewE5ProgramLibraryE5BundleImplWithE5BundleAtURLConfiguration is the pre-v0.6.19 name of NewMLE5ProgramLibraryE5BundleImplWithE5BundleAtURLConfiguration.
//
// Deprecated: use NewMLE5ProgramLibraryE5BundleImplWithE5BundleAtURLConfiguration.
//
//go:fix inline
func NewE5ProgramLibraryE5BundleImplWithE5BundleAtURLConfiguration(url foundation.NSURL, configuration objectivec.IObject) MLE5ProgramLibraryE5BundleImpl {
	return NewMLE5ProgramLibraryE5BundleImplWithE5BundleAtURLConfiguration(url, configuration)
}

// NewE5ProgramLibraryOnDeviceAOTCompilationImplWithMILTextAtURLContainerConfiguration is the pre-v0.6.19 name of NewMLE5ProgramLibraryOnDeviceAOTCompilationImplWithMILTextAtURLContainerConfiguration.
//
// Deprecated: use NewMLE5ProgramLibraryOnDeviceAOTCompilationImplWithMILTextAtURLContainerConfiguration.
//
//go:fix inline
func NewE5ProgramLibraryOnDeviceAOTCompilationImplWithMILTextAtURLContainerConfiguration(url foundation.NSURL, container objectivec.IObject, configuration objectivec.IObject) MLE5ProgramLibraryOnDeviceAOTCompilationImpl {
	return NewMLE5ProgramLibraryOnDeviceAOTCompilationImplWithMILTextAtURLContainerConfiguration(url, container, configuration)
}

// NewE5ProgramLibraryWithContainerConfigurationError is the pre-v0.6.19 name of NewMLE5ProgramLibraryWithContainerConfigurationError.
//
// Deprecated: use NewMLE5ProgramLibraryWithContainerConfigurationError.
//
//go:fix inline
func NewE5ProgramLibraryWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLE5ProgramLibrary, error) {
	return NewMLE5ProgramLibraryWithContainerConfigurationError(container, configuration)
}

// NewE5ProgramLibraryWithImplContainerConfiguration is the pre-v0.6.19 name of NewMLE5ProgramLibraryWithImplContainerConfiguration.
//
// Deprecated: use NewMLE5ProgramLibraryWithImplContainerConfiguration.
//
//go:fix inline
func NewE5ProgramLibraryWithImplContainerConfiguration(impl objectivec.IObject, container objectivec.IObject, configuration objectivec.IObject) MLE5ProgramLibrary {
	return NewMLE5ProgramLibraryWithImplContainerConfiguration(impl, container, configuration)
}

// NewE5RangeShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo is the pre-v0.6.19 name of NewMLE5RangeShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo.
//
// Deprecated: use NewMLE5RangeShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo.
//
//go:fix inline
func NewE5RangeShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5RangeShapeExecutionStreamOperationPool {
	return NewMLE5RangeShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library, name, description, configuration, id, info)
}

// NewE5StaticShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo is the pre-v0.6.19 name of NewMLE5StaticShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo.
//
// Deprecated: use NewMLE5StaticShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo.
//
//go:fix inline
func NewE5StaticShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library objectivec.IObject, name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, id uint64, info objectivec.IObject) MLE5StaticShapeExecutionStreamOperationPool {
	return NewMLE5StaticShapeExecutionStreamOperationPoolWithProgramLibraryFunctionNameModelDescriptionConfigurationModelSignpostIdCompilerVersionInfo(library, name, description, configuration, id, info)
}

// NewErfActivationBrickWithParameters is the pre-v0.6.19 name of NewMLErfActivationBrickWithParameters.
//
// Deprecated: use NewMLErfActivationBrickWithParameters.
//
//go:fix inline
func NewErfActivationBrickWithParameters(parameters objectivec.IObject) MLErfActivationBrick {
	return NewMLErfActivationBrickWithParameters(parameters)
}

// NewExpBrickWithParameters is the pre-v0.6.19 name of NewMLExpBrickWithParameters.
//
// Deprecated: use NewMLExpBrickWithParameters.
//
//go:fix inline
func NewExpBrickWithParameters(parameters objectivec.IObject) MLExpBrick {
	return NewMLExpBrickWithParameters(parameters)
}

// NewFeatureDescriptionWithNameTypeOptionalContraints is the pre-v0.6.19 name of NewMLFeatureDescriptionWithNameTypeOptionalContraints.
//
// Deprecated: use NewMLFeatureDescriptionWithNameTypeOptionalContraints.
//
//go:fix inline
func NewFeatureDescriptionWithNameTypeOptionalContraints(name objectivec.IObject, type_ int64, optional bool, contraints objectivec.IObject) MLFeatureDescription {
	return NewMLFeatureDescriptionWithNameTypeOptionalContraints(name, type_, optional, contraints)
}

// NewFeatureProviderConformerWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures is the pre-v0.6.19 name of NewMLFeatureProviderConformerWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures.
//
// Deprecated: use NewMLFeatureProviderConformerWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures.
//
//go:fix inline
func NewFeatureProviderConformerWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures(descriptions objectivec.IObject, values objectivec.IObject, rank5Mapping bool, types objectivec.IObject, features bool) MLFeatureProviderConformer {
	return NewMLFeatureProviderConformerWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures(descriptions, values, rank5Mapping, types, features)
}

// NewFeatureValueWithUndefinedValueAndType is the pre-v0.6.19 name of NewMLFeatureValueWithUndefinedValueAndType.
//
// Deprecated: use NewMLFeatureValueWithUndefinedValueAndType.
//
//go:fix inline
func NewFeatureValueWithUndefinedValueAndType(type_ int64) MLFeatureValue {
	return NewMLFeatureValueWithUndefinedValueAndType(type_)
}

// NewFeatureValueWithValueType is the pre-v0.6.19 name of NewMLFeatureValueWithValueType.
//
// Deprecated: use NewMLFeatureValueWithValueType.
//
//go:fix inline
func NewFeatureValueWithValueType(value objectivec.IObject, type_ int64) MLFeatureValue {
	return NewMLFeatureValueWithValueType(value, type_)
}

// NewFeatureVectorizerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLFeatureVectorizerWithDescriptionConfiguration.
//
// Deprecated: use NewMLFeatureVectorizerWithDescriptionConfiguration.
//
//go:fix inline
func NewFeatureVectorizerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	return NewMLFeatureVectorizerWithDescriptionConfiguration(description, configuration)
}

// NewFeatureVectorizerWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLFeatureVectorizerWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLFeatureVectorizerWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewFeatureVectorizerWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, encoding objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	return NewMLFeatureVectorizerWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with, encoding, name, description, description2, names, names2, configuration)
}

// NewFeatureVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLFeatureVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLFeatureVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewFeatureVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	return NewMLFeatureVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewFillBrickWithParameters is the pre-v0.6.19 name of NewMLFillBrickWithParameters.
//
// Deprecated: use NewMLFillBrickWithParameters.
//
//go:fix inline
func NewFillBrickWithParameters(parameters objectivec.IObject) MLFillBrick {
	return NewMLFillBrickWithParameters(parameters)
}

// NewFloorBrickWithParameters is the pre-v0.6.19 name of NewMLFloorBrickWithParameters.
//
// Deprecated: use NewMLFloorBrickWithParameters.
//
//go:fix inline
func NewFloorBrickWithParameters(parameters objectivec.IObject) MLFloorBrick {
	return NewMLFloorBrickWithParameters(parameters)
}

// NewGLMClassificationWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLGLMClassificationWithSpecificationConfigurationError.
//
// Deprecated: use NewMLGLMClassificationWithSpecificationConfigurationError.
//
//go:fix inline
func NewGLMClassificationWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMClassification, error) {
	return NewMLGLMClassificationWithSpecificationConfigurationError(specification, configuration)
}

// NewGLMRegressionWithLRSpecConfigurationError is the pre-v0.6.19 name of NewMLGLMRegressionWithLRSpecConfigurationError.
//
// Deprecated: use NewMLGLMRegressionWithLRSpecConfigurationError.
//
//go:fix inline
func NewGLMRegressionWithLRSpecConfigurationError(lRSpec unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error) {
	return NewMLGLMRegressionWithLRSpecConfigurationError(lRSpec, configuration)
}

// NewGLMRegressionWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLGLMRegressionWithSpecificationConfigurationError.
//
// Deprecated: use NewMLGLMRegressionWithSpecificationConfigurationError.
//
//go:fix inline
func NewGLMRegressionWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLGLMRegression, error) {
	return NewMLGLMRegressionWithSpecificationConfigurationError(specification, configuration)
}

// NewGPUComputeDeviceRegistryWithMetalDeviceObserver is the pre-v0.6.19 name of NewMLGPUComputeDeviceRegistryWithMetalDeviceObserver.
//
// Deprecated: use NewMLGPUComputeDeviceRegistryWithMetalDeviceObserver.
//
//go:fix inline
func NewGPUComputeDeviceRegistryWithMetalDeviceObserver(observer objectivec.IObject) MLGPUComputeDeviceRegistry {
	return NewMLGPUComputeDeviceRegistryWithMetalDeviceObserver(observer)
}

// NewGPUComputeDeviceWithMetalDevice is the pre-v0.6.19 name of NewMLGPUComputeDeviceWithMetalDevice.
//
// Deprecated: use NewMLGPUComputeDeviceWithMetalDevice.
//
//go:fix inline
func NewGPUComputeDeviceWithMetalDevice(device objectivec.IObject) MLGPUComputeDevice {
	return NewMLGPUComputeDeviceWithMetalDevice(device)
}

// NewGatherBrickWithParameters is the pre-v0.6.19 name of NewMLGatherBrickWithParameters.
//
// Deprecated: use NewMLGatherBrickWithParameters.
//
//go:fix inline
func NewGatherBrickWithParameters(parameters objectivec.IObject) MLGatherBrick {
	return NewMLGatherBrickWithParameters(parameters)
}

// NewGeluActivationBrickWithParameters is the pre-v0.6.19 name of NewMLGeluActivationBrickWithParameters.
//
// Deprecated: use NewMLGeluActivationBrickWithParameters.
//
//go:fix inline
func NewGeluActivationBrickWithParameters(parameters objectivec.IObject) MLGeluActivationBrick {
	return NewMLGeluActivationBrickWithParameters(parameters)
}

// NewGenericPredictionRequestForModelInputFeaturesOptions is the pre-v0.6.19 name of NewMLGenericPredictionRequestForModelInputFeaturesOptions.
//
// Deprecated: use NewMLGenericPredictionRequestForModelInputFeaturesOptions.
//
//go:fix inline
func NewGenericPredictionRequestForModelInputFeaturesOptions(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) MLGenericPredictionRequest {
	return NewMLGenericPredictionRequestForModelInputFeaturesOptions(model, features, options)
}

// NewIdentityDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLIdentityDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLIdentityDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewIdentityDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLIdentity, error) {
	return NewMLIdentityDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewIdentityInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLIdentityInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLIdentityInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewIdentityInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLIdentity, error) {
	return NewMLIdentityInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewIdentityWithConfiguration is the pre-v0.6.19 name of NewMLIdentityWithConfiguration.
//
// Deprecated: use NewMLIdentityWithConfiguration.
//
//go:fix inline
func NewIdentityWithConfiguration(configuration objectivec.IObject) MLIdentity {
	return NewMLIdentityWithConfiguration(configuration)
}

// NewIdentityWithDescription is the pre-v0.6.19 name of NewMLIdentityWithDescription.
//
// Deprecated: use NewMLIdentityWithDescription.
//
//go:fix inline
func NewIdentityWithDescription(description objectivec.IObject) MLIdentity {
	return NewMLIdentityWithDescription(description)
}

// NewIdentityWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLIdentityWithDescriptionConfiguration.
//
// Deprecated: use NewMLIdentityWithDescriptionConfiguration.
//
//go:fix inline
func NewIdentityWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLIdentity {
	return NewMLIdentityWithDescriptionConfiguration(description, configuration)
}

// NewIdentityWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLIdentityWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLIdentityWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewIdentityWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLIdentity {
	return NewMLIdentityWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewImageConstraintWithPixelsWidePixelsHighPixelTypeSizeConstraint is the pre-v0.6.19 name of NewMLImageConstraintWithPixelsWidePixelsHighPixelTypeSizeConstraint.
//
// Deprecated: use NewMLImageConstraintWithPixelsWidePixelsHighPixelTypeSizeConstraint.
//
//go:fix inline
func NewImageConstraintWithPixelsWidePixelsHighPixelTypeSizeConstraint(wide int64, high int64, type_ uint64, constraint objectivec.IObject) MLImageConstraint {
	return NewMLImageConstraintWithPixelsWidePixelsHighPixelTypeSizeConstraint(wide, high, type_, constraint)
}

// NewImageSizeConstraintUnspecified is the pre-v0.6.19 name of NewMLImageSizeConstraintUnspecified.
//
// Deprecated: use NewMLImageSizeConstraintUnspecified.
//
//go:fix inline
func NewImageSizeConstraintUnspecified() MLImageSizeConstraint {
	return NewMLImageSizeConstraintUnspecified()
}

// NewImageSizeConstraintWithEnumeratedImageSizes is the pre-v0.6.19 name of NewMLImageSizeConstraintWithEnumeratedImageSizes.
//
// Deprecated: use NewMLImageSizeConstraintWithEnumeratedImageSizes.
//
//go:fix inline
func NewImageSizeConstraintWithEnumeratedImageSizes(sizes objectivec.IObject) MLImageSizeConstraint {
	return NewMLImageSizeConstraintWithEnumeratedImageSizes(sizes)
}

// NewImageSizeWithPixelsWidePixelsHigh is the pre-v0.6.19 name of NewMLImageSizeWithPixelsWidePixelsHigh.
//
// Deprecated: use NewMLImageSizeWithPixelsWidePixelsHigh.
//
//go:fix inline
func NewImageSizeWithPixelsWidePixelsHigh(wide int64, high int64) MLImageSize {
	return NewMLImageSizeWithPixelsWidePixelsHigh(wide, high)
}

// NewImputerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLImputerWithDescriptionConfiguration.
//
// Deprecated: use NewMLImputerWithDescriptionConfiguration.
//
//go:fix inline
func NewImputerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLImputer {
	return NewMLImputerWithDescriptionConfiguration(description, configuration)
}

// NewImputerWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError is the pre-v0.6.19 name of NewMLImputerWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError.
//
// Deprecated: use NewMLImputerWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError.
//
//go:fix inline
func NewImputerWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLImputer, error) {
	return NewMLImputerWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with, value, value2, description, description2, names, names2, configuration)
}

// NewImputerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLImputerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLImputerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewImputerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLImputer {
	return NewMLImputerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewIndexedBatchProviderWithBatchIndicesError is the pre-v0.6.19 name of NewMLIndexedBatchProviderWithBatchIndicesError.
//
// Deprecated: use NewMLIndexedBatchProviderWithBatchIndicesError.
//
//go:fix inline
func NewIndexedBatchProviderWithBatchIndicesError(batch objectivec.IObject, indices objectivec.IObject) (MLIndexedBatchProvider, error) {
	return NewMLIndexedBatchProviderWithBatchIndicesError(batch, indices)
}

// NewInferenceFrameDataSerializationWithOutputDirectoryPrefix is the pre-v0.6.19 name of NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefix.
//
// Deprecated: use NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefix.
//
//go:fix inline
func NewInferenceFrameDataSerializationWithOutputDirectoryPrefix(directory objectivec.IObject, prefix objectivec.IObject) MLInferenceFrameDataSerialization {
	return NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefix(directory, prefix)
}

// NewInferenceFrameDataSerializationWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData is the pre-v0.6.19 name of NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData.
//
// Deprecated: use NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData.
//
//go:fix inline
func NewInferenceFrameDataSerializationWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData(directory objectivec.IObject, prefix objectivec.IObject, overwrite bool, data bool, data2 bool) MLInferenceFrameDataSerialization {
	return NewMLInferenceFrameDataSerializationWithOutputDirectoryPrefixShouldOverwriteModelIOFrameDataSegmentIOFrameData(directory, prefix, overwrite, data, data2)
}

// NewInternalSettingsWithCoder is the pre-v0.6.19 name of NewMLInternalSettingsWithCoder.
//
// Deprecated: use NewMLInternalSettingsWithCoder.
//
//go:fix inline
func NewInternalSettingsWithCoder(coder objectivec.IObject) MLInternalSettings {
	return NewMLInternalSettingsWithCoder(coder)
}

// NewItemSimilarityRecommenderDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLItemSimilarityRecommenderDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLItemSimilarityRecommenderDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewItemSimilarityRecommenderDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLItemSimilarityRecommender, error) {
	return NewMLItemSimilarityRecommenderDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewItemSimilarityRecommenderInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLItemSimilarityRecommenderInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLItemSimilarityRecommenderInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewItemSimilarityRecommenderInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLItemSimilarityRecommender, error) {
	return NewMLItemSimilarityRecommenderInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewItemSimilarityRecommenderWithConfiguration is the pre-v0.6.19 name of NewMLItemSimilarityRecommenderWithConfiguration.
//
// Deprecated: use NewMLItemSimilarityRecommenderWithConfiguration.
//
//go:fix inline
func NewItemSimilarityRecommenderWithConfiguration(configuration objectivec.IObject) MLItemSimilarityRecommender {
	return NewMLItemSimilarityRecommenderWithConfiguration(configuration)
}

// NewItemSimilarityRecommenderWithDescription is the pre-v0.6.19 name of NewMLItemSimilarityRecommenderWithDescription.
//
// Deprecated: use NewMLItemSimilarityRecommenderWithDescription.
//
//go:fix inline
func NewItemSimilarityRecommenderWithDescription(description objectivec.IObject) MLItemSimilarityRecommender {
	return NewMLItemSimilarityRecommenderWithDescription(description)
}

// NewItemSimilarityRecommenderWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLItemSimilarityRecommenderWithDescriptionConfiguration.
//
// Deprecated: use NewMLItemSimilarityRecommenderWithDescriptionConfiguration.
//
//go:fix inline
func NewItemSimilarityRecommenderWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLItemSimilarityRecommender {
	return NewMLItemSimilarityRecommenderWithDescriptionConfiguration(description, configuration)
}

// NewItemSimilarityRecommenderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLItemSimilarityRecommenderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLItemSimilarityRecommenderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewItemSimilarityRecommenderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLItemSimilarityRecommender {
	return NewMLItemSimilarityRecommenderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewKNearestNeighborsClassifierDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLKNearestNeighborsClassifierDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewKNearestNeighborsClassifierDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLKNearestNeighborsClassifier, error) {
	return NewMLKNearestNeighborsClassifierDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewKNearestNeighborsClassifierInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLKNearestNeighborsClassifierInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewKNearestNeighborsClassifierInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLKNearestNeighborsClassifier, error) {
	return NewMLKNearestNeighborsClassifierInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewKNearestNeighborsClassifierWithCoder is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierWithCoder.
//
// Deprecated: use NewMLKNearestNeighborsClassifierWithCoder.
//
//go:fix inline
func NewKNearestNeighborsClassifierWithCoder(coder objectivec.IObject) MLKNearestNeighborsClassifier {
	return NewMLKNearestNeighborsClassifierWithCoder(coder)
}

// NewKNearestNeighborsClassifierWithConfiguration is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierWithConfiguration.
//
// Deprecated: use NewMLKNearestNeighborsClassifierWithConfiguration.
//
//go:fix inline
func NewKNearestNeighborsClassifierWithConfiguration(configuration objectivec.IObject) MLKNearestNeighborsClassifier {
	return NewMLKNearestNeighborsClassifierWithConfiguration(configuration)
}

// NewKNearestNeighborsClassifierWithDescription is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierWithDescription.
//
// Deprecated: use NewMLKNearestNeighborsClassifierWithDescription.
//
//go:fix inline
func NewKNearestNeighborsClassifierWithDescription(description objectivec.IObject) MLKNearestNeighborsClassifier {
	return NewMLKNearestNeighborsClassifierWithDescription(description)
}

// NewKNearestNeighborsClassifierWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierWithDescriptionConfiguration.
//
// Deprecated: use NewMLKNearestNeighborsClassifierWithDescriptionConfiguration.
//
//go:fix inline
func NewKNearestNeighborsClassifierWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLKNearestNeighborsClassifier {
	return NewMLKNearestNeighborsClassifierWithDescriptionConfiguration(description, configuration)
}

// NewKNearestNeighborsClassifierWithDescriptionConfigurationParametersDataPointsLabelsError is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierWithDescriptionConfigurationParametersDataPointsLabelsError.
//
// Deprecated: use NewMLKNearestNeighborsClassifierWithDescriptionConfigurationParametersDataPointsLabelsError.
//
//go:fix inline
func NewKNearestNeighborsClassifierWithDescriptionConfigurationParametersDataPointsLabelsError(description objectivec.IObject, configuration objectivec.IObject, parameters objectivec.IObject, points unsafe.Pointer, labels objectivec.IObject) (MLKNearestNeighborsClassifier, error) {
	return NewMLKNearestNeighborsClassifierWithDescriptionConfigurationParametersDataPointsLabelsError(description, configuration, parameters, points, labels)
}

// NewKNearestNeighborsClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLKNearestNeighborsClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLKNearestNeighborsClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewKNearestNeighborsClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLKNearestNeighborsClassifier {
	return NewMLKNearestNeighborsClassifierWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewKeyWithKeyName is the pre-v0.6.19 name of NewMLKeyWithKeyName.
//
// Deprecated: use NewMLKeyWithKeyName.
//
//go:fix inline
func NewKeyWithKeyName(name objectivec.IObject) MLKey {
	return NewMLKeyWithKeyName(name)
}

// NewKeyWithKeyNameScope is the pre-v0.6.19 name of NewMLKeyWithKeyNameScope.
//
// Deprecated: use NewMLKeyWithKeyNameScope.
//
//go:fix inline
func NewKeyWithKeyNameScope(name objectivec.IObject, scope objectivec.IObject) MLKey {
	return NewMLKeyWithKeyNameScope(name, scope)
}

// NewLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex is the pre-v0.6.19 name of NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex.
//
// Deprecated: use NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex.
//
//go:fix inline
func NewLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64) MLLayerExecutionSchedule {
	return NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndex(units, name, error_, name2, units2, index)
}

// NewLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio is the pre-v0.6.19 name of NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio.
//
// Deprecated: use NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio.
//
//go:fix inline
func NewLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio(units uint64, name objectivec.IObject, error_ int64, name2 objectivec.IObject, units2 uint64, index int64, messages objectivec.IObject, ratio float64) MLLayerExecutionSchedule {
	return NewMLLayerExecutionScheduleWithComputeUnitsLayerNameLayerErrorLayerTypeNameSupportedComputeUnitsLayerIndexSupportMessagesComputeTimeRatio(units, name, error_, name2, units2, index, messages, ratio)
}

// NewLayerExecutionScheduleWithLayerError is the pre-v0.6.19 name of NewMLLayerExecutionScheduleWithLayerError.
//
// Deprecated: use NewMLLayerExecutionScheduleWithLayerError.
//
//go:fix inline
func NewLayerExecutionScheduleWithLayerError(error_ int64) MLLayerExecutionSchedule {
	return NewMLLayerExecutionScheduleWithLayerError(error_)
}

// NewLayerPathWithScopedModelAndLayerNameLayerName is the pre-v0.6.19 name of NewMLLayerPathWithScopedModelAndLayerNameLayerName.
//
// Deprecated: use NewMLLayerPathWithScopedModelAndLayerNameLayerName.
//
//go:fix inline
func NewLayerPathWithScopedModelAndLayerNameLayerName(name objectivec.IObject, name2 objectivec.IObject) MLLayerPath {
	return NewMLLayerPathWithScopedModelAndLayerNameLayerName(name, name2)
}

// NewLazyUnionBatchProviderWithFeaturesFromAddedToFeaturesFromError is the pre-v0.6.19 name of NewMLLazyUnionBatchProviderWithFeaturesFromAddedToFeaturesFromError.
//
// Deprecated: use NewMLLazyUnionBatchProviderWithFeaturesFromAddedToFeaturesFromError.
//
//go:fix inline
func NewLazyUnionBatchProviderWithFeaturesFromAddedToFeaturesFromError(from objectivec.IObject, from2 objectivec.IObject) (MLLazyUnionBatchProvider, error) {
	return NewMLLazyUnionBatchProviderWithFeaturesFromAddedToFeaturesFromError(from, from2)
}

// NewLazyUnionFeatureProviderWithFeaturesFromAddedToFeaturesFrom is the pre-v0.6.19 name of NewMLLazyUnionFeatureProviderWithFeaturesFromAddedToFeaturesFrom.
//
// Deprecated: use NewMLLazyUnionFeatureProviderWithFeaturesFromAddedToFeaturesFrom.
//
//go:fix inline
func NewLazyUnionFeatureProviderWithFeaturesFromAddedToFeaturesFrom(from objectivec.IObject, from2 objectivec.IObject) MLLazyUnionFeatureProvider {
	return NewMLLazyUnionFeatureProviderWithFeaturesFromAddedToFeaturesFrom(from, from2)
}

// NewLinkedModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLLinkedModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLLinkedModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewLinkedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLLinkedModel, error) {
	return NewMLLinkedModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewLinkedModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLLinkedModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLLinkedModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewLinkedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLLinkedModel, error) {
	return NewMLLinkedModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewLinkedModelWithConfiguration is the pre-v0.6.19 name of NewMLLinkedModelWithConfiguration.
//
// Deprecated: use NewMLLinkedModelWithConfiguration.
//
//go:fix inline
func NewLinkedModelWithConfiguration(configuration objectivec.IObject) MLLinkedModel {
	return NewMLLinkedModelWithConfiguration(configuration)
}

// NewLinkedModelWithDescription is the pre-v0.6.19 name of NewMLLinkedModelWithDescription.
//
// Deprecated: use NewMLLinkedModelWithDescription.
//
//go:fix inline
func NewLinkedModelWithDescription(description objectivec.IObject) MLLinkedModel {
	return NewMLLinkedModelWithDescription(description)
}

// NewLinkedModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLLinkedModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLLinkedModelWithDescriptionConfiguration.
//
//go:fix inline
func NewLinkedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	return NewMLLinkedModelWithDescriptionConfiguration(description, configuration)
}

// NewLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration is the pre-v0.6.19 name of NewMLLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration.
//
// Deprecated: use NewMLLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration.
//
//go:fix inline
func NewLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration(model objectivec.IObject, name objectivec.IObject, path objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	return NewMLLinkedModelWithLinkedModelModelFileNameModelSearchPathConfiguration(model, name, path, configuration)
}

// NewLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLLinkedModel {
	return NewMLLinkedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewLocalOutlierFactorDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLLocalOutlierFactorDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLLocalOutlierFactorDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewLocalOutlierFactorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLLocalOutlierFactor, error) {
	return NewMLLocalOutlierFactorDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewLocalOutlierFactorInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLLocalOutlierFactorInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLLocalOutlierFactorInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewLocalOutlierFactorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLLocalOutlierFactor, error) {
	return NewMLLocalOutlierFactorInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewLocalOutlierFactorWithConfiguration is the pre-v0.6.19 name of NewMLLocalOutlierFactorWithConfiguration.
//
// Deprecated: use NewMLLocalOutlierFactorWithConfiguration.
//
//go:fix inline
func NewLocalOutlierFactorWithConfiguration(configuration objectivec.IObject) MLLocalOutlierFactor {
	return NewMLLocalOutlierFactorWithConfiguration(configuration)
}

// NewLocalOutlierFactorWithDescription is the pre-v0.6.19 name of NewMLLocalOutlierFactorWithDescription.
//
// Deprecated: use NewMLLocalOutlierFactorWithDescription.
//
//go:fix inline
func NewLocalOutlierFactorWithDescription(description objectivec.IObject) MLLocalOutlierFactor {
	return NewMLLocalOutlierFactorWithDescription(description)
}

// NewLocalOutlierFactorWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLLocalOutlierFactorWithDescriptionConfiguration.
//
// Deprecated: use NewMLLocalOutlierFactorWithDescriptionConfiguration.
//
//go:fix inline
func NewLocalOutlierFactorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLLocalOutlierFactor {
	return NewMLLocalOutlierFactorWithDescriptionConfiguration(description, configuration)
}

// NewLocalOutlierFactorWithKNearestNeighborsModelAtURLConfigurationError is the pre-v0.6.19 name of NewMLLocalOutlierFactorWithKNearestNeighborsModelAtURLConfigurationError.
//
// Deprecated: use NewMLLocalOutlierFactorWithKNearestNeighborsModelAtURLConfigurationError.
//
//go:fix inline
func NewLocalOutlierFactorWithKNearestNeighborsModelAtURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (MLLocalOutlierFactor, error) {
	return NewMLLocalOutlierFactorWithKNearestNeighborsModelAtURLConfigurationError(url, configuration)
}

// NewLocalOutlierFactorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLLocalOutlierFactorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLLocalOutlierFactorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewLocalOutlierFactorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLLocalOutlierFactor {
	return NewMLLocalOutlierFactorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewMetalDeviceChangeInfoWithMetalDeviceChangeType is the pre-v0.6.19 name of NewMLMetalDeviceChangeInfoWithMetalDeviceChangeType.
//
// Deprecated: use NewMLMetalDeviceChangeInfoWithMetalDeviceChangeType.
//
//go:fix inline
func NewMetalDeviceChangeInfoWithMetalDeviceChangeType(device objectivec.IObject, type_ int64) MLMetalDeviceChangeInfo {
	return NewMLMetalDeviceChangeInfoWithMetalDeviceChangeType(device, type_)
}

// NewMetricKeyWithKeyName is the pre-v0.6.19 name of NewMLMetricKeyWithKeyName.
//
// Deprecated: use NewMLMetricKeyWithKeyName.
//
//go:fix inline
func NewMetricKeyWithKeyName(name objectivec.IObject) MLMetricKey {
	return NewMLMetricKeyWithKeyName(name)
}

// NewMetricKeyWithKeyNameScope is the pre-v0.6.19 name of NewMLMetricKeyWithKeyNameScope.
//
// Deprecated: use NewMLMetricKeyWithKeyNameScope.
//
//go:fix inline
func NewMetricKeyWithKeyNameScope(name objectivec.IObject, scope objectivec.IObject) MLMetricKey {
	return NewMLMetricKeyWithKeyNameScope(name, scope)
}

// NewModelAssetDescriptionFromModelDescriptionSpecification is the pre-v0.6.19 name of NewMLModelAssetDescriptionFromModelDescriptionSpecification.
//
// Deprecated: use NewMLModelAssetDescriptionFromModelDescriptionSpecification.
//
//go:fix inline
func NewModelAssetDescriptionFromModelDescriptionSpecification(specification MLModelDescriptionSpecificationRef) MLModelAssetDescription {
	return NewMLModelAssetDescriptionFromModelDescriptionSpecification(specification)
}

// NewModelAssetDescriptionFromModelSpecification is the pre-v0.6.19 name of NewMLModelAssetDescriptionFromModelSpecification.
//
// Deprecated: use NewMLModelAssetDescriptionFromModelSpecification.
//
//go:fix inline
func NewModelAssetDescriptionFromModelSpecification(specification MLModelSpecificationRef) MLModelAssetDescription {
	return NewMLModelAssetDescriptionFromModelSpecification(specification)
}

// NewModelAssetDescriptionVendorWithResourceFactory is the pre-v0.6.19 name of NewMLModelAssetDescriptionVendorWithResourceFactory.
//
// Deprecated: use NewMLModelAssetDescriptionVendorWithResourceFactory.
//
//go:fix inline
func NewModelAssetDescriptionVendorWithResourceFactory(factory objectivec.IObject) MLModelAssetDescriptionVendor {
	return NewMLModelAssetDescriptionVendorWithResourceFactory(factory)
}

// NewModelAssetDescriptionWithCompiledModelArchiveError is the pre-v0.6.19 name of NewMLModelAssetDescriptionWithCompiledModelArchiveError.
//
// Deprecated: use NewMLModelAssetDescriptionWithCompiledModelArchiveError.
//
//go:fix inline
func NewModelAssetDescriptionWithCompiledModelArchiveError(archive MLModelInputArchiverRef) (MLModelAssetDescription, error) {
	return NewMLModelAssetDescriptionWithCompiledModelArchiveError(archive)
}

// NewModelAssetDescriptionWithModelDescription is the pre-v0.6.19 name of NewMLModelAssetDescriptionWithModelDescription.
//
// Deprecated: use NewMLModelAssetDescriptionWithModelDescription.
//
//go:fix inline
func NewModelAssetDescriptionWithModelDescription(description objectivec.IObject) MLModelAssetDescription {
	return NewMLModelAssetDescriptionWithModelDescription(description)
}

// NewModelAssetDescriptionWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName is the pre-v0.6.19 name of NewMLModelAssetDescriptionWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName.
//
// Deprecated: use NewMLModelAssetDescriptionWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName.
//
//go:fix inline
func NewModelAssetDescriptionWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName(name objectivec.IObject, names objectivec.IObject, name2 objectivec.IObject) MLModelAssetDescription {
	return NewMLModelAssetDescriptionWithModelDescriptionsByFunctionNameFunctionNamesDefaultFunctionName(name, names, name2)
}

// NewModelAssetDescriptionWithRawModelDescription is the pre-v0.6.19 name of NewMLModelAssetDescriptionWithRawModelDescription.
//
// Deprecated: use NewMLModelAssetDescriptionWithRawModelDescription.
//
//go:fix inline
func NewModelAssetDescriptionWithRawModelDescription(description objectivec.IObject) MLModelAssetDescription {
	return NewMLModelAssetDescriptionWithRawModelDescription(description)
}

// NewModelAssetModelStructureVendorWithResourceFactory is the pre-v0.6.19 name of NewMLModelAssetModelStructureVendorWithResourceFactory.
//
// Deprecated: use NewMLModelAssetModelStructureVendorWithResourceFactory.
//
//go:fix inline
func NewModelAssetModelStructureVendorWithResourceFactory(factory objectivec.IObject) MLModelAssetModelStructureVendor {
	return NewMLModelAssetModelStructureVendorWithResourceFactory(factory)
}

// NewModelAssetModelVendorWithResourceFactory is the pre-v0.6.19 name of NewMLModelAssetModelVendorWithResourceFactory.
//
// Deprecated: use NewMLModelAssetModelVendorWithResourceFactory.
//
//go:fix inline
func NewModelAssetModelVendorWithResourceFactory(factory objectivec.IObject) MLModelAssetModelVendor {
	return NewMLModelAssetModelVendorWithResourceFactory(factory)
}

// NewModelAssetResourceFactoryInMemoryImplWithArchiveData is the pre-v0.6.19 name of NewMLModelAssetResourceFactoryInMemoryImplWithArchiveData.
//
// Deprecated: use NewMLModelAssetResourceFactoryInMemoryImplWithArchiveData.
//
//go:fix inline
func NewModelAssetResourceFactoryInMemoryImplWithArchiveData(data objectivec.IObject) MLModelAssetResourceFactoryInMemoryImpl {
	return NewMLModelAssetResourceFactoryInMemoryImplWithArchiveData(data)
}

// NewModelAssetResourceFactoryOnDiskImplWithModelURLError is the pre-v0.6.19 name of NewMLModelAssetResourceFactoryOnDiskImplWithModelURLError.
//
// Deprecated: use NewMLModelAssetResourceFactoryOnDiskImplWithModelURLError.
//
//go:fix inline
func NewModelAssetResourceFactoryOnDiskImplWithModelURLError(url foundation.NSURL) (MLModelAssetResourceFactoryOnDiskImpl, error) {
	return NewMLModelAssetResourceFactoryOnDiskImplWithModelURLError(url)
}

// NewModelAssetResourceFactoryWithImpl is the pre-v0.6.19 name of NewMLModelAssetResourceFactoryWithImpl.
//
// Deprecated: use NewMLModelAssetResourceFactoryWithImpl.
//
//go:fix inline
func NewModelAssetResourceFactoryWithImpl(impl objectivec.IObject) MLModelAssetResourceFactory {
	return NewMLModelAssetResourceFactoryWithImpl(impl)
}

// NewModelAssetWithArchiveData is the pre-v0.6.19 name of NewMLModelAssetWithArchiveData.
//
// Deprecated: use NewMLModelAssetWithArchiveData.
//
//go:fix inline
func NewModelAssetWithArchiveData(data objectivec.IObject) MLModelAsset {
	return NewMLModelAssetWithArchiveData(data)
}

// NewModelAssetWithResourceFactoryConfiguration is the pre-v0.6.19 name of NewMLModelAssetWithResourceFactoryConfiguration.
//
// Deprecated: use NewMLModelAssetWithResourceFactoryConfiguration.
//
//go:fix inline
func NewModelAssetWithResourceFactoryConfiguration(factory objectivec.IObject, configuration objectivec.IObject) MLModelAsset {
	return NewMLModelAssetWithResourceFactoryConfiguration(factory, configuration)
}

// NewModelAssetWithURLConfigurationError is the pre-v0.6.19 name of NewMLModelAssetWithURLConfigurationError.
//
// Deprecated: use NewMLModelAssetWithURLConfigurationError.
//
//go:fix inline
func NewModelAssetWithURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (MLModelAsset, error) {
	return NewMLModelAssetWithURLConfigurationError(url, configuration)
}

// NewModelAssetWithURLError is the pre-v0.6.19 name of NewMLModelAssetWithURLError.
//
// Deprecated: use NewMLModelAssetWithURLError.
//
//go:fix inline
func NewModelAssetWithURLError(url foundation.NSURL) (MLModelAsset, error) {
	return NewMLModelAssetWithURLError(url)
}

// NewModelCollectionWithIdentifier is the pre-v0.6.19 name of NewMLModelCollectionWithIdentifier.
//
// Deprecated: use NewMLModelCollectionWithIdentifier.
//
//go:fix inline
func NewModelCollectionWithIdentifier(identifier objectivec.IObject) MLModelCollection {
	return NewMLModelCollectionWithIdentifier(identifier)
}

// NewModelConfigurationWithComputeUnits is the pre-v0.6.19 name of NewMLModelConfigurationWithComputeUnits.
//
// Deprecated: use NewMLModelConfigurationWithComputeUnits.
//
//go:fix inline
func NewModelConfigurationWithComputeUnits(units int64) MLModelConfiguration {
	return NewMLModelConfigurationWithComputeUnits(units)
}

// NewModelDescriptionFromModelDescriptionSpecification is the pre-v0.6.19 name of NewMLModelDescriptionFromModelDescriptionSpecification.
//
// Deprecated: use NewMLModelDescriptionFromModelDescriptionSpecification.
//
//go:fix inline
func NewModelDescriptionFromModelDescriptionSpecification(specification unsafe.Pointer) MLModelDescription {
	return NewMLModelDescriptionFromModelDescriptionSpecification(specification)
}

// NewModelDescriptionFromRawCompiledModelArchiveError is the pre-v0.6.19 name of NewMLModelDescriptionFromRawCompiledModelArchiveError.
//
// Deprecated: use NewMLModelDescriptionFromRawCompiledModelArchiveError.
//
//go:fix inline
func NewModelDescriptionFromRawCompiledModelArchiveError(archive MLModelInputArchiverRef) (MLModelDescription, error) {
	return NewMLModelDescriptionFromRawCompiledModelArchiveError(archive)
}

// NewModelDescriptionFromRawModelDescriptionSpecification is the pre-v0.6.19 name of NewMLModelDescriptionFromRawModelDescriptionSpecification.
//
// Deprecated: use NewMLModelDescriptionFromRawModelDescriptionSpecification.
//
//go:fix inline
func NewModelDescriptionFromRawModelDescriptionSpecification(specification unsafe.Pointer) MLModelDescription {
	return NewMLModelDescriptionFromRawModelDescriptionSpecification(specification)
}

// NewModelDescriptionFromRawModelSpecification is the pre-v0.6.19 name of NewMLModelDescriptionFromRawModelSpecification.
//
// Deprecated: use NewMLModelDescriptionFromRawModelSpecification.
//
//go:fix inline
func NewModelDescriptionFromRawModelSpecification(specification unsafe.Pointer) MLModelDescription {
	return NewMLModelDescriptionFromRawModelSpecification(specification)
}

// NewModelDescriptionFromSingleFunctionCompiledModelArchiveError is the pre-v0.6.19 name of NewMLModelDescriptionFromSingleFunctionCompiledModelArchiveError.
//
// Deprecated: use NewMLModelDescriptionFromSingleFunctionCompiledModelArchiveError.
//
//go:fix inline
func NewModelDescriptionFromSingleFunctionCompiledModelArchiveError(archive MLModelInputArchiverRef) (MLModelDescription, error) {
	return NewMLModelDescriptionFromSingleFunctionCompiledModelArchiveError(archive)
}

// NewModelDescriptionFromSingleFunctionModelDescriptionSpecification is the pre-v0.6.19 name of NewMLModelDescriptionFromSingleFunctionModelDescriptionSpecification.
//
// Deprecated: use NewMLModelDescriptionFromSingleFunctionModelDescriptionSpecification.
//
//go:fix inline
func NewModelDescriptionFromSingleFunctionModelDescriptionSpecification(specification unsafe.Pointer) MLModelDescription {
	return NewMLModelDescriptionFromSingleFunctionModelDescriptionSpecification(specification)
}

// NewModelDescriptionFromSingleFunctionModelSpecification is the pre-v0.6.19 name of NewMLModelDescriptionFromSingleFunctionModelSpecification.
//
// Deprecated: use NewMLModelDescriptionFromSingleFunctionModelSpecification.
//
//go:fix inline
func NewModelDescriptionFromSingleFunctionModelSpecification(specification unsafe.Pointer) MLModelDescription {
	return NewMLModelDescriptionFromSingleFunctionModelSpecification(specification)
}

// NewModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLModel, error) {
	return NewMLModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath is the pre-v0.6.19 name of NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath.
//
// Deprecated: use NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath.
//
//go:fix inline
func NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions3 objectivec.IObject, updatable bool, descriptions4 objectivec.IObject, descriptions5 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, metadata objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, labels objectivec.IObject, url foundation.NSURL, path objectivec.IObject) MLModelDescription {
	return NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath(descriptions, descriptions2, name, name2, descriptions3, updatable, descriptions4, descriptions5, names, names2, metadata, name3, name4, labels, url, path)
}

// NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata is the pre-v0.6.19 name of NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata.
//
// Deprecated: use NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata.
//
//go:fix inline
func NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, metadata objectivec.IObject) MLModelDescription {
	return NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameMetadata(descriptions, descriptions2, name, name2, metadata)
}

// NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata is the pre-v0.6.19 name of NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata.
//
// Deprecated: use NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata.
//
//go:fix inline
func NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions3 objectivec.IObject, metadata objectivec.IObject) MLModelDescription {
	return NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsMetadata(descriptions, descriptions2, name, name2, descriptions3, metadata)
}

// NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata is the pre-v0.6.19 name of NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata.
//
// Deprecated: use NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata.
//
//go:fix inline
func NewModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata(descriptions objectivec.IObject, descriptions2 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions3 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, metadata objectivec.IObject) MLModelDescription {
	return NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsPredictedFeatureNamePredictedProbabilitiesNameTrainingInputDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesMetadata(descriptions, descriptions2, name, name2, descriptions3, names, names2, metadata)
}

// NewModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath is the pre-v0.6.19 name of NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath.
//
// Deprecated: use NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath.
//
//go:fix inline
func NewModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath(descriptions objectivec.IObject, descriptions2 objectivec.IObject, descriptions3 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, descriptions4 objectivec.IObject, updatable bool, descriptions5 objectivec.IObject, descriptions6 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, names3 objectivec.IObject, metadata objectivec.IObject, name3 objectivec.IObject, name4 objectivec.IObject, labels objectivec.IObject, url foundation.NSURL, path objectivec.IObject) MLModelDescription {
	return NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionDescriptionsIsUpdatableTrainingInputDescriptionsParameterDescriptionsOrderedInputFeatureNamesOrderedOutputFeatureNamesOrderedStateFeatureNamesMetadataDefaultFunctionNameFunctionNameClassLabelsModelURLModelPath(descriptions, descriptions2, descriptions3, name, name2, descriptions4, updatable, descriptions5, descriptions6, names, names2, names3, metadata, name3, name4, labels, url, path)
}

// NewModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName is the pre-v0.6.19 name of NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName.
//
// Deprecated: use NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName.
//
//go:fix inline
func NewModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName(descriptions objectivec.IObject, descriptions2 objectivec.IObject, descriptions3 objectivec.IObject, name objectivec.IObject, name2 objectivec.IObject, name3 objectivec.IObject) MLModelDescription {
	return NewMLModelDescriptionWithInputDescriptionsOutputDescriptionsStateDescriptionsPredictedFeatureNamePredictedProbabilitiesNameFunctionName(descriptions, descriptions2, descriptions3, name, name2, name3)
}

// NewModelDescriptionWithModelDescriptionSpecificationError is the pre-v0.6.19 name of NewMLModelDescriptionWithModelDescriptionSpecificationError.
//
// Deprecated: use NewMLModelDescriptionWithModelDescriptionSpecificationError.
//
//go:fix inline
func NewModelDescriptionWithModelDescriptionSpecificationError(specification unsafe.Pointer) (MLModelDescription, error) {
	return NewMLModelDescriptionWithModelDescriptionSpecificationError(specification)
}

// NewModelDescriptionWithModelSpecificationError is the pre-v0.6.19 name of NewMLModelDescriptionWithModelSpecificationError.
//
// Deprecated: use NewMLModelDescriptionWithModelSpecificationError.
//
//go:fix inline
func NewModelDescriptionWithModelSpecificationError(specification unsafe.Pointer) (MLModelDescription, error) {
	return NewMLModelDescriptionWithModelSpecificationError(specification)
}

// NewModelEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLModelEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLModelEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewModelEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLModelEngine {
	return NewMLModelEngineWithDescriptionConfiguration(description, configuration)
}

// NewModelEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLModelEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLModelEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewModelEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLModelEngine {
	return NewMLModelEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLModel, error) {
	return NewMLModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewModelMetadataWithName is the pre-v0.6.19 name of NewMLModelMetadataWithName.
//
// Deprecated: use NewMLModelMetadataWithName.
//
//go:fix inline
func NewModelMetadataWithName(name objectivec.IObject) MLModelMetadata {
	return NewMLModelMetadataWithName(name)
}

// NewModelMetadataWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined is the pre-v0.6.19 name of NewMLModelMetadataWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined.
//
// Deprecated: use NewMLModelMetadataWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined.
//
//go:fix inline
func NewModelMetadataWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined(name objectivec.IObject, description objectivec.IObject, string_ objectivec.IObject, author objectivec.IObject, license objectivec.IObject, defined objectivec.IObject) MLModelMetadata {
	return NewMLModelMetadataWithNameShortDescriptionVersionStringAuthorLicenseCreatorDefined(name, description, string_, author, license, defined)
}

// NewModelStructureNeuralNetworkLayerWithNameTypeInputNamesOutputNamesPath is the pre-v0.6.19 name of NewMLModelStructureNeuralNetworkLayerWithNameTypeInputNamesOutputNamesPath.
//
// Deprecated: use NewMLModelStructureNeuralNetworkLayerWithNameTypeInputNamesOutputNamesPath.
//
//go:fix inline
func NewModelStructureNeuralNetworkLayerWithNameTypeInputNamesOutputNamesPath(name objectivec.IObject, type_ objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, path objectivec.IObject) MLModelStructureNeuralNetworkLayer {
	return NewMLModelStructureNeuralNetworkLayerWithNameTypeInputNamesOutputNamesPath(name, type_, names, names2, path)
}

// NewModelStructureNeuralNetworkWithLayers is the pre-v0.6.19 name of NewMLModelStructureNeuralNetworkWithLayers.
//
// Deprecated: use NewMLModelStructureNeuralNetworkWithLayers.
//
//go:fix inline
func NewModelStructureNeuralNetworkWithLayers(layers objectivec.IObject) MLModelStructureNeuralNetwork {
	return NewMLModelStructureNeuralNetworkWithLayers(layers)
}

// NewModelStructurePathWithCppPath is the pre-v0.6.19 name of NewMLModelStructurePathWithCppPath.
//
// Deprecated: use NewMLModelStructurePathWithCppPath.
//
//go:fix inline
func NewModelStructurePathWithCppPath(path Path) MLModelStructurePath {
	return NewMLModelStructurePathWithCppPath(path)
}

// NewModelStructurePathWithMLProgramOperationPathComponentsScopedModelNamesError is the pre-v0.6.19 name of NewMLModelStructurePathWithMLProgramOperationPathComponentsScopedModelNamesError.
//
// Deprecated: use NewMLModelStructurePathWithMLProgramOperationPathComponentsScopedModelNamesError.
//
//go:fix inline
func NewModelStructurePathWithMLProgramOperationPathComponentsScopedModelNamesError(components objectivec.IObject, names objectivec.IObject) (MLModelStructurePath, error) {
	return NewMLModelStructurePathWithMLProgramOperationPathComponentsScopedModelNamesError(components, names)
}

// NewModelStructurePathWithNeuralNetworkLayerNameScopedModelNames is the pre-v0.6.19 name of NewMLModelStructurePathWithNeuralNetworkLayerNameScopedModelNames.
//
// Deprecated: use NewMLModelStructurePathWithNeuralNetworkLayerNameScopedModelNames.
//
//go:fix inline
func NewModelStructurePathWithNeuralNetworkLayerNameScopedModelNames(name objectivec.IObject, names objectivec.IObject) MLModelStructurePath {
	return NewMLModelStructurePathWithNeuralNetworkLayerNameScopedModelNames(name, names)
}

// NewModelStructurePipelineWithSubModelNamesSubModels is the pre-v0.6.19 name of NewMLModelStructurePipelineWithSubModelNamesSubModels.
//
// Deprecated: use NewMLModelStructurePipelineWithSubModelNamesSubModels.
//
//go:fix inline
func NewModelStructurePipelineWithSubModelNamesSubModels(names objectivec.IObject, models objectivec.IObject) MLModelStructurePipeline {
	return NewMLModelStructurePipelineWithSubModelNamesSubModels(names, models)
}

// NewModelStructureProgramArgumentWithBindings is the pre-v0.6.19 name of NewMLModelStructureProgramArgumentWithBindings.
//
// Deprecated: use NewMLModelStructureProgramArgumentWithBindings.
//
//go:fix inline
func NewModelStructureProgramArgumentWithBindings(bindings objectivec.IObject) MLModelStructureProgramArgument {
	return NewMLModelStructureProgramArgumentWithBindings(bindings)
}

// NewModelStructureProgramArgumentWithMILArguments is the pre-v0.6.19 name of NewMLModelStructureProgramArgumentWithMILArguments.
//
// Deprecated: use NewMLModelStructureProgramArgumentWithMILArguments.
//
//go:fix inline
func NewModelStructureProgramArgumentWithMILArguments(mILArguments unsafe.Pointer) MLModelStructureProgramArgument {
	return NewMLModelStructureProgramArgumentWithMILArguments(mILArguments)
}

// NewModelStructureProgramBindingWithName is the pre-v0.6.19 name of NewMLModelStructureProgramBindingWithName.
//
// Deprecated: use NewMLModelStructureProgramBindingWithName.
//
//go:fix inline
func NewModelStructureProgramBindingWithName(name objectivec.IObject) MLModelStructureProgramBinding {
	return NewMLModelStructureProgramBindingWithName(name)
}

// NewModelStructureProgramBindingWithValue is the pre-v0.6.19 name of NewMLModelStructureProgramBindingWithValue.
//
// Deprecated: use NewMLModelStructureProgramBindingWithValue.
//
//go:fix inline
func NewModelStructureProgramBindingWithValue(value objectivec.IObject) MLModelStructureProgramBinding {
	return NewMLModelStructureProgramBindingWithValue(value)
}

// NewModelStructureProgramBlockWithInputsOutputNamesOperations is the pre-v0.6.19 name of NewMLModelStructureProgramBlockWithInputsOutputNamesOperations.
//
// Deprecated: use NewMLModelStructureProgramBlockWithInputsOutputNamesOperations.
//
//go:fix inline
func NewModelStructureProgramBlockWithInputsOutputNamesOperations(inputs objectivec.IObject, names objectivec.IObject, operations objectivec.IObject) MLModelStructureProgramBlock {
	return NewMLModelStructureProgramBlockWithInputsOutputNamesOperations(inputs, names, operations)
}

// NewModelStructureProgramFunctionWithInputsBlock is the pre-v0.6.19 name of NewMLModelStructureProgramFunctionWithInputsBlock.
//
// Deprecated: use NewMLModelStructureProgramFunctionWithInputsBlock.
//
//go:fix inline
func NewModelStructureProgramFunctionWithInputsBlock(inputs objectivec.IObject, block objectivec.IObject) MLModelStructureProgramFunction {
	return NewMLModelStructureProgramFunctionWithInputsBlock(inputs, block)
}

// NewModelStructureProgramNamedValueTypeWithMILNamedValueType is the pre-v0.6.19 name of NewMLModelStructureProgramNamedValueTypeWithMILNamedValueType.
//
// Deprecated: use NewMLModelStructureProgramNamedValueTypeWithMILNamedValueType.
//
//go:fix inline
func NewModelStructureProgramNamedValueTypeWithMILNamedValueType(type_ unsafe.Pointer) MLModelStructureProgramNamedValueType {
	return NewMLModelStructureProgramNamedValueTypeWithMILNamedValueType(type_)
}

// NewModelStructureProgramNamedValueTypeWithNameType is the pre-v0.6.19 name of NewMLModelStructureProgramNamedValueTypeWithNameType.
//
// Deprecated: use NewMLModelStructureProgramNamedValueTypeWithNameType.
//
//go:fix inline
func NewModelStructureProgramNamedValueTypeWithNameType(name objectivec.IObject, type_ objectivec.IObject) MLModelStructureProgramNamedValueType {
	return NewMLModelStructureProgramNamedValueTypeWithNameType(name, type_)
}

// NewModelStructureProgramOperationWithMILOperationPath is the pre-v0.6.19 name of NewMLModelStructureProgramOperationWithMILOperationPath.
//
// Deprecated: use NewMLModelStructureProgramOperationWithMILOperationPath.
//
//go:fix inline
func NewModelStructureProgramOperationWithMILOperationPath(mILOperation unsafe.Pointer, path unsafe.Pointer) MLModelStructureProgramOperation {
	return NewMLModelStructureProgramOperationWithMILOperationPath(mILOperation, path)
}

// NewModelStructureProgramOperationWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId is the pre-v0.6.19 name of NewMLModelStructureProgramOperationWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId.
//
// Deprecated: use NewMLModelStructureProgramOperationWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId.
//
//go:fix inline
func NewModelStructureProgramOperationWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId(name objectivec.IObject, inputs objectivec.IObject, outputs objectivec.IObject, blocks objectivec.IObject, path objectivec.IObject, location objectivec.IObject, id objectivec.IObject) MLModelStructureProgramOperation {
	return NewMLModelStructureProgramOperationWithOperatorNameInputsOutputsBlocksPathMilTextLocationMilId(name, inputs, outputs, blocks, path, location, id)
}

// NewModelStructureProgramWithFunctions is the pre-v0.6.19 name of NewMLModelStructureProgramWithFunctions.
//
// Deprecated: use NewMLModelStructureProgramWithFunctions.
//
//go:fix inline
func NewModelStructureProgramWithFunctions(functions objectivec.IObject) MLModelStructureProgram {
	return NewMLModelStructureProgramWithFunctions(functions)
}

// NewModelStructureWithNeuralNetwork is the pre-v0.6.19 name of NewMLModelStructureWithNeuralNetwork.
//
// Deprecated: use NewMLModelStructureWithNeuralNetwork.
//
//go:fix inline
func NewModelStructureWithNeuralNetwork(network objectivec.IObject) MLModelStructure {
	return NewMLModelStructureWithNeuralNetwork(network)
}

// NewModelStructureWithNeuralNetworkProgramPipeline is the pre-v0.6.19 name of NewMLModelStructureWithNeuralNetworkProgramPipeline.
//
// Deprecated: use NewMLModelStructureWithNeuralNetworkProgramPipeline.
//
//go:fix inline
func NewModelStructureWithNeuralNetworkProgramPipeline(network objectivec.IObject, program objectivec.IObject, pipeline objectivec.IObject) MLModelStructure {
	return NewMLModelStructureWithNeuralNetworkProgramPipeline(network, program, pipeline)
}

// NewModelStructureWithPipeline is the pre-v0.6.19 name of NewMLModelStructureWithPipeline.
//
// Deprecated: use NewMLModelStructureWithPipeline.
//
//go:fix inline
func NewModelStructureWithPipeline(pipeline objectivec.IObject) MLModelStructure {
	return NewMLModelStructureWithPipeline(pipeline)
}

// NewModelStructureWithProgram is the pre-v0.6.19 name of NewMLModelStructureWithProgram.
//
// Deprecated: use NewMLModelStructureWithProgram.
//
//go:fix inline
func NewModelStructureWithProgram(program objectivec.IObject) MLModelStructure {
	return NewMLModelStructureWithProgram(program)
}

// NewModelSwiftEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLModelSwiftEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLModelSwiftEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewModelSwiftEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLModelSwiftEngine {
	return NewMLModelSwiftEngineWithDescriptionConfiguration(description, configuration)
}

// NewModelSwiftEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLModelSwiftEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLModelSwiftEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewModelSwiftEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLModelSwiftEngine {
	return NewMLModelSwiftEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewModelWithConfiguration is the pre-v0.6.19 name of NewMLModelWithConfiguration.
//
// Deprecated: use NewMLModelWithConfiguration.
//
//go:fix inline
func NewModelWithConfiguration(configuration objectivec.IObject) MLModel {
	return NewMLModelWithConfiguration(configuration)
}

// NewModelWithDescription is the pre-v0.6.19 name of NewMLModelWithDescription.
//
// Deprecated: use NewMLModelWithDescription.
//
//go:fix inline
func NewModelWithDescription(description objectivec.IObject) MLModel {
	return NewMLModelWithDescription(description)
}

// NewModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLModelWithDescriptionConfiguration.
//
//go:fix inline
func NewModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLModel {
	return NewMLModelWithDescriptionConfiguration(description, configuration)
}

// NewModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLModel {
	return NewMLModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewMultiArrayAsNSArrayWrapperWrappingMultiArray is the pre-v0.6.19 name of NewMLMultiArrayAsNSArrayWrapperWrappingMultiArray.
//
// Deprecated: use NewMLMultiArrayAsNSArrayWrapperWrappingMultiArray.
//
//go:fix inline
func NewMultiArrayAsNSArrayWrapperWrappingMultiArray(array objectivec.IObject) MLMultiArrayAsNSArrayWrapper {
	return NewMLMultiArrayAsNSArrayWrapperWrappingMultiArray(array)
}

// NewMultiArrayBufferLayoutWithShapeStrides is the pre-v0.6.19 name of NewMLMultiArrayBufferLayoutWithShapeStrides.
//
// Deprecated: use NewMLMultiArrayBufferLayoutWithShapeStrides.
//
//go:fix inline
func NewMultiArrayBufferLayoutWithShapeStrides(shape objectivec.IObject, strides objectivec.IObject) MLMultiArrayBufferLayout {
	return NewMLMultiArrayBufferLayoutWithShapeStrides(shape, strides)
}

// NewMultiArrayConstraintWithShapeDataTypeShapeConstraint is the pre-v0.6.19 name of NewMLMultiArrayConstraintWithShapeDataTypeShapeConstraint.
//
// Deprecated: use NewMLMultiArrayConstraintWithShapeDataTypeShapeConstraint.
//
//go:fix inline
func NewMultiArrayConstraintWithShapeDataTypeShapeConstraint(shape objectivec.IObject, type_ int64, constraint objectivec.IObject) MLMultiArrayConstraint {
	return NewMLMultiArrayConstraintWithShapeDataTypeShapeConstraint(shape, type_, constraint)
}

// NewMultiArrayConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue is the pre-v0.6.19 name of NewMLMultiArrayConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue.
//
// Deprecated: use NewMLMultiArrayConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue.
//
//go:fix inline
func NewMultiArrayConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue(shape objectivec.IObject, type_ int64, constraint objectivec.IObject, value objectivec.IObject) MLMultiArrayConstraint {
	return NewMLMultiArrayConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue(shape, type_, constraint, value)
}

// NewMultiArrayShapeConstraintUnspecified is the pre-v0.6.19 name of NewMLMultiArrayShapeConstraintUnspecified.
//
// Deprecated: use NewMLMultiArrayShapeConstraintUnspecified.
//
//go:fix inline
func NewMultiArrayShapeConstraintUnspecified() MLMultiArrayShapeConstraint {
	return NewMLMultiArrayShapeConstraintUnspecified()
}

// NewMultiArrayShapeConstraintWithEnumeratedShapes is the pre-v0.6.19 name of NewMLMultiArrayShapeConstraintWithEnumeratedShapes.
//
// Deprecated: use NewMLMultiArrayShapeConstraintWithEnumeratedShapes.
//
//go:fix inline
func NewMultiArrayShapeConstraintWithEnumeratedShapes(shapes objectivec.IObject) MLMultiArrayShapeConstraint {
	return NewMLMultiArrayShapeConstraintWithEnumeratedShapes(shapes)
}

// NewMultiArrayShapeConstraintWithSizeRangeForDimension is the pre-v0.6.19 name of NewMLMultiArrayShapeConstraintWithSizeRangeForDimension.
//
// Deprecated: use NewMLMultiArrayShapeConstraintWithSizeRangeForDimension.
//
//go:fix inline
func NewMultiArrayShapeConstraintWithSizeRangeForDimension(dimension objectivec.IObject) MLMultiArrayShapeConstraint {
	return NewMLMultiArrayShapeConstraintWithSizeRangeForDimension(dimension)
}

// NewMultiArrayViewExpandingDimensionsOfMultiArrayAxis is the pre-v0.6.19 name of NewMLMultiArrayViewExpandingDimensionsOfMultiArrayAxis.
//
// Deprecated: use NewMLMultiArrayViewExpandingDimensionsOfMultiArrayAxis.
//
//go:fix inline
func NewMultiArrayViewExpandingDimensionsOfMultiArrayAxis(array objectivec.IObject, axis int64) MLMultiArrayView {
	return NewMLMultiArrayViewExpandingDimensionsOfMultiArrayAxis(array, axis)
}

// NewMultiArrayViewSlicingMultiArrayOriginShapeSqueezeError is the pre-v0.6.19 name of NewMLMultiArrayViewSlicingMultiArrayOriginShapeSqueezeError.
//
// Deprecated: use NewMLMultiArrayViewSlicingMultiArrayOriginShapeSqueezeError.
//
//go:fix inline
func NewMultiArrayViewSlicingMultiArrayOriginShapeSqueezeError(array objectivec.IObject, origin objectivec.IObject, shape objectivec.IObject, squeeze bool) (MLMultiArrayView, error) {
	return NewMLMultiArrayViewSlicingMultiArrayOriginShapeSqueezeError(array, origin, shape, squeeze)
}

// NewMultiArrayViewSqueezingMultiArrayDimensionsError is the pre-v0.6.19 name of NewMLMultiArrayViewSqueezingMultiArrayDimensionsError.
//
// Deprecated: use NewMLMultiArrayViewSqueezingMultiArrayDimensionsError.
//
//go:fix inline
func NewMultiArrayViewSqueezingMultiArrayDimensionsError(array objectivec.IObject, dimensions objectivec.IObject) (MLMultiArrayView, error) {
	return NewMLMultiArrayViewSqueezingMultiArrayDimensionsError(array, dimensions)
}

// NewMultiArrayViewWithArrayDataType is the pre-v0.6.19 name of NewMLMultiArrayViewWithArrayDataType.
//
// Deprecated: use NewMLMultiArrayViewWithArrayDataType.
//
//go:fix inline
func NewMultiArrayViewWithArrayDataType(array objectivec.IObject, type_ int64) MLMultiArrayView {
	return NewMLMultiArrayViewWithArrayDataType(array, type_)
}

// NewMultiArrayViewWithMultiArrayBuffer is the pre-v0.6.19 name of NewMLMultiArrayViewWithMultiArrayBuffer.
//
// Deprecated: use NewMLMultiArrayViewWithMultiArrayBuffer.
//
//go:fix inline
func NewMultiArrayViewWithMultiArrayBuffer(buffer unsafe.Pointer) MLMultiArrayView {
	return NewMLMultiArrayViewWithMultiArrayBuffer(buffer)
}

// NewMultiArrayViewWithPixelBufferShapeStrides is the pre-v0.6.19 name of NewMLMultiArrayViewWithPixelBufferShapeStrides.
//
// Deprecated: use NewMLMultiArrayViewWithPixelBufferShapeStrides.
//
//go:fix inline
func NewMultiArrayViewWithPixelBufferShapeStrides(buffer corevideo.CVImageBufferRef, shape objectivec.IObject, strides objectivec.IObject) MLMultiArrayView {
	return NewMLMultiArrayViewWithPixelBufferShapeStrides(buffer, shape, strides)
}

// NewMultiArrayViewWithScalarsShapeDataType is the pre-v0.6.19 name of NewMLMultiArrayViewWithScalarsShapeDataType.
//
// Deprecated: use NewMLMultiArrayViewWithScalarsShapeDataType.
//
//go:fix inline
func NewMultiArrayViewWithScalarsShapeDataType(scalars objectivec.IObject, shape objectivec.IObject, type_ int64) MLMultiArrayView {
	return NewMLMultiArrayViewWithScalarsShapeDataType(scalars, shape, type_)
}

// NewMultiArrayViewWithShapeDataTypeStorageOrderBufferAlignment is the pre-v0.6.19 name of NewMLMultiArrayViewWithShapeDataTypeStorageOrderBufferAlignment.
//
// Deprecated: use NewMLMultiArrayViewWithShapeDataTypeStorageOrderBufferAlignment.
//
//go:fix inline
func NewMultiArrayViewWithShapeDataTypeStorageOrderBufferAlignment(shape objectivec.IObject, type_ int64, order int64, alignment uint64) MLMultiArrayView {
	return NewMLMultiArrayViewWithShapeDataTypeStorageOrderBufferAlignment(shape, type_, order, alignment)
}

// NewMultiArrayViewWithShapeDataTypeStorageOrderError is the pre-v0.6.19 name of NewMLMultiArrayViewWithShapeDataTypeStorageOrderError.
//
// Deprecated: use NewMLMultiArrayViewWithShapeDataTypeStorageOrderError.
//
//go:fix inline
func NewMultiArrayViewWithShapeDataTypeStorageOrderError(shape objectivec.IObject, type_ int64, order int64) (MLMultiArrayView, error) {
	return NewMLMultiArrayViewWithShapeDataTypeStorageOrderError(shape, type_, order)
}

// NewMultiArrayWithArrayDataType is the pre-v0.6.19 name of NewMLMultiArrayWithArrayDataType.
//
// Deprecated: use NewMLMultiArrayWithArrayDataType.
//
//go:fix inline
func NewMultiArrayWithArrayDataType(array objectivec.IObject, type_ int64) MLMultiArray {
	return NewMLMultiArrayWithArrayDataType(array, type_)
}

// NewMultiArrayWithMultiArrayBuffer is the pre-v0.6.19 name of NewMLMultiArrayWithMultiArrayBuffer.
//
// Deprecated: use NewMLMultiArrayWithMultiArrayBuffer.
//
//go:fix inline
func NewMultiArrayWithMultiArrayBuffer(buffer unsafe.Pointer) MLMultiArray {
	return NewMLMultiArrayWithMultiArrayBuffer(buffer)
}

// NewMultiArrayWithPixelBufferShapeStrides is the pre-v0.6.19 name of NewMLMultiArrayWithPixelBufferShapeStrides.
//
// Deprecated: use NewMLMultiArrayWithPixelBufferShapeStrides.
//
//go:fix inline
func NewMultiArrayWithPixelBufferShapeStrides(buffer corevideo.CVImageBufferRef, shape objectivec.IObject, strides objectivec.IObject) MLMultiArray {
	return NewMLMultiArrayWithPixelBufferShapeStrides(buffer, shape, strides)
}

// NewMultiArrayWithScalarsShapeDataType is the pre-v0.6.19 name of NewMLMultiArrayWithScalarsShapeDataType.
//
// Deprecated: use NewMLMultiArrayWithScalarsShapeDataType.
//
//go:fix inline
func NewMultiArrayWithScalarsShapeDataType(scalars objectivec.IObject, shape objectivec.IObject, type_ int64) MLMultiArray {
	return NewMLMultiArrayWithScalarsShapeDataType(scalars, shape, type_)
}

// NewMultiArrayWithShapeDataTypeStorageOrderBufferAlignment is the pre-v0.6.19 name of NewMLMultiArrayWithShapeDataTypeStorageOrderBufferAlignment.
//
// Deprecated: use NewMLMultiArrayWithShapeDataTypeStorageOrderBufferAlignment.
//
//go:fix inline
func NewMultiArrayWithShapeDataTypeStorageOrderBufferAlignment(shape objectivec.IObject, type_ int64, order int64, alignment uint64) MLMultiArray {
	return NewMLMultiArrayWithShapeDataTypeStorageOrderBufferAlignment(shape, type_, order, alignment)
}

// NewMultiArrayWithShapeDataTypeStorageOrderError is the pre-v0.6.19 name of NewMLMultiArrayWithShapeDataTypeStorageOrderError.
//
// Deprecated: use NewMLMultiArrayWithShapeDataTypeStorageOrderError.
//
//go:fix inline
func NewMultiArrayWithShapeDataTypeStorageOrderError(shape objectivec.IObject, type_ int64, order int64) (MLMultiArray, error) {
	return NewMLMultiArrayWithShapeDataTypeStorageOrderError(shape, type_, order)
}

// NewMultiFunctionProgramContainerWithContainerProgramError is the pre-v0.6.19 name of NewMLMultiFunctionProgramContainerWithContainerProgramError.
//
// Deprecated: use NewMLMultiFunctionProgramContainerWithContainerProgramError.
//
//go:fix inline
func NewMultiFunctionProgramContainerWithContainerProgramError(container objectivec.IObject, program unsafe.Pointer) (MLMultiFunctionProgramContainer, error) {
	return NewMLMultiFunctionProgramContainerWithContainerProgramError(container, program)
}

// NewMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo is the pre-v0.6.19 name of NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
// Deprecated: use NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
//go:fix inline
func NewMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLMultiFunctionProgramContainer {
	return NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions, description, names, name, labels, encrypted, info)
}

// NewMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo is the pre-v0.6.19 name of NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
// Deprecated: use NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
//go:fix inline
func NewMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLMultiFunctionProgramContainer {
	return NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions, description, names, name, labels, encrypted, info, info2)
}

// NewMultiFunctionProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters is the pre-v0.6.19 name of NewMLMultiFunctionProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
// Deprecated: use NewMLMultiFunctionProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
//go:fix inline
func NewMultiFunctionProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLMultiFunctionProgramContainer {
	return NewMLMultiFunctionProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path, names, names2, parameters)
}

// NewMultiFunctionProgramEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLMultiFunctionProgramEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLMultiFunctionProgramEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewMultiFunctionProgramEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLMultiFunctionProgramEngine {
	return NewMLMultiFunctionProgramEngineWithDescriptionConfiguration(description, configuration)
}

// NewMultiFunctionProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLMultiFunctionProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLMultiFunctionProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewMultiFunctionProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLMultiFunctionProgramEngine {
	return NewMLMultiFunctionProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewMultiFunctionProgramEngineWithProgramContainerConfigurationError is the pre-v0.6.19 name of NewMLMultiFunctionProgramEngineWithProgramContainerConfigurationError.
//
// Deprecated: use NewMLMultiFunctionProgramEngineWithProgramContainerConfigurationError.
//
//go:fix inline
func NewMultiFunctionProgramEngineWithProgramContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLMultiFunctionProgramEngine, error) {
	return NewMLMultiFunctionProgramEngineWithProgramContainerConfigurationError(container, configuration)
}

// NewMultiplyBroadcastableBrickWithParameters is the pre-v0.6.19 name of NewMLMultiplyBroadcastableBrickWithParameters.
//
// Deprecated: use NewMLMultiplyBroadcastableBrickWithParameters.
//
//go:fix inline
func NewMultiplyBroadcastableBrickWithParameters(parameters objectivec.IObject) MLMultiplyBroadcastableBrick {
	return NewMLMultiplyBroadcastableBrickWithParameters(parameters)
}

// NewNearestNeighborsLinearIndexWithCoder is the pre-v0.6.19 name of NewMLNearestNeighborsLinearIndexWithCoder.
//
// Deprecated: use NewMLNearestNeighborsLinearIndexWithCoder.
//
//go:fix inline
func NewNearestNeighborsLinearIndexWithCoder(coder objectivec.IObject) MLNearestNeighborsLinearIndex {
	return NewMLNearestNeighborsLinearIndexWithCoder(coder)
}

// NewNearestNeighborsLinearIndexWithDatasetNumberOfDimensions is the pre-v0.6.19 name of NewMLNearestNeighborsLinearIndexWithDatasetNumberOfDimensions.
//
// Deprecated: use NewMLNearestNeighborsLinearIndexWithDatasetNumberOfDimensions.
//
//go:fix inline
func NewNearestNeighborsLinearIndexWithDatasetNumberOfDimensions(dataset unsafe.Pointer, dimensions uint64) MLNearestNeighborsLinearIndex {
	return NewMLNearestNeighborsLinearIndexWithDatasetNumberOfDimensions(dataset, dimensions)
}

// NewNearestNeighborsSingleKdTreeIndexWithCoder is the pre-v0.6.19 name of NewMLNearestNeighborsSingleKdTreeIndexWithCoder.
//
// Deprecated: use NewMLNearestNeighborsSingleKdTreeIndexWithCoder.
//
//go:fix inline
func NewNearestNeighborsSingleKdTreeIndexWithCoder(coder objectivec.IObject) MLNearestNeighborsSingleKdTreeIndex {
	return NewMLNearestNeighborsSingleKdTreeIndexWithCoder(coder)
}

// NewNearestNeighborsSingleKdTreeIndexWithDatasetNumberOfDimensionsLeafSizeError is the pre-v0.6.19 name of NewMLNearestNeighborsSingleKdTreeIndexWithDatasetNumberOfDimensionsLeafSizeError.
//
// Deprecated: use NewMLNearestNeighborsSingleKdTreeIndexWithDatasetNumberOfDimensionsLeafSizeError.
//
//go:fix inline
func NewNearestNeighborsSingleKdTreeIndexWithDatasetNumberOfDimensionsLeafSizeError(dataset unsafe.Pointer, dimensions uint64, size uint64) (MLNearestNeighborsSingleKdTreeIndex, error) {
	return NewMLNearestNeighborsSingleKdTreeIndexWithDatasetNumberOfDimensionsLeafSizeError(dataset, dimensions, size)
}

// NewNeuralEngineComputeDeviceRegistryWithNeuralEngineDevice is the pre-v0.6.19 name of NewMLNeuralEngineComputeDeviceRegistryWithNeuralEngineDevice.
//
// Deprecated: use NewMLNeuralEngineComputeDeviceRegistryWithNeuralEngineDevice.
//
//go:fix inline
func NewNeuralEngineComputeDeviceRegistryWithNeuralEngineDevice(device objectivec.IObject) MLNeuralEngineComputeDeviceRegistry {
	return NewMLNeuralEngineComputeDeviceRegistryWithNeuralEngineDevice(device)
}

// NewNeuralEngineComputeDeviceWithTotalCoreCount is the pre-v0.6.19 name of NewMLNeuralEngineComputeDeviceWithTotalCoreCount.
//
// Deprecated: use NewMLNeuralEngineComputeDeviceWithTotalCoreCount.
//
//go:fix inline
func NewNeuralEngineComputeDeviceWithTotalCoreCount(count int64) MLNeuralEngineComputeDevice {
	return NewMLNeuralEngineComputeDeviceWithTotalCoreCount(count)
}

// NewNeuralNetworkCompilerDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkCompilerDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkCompilerDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewNeuralNetworkCompilerDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLNeuralNetworkCompiler, error) {
	return NewMLNeuralNetworkCompilerDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewNeuralNetworkCompilerInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLNeuralNetworkCompilerInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLNeuralNetworkCompilerInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewNeuralNetworkCompilerInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLNeuralNetworkCompiler, error) {
	return NewMLNeuralNetworkCompilerInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewNeuralNetworkCompilerWithConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkCompilerWithConfiguration.
//
// Deprecated: use NewMLNeuralNetworkCompilerWithConfiguration.
//
//go:fix inline
func NewNeuralNetworkCompilerWithConfiguration(configuration objectivec.IObject) MLNeuralNetworkCompiler {
	return NewMLNeuralNetworkCompilerWithConfiguration(configuration)
}

// NewNeuralNetworkCompilerWithDescription is the pre-v0.6.19 name of NewMLNeuralNetworkCompilerWithDescription.
//
// Deprecated: use NewMLNeuralNetworkCompilerWithDescription.
//
//go:fix inline
func NewNeuralNetworkCompilerWithDescription(description objectivec.IObject) MLNeuralNetworkCompiler {
	return NewMLNeuralNetworkCompilerWithDescription(description)
}

// NewNeuralNetworkCompilerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkCompilerWithDescriptionConfiguration.
//
// Deprecated: use NewMLNeuralNetworkCompilerWithDescriptionConfiguration.
//
//go:fix inline
func NewNeuralNetworkCompilerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkCompiler {
	return NewMLNeuralNetworkCompilerWithDescriptionConfiguration(description, configuration)
}

// NewNeuralNetworkCompilerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkCompilerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNeuralNetworkCompilerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNeuralNetworkCompilerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkCompiler {
	return NewMLNeuralNetworkCompilerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo is the pre-v0.6.19 name of NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
// Deprecated: use NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
//go:fix inline
func NewNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLNeuralNetworkContainer {
	return NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions, description, names, name, labels, encrypted, info)
}

// NewNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo is the pre-v0.6.19 name of NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
// Deprecated: use NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
//go:fix inline
func NewNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLNeuralNetworkContainer {
	return NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions, description, names, name, labels, encrypted, info, info2)
}

// NewNeuralNetworkContainerWithFilePathInputLayerNamesOutputLayerNamesParameters is the pre-v0.6.19 name of NewMLNeuralNetworkContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
// Deprecated: use NewMLNeuralNetworkContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
//go:fix inline
func NewNeuralNetworkContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLNeuralNetworkContainer {
	return NewMLNeuralNetworkContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path, names, names2, parameters)
}

// NewNeuralNetworkEngineWithContainerConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkEngineWithContainerConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkEngineWithContainerConfigurationError.
//
//go:fix inline
func NewNeuralNetworkEngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkEngine, error) {
	return NewMLNeuralNetworkEngineWithContainerConfigurationError(container, configuration)
}

// NewNeuralNetworkEngineWithContainerError is the pre-v0.6.19 name of NewMLNeuralNetworkEngineWithContainerError.
//
// Deprecated: use NewMLNeuralNetworkEngineWithContainerError.
//
//go:fix inline
func NewNeuralNetworkEngineWithContainerError(container objectivec.IObject) (MLNeuralNetworkEngine, error) {
	return NewMLNeuralNetworkEngineWithContainerError(container)
}

// NewNeuralNetworkEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLNeuralNetworkEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewNeuralNetworkEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkEngine {
	return NewMLNeuralNetworkEngineWithDescriptionConfiguration(description, configuration)
}

// NewNeuralNetworkEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNeuralNetworkEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNeuralNetworkEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkEngine {
	return NewMLNeuralNetworkEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewNeuralNetworkFunctionInfoWithCompiledModelArchiveCompilerVersionInfoError is the pre-v0.6.19 name of NewMLNeuralNetworkFunctionInfoWithCompiledModelArchiveCompilerVersionInfoError.
//
// Deprecated: use NewMLNeuralNetworkFunctionInfoWithCompiledModelArchiveCompilerVersionInfoError.
//
//go:fix inline
func NewNeuralNetworkFunctionInfoWithCompiledModelArchiveCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject) (MLNeuralNetworkFunctionInfo, error) {
	return NewMLNeuralNetworkFunctionInfoWithCompiledModelArchiveCompilerVersionInfoError(archive, info)
}

// NewNeuralNetworkMLComputeGraphWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError is the pre-v0.6.19 name of NewMLNeuralNetworkMLComputeGraphWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError.
//
// Deprecated: use NewMLNeuralNetworkMLComputeGraphWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError.
//
//go:fix inline
func NewNeuralNetworkMLComputeGraphWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError(archive unsafe.Pointer, description objectivec.IObject, size uint64, classes uint64, units int64) (MLNeuralNetworkMLComputeGraph, error) {
	return NewMLNeuralNetworkMLComputeGraphWithCompiledArchiveModelDescriptionBatchSizeNumberOfClassesComputeUnitsError(archive, description, size, classes, units)
}

// NewNeuralNetworkMLComputeUpdateEngineWithCompiledArchiveNnContainerConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkMLComputeUpdateEngineWithCompiledArchiveNnContainerConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkMLComputeUpdateEngineWithCompiledArchiveNnContainerConfigurationError.
//
//go:fix inline
func NewNeuralNetworkMLComputeUpdateEngineWithCompiledArchiveNnContainerConfigurationError(archive unsafe.Pointer, container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkMLComputeUpdateEngine, error) {
	return NewMLNeuralNetworkMLComputeUpdateEngineWithCompiledArchiveNnContainerConfigurationError(archive, container, configuration)
}

// NewNeuralNetworkMLComputeUpdateEngineWithContainerConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkMLComputeUpdateEngineWithContainerConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkMLComputeUpdateEngineWithContainerConfigurationError.
//
//go:fix inline
func NewNeuralNetworkMLComputeUpdateEngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkMLComputeUpdateEngine, error) {
	return NewMLNeuralNetworkMLComputeUpdateEngineWithContainerConfigurationError(container, configuration)
}

// NewNeuralNetworkMLComputeUpdateEngineWithContainerError is the pre-v0.6.19 name of NewMLNeuralNetworkMLComputeUpdateEngineWithContainerError.
//
// Deprecated: use NewMLNeuralNetworkMLComputeUpdateEngineWithContainerError.
//
//go:fix inline
func NewNeuralNetworkMLComputeUpdateEngineWithContainerError(container objectivec.IObject) (MLNeuralNetworkMLComputeUpdateEngine, error) {
	return NewMLNeuralNetworkMLComputeUpdateEngineWithContainerError(container)
}

// NewNeuralNetworkMLComputeUpdateEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkMLComputeUpdateEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLNeuralNetworkMLComputeUpdateEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewNeuralNetworkMLComputeUpdateEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkMLComputeUpdateEngine {
	return NewMLNeuralNetworkMLComputeUpdateEngineWithDescriptionConfiguration(description, configuration)
}

// NewNeuralNetworkMLComputeUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkMLComputeUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNeuralNetworkMLComputeUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNeuralNetworkMLComputeUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkMLComputeUpdateEngine {
	return NewMLNeuralNetworkMLComputeUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewNeuralNetworkUpdateEngineWithCoder is the pre-v0.6.19 name of NewMLNeuralNetworkUpdateEngineWithCoder.
//
// Deprecated: use NewMLNeuralNetworkUpdateEngineWithCoder.
//
//go:fix inline
func NewNeuralNetworkUpdateEngineWithCoder(coder objectivec.IObject) MLNeuralNetworkUpdateEngine {
	return NewMLNeuralNetworkUpdateEngineWithCoder(coder)
}

// NewNeuralNetworkUpdateEngineWithCompiledArchiveNnContainerConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkUpdateEngineWithCompiledArchiveNnContainerConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkUpdateEngineWithCompiledArchiveNnContainerConfigurationError.
//
//go:fix inline
func NewNeuralNetworkUpdateEngineWithCompiledArchiveNnContainerConfigurationError(archive unsafe.Pointer, container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkUpdateEngine, error) {
	return NewMLNeuralNetworkUpdateEngineWithCompiledArchiveNnContainerConfigurationError(archive, container, configuration)
}

// NewNeuralNetworkUpdateEngineWithContainerConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkUpdateEngineWithContainerConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkUpdateEngineWithContainerConfigurationError.
//
//go:fix inline
func NewNeuralNetworkUpdateEngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkUpdateEngine, error) {
	return NewMLNeuralNetworkUpdateEngineWithContainerConfigurationError(container, configuration)
}

// NewNeuralNetworkUpdateEngineWithContainerError is the pre-v0.6.19 name of NewMLNeuralNetworkUpdateEngineWithContainerError.
//
// Deprecated: use NewMLNeuralNetworkUpdateEngineWithContainerError.
//
//go:fix inline
func NewNeuralNetworkUpdateEngineWithContainerError(container objectivec.IObject) (MLNeuralNetworkUpdateEngine, error) {
	return NewMLNeuralNetworkUpdateEngineWithContainerError(container)
}

// NewNeuralNetworkUpdateEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkUpdateEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLNeuralNetworkUpdateEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewNeuralNetworkUpdateEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkUpdateEngine {
	return NewMLNeuralNetworkUpdateEngineWithDescriptionConfiguration(description, configuration)
}

// NewNeuralNetworkUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNeuralNetworkUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNeuralNetworkUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkUpdateEngine {
	return NewMLNeuralNetworkUpdateEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo is the pre-v0.6.19 name of NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
// Deprecated: use NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
//go:fix inline
func NewNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLNeuralNetworkV1Container {
	return NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions, description, names, name, labels, encrypted, info)
}

// NewNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo is the pre-v0.6.19 name of NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
// Deprecated: use NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
//go:fix inline
func NewNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLNeuralNetworkV1Container {
	return NewMLNeuralNetworkV1ContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions, description, names, name, labels, encrypted, info, info2)
}

// NewNeuralNetworkV1ContainerWithFilePathInputLayerNamesOutputLayerNamesParameters is the pre-v0.6.19 name of NewMLNeuralNetworkV1ContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
// Deprecated: use NewMLNeuralNetworkV1ContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
//go:fix inline
func NewNeuralNetworkV1ContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLNeuralNetworkV1Container {
	return NewMLNeuralNetworkV1ContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path, names, names2, parameters)
}

// NewNeuralNetworkV1EngineWithContainerConfigurationError is the pre-v0.6.19 name of NewMLNeuralNetworkV1EngineWithContainerConfigurationError.
//
// Deprecated: use NewMLNeuralNetworkV1EngineWithContainerConfigurationError.
//
//go:fix inline
func NewNeuralNetworkV1EngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkV1Engine, error) {
	return NewMLNeuralNetworkV1EngineWithContainerConfigurationError(container, configuration)
}

// NewNeuralNetworkV1EngineWithContainerError is the pre-v0.6.19 name of NewMLNeuralNetworkV1EngineWithContainerError.
//
// Deprecated: use NewMLNeuralNetworkV1EngineWithContainerError.
//
//go:fix inline
func NewNeuralNetworkV1EngineWithContainerError(container objectivec.IObject) (MLNeuralNetworkV1Engine, error) {
	return NewMLNeuralNetworkV1EngineWithContainerError(container)
}

// NewNeuralNetworkV1EngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkV1EngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLNeuralNetworkV1EngineWithDescriptionConfiguration.
//
//go:fix inline
func NewNeuralNetworkV1EngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkV1Engine {
	return NewMLNeuralNetworkV1EngineWithDescriptionConfiguration(description, configuration)
}

// NewNeuralNetworkV1EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNeuralNetworkV1EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNeuralNetworkV1EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNeuralNetworkV1EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkV1Engine {
	return NewMLNeuralNetworkV1EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewNeuralNetworksCompileTimeParamsWithCoder is the pre-v0.6.19 name of NewMLNeuralNetworksCompileTimeParamsWithCoder.
//
// Deprecated: use NewMLNeuralNetworksCompileTimeParamsWithCoder.
//
//go:fix inline
func NewNeuralNetworksCompileTimeParamsWithCoder(coder objectivec.IObject) MLNeuralNetworksCompileTimeParams {
	return NewMLNeuralNetworksCompileTimeParamsWithCoder(coder)
}

// NewNeuralNetworksCompileTimeParamsWithLossTypeOptimizerTypeOptimizerParametersLossParametersTrainableLayerNamesUpdateParameters is the pre-v0.6.19 name of NewMLNeuralNetworksCompileTimeParamsWithLossTypeOptimizerTypeOptimizerParametersLossParametersTrainableLayerNamesUpdateParameters.
//
// Deprecated: use NewMLNeuralNetworksCompileTimeParamsWithLossTypeOptimizerTypeOptimizerParametersLossParametersTrainableLayerNamesUpdateParameters.
//
//go:fix inline
func NewNeuralNetworksCompileTimeParamsWithLossTypeOptimizerTypeOptimizerParametersLossParametersTrainableLayerNamesUpdateParameters(type_ int64, type_2 int64, parameters objectivec.IObject, parameters2 objectivec.IObject, names objectivec.IObject, parameters3 objectivec.IObject) MLNeuralNetworksCompileTimeParams {
	return NewMLNeuralNetworksCompileTimeParamsWithLossTypeOptimizerTypeOptimizerParametersLossParametersTrainableLayerNamesUpdateParameters(type_, type_2, parameters, parameters2, names, parameters3)
}

// NewNonMaximumSuppressionWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNonMaximumSuppressionWithDescriptionConfiguration.
//
// Deprecated: use NewMLNonMaximumSuppressionWithDescriptionConfiguration.
//
//go:fix inline
func NewNonMaximumSuppressionWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNonMaximumSuppression {
	return NewMLNonMaximumSuppressionWithDescriptionConfiguration(description, configuration)
}

// NewNonMaximumSuppressionWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNonMaximumSuppressionWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNonMaximumSuppressionWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNonMaximumSuppressionWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNonMaximumSuppression {
	return NewMLNonMaximumSuppressionWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewNonMaximumSuppressionWithParametersModelDescriptionConfigurationError is the pre-v0.6.19 name of NewMLNonMaximumSuppressionWithParametersModelDescriptionConfigurationError.
//
// Deprecated: use NewMLNonMaximumSuppressionWithParametersModelDescriptionConfigurationError.
//
//go:fix inline
func NewNonMaximumSuppressionWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLNonMaximumSuppression, error) {
	return NewMLNonMaximumSuppressionWithParametersModelDescriptionConfigurationError(parameters, description, configuration)
}

// NewNormalizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNormalizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNormalizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNormalizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with int, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	return NewMLNormalizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(int32(with), name, description, description2, names, names2, configuration)
}

// NewNormalizerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLNormalizerWithDescriptionConfiguration.
//
// Deprecated: use NewMLNormalizerWithDescriptionConfiguration.
//
//go:fix inline
func NewNormalizerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	return NewMLNormalizerWithDescriptionConfiguration(description, configuration)
}

// NewNormalizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLNormalizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLNormalizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewNormalizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	return NewMLNormalizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewOneHotEncoderWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLOneHotEncoderWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLOneHotEncoderWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewOneHotEncoderWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, name objectivec.IObject, sparse bool, unknown bool, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	return NewMLOneHotEncoderWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with, name, sparse, unknown, description, description2, names, names2, configuration)
}

// NewOneHotEncoderWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLOneHotEncoderWithDescriptionConfiguration.
//
// Deprecated: use NewMLOneHotEncoderWithDescriptionConfiguration.
//
//go:fix inline
func NewOneHotEncoderWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	return NewMLOneHotEncoderWithDescriptionConfiguration(description, configuration)
}

// NewOneHotEncoderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLOneHotEncoderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLOneHotEncoderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewOneHotEncoderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	return NewMLOneHotEncoderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewOptimizationHintsWithCoder is the pre-v0.6.19 name of NewMLOptimizationHintsWithCoder.
//
// Deprecated: use NewMLOptimizationHintsWithCoder.
//
//go:fix inline
func NewOptimizationHintsWithCoder(coder objectivec.IObject) MLOptimizationHints {
	return NewMLOptimizationHintsWithCoder(coder)
}

// NewOutputBackingsVerifierWithOutputDescriptions is the pre-v0.6.19 name of NewMLOutputBackingsVerifierWithOutputDescriptions.
//
// Deprecated: use NewMLOutputBackingsVerifierWithOutputDescriptions.
//
//go:fix inline
func NewOutputBackingsVerifierWithOutputDescriptions(descriptions objectivec.IObject) MLOutputBackingsVerifier {
	return NewMLOutputBackingsVerifierWithOutputDescriptions(descriptions)
}

// NewParameterContainerWithCoder is the pre-v0.6.19 name of NewMLParameterContainerWithCoder.
//
// Deprecated: use NewMLParameterContainerWithCoder.
//
//go:fix inline
func NewParameterContainerWithCoder(coder objectivec.IObject) MLParameterContainer {
	return NewMLParameterContainerWithCoder(coder)
}

// NewParameterKeyWithKeyName is the pre-v0.6.19 name of NewMLParameterKeyWithKeyName.
//
// Deprecated: use NewMLParameterKeyWithKeyName.
//
//go:fix inline
func NewParameterKeyWithKeyName(name objectivec.IObject) MLParameterKey {
	return NewMLParameterKeyWithKeyName(name)
}

// NewParameterKeyWithKeyNameScope is the pre-v0.6.19 name of NewMLParameterKeyWithKeyNameScope.
//
// Deprecated: use NewMLParameterKeyWithKeyNameScope.
//
//go:fix inline
func NewParameterKeyWithKeyNameScope(name objectivec.IObject, scope objectivec.IObject) MLParameterKey {
	return NewMLParameterKeyWithKeyNameScope(name, scope)
}

// NewPipelineClassifierWithEngineDescriptionConfigurationError is the pre-v0.6.19 name of NewMLPipelineClassifierWithEngineDescriptionConfigurationError.
//
// Deprecated: use NewMLPipelineClassifierWithEngineDescriptionConfigurationError.
//
//go:fix inline
func NewPipelineClassifierWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineClassifier, error) {
	return NewMLPipelineClassifierWithEngineDescriptionConfigurationError(engine, description, configuration)
}

// NewPipelineRegressorWithEngineDescriptionConfigurationError is the pre-v0.6.19 name of NewMLPipelineRegressorWithEngineDescriptionConfigurationError.
//
// Deprecated: use NewMLPipelineRegressorWithEngineDescriptionConfigurationError.
//
//go:fix inline
func NewPipelineRegressorWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineRegressor, error) {
	return NewMLPipelineRegressorWithEngineDescriptionConfigurationError(engine, description, configuration)
}

// NewPipelineUpdateEngineFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError is the pre-v0.6.19 name of NewMLPipelineUpdateEngineFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError.
//
// Deprecated: use NewMLPipelineUpdateEngineFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError.
//
//go:fix inline
func NewPipelineUpdateEngineFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (MLPipelineUpdateEngine, error) {
	return NewMLPipelineUpdateEngineFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive, info, info2, configuration)
}

// NewPowBroadcastableBrickWithParameters is the pre-v0.6.19 name of NewMLPowBroadcastableBrickWithParameters.
//
// Deprecated: use NewMLPowBroadcastableBrickWithParameters.
//
//go:fix inline
func NewPowBroadcastableBrickWithParameters(parameters objectivec.IObject) MLPowBroadcastableBrick {
	return NewMLPowBroadcastableBrickWithParameters(parameters)
}

// NewPrecisionRecallCurveWithCoder is the pre-v0.6.19 name of NewMLPrecisionRecallCurveWithCoder.
//
// Deprecated: use NewMLPrecisionRecallCurveWithCoder.
//
//go:fix inline
func NewPrecisionRecallCurveWithCoder(coder objectivec.IObject) MLPrecisionRecallCurve {
	return NewMLPrecisionRecallCurveWithCoder(coder)
}

// NewPrecisionRecallCurveWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds is the pre-v0.6.19 name of NewMLPrecisionRecallCurveWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds.
//
// Deprecated: use NewMLPrecisionRecallCurveWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds.
//
//go:fix inline
func NewPrecisionRecallCurveWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds(values objectivec.IObject, thresholds objectivec.IObject, values2 objectivec.IObject, thresholds2 objectivec.IObject) MLPrecisionRecallCurve {
	return NewMLPrecisionRecallCurveWithPrecisionValuesPrecisionConfidenceThresholdsRecallValuesRecallConfidenceThresholds(values, thresholds, values2, thresholds2)
}

// NewPredictionEventMetricWithBundleIdentifierModelNameFirstPartyExecutableModelTypeFeaturesPredictionDurationFeaturesPredictionCountSoFar is the pre-v0.6.19 name of NewMLPredictionEventMetricWithBundleIdentifierModelNameFirstPartyExecutableModelTypeFeaturesPredictionDurationFeaturesPredictionCountSoFar.
//
// Deprecated: use NewMLPredictionEventMetricWithBundleIdentifierModelNameFirstPartyExecutableModelTypeFeaturesPredictionDurationFeaturesPredictionCountSoFar.
//
//go:fix inline
func NewPredictionEventMetricWithBundleIdentifierModelNameFirstPartyExecutableModelTypeFeaturesPredictionDurationFeaturesPredictionCountSoFar(identifier objectivec.IObject, name objectivec.IObject, executable objectivec.IObject, type_ objectivec.IObject, duration float64, far int64) MLPredictionEventMetric {
	return NewMLPredictionEventMetricWithBundleIdentifierModelNameFirstPartyExecutableModelTypeFeaturesPredictionDurationFeaturesPredictionCountSoFar(identifier, name, executable, type_, duration, far)
}

// NewPredictionOptionsWithCoder is the pre-v0.6.19 name of NewMLPredictionOptionsWithCoder.
//
// Deprecated: use NewMLPredictionOptionsWithCoder.
//
//go:fix inline
func NewPredictionOptionsWithCoder(coder objectivec.IObject) MLPredictionOptions {
	return NewMLPredictionOptionsWithCoder(coder)
}

// NewPredictionOptionsWithUsesCPUOnly is the pre-v0.6.19 name of NewMLPredictionOptionsWithUsesCPUOnly.
//
// Deprecated: use NewMLPredictionOptionsWithUsesCPUOnly.
//
//go:fix inline
func NewPredictionOptionsWithUsesCPUOnly(cPUOnly bool) MLPredictionOptions {
	return NewMLPredictionOptionsWithUsesCPUOnly(cPUOnly)
}

// NewPredictionSyncPointWithSharedEventValue is the pre-v0.6.19 name of NewMLPredictionSyncPointWithSharedEventValue.
//
// Deprecated: use NewMLPredictionSyncPointWithSharedEventValue.
//
//go:fix inline
func NewPredictionSyncPointWithSharedEventValue(event objectivec.IObject, value uint64) MLPredictionSyncPoint {
	return NewMLPredictionSyncPointWithSharedEventValue(event, value)
}

// NewProbabilityDictionaryArrayStorageWithArray is the pre-v0.6.19 name of NewMLProbabilityDictionaryArrayStorageWithArray.
//
// Deprecated: use NewMLProbabilityDictionaryArrayStorageWithArray.
//
//go:fix inline
func NewProbabilityDictionaryArrayStorageWithArray(array objectivec.IObject) MLProbabilityDictionaryArrayStorage {
	return NewMLProbabilityDictionaryArrayStorageWithArray(array)
}

// NewProbabilityDictionaryMultiArrayStorageWithMultiArray is the pre-v0.6.19 name of NewMLProbabilityDictionaryMultiArrayStorageWithMultiArray.
//
// Deprecated: use NewMLProbabilityDictionaryMultiArrayStorageWithMultiArray.
//
//go:fix inline
func NewProbabilityDictionaryMultiArrayStorageWithMultiArray(array objectivec.IObject) MLProbabilityDictionaryMultiArrayStorage {
	return NewMLProbabilityDictionaryMultiArrayStorageWithMultiArray(array)
}

// NewProbabilityDictionarySharedKeySetWithLabels is the pre-v0.6.19 name of NewMLProbabilityDictionarySharedKeySetWithLabels.
//
// Deprecated: use NewMLProbabilityDictionarySharedKeySetWithLabels.
//
//go:fix inline
func NewProbabilityDictionarySharedKeySetWithLabels(labels objectivec.IObject) MLProbabilityDictionarySharedKeySet {
	return NewMLProbabilityDictionarySharedKeySetWithLabels(labels)
}

// NewProbabilityDictionaryWithLabelIndexMapStorage is the pre-v0.6.19 name of NewMLProbabilityDictionaryWithLabelIndexMapStorage.
//
// Deprecated: use NewMLProbabilityDictionaryWithLabelIndexMapStorage.
//
//go:fix inline
func NewProbabilityDictionaryWithLabelIndexMapStorage(map_ objectivec.IObject, storage objectivec.IObject) MLProbabilityDictionary {
	return NewMLProbabilityDictionaryWithLabelIndexMapStorage(map_, storage)
}

// NewProbabilityDictionaryWithLabelsProbabilities is the pre-v0.6.19 name of NewMLProbabilityDictionaryWithLabelsProbabilities.
//
// Deprecated: use NewMLProbabilityDictionaryWithLabelsProbabilities.
//
//go:fix inline
func NewProbabilityDictionaryWithLabelsProbabilities(labels objectivec.IObject, probabilities []float64) MLProbabilityDictionary {
	return NewMLProbabilityDictionaryWithLabelsProbabilities(labels, probabilities)
}

// NewProbabilityDictionaryWithLabelsProbabilityArray is the pre-v0.6.19 name of NewMLProbabilityDictionaryWithLabelsProbabilityArray.
//
// Deprecated: use NewMLProbabilityDictionaryWithLabelsProbabilityArray.
//
//go:fix inline
func NewProbabilityDictionaryWithLabelsProbabilityArray(labels objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	return NewMLProbabilityDictionaryWithLabelsProbabilityArray(labels, array)
}

// NewProbabilityDictionaryWithSharedKeySetProbabilities is the pre-v0.6.19 name of NewMLProbabilityDictionaryWithSharedKeySetProbabilities.
//
// Deprecated: use NewMLProbabilityDictionaryWithSharedKeySetProbabilities.
//
//go:fix inline
func NewProbabilityDictionaryWithSharedKeySetProbabilities(set objectivec.IObject, probabilities []float64) MLProbabilityDictionary {
	return NewMLProbabilityDictionaryWithSharedKeySetProbabilities(set, probabilities)
}

// NewProbabilityDictionaryWithSharedKeySetProbabilityArray is the pre-v0.6.19 name of NewMLProbabilityDictionaryWithSharedKeySetProbabilityArray.
//
// Deprecated: use NewMLProbabilityDictionaryWithSharedKeySetProbabilityArray.
//
//go:fix inline
func NewProbabilityDictionaryWithSharedKeySetProbabilityArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	return NewMLProbabilityDictionaryWithSharedKeySetProbabilityArray(set, array)
}

// NewProbabilityDictionaryWithSharedKeySetProbabilityMultiArray is the pre-v0.6.19 name of NewMLProbabilityDictionaryWithSharedKeySetProbabilityMultiArray.
//
// Deprecated: use NewMLProbabilityDictionaryWithSharedKeySetProbabilityMultiArray.
//
//go:fix inline
func NewProbabilityDictionaryWithSharedKeySetProbabilityMultiArray(set objectivec.IObject, array objectivec.IObject) MLProbabilityDictionary {
	return NewMLProbabilityDictionaryWithSharedKeySetProbabilityMultiArray(set, array)
}

// NewProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo is the pre-v0.6.19 name of NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
// Deprecated: use NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo.
//
//go:fix inline
func NewProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLProgramContainer {
	return NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions, description, names, name, labels, encrypted, info)
}

// NewProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo is the pre-v0.6.19 name of NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
// Deprecated: use NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo.
//
//go:fix inline
func NewProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLProgramContainer {
	return NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions, description, names, name, labels, encrypted, info, info2)
}

// NewProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters is the pre-v0.6.19 name of NewMLProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
// Deprecated: use NewMLProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters.
//
//go:fix inline
func NewProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLProgramContainer {
	return NewMLProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path, names, names2, parameters)
}

// NewProgramContextWithExecutionStateFunctionNameToStateMap is the pre-v0.6.19 name of NewMLProgramContextWithExecutionStateFunctionNameToStateMap.
//
// Deprecated: use NewMLProgramContextWithExecutionStateFunctionNameToStateMap.
//
//go:fix inline
func NewProgramContextWithExecutionStateFunctionNameToStateMap(state objectivec.IObject, map_ objectivec.IObject) MLProgramContext {
	return NewMLProgramContextWithExecutionStateFunctionNameToStateMap(state, map_)
}

// NewProgramE5ContainerWithCompiledArchiveModelVersionInfoCompilerVersionInfoError is the pre-v0.6.19 name of NewMLProgramE5ContainerWithCompiledArchiveModelVersionInfoCompilerVersionInfoError.
//
// Deprecated: use NewMLProgramE5ContainerWithCompiledArchiveModelVersionInfoCompilerVersionInfoError.
//
//go:fix inline
func NewProgramE5ContainerWithCompiledArchiveModelVersionInfoCompilerVersionInfoError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject) (MLProgramE5Container, error) {
	return NewMLProgramE5ContainerWithCompiledArchiveModelVersionInfoCompilerVersionInfoError(archive, info, info2)
}

// NewProgramEngineWithContainerConfigurationError is the pre-v0.6.19 name of NewMLProgramEngineWithContainerConfigurationError.
//
// Deprecated: use NewMLProgramEngineWithContainerConfigurationError.
//
//go:fix inline
func NewProgramEngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLProgramEngine, error) {
	return NewMLProgramEngineWithContainerConfigurationError(container, configuration)
}

// NewProgramEngineWithContainerError is the pre-v0.6.19 name of NewMLProgramEngineWithContainerError.
//
// Deprecated: use NewMLProgramEngineWithContainerError.
//
//go:fix inline
func NewProgramEngineWithContainerError(container objectivec.IObject) (MLProgramEngine, error) {
	return NewMLProgramEngineWithContainerError(container)
}

// NewProgramEngineWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLProgramEngineWithDescriptionConfiguration.
//
// Deprecated: use NewMLProgramEngineWithDescriptionConfiguration.
//
//go:fix inline
func NewProgramEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLProgramEngine {
	return NewMLProgramEngineWithDescriptionConfiguration(description, configuration)
}

// NewProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLProgramEngine {
	return NewMLProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewProgramEvaluatorWithProgramError is the pre-v0.6.19 name of NewMLProgramEvaluatorWithProgramError.
//
// Deprecated: use NewMLProgramEvaluatorWithProgramError.
//
//go:fix inline
func NewProgramEvaluatorWithProgramError(program objectivec.IObject) (MLProgramEvaluator, error) {
	return NewMLProgramEvaluatorWithProgramError(program)
}

// NewProgramTrainerWithProgramLearningRateError is the pre-v0.6.19 name of NewMLProgramTrainerWithProgramLearningRateError.
//
// Deprecated: use NewMLProgramTrainerWithProgramLearningRateError.
//
//go:fix inline
func NewProgramTrainerWithProgramLearningRateError(program objectivec.IObject, rate float64) (MLProgramTrainer, error) {
	return NewMLProgramTrainerWithProgramLearningRateError(program, rate)
}

// NewProgramTrainingDeltaWithFlattenedModelUpdate is the pre-v0.6.19 name of NewMLProgramTrainingDeltaWithFlattenedModelUpdate.
//
// Deprecated: use NewMLProgramTrainingDeltaWithFlattenedModelUpdate.
//
//go:fix inline
func NewProgramTrainingDeltaWithFlattenedModelUpdate(update objectivec.IObject) MLProgramTrainingDelta {
	return NewMLProgramTrainingDeltaWithFlattenedModelUpdate(update)
}

// NewRangeBrickWithParameters is the pre-v0.6.19 name of NewMLRangeBrickWithParameters.
//
// Deprecated: use NewMLRangeBrickWithParameters.
//
//go:fix inline
func NewRangeBrickWithParameters(parameters objectivec.IObject) MLRangeBrick {
	return NewMLRangeBrickWithParameters(parameters)
}

// NewRegressorResultWithValueAdditionalFeatures is the pre-v0.6.19 name of NewMLRegressorResultWithValueAdditionalFeatures.
//
// Deprecated: use NewMLRegressorResultWithValueAdditionalFeatures.
//
//go:fix inline
func NewRegressorResultWithValueAdditionalFeatures(value objectivec.IObject, features objectivec.IObject) MLRegressorResult {
	return NewMLRegressorResultWithValueAdditionalFeatures(value, features)
}

// NewSVMEngineWithLibSVMFileClassLabels is the pre-v0.6.19 name of NewMLSVMEngineWithLibSVMFileClassLabels.
//
// Deprecated: use NewMLSVMEngineWithLibSVMFileClassLabels.
//
//go:fix inline
func NewSVMEngineWithLibSVMFileClassLabels(sVMFile objectivec.IObject, labels objectivec.IObject) MLSVMEngine {
	return NewMLSVMEngineWithLibSVMFileClassLabels(sVMFile, labels)
}

// NewSVMEngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSizeClassLabels is the pre-v0.6.19 name of NewMLSVMEngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSizeClassLabels.
//
// Deprecated: use NewMLSVMEngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSizeClassLabels.
//
//go:fix inline
func NewSVMEngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSizeClassLabels(sVMModel *SvmModel, dealloc bool, only bool, size uint64, labels objectivec.IObject) MLSVMEngine {
	return NewMLSVMEngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSizeClassLabels(sVMModel, dealloc, only, size, labels)
}

// NewSVMEngineWithSpecificationError is the pre-v0.6.19 name of NewMLSVMEngineWithSpecificationError.
//
// Deprecated: use NewMLSVMEngineWithSpecificationError.
//
//go:fix inline
func NewSVMEngineWithSpecificationError(specification unsafe.Pointer) (MLSVMEngine, error) {
	return NewMLSVMEngineWithSpecificationError(specification)
}

// NewSVREngineWithLibSVMFile is the pre-v0.6.19 name of NewMLSVREngineWithLibSVMFile.
//
// Deprecated: use NewMLSVREngineWithLibSVMFile.
//
//go:fix inline
func NewSVREngineWithLibSVMFile(sVMFile objectivec.IObject) MLSVREngine {
	return NewMLSVREngineWithLibSVMFile(sVMFile)
}

// NewSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize is the pre-v0.6.19 name of NewMLSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize.
//
// Deprecated: use NewMLSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize.
//
//go:fix inline
func NewSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize(sVMModel *SvmModel, dealloc bool, only bool, size uint64) MLSVREngine {
	return NewMLSVREngineWithSVMModelFreeOnDeallocIsInputSizeLowerBoundOnlyInputSize(sVMModel, dealloc, only, size)
}

// NewSVREngineWithSpecificationError is the pre-v0.6.19 name of NewMLSVREngineWithSpecificationError.
//
// Deprecated: use NewMLSVREngineWithSpecificationError.
//
//go:fix inline
func NewSVREngineWithSpecificationError(specification unsafe.Pointer) (MLSVREngine, error) {
	return NewMLSVREngineWithSpecificationError(specification)
}

// NewScalerWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLScalerWithDescriptionConfiguration.
//
// Deprecated: use NewMLScalerWithDescriptionConfiguration.
//
//go:fix inline
func NewScalerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLScaler {
	return NewMLScalerWithDescriptionConfiguration(description, configuration)
}

// NewScalerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLScalerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLScalerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewScalerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLScaler {
	return NewMLScalerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewScalerWithShiftValueScaleValueDescriptionConfiguration is the pre-v0.6.19 name of NewMLScalerWithShiftValueScaleValueDescriptionConfiguration.
//
// Deprecated: use NewMLScalerWithShiftValueScaleValueDescriptionConfiguration.
//
//go:fix inline
func NewScalerWithShiftValueScaleValueDescriptionConfiguration(value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) MLScaler {
	return NewMLScalerWithShiftValueScaleValueDescriptionConfiguration(value, value2, description, configuration)
}

// NewSecureModelDecryptCredentialWithCoder is the pre-v0.6.19 name of NewMLSecureModelDecryptCredentialWithCoder.
//
// Deprecated: use NewMLSecureModelDecryptCredentialWithCoder.
//
//go:fix inline
func NewSecureModelDecryptCredentialWithCoder(coder objectivec.IObject) MLSecureModelDecryptCredential {
	return NewMLSecureModelDecryptCredentialWithCoder(coder)
}

// NewSecureModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLSecureModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLSecureModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewSecureModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLSecureModel, error) {
	return NewMLSecureModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewSecureModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLSecureModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLSecureModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewSecureModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLSecureModel, error) {
	return NewMLSecureModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewSecureModelWithCoder is the pre-v0.6.19 name of NewMLSecureModelWithCoder.
//
// Deprecated: use NewMLSecureModelWithCoder.
//
//go:fix inline
func NewSecureModelWithCoder(coder objectivec.IObject) MLSecureModel {
	return NewMLSecureModelWithCoder(coder)
}

// NewSecureModelWithConfiguration is the pre-v0.6.19 name of NewMLSecureModelWithConfiguration.
//
// Deprecated: use NewMLSecureModelWithConfiguration.
//
//go:fix inline
func NewSecureModelWithConfiguration(configuration objectivec.IObject) MLSecureModel {
	return NewMLSecureModelWithConfiguration(configuration)
}

// NewSecureModelWithDescription is the pre-v0.6.19 name of NewMLSecureModelWithDescription.
//
// Deprecated: use NewMLSecureModelWithDescription.
//
//go:fix inline
func NewSecureModelWithDescription(description objectivec.IObject) MLSecureModel {
	return NewMLSecureModelWithDescription(description)
}

// NewSecureModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLSecureModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLSecureModelWithDescriptionConfiguration.
//
//go:fix inline
func NewSecureModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLSecureModel {
	return NewMLSecureModelWithDescriptionConfiguration(description, configuration)
}

// NewSecureModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLSecureModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLSecureModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewSecureModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLSecureModel {
	return NewMLSecureModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewSequenceWithArrayType is the pre-v0.6.19 name of NewMLSequenceWithArrayType.
//
// Deprecated: use NewMLSequenceWithArrayType.
//
//go:fix inline
func NewSequenceWithArrayType(array objectivec.IObject, type_ int64) MLSequence {
	return NewMLSequenceWithArrayType(array, type_)
}

// NewSequnceAsFeatureValueArrayWrappingSequence is the pre-v0.6.19 name of NewMLSequnceAsFeatureValueArrayWrappingSequence.
//
// Deprecated: use NewMLSequnceAsFeatureValueArrayWrappingSequence.
//
//go:fix inline
func NewSequnceAsFeatureValueArrayWrappingSequence(sequence objectivec.IObject) MLSequnceAsFeatureValueArray {
	return NewMLSequnceAsFeatureValueArrayWrappingSequence(sequence)
}

// NewShufflingBatchProviderWithBatchProviderSeed is the pre-v0.6.19 name of NewMLShufflingBatchProviderWithBatchProviderSeed.
//
// Deprecated: use NewMLShufflingBatchProviderWithBatchProviderSeed.
//
//go:fix inline
func NewShufflingBatchProviderWithBatchProviderSeed(provider objectivec.IObject, seed objectivec.IObject) MLShufflingBatchProvider {
	return NewMLShufflingBatchProviderWithBatchProviderSeed(provider, seed)
}

// NewSineBrickWithParameters is the pre-v0.6.19 name of NewMLSineBrickWithParameters.
//
// Deprecated: use NewMLSineBrickWithParameters.
//
//go:fix inline
func NewSineBrickWithParameters(parameters objectivec.IObject) MLSineBrick {
	return NewMLSineBrickWithParameters(parameters)
}

// NewSliceNDBrickWithParameters is the pre-v0.6.19 name of NewMLSliceNDBrickWithParameters.
//
// Deprecated: use NewMLSliceNDBrickWithParameters.
//
//go:fix inline
func NewSliceNDBrickWithParameters(parameters objectivec.IObject) MLSliceNDBrick {
	return NewMLSliceNDBrickWithParameters(parameters)
}

// NewSlidingWindowsBrickWithParameters is the pre-v0.6.19 name of NewMLSlidingWindowsBrickWithParameters.
//
// Deprecated: use NewMLSlidingWindowsBrickWithParameters.
//
//go:fix inline
func NewSlidingWindowsBrickWithParameters(parameters objectivec.IObject) MLSlidingWindowsBrick {
	return NewMLSlidingWindowsBrickWithParameters(parameters)
}

// NewSoftmaxNDBrickWithParameters is the pre-v0.6.19 name of NewMLSoftmaxNDBrickWithParameters.
//
// Deprecated: use NewMLSoftmaxNDBrickWithParameters.
//
//go:fix inline
func NewSoftmaxNDBrickWithParameters(parameters objectivec.IObject) MLSoftmaxNDBrick {
	return NewMLSoftmaxNDBrickWithParameters(parameters)
}

// NewSplitNDBrickWithParameters is the pre-v0.6.19 name of NewMLSplitNDBrickWithParameters.
//
// Deprecated: use NewMLSplitNDBrickWithParameters.
//
//go:fix inline
func NewSplitNDBrickWithParameters(parameters objectivec.IObject) MLSplitNDBrick {
	return NewMLSplitNDBrickWithParameters(parameters)
}

// NewStackNDBrickWithParameters is the pre-v0.6.19 name of NewMLStackNDBrickWithParameters.
//
// Deprecated: use NewMLStackNDBrickWithParameters.
//
//go:fix inline
func NewStackNDBrickWithParameters(parameters objectivec.IObject) MLStackNDBrick {
	return NewMLStackNDBrickWithParameters(parameters)
}

// NewStateConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue is the pre-v0.6.19 name of NewMLStateConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue.
//
// Deprecated: use NewMLStateConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue.
//
//go:fix inline
func NewStateConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue(shape objectivec.IObject, type_ int64, constraint objectivec.IObject, value objectivec.IObject) MLStateConstraint {
	return NewMLStateConstraintWithShapeDataTypeShapeConstraintDefaultOptionalValue(shape, type_, constraint, value)
}

// NewStateWithBackings is the pre-v0.6.19 name of NewMLStateWithBackings.
//
// Deprecated: use NewMLStateWithBackings.
//
//go:fix inline
func NewStateWithBackings(backings objectivec.IObject) MLState {
	return NewMLStateWithBackings(backings)
}

// NewStreamingInputDataSourceWithBatchSize is the pre-v0.6.19 name of NewMLStreamingInputDataSourceWithBatchSize.
//
// Deprecated: use NewMLStreamingInputDataSourceWithBatchSize.
//
//go:fix inline
func NewStreamingInputDataSourceWithBatchSize(size uint64) MLStreamingInputDataSource {
	return NewMLStreamingInputDataSourceWithBatchSize(size)
}

// NewSubtractBroadcastableBrickWithParameters is the pre-v0.6.19 name of NewMLSubtractBroadcastableBrickWithParameters.
//
// Deprecated: use NewMLSubtractBroadcastableBrickWithParameters.
//
//go:fix inline
func NewSubtractBroadcastableBrickWithParameters(parameters objectivec.IObject) MLSubtractBroadcastableBrick {
	return NewMLSubtractBroadcastableBrickWithParameters(parameters)
}

// NewSupervisedOnlineUpdateOptionsWithCoder is the pre-v0.6.19 name of NewMLSupervisedOnlineUpdateOptionsWithCoder.
//
// Deprecated: use NewMLSupervisedOnlineUpdateOptionsWithCoder.
//
//go:fix inline
func NewSupervisedOnlineUpdateOptionsWithCoder(coder objectivec.IObject) MLSupervisedOnlineUpdateOptions {
	return NewMLSupervisedOnlineUpdateOptionsWithCoder(coder)
}

// NewSupervisedOnlineUpdateOptionsWithUsesCPUOnly is the pre-v0.6.19 name of NewMLSupervisedOnlineUpdateOptionsWithUsesCPUOnly.
//
// Deprecated: use NewMLSupervisedOnlineUpdateOptionsWithUsesCPUOnly.
//
//go:fix inline
func NewSupervisedOnlineUpdateOptionsWithUsesCPUOnly(cPUOnly bool) MLSupervisedOnlineUpdateOptions {
	return NewMLSupervisedOnlineUpdateOptionsWithUsesCPUOnly(cPUOnly)
}

// NewSupportVectorClassifierWithEngineDescriptionConfigurationError is the pre-v0.6.19 name of NewMLSupportVectorClassifierWithEngineDescriptionConfigurationError.
//
// Deprecated: use NewMLSupportVectorClassifierWithEngineDescriptionConfigurationError.
//
//go:fix inline
func NewSupportVectorClassifierWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLSupportVectorClassifier, error) {
	return NewMLSupportVectorClassifierWithEngineDescriptionConfigurationError(engine, description, configuration)
}

// NewSupportVectorRegressorWithEngineDescriptionConfigurationError is the pre-v0.6.19 name of NewMLSupportVectorRegressorWithEngineDescriptionConfigurationError.
//
// Deprecated: use NewMLSupportVectorRegressorWithEngineDescriptionConfigurationError.
//
//go:fix inline
func NewSupportVectorRegressorWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLSupportVectorRegressor, error) {
	return NewMLSupportVectorRegressorWithEngineDescriptionConfigurationError(engine, description, configuration)
}

// NewTaskWithState is the pre-v0.6.19 name of NewMLTaskWithState.
//
// Deprecated: use NewMLTaskWithState.
//
//go:fix inline
func NewTaskWithState(state int64) MLTask {
	return NewMLTaskWithState(state)
}

// NewTileBrickWithParameters is the pre-v0.6.19 name of NewMLTileBrickWithParameters.
//
// Deprecated: use NewMLTileBrickWithParameters.
//
//go:fix inline
func NewTileBrickWithParameters(parameters objectivec.IObject) MLTileBrick {
	return NewMLTileBrickWithParameters(parameters)
}

// NewTransposeBrickWithParameters is the pre-v0.6.19 name of NewMLTransposeBrickWithParameters.
//
// Deprecated: use NewMLTransposeBrickWithParameters.
//
//go:fix inline
func NewTransposeBrickWithParameters(parameters objectivec.IObject) MLTransposeBrick {
	return NewMLTransposeBrickWithParameters(parameters)
}

// NewTreeEnsembleXGBoostClassifierWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError is the pre-v0.6.19 name of NewMLTreeEnsembleXGBoostClassifierWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError.
//
// Deprecated: use NewMLTreeEnsembleXGBoostClassifierWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError.
//
//go:fix inline
func NewTreeEnsembleXGBoostClassifierWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError(description objectivec.IObject, configuration objectivec.IObject, array unsafe.Pointer, array2 unsafe.Pointer, url foundation.NSURL) (MLTreeEnsembleXGBoostClassifier, error) {
	return NewMLTreeEnsembleXGBoostClassifierWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError(description, configuration, array, array2, url)
}

// NewTreeEnsembleXGBoostUpdateEngineWithCompiledArchiveConfigurationError is the pre-v0.6.19 name of NewMLTreeEnsembleXGBoostUpdateEngineWithCompiledArchiveConfigurationError.
//
// Deprecated: use NewMLTreeEnsembleXGBoostUpdateEngineWithCompiledArchiveConfigurationError.
//
//go:fix inline
func NewTreeEnsembleXGBoostUpdateEngineWithCompiledArchiveConfigurationError(archive unsafe.Pointer, configuration objectivec.IObject) (MLTreeEnsembleXGBoostUpdateEngine, error) {
	return NewMLTreeEnsembleXGBoostUpdateEngineWithCompiledArchiveConfigurationError(archive, configuration)
}

// NewTreeEnsembleXGBoostUpdateEngineWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError is the pre-v0.6.19 name of NewMLTreeEnsembleXGBoostUpdateEngineWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError.
//
// Deprecated: use NewMLTreeEnsembleXGBoostUpdateEngineWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError.
//
//go:fix inline
func NewTreeEnsembleXGBoostUpdateEngineWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError(description objectivec.IObject, configuration objectivec.IObject, array unsafe.Pointer, array2 unsafe.Pointer, url foundation.NSURL) (MLTreeEnsembleXGBoostUpdateEngine, error) {
	return NewMLTreeEnsembleXGBoostUpdateEngineWithDescriptionConfigurationIndexToStringLabelArrayIndexToIntLabelArrayModelURLError(description, configuration, array, array2, url)
}

// NewUpdateTaskWithModelAtURLTrainingDataConfigurationProgressHandlersError is the pre-v0.6.19 name of NewMLUpdateTaskWithModelAtURLTrainingDataConfigurationProgressHandlersError.
//
// Deprecated: use NewMLUpdateTaskWithModelAtURLTrainingDataConfigurationProgressHandlersError.
//
//go:fix inline
func NewUpdateTaskWithModelAtURLTrainingDataConfigurationProgressHandlersError(url foundation.NSURL, data objectivec.IObject, configuration objectivec.IObject, handlers objectivec.IObject) (MLUpdateTask, error) {
	return NewMLUpdateTaskWithModelAtURLTrainingDataConfigurationProgressHandlersError(url, data, configuration, handlers)
}

// NewUpdateTaskWithState is the pre-v0.6.19 name of NewMLUpdateTaskWithState.
//
// Deprecated: use NewMLUpdateTaskWithState.
//
//go:fix inline
func NewUpdateTaskWithState(state int64) MLUpdateTask {
	return NewMLUpdateTaskWithState(state)
}

// NewVersionInfoWithMajorMinorPatchVariant is the pre-v0.6.19 name of NewMLVersionInfoWithMajorMinorPatchVariant.
//
// Deprecated: use NewMLVersionInfoWithMajorMinorPatchVariant.
//
//go:fix inline
func NewVersionInfoWithMajorMinorPatchVariant(major int64, minor int64, patch int64, variant objectivec.IObject) MLVersionInfo {
	return NewMLVersionInfoWithMajorMinorPatchVariant(major, minor, patch, variant)
}

// NewWindowedBatchProviderWithBatchStartIndexWindowLengthError is the pre-v0.6.19 name of NewMLWindowedBatchProviderWithBatchStartIndexWindowLengthError.
//
// Deprecated: use NewMLWindowedBatchProviderWithBatchStartIndexWindowLengthError.
//
//go:fix inline
func NewWindowedBatchProviderWithBatchStartIndexWindowLengthError(batch objectivec.IObject, index int64, length int64) (MLWindowedBatchProvider, error) {
	return NewMLWindowedBatchProviderWithBatchStartIndexWindowLengthError(batch, index, length)
}

// NewWrappedModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLWrappedModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLWrappedModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewWrappedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLWrappedModel, error) {
	return NewMLWrappedModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewWrappedModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLWrappedModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLWrappedModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewWrappedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLWrappedModel, error) {
	return NewMLWrappedModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewWrappedModelWithConfiguration is the pre-v0.6.19 name of NewMLWrappedModelWithConfiguration.
//
// Deprecated: use NewMLWrappedModelWithConfiguration.
//
//go:fix inline
func NewWrappedModelWithConfiguration(configuration objectivec.IObject) MLWrappedModel {
	return NewMLWrappedModelWithConfiguration(configuration)
}

// NewWrappedModelWithDescription is the pre-v0.6.19 name of NewMLWrappedModelWithDescription.
//
// Deprecated: use NewMLWrappedModelWithDescription.
//
//go:fix inline
func NewWrappedModelWithDescription(description objectivec.IObject) MLWrappedModel {
	return NewMLWrappedModelWithDescription(description)
}

// NewWrappedModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLWrappedModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLWrappedModelWithDescriptionConfiguration.
//
//go:fix inline
func NewWrappedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLWrappedModel {
	return NewMLWrappedModelWithDescriptionConfiguration(description, configuration)
}

// NewWrappedModelWithInnerModel is the pre-v0.6.19 name of NewMLWrappedModelWithInnerModel.
//
// Deprecated: use NewMLWrappedModelWithInnerModel.
//
//go:fix inline
func NewWrappedModelWithInnerModel(model objectivec.IObject) MLWrappedModel {
	return NewMLWrappedModelWithInnerModel(model)
}

// NewWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLWrappedModel {
	return NewMLWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}

// NewWritableWrappedModelDescriptionOnlyWithSpecificationConfigurationError is the pre-v0.6.19 name of NewMLWritableWrappedModelDescriptionOnlyWithSpecificationConfigurationError.
//
// Deprecated: use NewMLWritableWrappedModelDescriptionOnlyWithSpecificationConfigurationError.
//
//go:fix inline
func NewWritableWrappedModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLWritableWrappedModel, error) {
	return NewMLWritableWrappedModelDescriptionOnlyWithSpecificationConfigurationError(specification, configuration)
}

// NewWritableWrappedModelInterfaceAndMetadataWithCompiledArchiveError is the pre-v0.6.19 name of NewMLWritableWrappedModelInterfaceAndMetadataWithCompiledArchiveError.
//
// Deprecated: use NewMLWritableWrappedModelInterfaceAndMetadataWithCompiledArchiveError.
//
//go:fix inline
func NewWritableWrappedModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLWritableWrappedModel, error) {
	return NewMLWritableWrappedModelInterfaceAndMetadataWithCompiledArchiveError(archive)
}

// NewWritableWrappedModelWithConfiguration is the pre-v0.6.19 name of NewMLWritableWrappedModelWithConfiguration.
//
// Deprecated: use NewMLWritableWrappedModelWithConfiguration.
//
//go:fix inline
func NewWritableWrappedModelWithConfiguration(configuration objectivec.IObject) MLWritableWrappedModel {
	return NewMLWritableWrappedModelWithConfiguration(configuration)
}

// NewWritableWrappedModelWithDescription is the pre-v0.6.19 name of NewMLWritableWrappedModelWithDescription.
//
// Deprecated: use NewMLWritableWrappedModelWithDescription.
//
//go:fix inline
func NewWritableWrappedModelWithDescription(description objectivec.IObject) MLWritableWrappedModel {
	return NewMLWritableWrappedModelWithDescription(description)
}

// NewWritableWrappedModelWithDescriptionConfiguration is the pre-v0.6.19 name of NewMLWritableWrappedModelWithDescriptionConfiguration.
//
// Deprecated: use NewMLWritableWrappedModelWithDescriptionConfiguration.
//
//go:fix inline
func NewWritableWrappedModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLWritableWrappedModel {
	return NewMLWritableWrappedModelWithDescriptionConfiguration(description, configuration)
}

// NewWritableWrappedModelWithInnerModel is the pre-v0.6.19 name of NewMLWritableWrappedModelWithInnerModel.
//
// Deprecated: use NewMLWritableWrappedModelWithInnerModel.
//
//go:fix inline
func NewWritableWrappedModelWithInnerModel(model objectivec.IObject) MLWritableWrappedModel {
	return NewMLWritableWrappedModelWithInnerModel(model)
}

// NewWritableWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration is the pre-v0.6.19 name of NewMLWritableWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
// Deprecated: use NewMLWritableWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration.
//
//go:fix inline
func NewWritableWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLWritableWrappedModel {
	return NewMLWritableWrappedModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name, description, description2, names, names2, configuration)
}
