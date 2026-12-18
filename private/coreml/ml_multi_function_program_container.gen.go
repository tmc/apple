// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMultiFunctionProgramContainer] class.
var (
	_MLMultiFunctionProgramContainerClass     MLMultiFunctionProgramContainerClass
	_MLMultiFunctionProgramContainerClassOnce sync.Once
)

func getMLMultiFunctionProgramContainerClass() MLMultiFunctionProgramContainerClass {
	_MLMultiFunctionProgramContainerClassOnce.Do(func() {
		_MLMultiFunctionProgramContainerClass = MLMultiFunctionProgramContainerClass{class: objc.GetClass("MLMultiFunctionProgramContainer")}
	})
	return _MLMultiFunctionProgramContainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMultiFunctionProgramContainerClass returns the class object for MLMultiFunctionProgramContainer.
func GetMLMultiFunctionProgramContainerClass() MLMultiFunctionProgramContainerClass {
	return getMLMultiFunctionProgramContainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMultiFunctionProgramContainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMultiFunctionProgramContainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMultiFunctionProgramContainerClass) Alloc() MLMultiFunctionProgramContainer {
	rv := objc.SendIfResponds[MLMultiFunctionProgramContainer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLMultiFunctionProgramContainer.SetActiveFunction]
//   - [MLMultiFunctionProgramContainer.FunctionNameToInputLayersNames]
//   - [MLMultiFunctionProgramContainer.SetFunctionNameToInputLayersNames]
//   - [MLMultiFunctionProgramContainer.FunctionNameToOutputLayersNames]
//   - [MLMultiFunctionProgramContainer.SetFunctionNameToOutputLayersNames]
//   - [MLMultiFunctionProgramContainer.InitWithContainerProgramError]
type MLMultiFunctionProgramContainer struct {
	MLProgramContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMultiFunctionProgramContainerFromID constructs a [MLMultiFunctionProgramContainer] from an objc.ID.
func MLMultiFunctionProgramContainerFromID(id objc.ID) MLMultiFunctionProgramContainer {
	return MLMultiFunctionProgramContainer{MLProgramContainer: MLProgramContainerFromID(id)}
}

// Ensure MLMultiFunctionProgramContainer implements IMLMultiFunctionProgramContainer.
var _ IMLMultiFunctionProgramContainer = MLMultiFunctionProgramContainer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMultiFunctionProgramContainer] class.
//
// # Methods
//
//   - [IMLMultiFunctionProgramContainer.SetActiveFunction]
//   - [IMLMultiFunctionProgramContainer.FunctionNameToInputLayersNames]
//   - [IMLMultiFunctionProgramContainer.SetFunctionNameToInputLayersNames]
//   - [IMLMultiFunctionProgramContainer.FunctionNameToOutputLayersNames]
//   - [IMLMultiFunctionProgramContainer.SetFunctionNameToOutputLayersNames]
//   - [IMLMultiFunctionProgramContainer.InitWithContainerProgramError]
type IMLMultiFunctionProgramContainer interface {
	IMLProgramContainer

	// Topic: Methods

	SetActiveFunction(value string)
	FunctionNameToInputLayersNames() foundation.INSDictionary
	SetFunctionNameToInputLayersNames(value foundation.INSDictionary)
	FunctionNameToOutputLayersNames() foundation.INSDictionary
	SetFunctionNameToOutputLayersNames(value foundation.INSDictionary)
	InitWithContainerProgramError(container objectivec.IObject, program unsafe.Pointer) (MLMultiFunctionProgramContainer, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMultiFunctionProgramContainer) Init() MLMultiFunctionProgramContainer {
	rv := objc.SendIfResponds[MLMultiFunctionProgramContainer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMultiFunctionProgramContainer) Autorelease() MLMultiFunctionProgramContainer {
	rv := objc.SendIfResponds[MLMultiFunctionProgramContainer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMultiFunctionProgramContainer creates a new MLMultiFunctionProgramContainer instance.
func NewMLMultiFunctionProgramContainer() MLMultiFunctionProgramContainer {
	class := getMLMultiFunctionProgramContainerClass()
	rv := objc.SendIfResponds[MLMultiFunctionProgramContainer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramContainerWithContainerProgramError(container objectivec.IObject, program unsafe.Pointer) (MLMultiFunctionProgramContainer, error) {
	var errorPtr objc.ID
	instance := getMLMultiFunctionProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContainer:program:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramContainer{}, &objc.UnrecognizedSelectorError{Selector: "initWithContainer:program:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContainer:program:error:"), container, program, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLMultiFunctionProgramContainer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLMultiFunctionProgramContainer{}, objc.ErrInitFailed
	}
	return MLMultiFunctionProgramContainerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject) MLMultiFunctionProgramContainer {
	instance := getMLMultiFunctionProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:"), descriptions, description, names, name, labels, encrypted, info)
	return MLMultiFunctionProgramContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramContainerWithFeatureDescriptionsModelDescriptionOutputLayerNamesClassScoreVectorNameClassLabelsIsEncryptedModelVersionInfoCompilerVersionInfo(descriptions objectivec.IObject, description objectivec.IObject, names objectivec.IObject, name objectivec.IObject, labels objectivec.IObject, encrypted bool, info objectivec.IObject, info2 objectivec.IObject) MLMultiFunctionProgramContainer {
	instance := getMLMultiFunctionProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:modelDescription:outputLayerNames:classScoreVectorName:classLabels:isEncrypted:modelVersionInfo:compilerVersionInfo:"), descriptions, description, names, name, labels, encrypted, info, info2)
	return MLMultiFunctionProgramContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMultiFunctionProgramContainerWithFilePathInputLayerNamesOutputLayerNamesParameters(path objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, parameters objectivec.IObject) MLMultiFunctionProgramContainer {
	instance := getMLMultiFunctionProgramContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMultiFunctionProgramContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFilePath:inputLayerNames:outputLayerNames:parameters:"), path, names, names2, parameters)
	return MLMultiFunctionProgramContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramContainer) InitWithContainerProgramError(container objectivec.IObject, program unsafe.Pointer) (MLMultiFunctionProgramContainer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithContainer:program:error:"), container, program, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLMultiFunctionProgramContainer{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLMultiFunctionProgramContainerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetActiveFunction sets the activeFunction property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/CoreML/MLMultiFunctionProgramContainer/activeFunction
func (m MLMultiFunctionProgramContainer) SetActiveFunction(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setActiveFunction:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramContainer) FunctionNameToInputLayersNames() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionNameToInputLayersNames"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramContainer) SetFunctionNameToInputLayersNames(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFunctionNameToInputLayersNames:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramContainer) FunctionNameToOutputLayersNames() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("functionNameToOutputLayersNames"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMultiFunctionProgramContainer) SetFunctionNameToOutputLayersNames(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setFunctionNameToOutputLayersNames:"), value)
}
