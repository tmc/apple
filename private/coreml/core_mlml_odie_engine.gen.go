// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMLOdieEngine] class.
var (
	_CoreMLMLOdieEngineClass     CoreMLMLOdieEngineClass
	_CoreMLMLOdieEngineClassOnce sync.Once
)

func getCoreMLMLOdieEngineClass() CoreMLMLOdieEngineClass {
	_CoreMLMLOdieEngineClassOnce.Do(func() {
		_CoreMLMLOdieEngineClass = CoreMLMLOdieEngineClass{class: objc.GetClass("CoreML.MLOdieEngine")}
	})
	return _CoreMLMLOdieEngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMLOdieEngineClass returns the class object for CoreML.MLOdieEngine.
func GetCoreMLMLOdieEngineClass() CoreMLMLOdieEngineClass {
	return getCoreMLMLOdieEngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMLOdieEngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMLOdieEngineClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMLOdieEngineClass) Alloc() CoreMLMLOdieEngine {
	rv := objc.SendIfResponds[CoreMLMLOdieEngine](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [CoreMLMLOdieEngine.NewRequestForModelInputFeaturesUsingStateOptionsError]
//   - [CoreMLMLOdieEngine.NewStateWithClientBuffers]
//   - [CoreMLMLOdieEngine.PredictionFromFeaturesUsingStateOptionsError]
type CoreMLMLOdieEngine struct {
	MLModelSwiftEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMLOdieEngineFromID constructs a [CoreMLMLOdieEngine] from an objc.ID.
func CoreMLMLOdieEngineFromID(id objc.ID) CoreMLMLOdieEngine {
	return CoreMLMLOdieEngine{MLModelSwiftEngine: MLModelSwiftEngineFromID(id)}
}

// Ensure CoreMLMLOdieEngine implements ICoreMLMLOdieEngine.
var _ ICoreMLMLOdieEngine = CoreMLMLOdieEngine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMLOdieEngine] class.
//
// # Methods
//
//   - [ICoreMLMLOdieEngine.NewRequestForModelInputFeaturesUsingStateOptionsError]
//   - [ICoreMLMLOdieEngine.NewStateWithClientBuffers]
//   - [ICoreMLMLOdieEngine.PredictionFromFeaturesUsingStateOptionsError]
type ICoreMLMLOdieEngine interface {
	IMLModelSwiftEngine

	// Topic: Methods

	NewRequestForModelInputFeaturesUsingStateOptionsError(model objectivec.IObject, features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
	NewStateWithClientBuffers(buffers objectivec.IObject) objectivec.IObject
	PredictionFromFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMLOdieEngine) Init() CoreMLMLOdieEngine {
	rv := objc.SendIfResponds[CoreMLMLOdieEngine](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMLOdieEngine) Autorelease() CoreMLMLOdieEngine {
	rv := objc.SendIfResponds[CoreMLMLOdieEngine](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMLOdieEngine creates a new CoreMLMLOdieEngine instance.
func NewCoreMLMLOdieEngine() CoreMLMLOdieEngine {
	class := getCoreMLMLOdieEngineClass()
	rv := objc.SendIfResponds[CoreMLMLOdieEngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewCoreMLMLOdieEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) CoreMLMLOdieEngine {
	instance := getCoreMLMLOdieEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CoreMLMLOdieEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return CoreMLMLOdieEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewCoreMLMLOdieEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) CoreMLMLOdieEngine {
	instance := getCoreMLMLOdieEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return CoreMLMLOdieEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return CoreMLMLOdieEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLMLOdieEngine) NewRequestForModelInputFeaturesUsingStateOptionsError(model objectivec.IObject, features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newRequestForModel:inputFeatures:usingState:options:error:"), model, features, state, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLMLOdieEngine) NewStateWithClientBuffers(buffers objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("newStateWithClientBuffers:"), buffers)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLMLOdieEngine) PredictionFromFeaturesUsingStateOptionsError(features objectivec.IObject, state objectivec.IObject, options objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("predictionFromFeatures:usingState:options:error:"), features, state, options, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
