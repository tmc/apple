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

// The class instance for the [MLTreeEnsembleXGBoostClassifier] class.
var (
	_MLTreeEnsembleXGBoostClassifierClass     MLTreeEnsembleXGBoostClassifierClass
	_MLTreeEnsembleXGBoostClassifierClassOnce sync.Once
)

func getMLTreeEnsembleXGBoostClassifierClass() MLTreeEnsembleXGBoostClassifierClass {
	_MLTreeEnsembleXGBoostClassifierClassOnce.Do(func() {
		_MLTreeEnsembleXGBoostClassifierClass = MLTreeEnsembleXGBoostClassifierClass{class: objc.GetClass("MLTreeEnsembleXGBoostClassifier")}
	})
	return _MLTreeEnsembleXGBoostClassifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLTreeEnsembleXGBoostClassifierClass returns the class object for MLTreeEnsembleXGBoostClassifier.
func GetMLTreeEnsembleXGBoostClassifierClass() MLTreeEnsembleXGBoostClassifierClass {
	return getMLTreeEnsembleXGBoostClassifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLTreeEnsembleXGBoostClassifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLTreeEnsembleXGBoostClassifierClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLTreeEnsembleXGBoostClassifierClass) Alloc() MLTreeEnsembleXGBoostClassifier {
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostClassifier](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLTreeEnsembleXGBoostClassifier.BatchProviderFromXGboostResultsLengthError]
//   - [MLTreeEnsembleXGBoostClassifier.Booster]
//   - [MLTreeEnsembleXGBoostClassifier.SetBooster]
//   - [MLTreeEnsembleXGBoostClassifier.FeatureProviderArrayFromXGBoostResultLengthError]
//   - [MLTreeEnsembleXGBoostClassifier.FeatureProviderFromXGboostResultsLengthError]
//   - [MLTreeEnsembleXGBoostClassifier.InitializeAndvalidateObjectiveAndNumClassesWithConfigurationError]
//   - [MLTreeEnsembleXGBoostClassifier.InitializeBoosterIfOneExists]
//   - [MLTreeEnsembleXGBoostClassifier.LabelsForDataPoints]
//   - [MLTreeEnsembleXGBoostClassifier.SetLabelsForDataPoints]
//   - [MLTreeEnsembleXGBoostClassifier.ModelURL]
//   - [MLTreeEnsembleXGBoostClassifier.SetModelURL]
//   - [MLTreeEnsembleXGBoostClassifier.NumClasses]
//   - [MLTreeEnsembleXGBoostClassifier.SetNumClasses]
//   - [MLTreeEnsembleXGBoostClassifier.Objective]
//   - [MLTreeEnsembleXGBoostClassifier.SetObjective]
//   - [MLTreeEnsembleXGBoostClassifier.PackageOutputWithPredictedLabelClassProbabilities]
//   - [MLTreeEnsembleXGBoostClassifier.PopulateXGBoostDataFormatTrainingDataDataIndexInputNameNeedLabelsError]
//   - [MLTreeEnsembleXGBoostClassifier.PredictionFromFeaturesError]
//   - [MLTreeEnsembleXGBoostClassifier.PredictionFromFeaturesOptionsError]
//   - [MLTreeEnsembleXGBoostClassifier.PredictionsFromBatchError]
//   - [MLTreeEnsembleXGBoostClassifier.PredictionsFromBatchOptionsError]
type MLTreeEnsembleXGBoostClassifier struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLTreeEnsembleXGBoostClassifierFromID constructs a [MLTreeEnsembleXGBoostClassifier] from an objc.ID.
func MLTreeEnsembleXGBoostClassifierFromID(id objc.ID) MLTreeEnsembleXGBoostClassifier {
	return MLTreeEnsembleXGBoostClassifier{objectivec.Object{ID: id}}
}

// NOTE: MLTreeEnsembleXGBoostClassifier embeds objectivec.Object because the parent type is
// unavailable, but IMLTreeEnsembleXGBoostClassifier embeds IMLClassifier, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLTreeEnsembleXGBoostClassifier] class.
//
// # Methods
//
//   - [IMLTreeEnsembleXGBoostClassifier.BatchProviderFromXGboostResultsLengthError]
//   - [IMLTreeEnsembleXGBoostClassifier.Booster]
//   - [IMLTreeEnsembleXGBoostClassifier.SetBooster]
//   - [IMLTreeEnsembleXGBoostClassifier.FeatureProviderArrayFromXGBoostResultLengthError]
//   - [IMLTreeEnsembleXGBoostClassifier.FeatureProviderFromXGboostResultsLengthError]
//   - [IMLTreeEnsembleXGBoostClassifier.InitializeAndvalidateObjectiveAndNumClassesWithConfigurationError]
//   - [IMLTreeEnsembleXGBoostClassifier.InitializeBoosterIfOneExists]
//   - [IMLTreeEnsembleXGBoostClassifier.LabelsForDataPoints]
//   - [IMLTreeEnsembleXGBoostClassifier.SetLabelsForDataPoints]
//   - [IMLTreeEnsembleXGBoostClassifier.ModelURL]
//   - [IMLTreeEnsembleXGBoostClassifier.SetModelURL]
//   - [IMLTreeEnsembleXGBoostClassifier.NumClasses]
//   - [IMLTreeEnsembleXGBoostClassifier.SetNumClasses]
//   - [IMLTreeEnsembleXGBoostClassifier.Objective]
//   - [IMLTreeEnsembleXGBoostClassifier.SetObjective]
//   - [IMLTreeEnsembleXGBoostClassifier.PackageOutputWithPredictedLabelClassProbabilities]
//   - [IMLTreeEnsembleXGBoostClassifier.PopulateXGBoostDataFormatTrainingDataDataIndexInputNameNeedLabelsError]
//   - [IMLTreeEnsembleXGBoostClassifier.PredictionFromFeaturesError]
//   - [IMLTreeEnsembleXGBoostClassifier.PredictionFromFeaturesOptionsError]
//   - [IMLTreeEnsembleXGBoostClassifier.PredictionsFromBatchError]
//   - [IMLTreeEnsembleXGBoostClassifier.PredictionsFromBatchOptionsError]
type IMLTreeEnsembleXGBoostClassifier interface {
	IMLClassifier

	// Topic: Methods

	BatchProviderFromXGboostResultsLengthError(results *float32, length uint64) (objectivec.IObject, error)
	Booster() unsafe.Pointer
	SetBooster(value unsafe.Pointer)
	FeatureProviderArrayFromXGBoostResultLengthError(result *float32, length uint64) (objectivec.IObject, error)
	FeatureProviderFromXGboostResultsLengthError(results *float32, length uint64) (objectivec.IObject, error)
	InitializeAndvalidateObjectiveAndNumClassesWithConfigurationError(configuration objectivec.IObject) (bool, error)
	InitializeBoosterIfOneExists() bool
	LabelsForDataPoints() foundation.INSArray
	SetLabelsForDataPoints(value foundation.INSArray)
	ModelURL() foundation.NSURL
	SetModelURL(value foundation.NSURL)
	NumClasses() uint64
	SetNumClasses(value uint64)
	Objective() string
	SetObjective(value string)
	PackageOutputWithPredictedLabelClassProbabilities(label objectivec.IObject, probabilities objectivec.IObject) objectivec.IObject
	PopulateXGBoostDataFormatTrainingDataDataIndexInputNameNeedLabelsError(format unsafe.Pointer, data objectivec.IObject, index int64, name objectivec.IObject, labels bool) error
	PredictionFromFeaturesError(features objectivec.IObject) (objectivec.IObject, error)
	PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	PredictionsFromBatchError(batch objectivec.IObject) (objectivec.IObject, error)
	PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLTreeEnsembleXGBoostClassifier) Init() MLTreeEnsembleXGBoostClassifier {
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostClassifier](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLTreeEnsembleXGBoostClassifier) Autorelease() MLTreeEnsembleXGBoostClassifier {
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostClassifier](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLTreeEnsembleXGBoostClassifier creates a new MLTreeEnsembleXGBoostClassifier instance.
func NewMLTreeEnsembleXGBoostClassifier() MLTreeEnsembleXGBoostClassifier {
	class := getMLTreeEnsembleXGBoostClassifierClass()
	rv := objc.SendIfResponds[MLTreeEnsembleXGBoostClassifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) BatchProviderFromXGboostResultsLengthError(results *float32, length uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("batchProviderFromXGboostResults:length:error:"), results, length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) FeatureProviderArrayFromXGBoostResultLengthError(result *float32, length uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureProviderArrayFromXGBoostResult:length:error:"), result, length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) FeatureProviderFromXGboostResultsLengthError(results *float32, length uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureProviderFromXGboostResults:length:error:"), results, length, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) InitializeAndvalidateObjectiveAndNumClassesWithConfigurationError(configuration objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("initializeAndvalidateObjectiveAndNumClassesWithConfiguration:error:"), configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("initializeAndvalidateObjectiveAndNumClassesWithConfiguration:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) InitializeBoosterIfOneExists() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("initializeBoosterIfOneExists"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) PackageOutputWithPredictedLabelClassProbabilities(label objectivec.IObject, probabilities objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("packageOutputWithPredictedLabel:classProbabilities:"), label, probabilities)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) PopulateXGBoostDataFormatTrainingDataDataIndexInputNameNeedLabelsError(format unsafe.Pointer, data objectivec.IObject, index int64, name objectivec.IObject, labels bool) error {
	var errorPtr objc.ID
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("populateXGBoostDataFormat:trainingData:dataIndex:inputName:needLabels:error:"), format, data, index, name, labels, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return foundation.NSErrorFrom(errorPtr)
	}
	return nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) PredictionFromFeaturesError(features objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:error:"), features, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) PredictionFromFeaturesOptionsError(features objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionFromFeatures:options:error:"), features, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) PredictionsFromBatchError(batch objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionsFromBatch:error:"), batch, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) PredictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionsFromBatch:options:error:"), batch, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) Booster() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("booster"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) SetBooster(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setBooster:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) LabelsForDataPoints() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("labelsForDataPoints"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) SetLabelsForDataPoints(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLabelsForDataPoints:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) ModelURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelURL"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) SetModelURL(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelURL:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) NumClasses() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("numClasses"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) SetNumClasses(value uint64) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumClasses:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) Objective() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("objective"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLTreeEnsembleXGBoostClassifier) SetObjective(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setObjective:"), objc.String(value))
}
