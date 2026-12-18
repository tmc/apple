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

// The class instance for the [MLGenericPredictionRequest] class.
var (
	_MLGenericPredictionRequestClass     MLGenericPredictionRequestClass
	_MLGenericPredictionRequestClassOnce sync.Once
)

func getMLGenericPredictionRequestClass() MLGenericPredictionRequestClass {
	_MLGenericPredictionRequestClassOnce.Do(func() {
		_MLGenericPredictionRequestClass = MLGenericPredictionRequestClass{class: objc.GetClass("MLGenericPredictionRequest")}
	})
	return _MLGenericPredictionRequestClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLGenericPredictionRequestClass returns the class object for MLGenericPredictionRequest.
func GetMLGenericPredictionRequestClass() MLGenericPredictionRequestClass {
	return getMLGenericPredictionRequestClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLGenericPredictionRequestClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLGenericPredictionRequestClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLGenericPredictionRequestClass) Alloc() MLGenericPredictionRequest {
	rv := objc.SendIfResponds[MLGenericPredictionRequest](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLGenericPredictionRequest.Cancel]
//   - [MLGenericPredictionRequest.InputFeatures]
//   - [MLGenericPredictionRequest.IsCancelled]
//   - [MLGenericPredictionRequest.Model]
//   - [MLGenericPredictionRequest.PredictionOptions]
//   - [MLGenericPredictionRequest.SubmitWithCompletionHandler]
//   - [MLGenericPredictionRequest.InitForModelInputFeaturesOptions]
//   - [MLGenericPredictionRequest.DebugDescription]
//   - [MLGenericPredictionRequest.Description]
//   - [MLGenericPredictionRequest.Hash]
//   - [MLGenericPredictionRequest.Superclass]
type MLGenericPredictionRequest struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLGenericPredictionRequestFromID constructs a [MLGenericPredictionRequest] from an objc.ID.
func MLGenericPredictionRequestFromID(id objc.ID) MLGenericPredictionRequest {
	return MLGenericPredictionRequest{objectivec.Object{ID: id}}
}

// Ensure MLGenericPredictionRequest implements IMLGenericPredictionRequest.
var _ IMLGenericPredictionRequest = MLGenericPredictionRequest{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLGenericPredictionRequest] class.
//
// # Methods
//
//   - [IMLGenericPredictionRequest.Cancel]
//   - [IMLGenericPredictionRequest.InputFeatures]
//   - [IMLGenericPredictionRequest.IsCancelled]
//   - [IMLGenericPredictionRequest.Model]
//   - [IMLGenericPredictionRequest.PredictionOptions]
//   - [IMLGenericPredictionRequest.SubmitWithCompletionHandler]
//   - [IMLGenericPredictionRequest.InitForModelInputFeaturesOptions]
//   - [IMLGenericPredictionRequest.DebugDescription]
//   - [IMLGenericPredictionRequest.Description]
//   - [IMLGenericPredictionRequest.Hash]
//   - [IMLGenericPredictionRequest.Superclass]
type IMLGenericPredictionRequest interface {
	objectivec.IObject

	// Topic: Methods

	Cancel()
	InputFeatures() unsafe.Pointer
	IsCancelled() bool
	Model() publicapi.IMLModel
	PredictionOptions() publicapi.IMLPredictionOptions
	SubmitWithCompletionHandler(handler ErrorHandler)
	InitForModelInputFeaturesOptions(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) MLGenericPredictionRequest
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLGenericPredictionRequest) Init() MLGenericPredictionRequest {
	rv := objc.SendIfResponds[MLGenericPredictionRequest](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLGenericPredictionRequest) Autorelease() MLGenericPredictionRequest {
	rv := objc.SendIfResponds[MLGenericPredictionRequest](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLGenericPredictionRequest creates a new MLGenericPredictionRequest instance.
func NewMLGenericPredictionRequest() MLGenericPredictionRequest {
	class := getMLGenericPredictionRequestClass()
	rv := objc.SendIfResponds[MLGenericPredictionRequest](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLGenericPredictionRequestForModelInputFeaturesOptions(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) MLGenericPredictionRequest {
	instance := getMLGenericPredictionRequestClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initForModel:inputFeatures:options:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLGenericPredictionRequest{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initForModel:inputFeatures:options:"), model, features, options)
	return MLGenericPredictionRequestFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) Cancel() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("cancel"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) SubmitWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("submitWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) InitForModelInputFeaturesOptions(model objectivec.IObject, features objectivec.IObject, options objectivec.IObject) MLGenericPredictionRequest {
	rv := objc.SendIfResponds[MLGenericPredictionRequest](m.ID, objc.Sel("initForModel:inputFeatures:options:"), model, features, options)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) InputFeatures() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("inputFeatures"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) IsCancelled() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isCancelled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) Model() publicapi.IMLModel {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("model"))
	return publicapi.MLModelFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) PredictionOptions() publicapi.IMLPredictionOptions {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("predictionOptions"))
	return publicapi.MLPredictionOptionsFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLGenericPredictionRequest) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Submit is a synchronous wrapper around [MLGenericPredictionRequest.SubmitWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLGenericPredictionRequest) Submit(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.SubmitWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
