// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/metal"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelConfiguration] class.
var (
	_MLModelConfigurationClass     MLModelConfigurationClass
	_MLModelConfigurationClassOnce sync.Once
)

func getMLModelConfigurationClass() MLModelConfigurationClass {
	_MLModelConfigurationClassOnce.Do(func() {
		_MLModelConfigurationClass = MLModelConfigurationClass{class: objc.GetClass("MLModelConfiguration")}
	})
	return _MLModelConfigurationClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelConfigurationClass returns the class object for MLModelConfiguration.
func GetMLModelConfigurationClass() MLModelConfigurationClass {
	return getMLModelConfigurationClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelConfigurationClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelConfigurationClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelConfiguration extends [publicapi.MLModelConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModelConfiguration{MLModelConfiguration: x}
//
// # Methods
//
//   - [MLModelConfiguration.BnnsGraphBackendUsageToString]
//   - [MLModelConfiguration.ComputeUnitsToString]
//   - [MLModelConfiguration.ExperimentalMLE5EngineUsageToString]
//   - [MLModelConfiguration.ExperimentalMLProgramEncryptedCacheUsageToString]
//   - [MLModelConfiguration.IsEqualToModelConfiguration]
//   - [MLModelConfiguration.NeuralEngineCompilerOptions]
//   - [MLModelConfiguration.UsesCompileTimeMPSGraphTypeInferenceForModelVersion]
//   - [MLModelConfiguration.InitWithComputeUnits]
//   - [MLModelConfiguration.AllowBackgroundGPUCompute]
//   - [MLModelConfiguration.SetAllowBackgroundGPUCompute]
//   - [MLModelConfiguration.AllowBackgroundGPUComputeSetting]
//   - [MLModelConfiguration.SetAllowBackgroundGPUComputeSetting]
//   - [MLModelConfiguration.AllowFloat16AccumulationOnGPU]
//   - [MLModelConfiguration.SetAllowFloat16AccumulationOnGPU]
//   - [MLModelConfiguration.AllowsInstrumentation]
//   - [MLModelConfiguration.SetAllowsInstrumentation]
//   - [MLModelConfiguration.E5rtComputeDeviceTypeMask]
//   - [MLModelConfiguration.SetE5rtComputeDeviceTypeMask]
//   - [MLModelConfiguration.E5rtCustomANECompilerOptions]
//   - [MLModelConfiguration.SetE5rtCustomANECompilerOptions]
//   - [MLModelConfiguration.E5rtDynamicCallableFunctions]
//   - [MLModelConfiguration.SetE5rtDynamicCallableFunctions]
//   - [MLModelConfiguration.E5rtMutableMILWeightURLs]
//   - [MLModelConfiguration.SetE5rtMutableMILWeightURLs]
//   - [MLModelConfiguration.EnableTestVectorMode]
//   - [MLModelConfiguration.SetEnableTestVectorMode]
//   - [MLModelConfiguration.ExperimentalMLE5BNNSGraphBackendUsage]
//   - [MLModelConfiguration.SetExperimentalMLE5BNNSGraphBackendUsage]
//   - [MLModelConfiguration.ExperimentalMLE5BNNSGraphBackendUsageMultiSegment]
//   - [MLModelConfiguration.SetExperimentalMLE5BNNSGraphBackendUsageMultiSegment]
//   - [MLModelConfiguration.ExperimentalMLE5EngineUsage]
//   - [MLModelConfiguration.SetExperimentalMLE5EngineUsage]
//   - [MLModelConfiguration.ExperimentalMLProgramEncryptedCacheUsage]
//   - [MLModelConfiguration.SetExperimentalMLProgramEncryptedCacheUsage]
//   - [MLModelConfiguration.ParentModelName]
//   - [MLModelConfiguration.SetParentModelName]
//   - [MLModelConfiguration.PredictionConcurrencyHint]
//   - [MLModelConfiguration.SetPredictionConcurrencyHint]
//   - [MLModelConfiguration.PreferredMTLDevice]
//   - [MLModelConfiguration.SetPreferredMTLDevice]
//   - [MLModelConfiguration.PreparesLazily]
//   - [MLModelConfiguration.SetPreparesLazily]
//   - [MLModelConfiguration.ProfilingOptions]
//   - [MLModelConfiguration.SetProfilingOptions]
//   - [MLModelConfiguration.RootModelURL]
//   - [MLModelConfiguration.SetRootModelURL]
//   - [MLModelConfiguration.SerializesMILTextForDebugging]
//   - [MLModelConfiguration.SetSerializesMILTextForDebugging]
//   - [MLModelConfiguration.SpecializationUsesMPSGraphExecutable]
//   - [MLModelConfiguration.SetSpecializationUsesMPSGraphExecutable]
//   - [MLModelConfiguration.TrainWithMLCompute]
//   - [MLModelConfiguration.SetTrainWithMLCompute]
//   - [MLModelConfiguration.UsePrecompiledE5Bundle]
//   - [MLModelConfiguration.SetUsePrecompiledE5Bundle]
//   - [MLModelConfiguration.UsePreloadedKey]
//   - [MLModelConfiguration.SetUsePreloadedKey]
//   - [MLModelConfiguration.UseWatchSPIForScribble]
//   - [MLModelConfiguration.SetUseWatchSPIForScribble]
type MLModelConfiguration struct {
	publicapi.MLModelConfiguration
}

var _ publicapi.IMLModelConfiguration = MLModelConfiguration{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) BnnsGraphBackendUsageToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("bnnsGraphBackendUsageToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ComputeUnitsToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("computeUnitsToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ExperimentalMLE5EngineUsageToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("experimentalMLE5EngineUsageToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ExperimentalMLProgramEncryptedCacheUsageToString(string_ int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("experimentalMLProgramEncryptedCacheUsageToString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) IsEqualToModelConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isEqualToModelConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) NeuralEngineCompilerOptions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("neuralEngineCompilerOptions"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) UsesCompileTimeMPSGraphTypeInferenceForModelVersion(version objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("usesCompileTimeMPSGraphTypeInferenceForModelVersion:"), version)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) InitWithComputeUnits(units int64) publicapi.MLModelConfiguration {
	rv := objc.SendIfResponds[publicapi.MLModelConfiguration](m.ID, objc.Sel("initWithComputeUnits:"), units)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelConfigurationClass MLModelConfigurationClass) DefaultConfiguration() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelConfigurationClass.class), objc.Sel("defaultConfiguration"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelConfigurationClass MLModelConfigurationClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelConfigurationClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) AllowBackgroundGPUCompute() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("allowBackgroundGPUCompute"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetAllowBackgroundGPUCompute(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAllowBackgroundGPUCompute:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) AllowBackgroundGPUComputeSetting() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("allowBackgroundGPUComputeSetting"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetAllowBackgroundGPUComputeSetting(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAllowBackgroundGPUComputeSetting:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) AllowFloat16AccumulationOnGPU() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("allowFloat16AccumulationOnGPU"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetAllowFloat16AccumulationOnGPU(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAllowFloat16AccumulationOnGPU:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) AllowsInstrumentation() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("allowsInstrumentation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetAllowsInstrumentation(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setAllowsInstrumentation:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) E5rtComputeDeviceTypeMask() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("e5rtComputeDeviceTypeMask"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetE5rtComputeDeviceTypeMask(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setE5rtComputeDeviceTypeMask:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) E5rtCustomANECompilerOptions() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("e5rtCustomANECompilerOptions"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetE5rtCustomANECompilerOptions(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setE5rtCustomANECompilerOptions:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) E5rtDynamicCallableFunctions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("e5rtDynamicCallableFunctions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetE5rtDynamicCallableFunctions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setE5rtDynamicCallableFunctions:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) E5rtMutableMILWeightURLs() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("e5rtMutableMILWeightURLs"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetE5rtMutableMILWeightURLs(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setE5rtMutableMILWeightURLs:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) EnableTestVectorMode() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("enableTestVectorMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetEnableTestVectorMode(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEnableTestVectorMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ExperimentalMLE5BNNSGraphBackendUsage() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("experimentalMLE5BNNSGraphBackendUsage"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetExperimentalMLE5BNNSGraphBackendUsage(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setExperimentalMLE5BNNSGraphBackendUsage:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ExperimentalMLE5BNNSGraphBackendUsageMultiSegment() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("experimentalMLE5BNNSGraphBackendUsageMultiSegment"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetExperimentalMLE5BNNSGraphBackendUsageMultiSegment(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setExperimentalMLE5BNNSGraphBackendUsageMultiSegment:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ExperimentalMLE5EngineUsage() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("experimentalMLE5EngineUsage"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetExperimentalMLE5EngineUsage(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setExperimentalMLE5EngineUsage:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ExperimentalMLProgramEncryptedCacheUsage() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("experimentalMLProgramEncryptedCacheUsage"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetExperimentalMLProgramEncryptedCacheUsage(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setExperimentalMLProgramEncryptedCacheUsage:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ParentModelName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parentModelName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetParentModelName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParentModelName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) PredictionConcurrencyHint() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("predictionConcurrencyHint"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetPredictionConcurrencyHint(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPredictionConcurrencyHint:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) PreferredMTLDevice() metal.MTLDeviceObject {
	rv := objc.SendIfResponds[metal.MTLDeviceObject](m.ID, objc.Sel("preferredMTLDevice"))
	return metal.MTLDeviceObject(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetPreferredMTLDevice(value metal.MTLDeviceObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPreferredMTLDevice:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) PreparesLazily() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("preparesLazily"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetPreparesLazily(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPreparesLazily:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) ProfilingOptions() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("profilingOptions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetProfilingOptions(value int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProfilingOptions:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) RootModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("rootModelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetRootModelURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setRootModelURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SerializesMILTextForDebugging() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("serializesMILTextForDebugging"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetSerializesMILTextForDebugging(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSerializesMILTextForDebugging:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SpecializationUsesMPSGraphExecutable() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("specializationUsesMPSGraphExecutable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetSpecializationUsesMPSGraphExecutable(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSpecializationUsesMPSGraphExecutable:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) TrainWithMLCompute() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("trainWithMLCompute"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetTrainWithMLCompute(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTrainWithMLCompute:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) UsePrecompiledE5Bundle() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("usePrecompiledE5Bundle"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetUsePrecompiledE5Bundle(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUsePrecompiledE5Bundle:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) UsePreloadedKey() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("usePreloadedKey"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetUsePreloadedKey(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUsePreloadedKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) UseWatchSPIForScribble() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("useWatchSPIForScribble"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModelConfiguration) SetUseWatchSPIForScribble(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUseWatchSPIForScribble:"), value)
}
