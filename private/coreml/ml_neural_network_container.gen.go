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

// The class instance for the [MLNeuralNetworkContainer] class.
var (
	_MLNeuralNetworkContainerClass     MLNeuralNetworkContainerClass
	_MLNeuralNetworkContainerClassOnce sync.Once
)

func getMLNeuralNetworkContainerClass() MLNeuralNetworkContainerClass {
	_MLNeuralNetworkContainerClassOnce.Do(func() {
		_MLNeuralNetworkContainerClass = MLNeuralNetworkContainerClass{class: objc.GetClass("MLNeuralNetworkContainer")}
	})
	return _MLNeuralNetworkContainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkContainerClass returns the class object for MLNeuralNetworkContainer.
func GetMLNeuralNetworkContainerClass() MLNeuralNetworkContainerClass {
	return getMLNeuralNetworkContainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkContainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkContainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkContainerClass) Alloc() MLNeuralNetworkContainer {
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNeuralNetworkContainer.ActiveFunction]
//   - [MLNeuralNetworkContainer.ClassLabels]
//   - [MLNeuralNetworkContainer.SetClassLabels]
//   - [MLNeuralNetworkContainer.ClassScoreVectorName]
//   - [MLNeuralNetworkContainer.SetClassScoreVectorName]
//   - [MLNeuralNetworkContainer.CompilerOutput]
//   - [MLNeuralNetworkContainer.SetCompilerOutput]
//   - [MLNeuralNetworkContainer.CompilerVersionInfo]
//   - [MLNeuralNetworkContainer.SetCompilerVersionInfo]
//   - [MLNeuralNetworkContainer.ConfigurationList]
//   - [MLNeuralNetworkContainer.SetConfigurationList]
//   - [MLNeuralNetworkContainer.Engine]
//   - [MLNeuralNetworkContainer.SetEngine]
//   - [MLNeuralNetworkContainer.HasBidirectionalLayer]
//   - [MLNeuralNetworkContainer.SetHasBidirectionalLayer]
//   - [MLNeuralNetworkContainer.HasDynamicLayer]
//   - [MLNeuralNetworkContainer.SetHasDynamicLayer]
//   - [MLNeuralNetworkContainer.HasOptionalInputSequenceConcat]
//   - [MLNeuralNetworkContainer.SetHasOptionalInputSequenceConcat]
//   - [MLNeuralNetworkContainer.ImageParameters]
//   - [MLNeuralNetworkContainer.SetImageParameters]
//   - [MLNeuralNetworkContainer.ImagePreprocessingParams]
//   - [MLNeuralNetworkContainer.SetImagePreprocessingParams]
//   - [MLNeuralNetworkContainer.InputDescription]
//   - [MLNeuralNetworkContainer.SetInputDescription]
//   - [MLNeuralNetworkContainer.InputLayerNames]
//   - [MLNeuralNetworkContainer.SetInputLayerNames]
//   - [MLNeuralNetworkContainer.ModelDescription]
//   - [MLNeuralNetworkContainer.ModelFilePath]
//   - [MLNeuralNetworkContainer.SetModelFilePath]
//   - [MLNeuralNetworkContainer.ModelIsEncrypted]
//   - [MLNeuralNetworkContainer.SetModelIsEncrypted]
//   - [MLNeuralNetworkContainer.ModelIsMIL]
//   - [MLNeuralNetworkContainer.SetModelIsMIL]
//   - [MLNeuralNetworkContainer.ModelIsTrainingProgram]
//   - [MLNeuralNetworkContainer.SetModelIsTrainingProgram]
//   - [MLNeuralNetworkContainer.ModelVersionInfo]
//   - [MLNeuralNetworkContainer.SetModelVersionInfo]
//   - [MLNeuralNetworkContainer.Name]
//   - [MLNeuralNetworkContainer.SetName]
//   - [MLNeuralNetworkContainer.NdArrayInterpretation]
//   - [MLNeuralNetworkContainer.SetNdArrayInterpretation]
//   - [MLNeuralNetworkContainer.OptionalInputDefaultValues]
//   - [MLNeuralNetworkContainer.SetOptionalInputDefaultValues]
//   - [MLNeuralNetworkContainer.OptionalInputTypes]
//   - [MLNeuralNetworkContainer.SetOptionalInputTypes]
//   - [MLNeuralNetworkContainer.OutputDescription]
//   - [MLNeuralNetworkContainer.SetOutputDescription]
//   - [MLNeuralNetworkContainer.OutputLayerNames]
//   - [MLNeuralNetworkContainer.SetOutputLayerNames]
//   - [MLNeuralNetworkContainer.Precision]
//   - [MLNeuralNetworkContainer.SetPrecision]
//   - [MLNeuralNetworkContainer.UpdatableModelCompiledParams]
//   - [MLNeuralNetworkContainer.SetUpdatableModelCompiledParams]
//   - [MLNeuralNetworkContainer.InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo]
//   - [MLNeuralNetworkContainer.InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo]
//   - [MLNeuralNetworkContainer.InitWithFilePathInputLayerNamesOutputLayerNamesParameters]
type MLNeuralNetworkContainer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkContainerFromID constructs a [MLNeuralNetworkContainer] from an objc.ID.
func MLNeuralNetworkContainerFromID(id objc.ID) MLNeuralNetworkContainer {
	return MLNeuralNetworkContainer{objectivec.Object{ID: id}}
}

// Ensure MLNeuralNetworkContainer implements IMLNeuralNetworkContainer.
var _ IMLNeuralNetworkContainer = MLNeuralNetworkContainer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkContainer] class.
//
// # Methods
//
//   - [IMLNeuralNetworkContainer.ActiveFunction]
//   - [IMLNeuralNetworkContainer.ClassLabels]
//   - [IMLNeuralNetworkContainer.SetClassLabels]
//   - [IMLNeuralNetworkContainer.ClassScoreVectorName]
//   - [IMLNeuralNetworkContainer.SetClassScoreVectorName]
//   - [IMLNeuralNetworkContainer.CompilerOutput]
//   - [IMLNeuralNetworkContainer.SetCompilerOutput]
//   - [IMLNeuralNetworkContainer.CompilerVersionInfo]
//   - [IMLNeuralNetworkContainer.SetCompilerVersionInfo]
//   - [IMLNeuralNetworkContainer.ConfigurationList]
//   - [IMLNeuralNetworkContainer.SetConfigurationList]
//   - [IMLNeuralNetworkContainer.Engine]
//   - [IMLNeuralNetworkContainer.SetEngine]
//   - [IMLNeuralNetworkContainer.HasBidirectionalLayer]
//   - [IMLNeuralNetworkContainer.SetHasBidirectionalLayer]
//   - [IMLNeuralNetworkContainer.HasDynamicLayer]
//   - [IMLNeuralNetworkContainer.SetHasDynamicLayer]
//   - [IMLNeuralNetworkContainer.HasOptionalInputSequenceConcat]
//   - [IMLNeuralNetworkContainer.SetHasOptionalInputSequenceConcat]
//   - [IMLNeuralNetworkContainer.ImageParameters]
//   - [IMLNeuralNetworkContainer.SetImageParameters]
//   - [IMLNeuralNetworkContainer.ImagePreprocessingParams]
//   - [IMLNeuralNetworkContainer.SetImagePreprocessingParams]
//   - [IMLNeuralNetworkContainer.InputDescription]
//   - [IMLNeuralNetworkContainer.SetInputDescription]
//   - [IMLNeuralNetworkContainer.InputLayerNames]
//   - [IMLNeuralNetworkContainer.SetInputLayerNames]
//   - [IMLNeuralNetworkContainer.ModelDescription]
//   - [IMLNeuralNetworkContainer.ModelFilePath]
//   - [IMLNeuralNetworkContainer.SetModelFilePath]
//   - [IMLNeuralNetworkContainer.ModelIsEncrypted]
//   - [IMLNeuralNetworkContainer.SetModelIsEncrypted]
//   - [IMLNeuralNetworkContainer.ModelIsMIL]
//   - [IMLNeuralNetworkContainer.SetModelIsMIL]
//   - [IMLNeuralNetworkContainer.ModelIsTrainingProgram]
//   - [IMLNeuralNetworkContainer.SetModelIsTrainingProgram]
//   - [IMLNeuralNetworkContainer.ModelVersionInfo]
//   - [IMLNeuralNetworkContainer.SetModelVersionInfo]
//   - [IMLNeuralNetworkContainer.Name]
//   - [IMLNeuralNetworkContainer.SetName]
//   - [IMLNeuralNetworkContainer.NdArrayInterpretation]
//   - [IMLNeuralNetworkContainer.SetNdArrayInterpretation]
//   - [IMLNeuralNetworkContainer.OptionalInputDefaultValues]
//   - [IMLNeuralNetworkContainer.SetOptionalInputDefaultValues]
//   - [IMLNeuralNetworkContainer.OptionalInputTypes]
//   - [IMLNeuralNetworkContainer.SetOptionalInputTypes]
//   - [IMLNeuralNetworkContainer.OutputDescription]
//   - [IMLNeuralNetworkContainer.SetOutputDescription]
//   - [IMLNeuralNetworkContainer.OutputLayerNames]
//   - [IMLNeuralNetworkContainer.SetOutputLayerNames]
//   - [IMLNeuralNetworkContainer.Precision]
//   - [IMLNeuralNetworkContainer.SetPrecision]
//   - [IMLNeuralNetworkContainer.UpdatableModelCompiledParams]
//   - [IMLNeuralNetworkContainer.SetUpdatableModelCompiledParams]
//   - [IMLNeuralNetworkContainer.InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo]
//   - [IMLNeuralNetworkContainer.InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo]
//   - [IMLNeuralNetworkContainer.InitWithFilePathInputLayerNamesOutputLayerNamesParameters]
type IMLNeuralNetworkContainer interface {
	objectivec.IObject

	// Topic: Methods

	ActiveFunction() string
	ClassLabels() foundation.INSArray
	SetClassLabels(value foundation.INSArray)
	ClassScoreVectorName() string
	SetClassScoreVectorName(value string)
	CompilerOutput() IMLCompilerNeuralNetworkOutput
	SetCompilerOutput(value IMLCompilerNeuralNetworkOutput)
	CompilerVersionInfo() IMLVersionInfo
	SetCompilerVersionInfo(value IMLVersionInfo)
	ConfigurationList() foundation.INSArray
	SetConfigurationList(value foundation.INSArray)
	Engine() int32
	SetEngine(value int32)
	HasBidirectionalLayer() bool
	SetHasBidirectionalLayer(value bool)
	HasDynamicLayer() bool
	SetHasDynamicLayer(value bool)
	HasOptionalInputSequenceConcat() bool
	SetHasOptionalInputSequenceConcat(value bool)
	ImageParameters() foundation.INSDictionary
	SetImageParameters(value foundation.INSDictionary)
	ImagePreprocessingParams() foundation.INSDictionary
	SetImagePreprocessingParams(value foundation.INSDictionary)
	InputDescription() foundation.INSDictionary
	SetInputDescription(value foundation.INSDictionary)
	InputLayerNames() foundation.INSArray
	SetInputLayerNames(value foundation.INSArray)
	ModelDescription() publicapi.IMLModelDescription
	ModelFilePath() string
	SetModelFilePath(value string)
	ModelIsEncrypted() bool
	SetModelIsEncrypted(value bool)
	ModelIsMIL() bool
	SetModelIsMIL(value bool)
	ModelIsTrainingProgram() bool
	SetModelIsTrainingProgram(value bool)
	ModelVersionInfo() IMLVersionInfo
	SetModelVersionInfo(value IMLVersionInfo)
	Name() string
	SetName(value string)
	NdArrayInterpretation() bool
	SetNdArrayInterpretation(value bool)
	OptionalInputDefaultValues() foundation.INSDictionary
	SetOptionalInputDefaultValues(value foundation.INSDictionary)
	OptionalInputTypes() foundation.INSDictionary
	SetOptionalInputTypes(value foundation.INSDictionary)
	OutputDescription() foundation.INSDictionary
	SetOutputDescription(value foundation.INSDictionary)
	OutputLayerNames() foundation.INSArray
	SetOutputLayerNames(value foundation.INSArray)
	Precision() int32
	SetPrecision(value int32)
	UpdatableModelCompiledParams() IMLNeuralNetworksCompileTimeParams
	SetUpdatableModelCompiledParams(value IMLNeuralNetworksCompileTimeParams)
	InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLNeuralNetworkContainer
	InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLNeuralNetworkContainer
	InitWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLNeuralNetworkContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkContainer) Init() MLNeuralNetworkContainer {
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkContainer) Autorelease() MLNeuralNetworkContainer {
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkContainer creates a new MLNeuralNetworkContainer instance.
func NewMLNeuralNetworkContainer() MLNeuralNetworkContainer {
	class := getMLNeuralNetworkContainerClass()
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLNeuralNetworkContainer {
	instance := getMLNeuralNetworkContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:"), descriptions, description, names, name, labels, encrypted, info)
	return MLNeuralNetworkContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLNeuralNetworkContainer {
	instance := getMLNeuralNetworkContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:"), descriptions, description, names, name, labels, encrypted, info, info2)
	return MLNeuralNetworkContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLNeuralNetworkContainer {
	instance := getMLNeuralNetworkContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:"), path, names, names2, parameters)
	return MLNeuralNetworkContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLNeuralNetworkContainer {
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](m.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:"), descriptions, description, names, name, labels, encrypted, info)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) InitWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLNeuralNetworkContainer {
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](m.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:"), descriptions, description, names, name, labels, encrypted, info, info2)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) InitWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLNeuralNetworkContainer {
	rv := objc.SendIfResponds[MLNeuralNetworkContainer](m.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:"), path, names, names2, parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkContainerClass MLNeuralNetworkContainerClass) ContainerFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkContainerClass.class), objc.Sel("containerFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkContainerClass MLNeuralNetworkContainerClass) ContainerFromCompiledArchiveCommonFilenameModelVersionInfoCompilerVersionInfoConfigurationError(common unsafe.Pointer, filename objectivec.IObject, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkContainerClass.class), objc.Sel("containerFromCompiledArchiveCommon:filename:modelVersionInfo:compilerVersionInfo:configuration:error:"), common, filename, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNeuralNetworkContainerClass MLNeuralNetworkContainerClass) ContainerFromFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNeuralNetworkContainerClass.class), objc.Sel("containerFromFilePath:inputLayerNames:outputLayerNames:parameters:"), path, names, names2, parameters)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ActiveFunction() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("activeFunction"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ClassLabels() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classLabels"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetClassLabels(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setClassLabels:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ClassScoreVectorName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classScoreVectorName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetClassScoreVectorName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setClassScoreVectorName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) CompilerOutput() IMLCompilerNeuralNetworkOutput {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compilerOutput"))
	return MLCompilerNeuralNetworkOutputFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetCompilerOutput(value IMLCompilerNeuralNetworkOutput) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCompilerOutput:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) CompilerVersionInfo() IMLVersionInfo {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("compilerVersionInfo"))
	return MLVersionInfoFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetCompilerVersionInfo(value IMLVersionInfo) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCompilerVersionInfo:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ConfigurationList() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configurationList"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetConfigurationList(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfigurationList:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) Engine() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("engine"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetEngine(value int32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEngine:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) HasBidirectionalLayer() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasBidirectionalLayer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetHasBidirectionalLayer(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHasBidirectionalLayer:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) HasDynamicLayer() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasDynamicLayer"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetHasDynamicLayer(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHasDynamicLayer:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) HasOptionalInputSequenceConcat() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("hasOptionalInputSequenceConcat"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetHasOptionalInputSequenceConcat(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setHasOptionalInputSequenceConcat:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ImageParameters() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("imageParameters"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetImageParameters(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setImageParameters:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ImagePreprocessingParams() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("imagePreprocessingParams"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetImagePreprocessingParams(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setImagePreprocessingParams:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) InputDescription() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputDescription"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetInputDescription(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInputDescription:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) InputLayerNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("inputLayerNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetInputLayerNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setInputLayerNames:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ModelFilePath() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelFilePath"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetModelFilePath(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelFilePath:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ModelIsEncrypted() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("modelIsEncrypted"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetModelIsEncrypted(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelIsEncrypted:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ModelIsMIL() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("modelIsMIL"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetModelIsMIL(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelIsMIL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ModelIsTrainingProgram() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("modelIsTrainingProgram"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetModelIsTrainingProgram(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelIsTrainingProgram:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) ModelVersionInfo() IMLVersionInfo {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelVersionInfo"))
	return MLVersionInfoFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetModelVersionInfo(value IMLVersionInfo) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelVersionInfo:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) Name() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("name"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetName(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setName:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) NdArrayInterpretation() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("ndArrayInterpretation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetNdArrayInterpretation(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNdArrayInterpretation:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) OptionalInputDefaultValues() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optionalInputDefaultValues"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetOptionalInputDefaultValues(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOptionalInputDefaultValues:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) OptionalInputTypes() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optionalInputTypes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetOptionalInputTypes(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOptionalInputTypes:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) OutputDescription() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputDescription"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetOutputDescription(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputDescription:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) OutputLayerNames() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("outputLayerNames"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetOutputLayerNames(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setOutputLayerNames:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) Precision() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("precision"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetPrecision(value int32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPrecision:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) UpdatableModelCompiledParams() IMLNeuralNetworksCompileTimeParams {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updatableModelCompiledParams"))
	return MLNeuralNetworksCompileTimeParamsFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNeuralNetworkContainer) SetUpdatableModelCompiledParams(value IMLNeuralNetworksCompileTimeParams) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUpdatableModelCompiledParams:"), value)
}
