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

// The class instance for the [MLTreeEnsembleXGBoostUpdateEngine] class.
var (
	_MLTreeEnsembleXGBoostUpdateEngineClass     MLTreeEnsembleXGBoostUpdateEngineClass
	_MLTreeEnsembleXGBoostUpdateEngineClassOnce sync.Once
)

func getMLTreeEnsembleXGBoostUpdateEngineClass() MLTreeEnsembleXGBoostUpdateEngineClass {
	_MLTreeEnsembleXGBoostUpdateEngineClassOnce.Do(func() {
		_MLTreeEnsembleXGBoostUpdateEngineClass = MLTreeEnsembleXGBoostUpdateEngineClass{class: objc.GetClass("MLTreeEnsembleXGBoostUpdateEngine")}
	})
	return _MLTreeEnsembleXGBoostUpdateEngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLTreeEnsembleXGBoostUpdateEngineClass returns the class object for MLTreeEnsembleXGBoostUpdateEngine.
func GetMLTreeEnsembleXGBoostUpdateEngineClass() MLTreeEnsembleXGBoostUpdateEngineClass {
	return getMLTreeEnsembleXGBoostUpdateEngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLTreeEnsembleXGBoostUpdateEngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLTreeEnsembleXGBoostUpdateEngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLTreeEnsembleXGBoostUpdateEngineClass) Alloc() MLTreeEnsembleXGBoostUpdateEngine {
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostUpdateEngine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLTreeEnsembleXGBoostUpdateEngine.CancelUpdate]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ContinueWithUpdate]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetContinueWithUpdate]
//   - [MLTreeEnsembleXGBoostUpdateEngine.LoadParameterDescriptionsAndContainerFromConfigurationModelDescriptionError]
//   - [MLTreeEnsembleXGBoostUpdateEngine.NumDimensions]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetNumDimensions]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ParameterContainer]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetParameterContainer]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ParameterValueForKey]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ParameterValueForKeyError]
//   - [MLTreeEnsembleXGBoostUpdateEngine.Personalization]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetPersonalization]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ProgressHandlers]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetProgressHandlers]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ProgressHandlersDispatchQueue]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetProgressHandlersDispatchQueue]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ResumeUpdate]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ResumeUpdateWithParameters]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetBoosterParametersError]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SetUpdateProgressHandlersDispatchQueue]
//   - [MLTreeEnsembleXGBoostUpdateEngine.UpdateModelWithData]
//   - [MLTreeEnsembleXGBoostUpdateEngine.UpdateParameters]
//   - [MLTreeEnsembleXGBoostUpdateEngine.WriteToURLError]
//   - [MLTreeEnsembleXGBoostUpdateEngine.InitWithCompiledArchiveConfigurationError]
//   - [MLTreeEnsembleXGBoostUpdateEngine.Configuration]
//   - [MLTreeEnsembleXGBoostUpdateEngine.DebugDescription]
//   - [MLTreeEnsembleXGBoostUpdateEngine.Description]
//   - [MLTreeEnsembleXGBoostUpdateEngine.Hash]
//   - [MLTreeEnsembleXGBoostUpdateEngine.Metadata]
//   - [MLTreeEnsembleXGBoostUpdateEngine.ModelDescription]
//   - [MLTreeEnsembleXGBoostUpdateEngine.PredictionTypeForKTrace]
//   - [MLTreeEnsembleXGBoostUpdateEngine.RecordsPredictionEvent]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SignpostID]
//   - [MLTreeEnsembleXGBoostUpdateEngine.Superclass]
//   - [MLTreeEnsembleXGBoostUpdateEngine.SupportsConcurrentSubmissions]
type MLTreeEnsembleXGBoostUpdateEngine struct {
	MLTreeEnsembleXGBoostClassifier
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTreeEnsembleXGBoostUpdateEngineFromID constructs a [MLTreeEnsembleXGBoostUpdateEngine] from an objc.ID.
func MLTreeEnsembleXGBoostUpdateEngineFromID(id objc.ID) MLTreeEnsembleXGBoostUpdateEngine {
	return MLTreeEnsembleXGBoostUpdateEngine{MLTreeEnsembleXGBoostClassifier: MLTreeEnsembleXGBoostClassifierFromID(id)}
}

// Ensure MLTreeEnsembleXGBoostUpdateEngine implements IMLTreeEnsembleXGBoostUpdateEngine.
var _ IMLTreeEnsembleXGBoostUpdateEngine = MLTreeEnsembleXGBoostUpdateEngine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLTreeEnsembleXGBoostUpdateEngine] class.
//
// # Methods
//
//   - [IMLTreeEnsembleXGBoostUpdateEngine.CancelUpdate]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ContinueWithUpdate]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetContinueWithUpdate]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.LoadParameterDescriptionsAndContainerFromConfigurationModelDescriptionError]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.NumDimensions]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetNumDimensions]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ParameterContainer]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetParameterContainer]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ParameterValueForKey]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ParameterValueForKeyError]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.Personalization]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetPersonalization]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ProgressHandlers]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetProgressHandlers]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ProgressHandlersDispatchQueue]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetProgressHandlersDispatchQueue]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ResumeUpdate]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ResumeUpdateWithParameters]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetBoosterParametersError]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SetUpdateProgressHandlersDispatchQueue]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.UpdateModelWithData]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.UpdateParameters]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.WriteToURLError]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.InitWithCompiledArchiveConfigurationError]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.Configuration]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.DebugDescription]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.Description]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.Hash]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.Metadata]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.ModelDescription]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.PredictionTypeForKTrace]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.RecordsPredictionEvent]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SignpostID]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.Superclass]
//   - [IMLTreeEnsembleXGBoostUpdateEngine.SupportsConcurrentSubmissions]
type IMLTreeEnsembleXGBoostUpdateEngine interface {
	IMLTreeEnsembleXGBoostClassifier

	// Topic: Methods

	CancelUpdate()
	ContinueWithUpdate() bool
	SetContinueWithUpdate(value bool)
	LoadParameterDescriptionsAndContainerFromConfigurationModelDescriptionError(configuration objectivec.IObject, description objectivec.IObject) (objectivec.IObject, error)
	NumDimensions() uint64
	SetNumDimensions(value uint64)
	ParameterContainer() IMLParameterContainer
	SetParameterContainer(value IMLParameterContainer)
	ParameterValueForKey(key objectivec.IObject) objectivec.IObject
	ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error)
	Personalization() bool
	SetPersonalization(value bool)
	ProgressHandlers() publicapi.IMLUpdateProgressHandlers
	SetProgressHandlers(value publicapi.IMLUpdateProgressHandlers)
	ProgressHandlersDispatchQueue() objectivec.Object
	SetProgressHandlersDispatchQueue(value objectivec.Object)
	ResumeUpdate()
	ResumeUpdateWithParameters(parameters objectivec.IObject)
	SetBoosterParametersError(parameters unsafe.Pointer) (bool, error)
	SetUpdateProgressHandlersDispatchQueue(handlers objectivec.IObject, queue objectivec.IObject)
	UpdateModelWithData(data objectivec.IObject)
	UpdateParameters() objectivec.IObject
	WriteToURLError(url foundation.NSURL) (bool, error)
	InitWithCompiledArchiveConfigurationError(archive unsafe.Pointer, configuration objectivec.IObject) (MLTreeEnsembleXGBoostUpdateEngine, error)
	Configuration() publicapi.IMLModelConfiguration
	DebugDescription() string
	Description() string
	Hash() uint64
	Metadata() IMLModelMetadata
	ModelDescription() publicapi.IMLModelDescription
	PredictionTypeForKTrace() uint64
	RecordsPredictionEvent() bool
	SignpostID() uint64
	Superclass() objc.Class
	SupportsConcurrentSubmissions() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLTreeEnsembleXGBoostUpdateEngine) Init() MLTreeEnsembleXGBoostUpdateEngine {
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostUpdateEngine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLTreeEnsembleXGBoostUpdateEngine) Autorelease() MLTreeEnsembleXGBoostUpdateEngine {
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostUpdateEngine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLTreeEnsembleXGBoostUpdateEngine creates a new MLTreeEnsembleXGBoostUpdateEngine instance.
func NewMLTreeEnsembleXGBoostUpdateEngine() MLTreeEnsembleXGBoostUpdateEngine {
	class := getMLTreeEnsembleXGBoostUpdateEngineClass()
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostUpdateEngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLTreeEnsembleXGBoostUpdateEngineWithCompiledArchiveConfigurationError(archive unsafe.Pointer, configuration objectivec.IObject) (MLTreeEnsembleXGBoostUpdateEngine, error) {
	var errorPtr objc.ID
	instance := getMLTreeEnsembleXGBoostUpdateEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCompiledArchive:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLTreeEnsembleXGBoostUpdateEngine{}, &objc.UnrecognizedSelectorError{Selector: "initWithCompiledArchive:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCompiledArchive:configuration:error:"), archive, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLTreeEnsembleXGBoostUpdateEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLTreeEnsembleXGBoostUpdateEngine{}, objc.ErrInitFailed
	}
	return MLTreeEnsembleXGBoostUpdateEngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) CancelUpdate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("cancelUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) LoadParameterDescriptionsAndContainerFromConfigurationModelDescriptionError(configuration objectivec.IObject, description objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("loadParameterDescriptionsAndContainerFromConfiguration:modelDescription:error:"), configuration, description, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ParameterValueForKey(key objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterValueForKey:"), key)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterValueForKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ResumeUpdate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ResumeUpdateWithParameters(parameters objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeUpdateWithParameters:"), parameters)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetBoosterParametersError(parameters unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("setBoosterParameters:error:"), parameters, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setBoosterParameters:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetUpdateProgressHandlersDispatchQueue(handlers objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUpdateProgressHandlers:dispatchQueue:"), handlers, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) UpdateModelWithData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateModelWithData:"), data)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) UpdateParameters() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updateParameters"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) WriteToURLError(url foundation.NSURL) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("writeToURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("writeToURL:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) InitWithCompiledArchiveConfigurationError(archive unsafe.Pointer, configuration objectivec.IObject) (MLTreeEnsembleXGBoostUpdateEngine, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithCompiledArchive:configuration:error:"), archive, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLTreeEnsembleXGBoostUpdateEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLTreeEnsembleXGBoostUpdateEngineFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLTreeEnsembleXGBoostUpdateEngineClass MLTreeEnsembleXGBoostUpdateEngineClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLTreeEnsembleXGBoostUpdateEngineClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ContinueWithUpdate() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("continueWithUpdate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetContinueWithUpdate(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setContinueWithUpdate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) Metadata() IMLModelMetadata {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metadata"))
	return MLModelMetadataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) NumDimensions() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numDimensions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetNumDimensions(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumDimensions:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ParameterContainer() IMLParameterContainer {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterContainer"))
	return MLParameterContainerFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetParameterContainer(value IMLParameterContainer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParameterContainer:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) Personalization() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("personalization"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetPersonalization(value bool) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPersonalization:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) PredictionTypeForKTrace() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("predictionTypeForKTrace"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ProgressHandlers() publicapi.IMLUpdateProgressHandlers {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("progressHandlers"))
	return publicapi.MLUpdateProgressHandlersFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetProgressHandlers(value publicapi.IMLUpdateProgressHandlers) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProgressHandlers:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) ProgressHandlersDispatchQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("progressHandlersDispatchQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SetProgressHandlersDispatchQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProgressHandlersDispatchQueue:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) RecordsPredictionEvent() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("recordsPredictionEvent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("signpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostUpdateEngine) SupportsConcurrentSubmissions() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsConcurrentSubmissions"))
	return rv
}
