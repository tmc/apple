// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLSupportVectorRegressor] class.
var (
	_MLSupportVectorRegressorClass     MLSupportVectorRegressorClass
	_MLSupportVectorRegressorClassOnce sync.Once
)

func getMLSupportVectorRegressorClass() MLSupportVectorRegressorClass {
	_MLSupportVectorRegressorClassOnce.Do(func() {
		_MLSupportVectorRegressorClass = MLSupportVectorRegressorClass{class: objc.GetClass("MLSupportVectorRegressor")}
	})
	return _MLSupportVectorRegressorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLSupportVectorRegressorClass returns the class object for MLSupportVectorRegressor.
func GetMLSupportVectorRegressorClass() MLSupportVectorRegressorClass {
	return getMLSupportVectorRegressorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLSupportVectorRegressorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLSupportVectorRegressorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLSupportVectorRegressorClass) Alloc() MLSupportVectorRegressor {
	rv := objc.SendIfResponds[MLSupportVectorRegressor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLSupportVectorRegressor.Engine]
//   - [MLSupportVectorRegressor.SetEngine]
//   - [MLSupportVectorRegressor.RegressOptionsError]
//   - [MLSupportVectorRegressor.InitWithEngineDescriptionConfigurationError]
type MLSupportVectorRegressor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLSupportVectorRegressorFromID constructs a [MLSupportVectorRegressor] from an objc.ID.
func MLSupportVectorRegressorFromID(id objc.ID) MLSupportVectorRegressor {
	return MLSupportVectorRegressor{objectivec.Object{ID: id}}
}

// NOTE: MLSupportVectorRegressor embeds objectivec.Object because the parent type is
// unavailable, but IMLSupportVectorRegressor embeds IMLRegressor, which that fallback
// cannot satisfy; skip compile-time assertion.

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLSupportVectorRegressor] class.
//
// # Methods
//
//   - [IMLSupportVectorRegressor.Engine]
//   - [IMLSupportVectorRegressor.SetEngine]
//   - [IMLSupportVectorRegressor.RegressOptionsError]
//   - [IMLSupportVectorRegressor.InitWithEngineDescriptionConfigurationError]
type IMLSupportVectorRegressor interface {
	IMLRegressor

	// Topic: Methods

	Engine() IMLSVREngine
	SetEngine(value IMLSVREngine)
	RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	InitWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLSupportVectorRegressor, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLSupportVectorRegressor) Init() MLSupportVectorRegressor {
	rv := objc.SendIfResponds[MLSupportVectorRegressor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLSupportVectorRegressor) Autorelease() MLSupportVectorRegressor {
	rv := objc.SendIfResponds[MLSupportVectorRegressor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLSupportVectorRegressor creates a new MLSupportVectorRegressor instance.
func NewMLSupportVectorRegressor() MLSupportVectorRegressor {
	class := getMLSupportVectorRegressorClass()
	rv := objc.SendIfResponds[MLSupportVectorRegressor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLSupportVectorRegressorWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLSupportVectorRegressor, error) {
	var errorPtr objc.ID
	instance := getMLSupportVectorRegressorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithEngine:description:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLSupportVectorRegressor{}, &objc.UnrecognizedSelectorError{Selector: "initWithEngine:description:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithEngine:description:configuration:error:"), engine, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSupportVectorRegressor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLSupportVectorRegressor{}, objc.ErrInitFailed
	}
	return MLSupportVectorRegressorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSupportVectorRegressor) RegressOptionsError(regress objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regress:options:error:"), regress, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSupportVectorRegressor) InitWithEngineDescriptionConfigurationError(engine objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLSupportVectorRegressor, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithEngine:description:configuration:error:"), engine, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLSupportVectorRegressor{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLSupportVectorRegressorFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSupportVectorRegressor) Engine() IMLSVREngine {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("engine"))
	return MLSVREngineFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLSupportVectorRegressor) SetEngine(value IMLSVREngine) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setEngine:"), value)
}
