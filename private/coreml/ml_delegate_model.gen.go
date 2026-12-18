// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"context"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLDelegateModel] class.
var (
	_MLDelegateModelClass     MLDelegateModelClass
	_MLDelegateModelClassOnce sync.Once
)

func getMLDelegateModelClass() MLDelegateModelClass {
	_MLDelegateModelClassOnce.Do(func() {
		_MLDelegateModelClass = MLDelegateModelClass{class: objc.GetClass("MLDelegateModel")}
	})
	return _MLDelegateModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDelegateModelClass returns the class object for MLDelegateModel.
func GetMLDelegateModelClass() MLDelegateModelClass {
	return getMLDelegateModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDelegateModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDelegateModelClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLDelegateModelClass) Alloc() MLDelegateModel {
	rv := objc.SendIfResponds[MLDelegateModel](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLDelegateModel._finishPredictionAndDispatchPendingPredictions]
//   - [MLDelegateModel._predictionFromFeaturesUsingStateOptionsCompletionHandler]
//   - [MLDelegateModel._predictionFromFeaturesUsingStateOptionsError]
//   - [MLDelegateModel._predictionsFromBatchOptionsError]
//   - [MLDelegateModel._schedulePredictionRequestCompletionHandler]
//   - [MLDelegateModel._submitPredictionRequestCompletionHandler]
//   - [MLDelegateModel._validateStateFeatureNamedBackingMultiArray]
//   - [MLDelegateModel.Engine]
//   - [MLDelegateModel.MaxAsyncPredictionsInFlight]
//   - [MLDelegateModel.PendingPredictionQueue]
//   - [MLDelegateModel.InitWithEngineError]
type MLDelegateModel struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDelegateModelFromID constructs a [MLDelegateModel] from an objc.ID.
func MLDelegateModelFromID(id objc.ID) MLDelegateModel {
	return MLDelegateModel{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLDelegateModel implements IMLDelegateModel.
var _ IMLDelegateModel = MLDelegateModel{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLDelegateModel] class.
//
// # Methods
//
//   - [IMLDelegateModel._finishPredictionAndDispatchPendingPredictions]
//   - [IMLDelegateModel._predictionFromFeaturesUsingStateOptionsCompletionHandler]
//   - [IMLDelegateModel._predictionFromFeaturesUsingStateOptionsError]
//   - [IMLDelegateModel._predictionsFromBatchOptionsError]
//   - [IMLDelegateModel._schedulePredictionRequestCompletionHandler]
//   - [IMLDelegateModel._submitPredictionRequestCompletionHandler]
//   - [IMLDelegateModel._validateStateFeatureNamedBackingMultiArray]
//   - [IMLDelegateModel.Engine]
//   - [IMLDelegateModel.MaxAsyncPredictionsInFlight]
//   - [IMLDelegateModel.PendingPredictionQueue]
//   - [IMLDelegateModel.InitWithEngineError]
type IMLDelegateModel interface {
	publicapi.IMLModel

	// Topic: Methods

	_finishPredictionAndDispatchPendingPredictions()
	_predictionFromFeaturesUsingStateOptionsCompletionHandler(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
	_predictionFromFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	_predictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	_schedulePredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler)
	_submitPredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler)
	_validateStateFeatureNamedBackingMultiArray(named objectivec.IObject, array objectivec.IObject)
	Engine() int32
	MaxAsyncPredictionsInFlight() uint64

	PendingPredictionQueue() foundation.INSArray

	InitWithEngineError(engine objectivec.IObject) (MLDelegateModel, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLDelegateModel) Init() MLDelegateModel {
	rv := objc.SendIfResponds[MLDelegateModel](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLDelegateModel) Autorelease() MLDelegateModel {
	rv := objc.SendIfResponds[MLDelegateModel](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLDelegateModel creates a new MLDelegateModel instance.
func NewMLDelegateModel() MLDelegateModel {
	class := getMLDelegateModelClass()
	rv := objc.SendIfResponds[MLDelegateModel](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLDelegateModel, error) {
	var errorPtr objc.ID
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLDelegateModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDelegateModel{}, objc.ErrInitFailed
	}
	return MLDelegateModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLDelegateModel, error) {
	var errorPtr objc.ID
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLDelegateModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDelegateModel{}, objc.ErrInitFailed
	}
	return MLDelegateModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelWithConfiguration(configuration objectivec.IObject) MLDelegateModel {
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLDelegateModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelWithDescription(description objectivec.IObject) MLDelegateModel {
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLDelegateModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLDelegateModel {
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLDelegateModelFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelWithEngineError(engine objectivec.IObject) (MLDelegateModel, error) {
	var errorPtr objc.ID
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEngine:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}, &objc.UnrecognizedSelectorError{Selector: "initWithEngine:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEngine:error:"), engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLDelegateModel{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDelegateModel{}, objc.ErrInitFailed
	}
	return MLDelegateModelFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDelegateModelWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLDelegateModel {
	instance := getMLDelegateModelClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDelegateModel{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLDelegateModelFromID(rv)
}

func (m MLDelegateModel) _finishPredictionAndDispatchPendingPredictions() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_finishPredictionAndDispatchPendingPredictions"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// FinishPredictionAndDispatchPendingPredictions is an exported wrapper for the private method _finishPredictionAndDispatchPendingPredictions.
func (m MLDelegateModel) FinishPredictionAndDispatchPendingPredictions() error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_finishPredictionAndDispatchPendingPredictions")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_finishPredictionAndDispatchPendingPredictions"}
		return err
	}
	m._finishPredictionAndDispatchPendingPredictions()
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFinishPredictionAndDispatchPendingPredictions reports whether the receiver responds to the private selector _finishPredictionAndDispatchPendingPredictions.
func (m MLDelegateModel) CanFinishPredictionAndDispatchPendingPredictions() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_finishPredictionAndDispatchPendingPredictions"))
}
func (m MLDelegateModel) _predictionFromFeaturesUsingStateOptionsCompletionHandler(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block3, _cleanup3 := NewErrorBlock(handler)
	defer _cleanup3()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_predictionFromFeatures:usingState:options:completionHandler:"), features, state, options, _block3)
}
func (m MLDelegateModel) _predictionFromFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_predictionFromFeatures:usingState:options:error:"), features, state, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLDelegateModel) _predictionsFromBatchOptionsError(batch objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_predictionsFromBatch:options:error:"), batch, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (m MLDelegateModel) _schedulePredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_schedulePredictionRequest:completionHandler:"), request, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SchedulePredictionRequestCompletionHandler is an exported wrapper for the private method _schedulePredictionRequestCompletionHandler.
func (m MLDelegateModel) SchedulePredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_schedulePredictionRequest:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_schedulePredictionRequest:completionHandler:"}
		return err
	}
	m._schedulePredictionRequestCompletionHandler(request, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSchedulePredictionRequestCompletionHandler reports whether the receiver responds to the private selector _schedulePredictionRequest:completionHandler:.
func (m MLDelegateModel) CanSchedulePredictionRequestCompletionHandler() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_schedulePredictionRequest:completionHandler:"))
}
func (m MLDelegateModel) _submitPredictionRequestCompletionHandler(request objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_submitPredictionRequest:completionHandler:"), request, _block1)
}
func (m MLDelegateModel) _validateStateFeatureNamedBackingMultiArray(named objectivec.IObject, array objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("_validateStateFeatureNamed:backingMultiArray:"), named, array)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ValidateStateFeatureNamedBackingMultiArray is an exported wrapper for the private method _validateStateFeatureNamedBackingMultiArray.
func (m MLDelegateModel) ValidateStateFeatureNamedBackingMultiArray(named objectivec.IObject, array objectivec.IObject) error {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_validateStateFeatureNamed:backingMultiArray:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateStateFeatureNamed:backingMultiArray:"}
		return err
	}
	m._validateStateFeatureNamedBackingMultiArray(named, array)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanValidateStateFeatureNamedBackingMultiArray reports whether the receiver responds to the private selector _validateStateFeatureNamed:backingMultiArray:.
func (m MLDelegateModel) CanValidateStateFeatureNamedBackingMultiArray() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_validateStateFeatureNamed:backingMultiArray:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateModel) InitWithEngineError(engine objectivec.IObject) (MLDelegateModel, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithEngine:error:"), engine, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLDelegateModel{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLDelegateModelFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateModel) Engine() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("engine"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateModel) MaxAsyncPredictionsInFlight() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("maxAsyncPredictionsInFlight"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDelegateModel) PendingPredictionQueue() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pendingPredictionQueue"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// _predictionFromFeaturesUsingStateOptions is a synchronous wrapper around [MLDelegateModel._predictionFromFeaturesUsingStateOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLDelegateModel) _predictionFromFeaturesUsingStateOptions(ctx context.Context, features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m._predictionFromFeaturesUsingStateOptionsCompletionHandler(features, state, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _schedulePredictionRequest is a synchronous wrapper around [MLDelegateModel._schedulePredictionRequestCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLDelegateModel) _schedulePredictionRequest(ctx context.Context, request objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m._schedulePredictionRequestCompletionHandler(request, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _submitPredictionRequest is a synchronous wrapper around [MLDelegateModel._submitPredictionRequestCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLDelegateModel) _submitPredictionRequest(ctx context.Context, request objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m._submitPredictionRequestCompletionHandler(request, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
