// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPipelineRegressor] class.
var (
	_MLPipelineRegressorClass     MLPipelineRegressorClass
	_MLPipelineRegressorClassOnce sync.Once
)

func getMLPipelineRegressorClass() MLPipelineRegressorClass {
	_MLPipelineRegressorClassOnce.Do(func() {
		_MLPipelineRegressorClass = MLPipelineRegressorClass{class: objc.GetClass("MLPipelineRegressor")}
	})
	return _MLPipelineRegressorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPipelineRegressorClass returns the class object for MLPipelineRegressor.
func GetMLPipelineRegressorClass() MLPipelineRegressorClass {
	return getMLPipelineRegressorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPipelineRegressorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPipelineRegressorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPipelineRegressorClass) Alloc() MLPipelineRegressor {
	rv := objc.SendIfResponds[MLPipelineRegressor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLPipelineRegressor.Engine]
//   - [MLPipelineRegressor.SetEngine]
//   - [MLPipelineRegressor.ExecutionSchedule]
//   - [MLPipelineRegressor.Pipeline]
//   - [MLPipelineRegressor.RegressOptionsError]
//   - [MLPipelineRegressor.SignpostID]
//   - [MLPipelineRegressor.InitWithEngineDescriptionConfigurationError]
type MLPipelineRegressor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPipelineRegressorFromID constructs a [MLPipelineRegressor] from an objc.ID.
func MLPipelineRegressorFromID(id objc.ID) MLPipelineRegressor {
	return MLPipelineRegressor{objectivec.Object{ID: id}}
}

// NOTE: MLPipelineRegressor embeds objectivec.Object because the parent type is
// unavailable, but IMLPipelineRegressor embeds IMLRegressor, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPipelineRegressor] class.
//
// # Methods
//
//   - [IMLPipelineRegressor.Engine]
//   - [IMLPipelineRegressor.SetEngine]
//   - [IMLPipelineRegressor.ExecutionSchedule]
//   - [IMLPipelineRegressor.Pipeline]
//   - [IMLPipelineRegressor.RegressOptionsError]
//   - [IMLPipelineRegressor.SignpostID]
//   - [IMLPipelineRegressor.InitWithEngineDescriptionConfigurationError]
type IMLPipelineRegressor interface {
	IMLRegressor

	// Topic: Methods

	Engine() MLPipeline
	SetEngine(value MLPipeline)
	ExecutionSchedule() objectivec.IObject
	Pipeline() MLPipeline
	RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	SignpostID() uint64
	InitWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineRegressor, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPipelineRegressor) Init() MLPipelineRegressor {
	rv := objc.SendIfResponds[MLPipelineRegressor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPipelineRegressor) Autorelease() MLPipelineRegressor {
	rv := objc.SendIfResponds[MLPipelineRegressor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPipelineRegressor creates a new MLPipelineRegressor instance.
func NewMLPipelineRegressor() MLPipelineRegressor {
	class := getMLPipelineRegressorClass()
	rv := objc.SendIfResponds[MLPipelineRegressor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLPipelineRegressorWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineRegressor, error) {
	var errorPtr objc.ID
	instance := getMLPipelineRegressorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEngine:description:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLPipelineRegressor{}, &objc.UnrecognizedSelectorError{Selector: "initWithEngine:description:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEngine:description:configuration:error:"), engine, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLPipelineRegressor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLPipelineRegressor{}, objc.ErrInitFailed
	}
	return MLPipelineRegressorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) ExecutionSchedule() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("executionSchedule"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regress:options:error:"), regress, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) SignpostID() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("signpostID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) InitWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLPipelineRegressor, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithEngine:description:configuration:error:"), engine, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLPipelineRegressor{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLPipelineRegressorFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) Engine() MLPipeline {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("engine"))
	return MLPipelineObjectFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) SetEngine(value MLPipeline) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEngine:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLPipelineRegressor) Pipeline() MLPipeline {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("pipeline"))
	return MLPipelineObjectFromID(rv)
}
