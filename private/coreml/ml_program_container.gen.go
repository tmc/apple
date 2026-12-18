// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProgramContainer] class.
var (
	_MLProgramContainerClass     MLProgramContainerClass
	_MLProgramContainerClassOnce sync.Once
)

func getMLProgramContainerClass() MLProgramContainerClass {
	_MLProgramContainerClassOnce.Do(func() {
		_MLProgramContainerClass = MLProgramContainerClass{class: objc.GetClass("MLProgramContainer")}
	})
	return _MLProgramContainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProgramContainerClass returns the class object for MLProgramContainer.
func GetMLProgramContainerClass() MLProgramContainerClass {
	return getMLProgramContainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramContainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProgramContainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProgramContainerClass) Alloc() MLProgramContainer {
	rv := objc.SendIfResponds[MLProgramContainer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramContainer struct {
	MLNeuralNetworkContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramContainerFromID constructs a [MLProgramContainer] from an objc.ID.
func MLProgramContainerFromID(id objc.ID) MLProgramContainer {
	return MLProgramContainer{MLNeuralNetworkContainer: MLNeuralNetworkContainerFromID(id)}
}

// Ensure MLProgramContainer implements IMLProgramContainer.
var _ IMLProgramContainer = MLProgramContainer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProgramContainer] class.
type IMLProgramContainer interface {
	IMLNeuralNetworkContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProgramContainer) Init() MLProgramContainer {
	rv := objc.SendIfResponds[MLProgramContainer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProgramContainer) Autorelease() MLProgramContainer {
	rv := objc.SendIfResponds[MLProgramContainer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProgramContainer creates a new MLProgramContainer instance.
func NewMLProgramContainer() MLProgramContainer {
	class := getMLProgramContainerClass()
	rv := objc.SendIfResponds[MLProgramContainer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLProgramContainer {
	instance := getMLProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:"), descriptions, description, names, name, labels, encrypted, info)
	return MLProgramContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLProgramContainer {
	instance := getMLProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:"), descriptions, description, names, name, labels, encrypted, info, info2)
	return MLProgramContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLProgramContainer {
	instance := getMLProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:"), path, names, names2, parameters)
	return MLProgramContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLProgramContainerClass MLProgramContainerClass) PopulateInputNameToShapeMapFromContainerForFunctionProgramWithValidationError(map_ unsafe.Pointer, container objectivec.IObject, function unsafe.Pointer, program unsafe.Pointer, validation bool) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLProgramContainerClass.class), objc.Sel("populateInputNameToShapeMap:fromContainer:forFunction:program:withValidation:error:"), map_, container, function, program, validation, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("populateInputNameToShapeMap:fromContainer:forFunction:program:withValidation:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLProgramContainerClass MLProgramContainerClass) UpdateOptionalDefaultValueParametersInContainerUsingProgramFunctionNameModelDescription(container objectivec.IObject, program unsafe.Pointer, name objectivec.IObject, description objectivec.IObject) {
	objc.SendIfResponds[struct{}](objc.ID(_MLProgramContainerClass.class), objc.Sel("updateOptionalDefaultValueParametersInContainer:usingProgram:functionName:modelDescription:"), container, program, name, description)
}
