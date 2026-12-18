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

// The class instance for the [MLPipelineClassifier] class.
var (
	_MLPipelineClassifierClass     MLPipelineClassifierClass
	_MLPipelineClassifierClassOnce sync.Once
)

func getMLPipelineClassifierClass() MLPipelineClassifierClass {
	_MLPipelineClassifierClassOnce.Do(func() {
		_MLPipelineClassifierClass = MLPipelineClassifierClass{class: objc.GetClass("MLPipelineClassifier")}
	})
	return _MLPipelineClassifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPipelineClassifierClass returns the class object for MLPipelineClassifier.
func GetMLPipelineClassifierClass() MLPipelineClassifierClass {
	return getMLPipelineClassifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineClassifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPipelineClassifierClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPipelineClassifierClass) Alloc() MLPipelineClassifier {
	rv := objc.SendIfResponds[MLPipelineClassifier](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPipelineClassifier.ClassifyOptionsCompletionHandler]
//   - [MLPipelineClassifier.ClassifyOptionsError]
//   - [MLPipelineClassifier.EnableInstrumentsTracing]
//   - [MLPipelineClassifier.Engine]
//   - [MLPipelineClassifier.SetEngine]
//   - [MLPipelineClassifier.ExecutionSchedule]
//   - [MLPipelineClassifier.Pipeline]
//   - [MLPipelineClassifier.SignpostID]
//   - [MLPipelineClassifier.InitWithEngineDescriptionConfigurationError]
//   - [MLPipelineClassifier.Configuration]
//   - [MLPipelineClassifier.DebugDescription]
//   - [MLPipelineClassifier.Description]
//   - [MLPipelineClassifier.Hash]
//   - [MLPipelineClassifier.Metadata]
//   - [MLPipelineClassifier.ModelDescription]
//   - [MLPipelineClassifier.PredictionTypeForKTrace]
//   - [MLPipelineClassifier.RecordsPredictionEvent]
//   - [MLPipelineClassifier.Superclass]
//   - [MLPipelineClassifier.SupportsConcurrentSubmissions]
type MLPipelineClassifier struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineClassifierFromID constructs a [MLPipelineClassifier] from an objc.ID.
func MLPipelineClassifierFromID(id objc.ID) MLPipelineClassifier {
	return MLPipelineClassifier{objectivec.Object{ID: id}}
}

// NOTE: MLPipelineClassifier embeds objectivec.Object because the parent type is
// unavailable, but IMLPipelineClassifier embeds IMLClassifier, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPipelineClassifier] class.
//
// # Methods
//
//   - [IMLPipelineClassifier.ClassifyOptionsCompletionHandler]
//   - [IMLPipelineClassifier.ClassifyOptionsError]
//   - [IMLPipelineClassifier.EnableInstrumentsTracing]
//   - [IMLPipelineClassifier.Engine]
//   - [IMLPipelineClassifier.SetEngine]
//   - [IMLPipelineClassifier.ExecutionSchedule]
//   - [IMLPipelineClassifier.Pipeline]
//   - [IMLPipelineClassifier.SignpostID]
//   - [IMLPipelineClassifier.InitWithEngineDescriptionConfigurationError]
//   - [IMLPipelineClassifier.Configuration]
//   - [IMLPipelineClassifier.DebugDescription]
//   - [IMLPipelineClassifier.Description]
//   - [IMLPipelineClassifier.Hash]
//   - [IMLPipelineClassifier.Metadata]
//   - [IMLPipelineClassifier.ModelDescription]
//   - [IMLPipelineClassifier.PredictionTypeForKTrace]
//   - [IMLPipelineClassifier.RecordsPredictionEvent]
//   - [IMLPipelineClassifier.Superclass]
//   - [IMLPipelineClassifier.SupportsConcurrentSubmissions]
type IMLPipelineClassifier interface {
	IMLClassifier

	// Topic: Methods

	ClassifyOptionsCompletionHandler(classify objectivec.IObject, options objectivec.IObject, handler ErrorHandler)
	ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	EnableInstrumentsTracing()
	Engine() MLPipeline
	SetEngine(value MLPipeline)
	ExecutionSchedule() objectivec.IObject
	Pipeline() MLPipeline
	SignpostID() uint64
	InitWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineClassifier, error)
	Configuration() publicapi.IMLModelConfiguration
	DebugDescription() string
	Description() string
	Hash() uint64
	Metadata() IMLModelMetadata
	ModelDescription() publicapi.IMLModelDescription
	PredictionTypeForKTrace() uint64
	RecordsPredictionEvent() bool
	Superclass() objc.Class
	SupportsConcurrentSubmissions() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPipelineClassifier) Init() MLPipelineClassifier {
	rv := objc.SendIfResponds[MLPipelineClassifier](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPipelineClassifier) Autorelease() MLPipelineClassifier {
	rv := objc.SendIfResponds[MLPipelineClassifier](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPipelineClassifier creates a new MLPipelineClassifier instance.
func NewMLPipelineClassifier() MLPipelineClassifier {
	class := getMLPipelineClassifierClass()
	rv := objc.SendIfResponds[MLPipelineClassifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPipelineClassifierWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineClassifier, error) {
	var errorPtr objc.ID
	instance := getMLPipelineClassifierClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEngine:description:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPipelineClassifier{}, &objc.UnrecognizedSelectorError{Selector: "initWithEngine:description:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEngine:description:configuration:error:"), engine, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLPipelineClassifier{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLPipelineClassifier{}, objc.ErrInitFailed
	}
	return MLPipelineClassifierFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) ClassifyOptionsCompletionHandler(classify objectivec.IObject, options objectivec.IObject, handler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("classify:options:completionHandler:"), classify, options, _block2)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) ClassifyOptionsError(classify objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("classify:options:error:"), classify, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) EnableInstrumentsTracing() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("enableInstrumentsTracing"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) ExecutionSchedule() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executionSchedule"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) InitWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineClassifier, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithEngine:description:configuration:error:"), engine, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return MLPipelineClassifier{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLPipelineClassifierFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Configuration() publicapi.IMLModelConfiguration {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("configuration"))
	return publicapi.MLModelConfigurationFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Engine() MLPipeline {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("engine"))
	return MLPipelineObjectFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) SetEngine(value MLPipeline) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEngine:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Metadata() IMLModelMetadata {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("metadata"))
	return MLModelMetadataFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) ModelDescription() publicapi.IMLModelDescription {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelDescription"))
	return publicapi.MLModelDescriptionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Pipeline() MLPipeline {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pipeline"))
	return MLPipelineObjectFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) PredictionTypeForKTrace() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("predictionTypeForKTrace"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) RecordsPredictionEvent() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("recordsPredictionEvent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("signpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineClassifier) SupportsConcurrentSubmissions() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("supportsConcurrentSubmissions"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ClassifyOptions is a synchronous wrapper around [MLPipelineClassifier.ClassifyOptionsCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLPipelineClassifier) ClassifyOptions(ctx context.Context, classify objectivec.IObject, options objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	m.ClassifyOptionsCompletionHandler(classify, options, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
