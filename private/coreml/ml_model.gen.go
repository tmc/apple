// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModel] class.
var (
	_MLModelClass     MLModelClass
	_MLModelClassOnce sync.Once
)

func getMLModelClass() MLModelClass {
	_MLModelClassOnce.Do(func() {
		_MLModelClass = MLModelClass{class: objc.GetClass("MLModel")}
	})
	return _MLModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelClass returns the class object for MLModel.
func GetMLModelClass() MLModelClass {
	return getMLModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModel extends [publicapi.MLModel] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLModel{MLModel: x}
//
// # Methods
//
//   - [MLModel.CancelPredictionRequest]
//   - [MLModel.DebugQuickLookObject]
//   - [MLModel.EnableInstrumentsTracing]
//   - [MLModel.EnableInstrumentsTracingIfNeeded]
//   - [MLModel.ExecutionSchedule]
//   - [MLModel.InternalEngine]
//   - [MLModel.ModelPath]
//   - [MLModel.NewRequestForModelInputFeaturesOptionsError]
//   - [MLModel.NewRequestWithInputFeaturesOptionsError]
//   - [MLModel.NewRequestWithInputFeaturesUsingStateOptionsError]
//   - [MLModel.NewStateForFeatureNamedInitializerBlock]
//   - [MLModel.NewStateWithClientBuffers]
//   - [MLModel.NextPredictionRequestID]
//   - [MLModel.ObjectBoundingBoxOutputDescription]
//   - [MLModel.PipelineOfPostVisionFeaturePrintModelsFromPipeline]
//   - [MLModel.PrepareWithCompletionHandler]
//   - [MLModel.PrepareWithConcurrencyHint]
//   - [MLModel.SetModelPathModelName]
//   - [MLModel.SubmitPredictionRequestCompletionHandler]
//   - [MLModel.Updatable]
//   - [MLModel.VectorizeInputError]
//   - [MLModel.VisionFeaturePrintInfo]
//   - [MLModel.InitDescriptionOnlyWithSpecificationConfigurationError]
//   - [MLModel.InitInterfaceAndMetadataWithCompiledArchiveError]
//   - [MLModel.InitWithConfiguration]
//   - [MLModel.InitWithDescription]
//   - [MLModel.InitWithDescriptionConfiguration]
//   - [MLModel.InitWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
//   - [MLModel.Classifier]
//   - [MLModel.SetConfiguration]
//   - [MLModel.DecryptSession]
//   - [MLModel.SetDecryptSession]
//   - [MLModel.Hash]
//   - [MLModel.Metadata]
//   - [MLModel.SetModelDescription]
//   - [MLModel.NeuralNetwork]
//   - [MLModel.Pipeline]
//   - [MLModel.PredictionEvent]
//   - [MLModel.SetPredictionEvent]
//   - [MLModel.PredictionTypeForKTrace]
//   - [MLModel.Program]
//   - [MLModel.RecordsPredictionEvent]
//   - [MLModel.Regressor]
//   - [MLModel.SignpostID]
//   - [MLModel.SetSignpostID]
//   - [MLModel.Superclass]
//   - [MLModel.SupportsConcurrentSubmissions]
//   - [MLModel.Writable]
//   - [MLModel.NewStateForFeatureNamedInitializerBlockSync]
//   - [MLModel.Prepare]
//   - [MLModel.SubmitPredictionRequest]
type MLModel struct {
	publicapi.MLModel
}

var _ publicapi.IMLModel = MLModel{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) CancelPredictionRequest(request objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("cancelPredictionRequest:"), request)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) DebugQuickLookObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugQuickLookObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) EnableInstrumentsTracing() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("enableInstrumentsTracing"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) EnableInstrumentsTracingIfNeeded() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("enableInstrumentsTracingIfNeeded"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) ExecutionSchedule() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executionSchedule"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InternalEngine() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("internalEngine"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) ModelPath() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelPath"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NewRequestForModelInputFeaturesOptionsError(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newRequestForModel:inputFeatures:options:error:"), model, features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NewRequestWithInputFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newRequestWithInputFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NewRequestWithInputFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newRequestWithInputFeatures:usingState:options:error:"), features, state, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NewStateForFeatureNamedInitializerBlock(named objectivec.IObject, block VoidHandler) objectivec.IObject {
	_block1, _cleanup1 := NewVoidBlock(block)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newStateForFeatureNamed:initializerBlock:"), named, _block1)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NewStateWithClientBuffers(buffers objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("newStateWithClientBuffers:"), buffers)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NextPredictionRequestID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("nextPredictionRequestID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) ObjectBoundingBoxOutputDescription() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("objectBoundingBoxOutputDescription"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) PipelineOfPostVisionFeaturePrintModelsFromPipeline(pipeline objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pipelineOfPostVisionFeaturePrintModelsFromPipeline:"), pipeline)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) PrepareWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("prepareWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) PrepareWithConcurrencyHint(hint int64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("prepareWithConcurrencyHint:"), hint)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SetModelPathModelName(path objectivec.IObject, name objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelPath:modelName:"), path, name)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SubmitPredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("submitPredictionRequest:completionHandler:"), request, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Updatable() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("updatable"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) VectorizeInputError(input objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("vectorizeInput:error:"), input, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) VisionFeaturePrintInfo() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("visionFeaturePrintInfo"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InitDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (publicapi.MLModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModel{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InitInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (publicapi.MLModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return publicapi.MLModel{}, foundation.NSErrorFrom(errorPtr)
	}
	return publicapi.MLModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InitWithConfiguration(configuration objectivec.IObject) publicapi.MLModel {
	rv := objc.SendIfResponds[publicapi.MLModel](m.ID, objc.Sel("initWithConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InitWithDescription(description objectivec.IObject) publicapi.MLModel {
	rv := objc.SendIfResponds[publicapi.MLModel](m.ID, objc.Sel("initWithDescription:"), description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InitWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) publicapi.MLModel {
	rv := objc.SendIfResponds[publicapi.MLModel](m.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) InitWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) publicapi.MLModel {
	rv := objc.SendIfResponds[publicapi.MLModel](m.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return rv
}

func (_MLModelClass MLModelClass) _compileModelAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("_compileModelAtURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// CompileModelAtURLOptionsError is an exported wrapper for the private method _compileModelAtURLOptionsError.
func (_MLModelClass MLModelClass) CompileModelAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_MLModelClass.class), objc.Sel("_compileModelAtURL:options:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_compileModelAtURL:options:error:"}
		return nil, err
	}
	return _MLModelClass._compileModelAtURLOptionsError(url, options)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanCompileModelAtURLOptionsError reports whether the receiver responds to the private selector _compileModelAtURL:options:error:.
func (_MLModelClass MLModelClass) CanCompileModelAtURLOptionsError() bool {
	return objc.RespondsToSelector(objc.ID(_MLModelClass.class), objc.Sel("_compileModelAtURL:options:error:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) CompileModelAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("compileModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) CompileModelWithoutAutoreleaseAtURLOptionsError(url foundation.NSURL, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("compileModelWithoutAutoreleaseAtURL:options:error:"), url, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) GenerateSignpostId() uint64 {
	rv := objc.SendIfResponds[uint64](objc.ID(_MLModelClass.class), objc.Sel("generateSignpostId"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) MaxPredictionsInFlight() int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_MLModelClass.class), objc.Sel("maxPredictionsInFlight"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) ModelWithContentsOfURLConfigurationError(url foundation.NSURL, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("modelWithContentsOfURL:configuration:error:"), url, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) ModelWithContentsOfURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("modelWithContentsOfURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) PredictionsFromLoopingOverBatchModelOptionsError(batch objectivec.IObject, model objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("predictionsFromLoopingOverBatch:model:options:error:"), batch, model, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) PredictionsFromSubbatchingBatchMaxSubbatchLengthPredictionBlockOptionsError(batch objectivec.IObject, length int64, block func(), options objectivec.IObject) (objectivec.IObject, error) {
	_block2, _cleanup2 := NewVoidBlock(block)
	defer _cleanup2()
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelClass.class), objc.Sel("predictionsFromSubbatchingBatch:maxSubbatchLength:predictionBlock:options:error:"), batch, length, objc.ID(_block2), options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelClass MLModelClass) SerializeInterfaceAndMetadataToArchiveError(metadata unsafe.Pointer, archive unsafe.Pointer) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLModelClass.class), objc.Sel("serializeInterfaceAndMetadata:toArchive:error:"), metadata, archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("serializeInterfaceAndMetadata:toArchive:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Classifier() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("classifier"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SetConfiguration(value publicapi.IMLModelConfiguration) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setConfiguration:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) DecryptSession() IMLFairPlayDecryptSession {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("decryptSession"))
	return MLFairPlayDecryptSessionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SetDecryptSession(value IMLFairPlayDecryptSession) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDecryptSession:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Metadata() IMLModelMetadata {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metadata"))
	return MLModelMetadataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SetModelDescription(value publicapi.IMLModelDescription) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelDescription:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) NeuralNetwork() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("neuralNetwork"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Pipeline() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("pipeline"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) PredictionEvent() IMLPredictionEvent {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionEvent"))
	return MLPredictionEventFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SetPredictionEvent(value IMLPredictionEvent) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPredictionEvent:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) PredictionTypeForKTrace() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("predictionTypeForKTrace"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Program() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("program"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) RecordsPredictionEvent() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("recordsPredictionEvent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Regressor() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("regressor"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("signpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SetSignpostID(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSignpostID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) SupportsConcurrentSubmissions() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsConcurrentSubmissions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLModel) Writable() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("writable"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewStateForFeatureNamedInitializerBlockSync is a synchronous wrapper around [MLModel.NewStateForFeatureNamedInitializerBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModel) NewStateForFeatureNamedInitializerBlockSync(ctx context.Context, named objectivec.IObject) error {
	done := make(chan struct{}, 1)
	m.NewStateForFeatureNamedInitializerBlock(named, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Prepare is a synchronous wrapper around [MLModel.PrepareWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModel) Prepare(ctx context.Context) error {
	done := make(chan error, 1)
	m.PrepareWithCompletionHandler(func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SubmitPredictionRequest is a synchronous wrapper around [MLModel.SubmitPredictionRequestCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLModel) SubmitPredictionRequest(ctx context.Context, request objectivec.IObject) error {
	done := make(chan error, 1)
	m.SubmitPredictionRequestCompletionHandler(request, func(err error) {
		done <- err
	})
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
