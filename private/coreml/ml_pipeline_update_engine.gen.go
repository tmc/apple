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

// The class instance for the [MLPipelineUpdateEngine] class.
var (
	_MLPipelineUpdateEngineClass     MLPipelineUpdateEngineClass
	_MLPipelineUpdateEngineClassOnce sync.Once
)

func getMLPipelineUpdateEngineClass() MLPipelineUpdateEngineClass {
	_MLPipelineUpdateEngineClassOnce.Do(func() {
		_MLPipelineUpdateEngineClass = MLPipelineUpdateEngineClass{class: objc.GetClass("MLPipelineUpdateEngine")}
	})
	return _MLPipelineUpdateEngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPipelineUpdateEngineClass returns the class object for MLPipelineUpdateEngine.
func GetMLPipelineUpdateEngineClass() MLPipelineUpdateEngineClass {
	return getMLPipelineUpdateEngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineUpdateEngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPipelineUpdateEngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPipelineUpdateEngineClass) Alloc() MLPipelineUpdateEngine {
	rv := objc.SendIfResponds[MLPipelineUpdateEngine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPipelineUpdateEngine.CancelUpdate]
//   - [MLPipelineUpdateEngine.DispatchQueue]
//   - [MLPipelineUpdateEngine.SetDispatchQueue]
//   - [MLPipelineUpdateEngine.ParameterValueForKeyError]
//   - [MLPipelineUpdateEngine.ProgressHandlers]
//   - [MLPipelineUpdateEngine.SetProgressHandlers]
//   - [MLPipelineUpdateEngine.ResumeUpdate]
//   - [MLPipelineUpdateEngine.ResumeUpdateWithParameters]
//   - [MLPipelineUpdateEngine.SetUpdateProgressHandlersDispatchQueue]
//   - [MLPipelineUpdateEngine.UpdateModelWithData]
//   - [MLPipelineUpdateEngine.WriteToURLError]
//   - [MLPipelineUpdateEngine.InitFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError]
//   - [MLPipelineUpdateEngine.Configuration]
//   - [MLPipelineUpdateEngine.DebugDescription]
//   - [MLPipelineUpdateEngine.Description]
//   - [MLPipelineUpdateEngine.Hash]
//   - [MLPipelineUpdateEngine.Metadata]
//   - [MLPipelineUpdateEngine.ModelDescription]
//   - [MLPipelineUpdateEngine.PredictionTypeForKTrace]
//   - [MLPipelineUpdateEngine.RecordsPredictionEvent]
//   - [MLPipelineUpdateEngine.SignpostID]
//   - [MLPipelineUpdateEngine.Superclass]
//   - [MLPipelineUpdateEngine.SupportsConcurrentSubmissions]
type MLPipelineUpdateEngine struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineUpdateEngineFromID constructs a [MLPipelineUpdateEngine] from an objc.ID.
func MLPipelineUpdateEngineFromID(id objc.ID) MLPipelineUpdateEngine {
	return MLPipelineUpdateEngine{objectivec.Object{ID: id}}
}

// NOTE: MLPipelineUpdateEngine embeds objectivec.Object because the parent type is
// unavailable, but IMLPipelineUpdateEngine embeds IMLPipeline, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPipelineUpdateEngine] class.
//
// # Methods
//
//   - [IMLPipelineUpdateEngine.CancelUpdate]
//   - [IMLPipelineUpdateEngine.DispatchQueue]
//   - [IMLPipelineUpdateEngine.SetDispatchQueue]
//   - [IMLPipelineUpdateEngine.ParameterValueForKeyError]
//   - [IMLPipelineUpdateEngine.ProgressHandlers]
//   - [IMLPipelineUpdateEngine.SetProgressHandlers]
//   - [IMLPipelineUpdateEngine.ResumeUpdate]
//   - [IMLPipelineUpdateEngine.ResumeUpdateWithParameters]
//   - [IMLPipelineUpdateEngine.SetUpdateProgressHandlersDispatchQueue]
//   - [IMLPipelineUpdateEngine.UpdateModelWithData]
//   - [IMLPipelineUpdateEngine.WriteToURLError]
//   - [IMLPipelineUpdateEngine.InitFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError]
//   - [IMLPipelineUpdateEngine.Configuration]
//   - [IMLPipelineUpdateEngine.DebugDescription]
//   - [IMLPipelineUpdateEngine.Description]
//   - [IMLPipelineUpdateEngine.Hash]
//   - [IMLPipelineUpdateEngine.Metadata]
//   - [IMLPipelineUpdateEngine.ModelDescription]
//   - [IMLPipelineUpdateEngine.PredictionTypeForKTrace]
//   - [IMLPipelineUpdateEngine.RecordsPredictionEvent]
//   - [IMLPipelineUpdateEngine.SignpostID]
//   - [IMLPipelineUpdateEngine.Superclass]
//   - [IMLPipelineUpdateEngine.SupportsConcurrentSubmissions]
type IMLPipelineUpdateEngine interface {
	IMLPipeline

	// Topic: Methods

	CancelUpdate()
	DispatchQueue() objectivec.Object
	SetDispatchQueue(value objectivec.Object)
	ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error)
	ProgressHandlers() publicapi.IMLUpdateProgressHandlers
	SetProgressHandlers(value publicapi.IMLUpdateProgressHandlers)
	ResumeUpdate()
	ResumeUpdateWithParameters(parameters objectivec.IObject)
	SetUpdateProgressHandlersDispatchQueue(handlers objectivec.IObject, queue objectivec.IObject)
	UpdateModelWithData(data objectivec.IObject)
	WriteToURLError(url foundation.NSURL) (bool, error)
	InitFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (MLPipelineUpdateEngine, error)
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
func (m MLPipelineUpdateEngine) Init() MLPipelineUpdateEngine {
	rv := objc.SendIfResponds[MLPipelineUpdateEngine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPipelineUpdateEngine) Autorelease() MLPipelineUpdateEngine {
	rv := objc.SendIfResponds[MLPipelineUpdateEngine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPipelineUpdateEngine creates a new MLPipelineUpdateEngine instance.
func NewMLPipelineUpdateEngine() MLPipelineUpdateEngine {
	class := getMLPipelineUpdateEngineClass()
	rv := objc.SendIfResponds[MLPipelineUpdateEngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPipelineUpdateEngineFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (MLPipelineUpdateEngine, error) {
	var errorPtr objc.ID
	instance := getMLPipelineUpdateEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPipelineUpdateEngine{}, &objc.UnrecognizedSelectorError{Selector: "initFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLPipelineUpdateEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLPipelineUpdateEngine{}, objc.ErrInitFailed
	}
	return MLPipelineUpdateEngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) CancelUpdate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("cancelUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) ParameterValueForKeyError(key objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterValueForKey:error:"), key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) ResumeUpdate() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeUpdate"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) ResumeUpdateWithParameters(parameters objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("resumeUpdateWithParameters:"), parameters)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) SetUpdateProgressHandlersDispatchQueue(handlers objectivec.IObject, queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUpdateProgressHandlers:dispatchQueue:"), handlers, queue)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) UpdateModelWithData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("updateModelWithData:"), data)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) WriteToURLError(url foundation.NSURL) (bool, error) {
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
func (m MLPipelineUpdateEngine) InitFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (MLPipelineUpdateEngine, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLPipelineUpdateEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLPipelineUpdateEngineFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPipelineUpdateEngineClass MLPipelineUpdateEngineClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPipelineUpdateEngineClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) DispatchQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dispatchQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) SetDispatchQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDispatchQueue:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) Metadata() IMLModelMetadata {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metadata"))
	return MLModelMetadataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) PredictionTypeForKTrace() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("predictionTypeForKTrace"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) ProgressHandlers() publicapi.IMLUpdateProgressHandlers {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("progressHandlers"))
	return publicapi.MLUpdateProgressHandlersFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) SetProgressHandlers(value publicapi.IMLUpdateProgressHandlers) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProgressHandlers:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) RecordsPredictionEvent() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("recordsPredictionEvent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("signpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineUpdateEngine) SupportsConcurrentSubmissions() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsConcurrentSubmissions"))
	return rv
}
