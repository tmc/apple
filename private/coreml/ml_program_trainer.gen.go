// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProgramTrainer] class.
var (
	_MLProgramTrainerClass     MLProgramTrainerClass
	_MLProgramTrainerClassOnce sync.Once
)

func getMLProgramTrainerClass() MLProgramTrainerClass {
	_MLProgramTrainerClassOnce.Do(func() {
		_MLProgramTrainerClass = MLProgramTrainerClass{class: objc.GetClass("MLProgramTrainer")}
	})
	return _MLProgramTrainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProgramTrainerClass returns the class object for MLProgramTrainer.
func GetMLProgramTrainerClass() MLProgramTrainerClass {
	return getMLProgramTrainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramTrainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProgramTrainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProgramTrainerClass) Alloc() MLProgramTrainer {
	rv := objc.SendIfResponds[MLProgramTrainer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLProgramTrainer.AttachLearningRateToFeatures]
//   - [MLProgramTrainer.Context]
//   - [MLProgramTrainer.SetContext]
//   - [MLProgramTrainer.CopyCurrentTrainingDelta]
//   - [MLProgramTrainer.CurrentUpdatedWeights]
//   - [MLProgramTrainer.SetCurrentUpdatedWeights]
//   - [MLProgramTrainer.EvaluateUsingTestDataError]
//   - [MLProgramTrainer.EvaluateUsingTestDataEvaluationMetricNamesError]
//   - [MLProgramTrainer.EvaluateUsingTestDataEvaluationMetricNamesEvaluateOnTrainFunctionError]
//   - [MLProgramTrainer.Evaluator]
//   - [MLProgramTrainer.SetEvaluator]
//   - [MLProgramTrainer.FlattenFeaturesOrderedFeatures]
//   - [MLProgramTrainer.InferenceModel]
//   - [MLProgramTrainer.LearningRate]
//   - [MLProgramTrainer.SetLearningRate]
//   - [MLProgramTrainer.OrderedTrainableWeightsNames]
//   - [MLProgramTrainer.Program]
//   - [MLProgramTrainer.SetProgram]
//   - [MLProgramTrainer.TrainUsingTrainingDataError]
//   - [MLProgramTrainer.TrainUsingTrainingDataEvaluationMetricNamesError]
//   - [MLProgramTrainer.InitWithProgramLearningRateError]
type MLProgramTrainer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramTrainerFromID constructs a [MLProgramTrainer] from an objc.ID.
func MLProgramTrainerFromID(id objc.ID) MLProgramTrainer {
	return MLProgramTrainer{objectivec.Object{ID: id}}
}

// Ensure MLProgramTrainer implements IMLProgramTrainer.
var _ IMLProgramTrainer = MLProgramTrainer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProgramTrainer] class.
//
// # Methods
//
//   - [IMLProgramTrainer.AttachLearningRateToFeatures]
//   - [IMLProgramTrainer.Context]
//   - [IMLProgramTrainer.SetContext]
//   - [IMLProgramTrainer.CopyCurrentTrainingDelta]
//   - [IMLProgramTrainer.CurrentUpdatedWeights]
//   - [IMLProgramTrainer.SetCurrentUpdatedWeights]
//   - [IMLProgramTrainer.EvaluateUsingTestDataError]
//   - [IMLProgramTrainer.EvaluateUsingTestDataEvaluationMetricNamesError]
//   - [IMLProgramTrainer.EvaluateUsingTestDataEvaluationMetricNamesEvaluateOnTrainFunctionError]
//   - [IMLProgramTrainer.Evaluator]
//   - [IMLProgramTrainer.SetEvaluator]
//   - [IMLProgramTrainer.FlattenFeaturesOrderedFeatures]
//   - [IMLProgramTrainer.InferenceModel]
//   - [IMLProgramTrainer.LearningRate]
//   - [IMLProgramTrainer.SetLearningRate]
//   - [IMLProgramTrainer.OrderedTrainableWeightsNames]
//   - [IMLProgramTrainer.Program]
//   - [IMLProgramTrainer.SetProgram]
//   - [IMLProgramTrainer.TrainUsingTrainingDataError]
//   - [IMLProgramTrainer.TrainUsingTrainingDataEvaluationMetricNamesError]
//   - [IMLProgramTrainer.InitWithProgramLearningRateError]
type IMLProgramTrainer interface {
	objectivec.IObject

	// Topic: Methods

	AttachLearningRateToFeatures(features objectivec.IObject) objectivec.IObject
	Context() IMLProgramContext
	SetContext(value IMLProgramContext)
	CopyCurrentTrainingDelta() objectivec.IObject
	CurrentUpdatedWeights() unsafe.Pointer
	SetCurrentUpdatedWeights(value unsafe.Pointer)
	EvaluateUsingTestDataError(data objectivec.IObject) (objectivec.IObject, error)
	EvaluateUsingTestDataEvaluationMetricNamesError(data objectivec.IObject, names objectivec.IObject) (objectivec.IObject, error)
	EvaluateUsingTestDataEvaluationMetricNamesEvaluateOnTrainFunctionError(data objectivec.IObject, names objectivec.IObject, function bool) (objectivec.IObject, error)
	Evaluator() IMLProgramEvaluator
	SetEvaluator(value IMLProgramEvaluator)
	FlattenFeaturesOrderedFeatures(features objectivec.IObject, features2 objectivec.IObject) objectivec.IObject
	InferenceModel() unsafe.Pointer
	LearningRate() float64
	SetLearningRate(value float64)
	OrderedTrainableWeightsNames() objectivec.IObject
	Program() unsafe.Pointer
	SetProgram(value unsafe.Pointer)
	TrainUsingTrainingDataError(data objectivec.IObject) (objectivec.IObject, error)
	TrainUsingTrainingDataEvaluationMetricNamesError(data objectivec.IObject, names objectivec.IObject) (objectivec.IObject, error)
	InitWithProgramLearningRateError(program objectivec.IObject, rate float64) (MLProgramTrainer, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProgramTrainer) Init() MLProgramTrainer {
	rv := objc.SendIfResponds[MLProgramTrainer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProgramTrainer) Autorelease() MLProgramTrainer {
	rv := objc.SendIfResponds[MLProgramTrainer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProgramTrainer creates a new MLProgramTrainer instance.
func NewMLProgramTrainer() MLProgramTrainer {
	class := getMLProgramTrainerClass()
	rv := objc.SendIfResponds[MLProgramTrainer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramTrainerWithProgramLearningRateError(program objectivec.IObject, rate float64) (MLProgramTrainer, error) {
	var errorPtr objc.ID
	instance := getMLProgramTrainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithProgram:learningRate:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramTrainer{}, &objc.UnrecognizedSelectorError{Selector: "initWithProgram:learningRate:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithProgram:learningRate:error:"), program, rate, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLProgramTrainer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLProgramTrainer{}, objc.ErrInitFailed
	}
	return MLProgramTrainerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) AttachLearningRateToFeatures(features objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("attachLearningRateToFeatures:"), features)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) CopyCurrentTrainingDelta() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("copyCurrentTrainingDelta"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) EvaluateUsingTestDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("evaluateUsingTestData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) EvaluateUsingTestDataEvaluationMetricNamesError(data objectivec.IObject, names objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("evaluateUsingTestData:evaluationMetricNames:error:"), data, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) EvaluateUsingTestDataEvaluationMetricNamesEvaluateOnTrainFunctionError(data objectivec.IObject, names objectivec.IObject, function bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("evaluateUsingTestData:evaluationMetricNames:evaluateOnTrainFunction:error:"), data, names, function, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) FlattenFeaturesOrderedFeatures(features objectivec.IObject, features2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("flattenFeatures:orderedFeatures:"), features, features2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) OrderedTrainableWeightsNames() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("orderedTrainableWeightsNames"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) TrainUsingTrainingDataError(data objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("trainUsingTrainingData:error:"), data, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) TrainUsingTrainingDataEvaluationMetricNamesError(data objectivec.IObject, names objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("trainUsingTrainingData:evaluationMetricNames:error:"), data, names, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) InitWithProgramLearningRateError(program objectivec.IObject, rate float64) (MLProgramTrainer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithProgram:learningRate:error:"), program, rate, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLProgramTrainer{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLProgramTrainerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) Context() IMLProgramContext {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("context"))
	return MLProgramContextFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) SetContext(value IMLProgramContext) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setContext:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) CurrentUpdatedWeights() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("currentUpdatedWeights"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) SetCurrentUpdatedWeights(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCurrentUpdatedWeights:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) Evaluator() IMLProgramEvaluator {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("evaluator"))
	return MLProgramEvaluatorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) SetEvaluator(value IMLProgramEvaluator) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEvaluator:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) InferenceModel() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("inferenceModel"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) LearningRate() float64 {
	rv := objc.SendIfResponds[float64](m.ID, objc.Sel("learningRate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) SetLearningRate(value float64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLearningRate:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) Program() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("program"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLProgramTrainer) SetProgram(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setProgram:"), value)
}
