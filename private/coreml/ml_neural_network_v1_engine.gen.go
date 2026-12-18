// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNeuralNetworkV1Engine] class.
var (
	_MLNeuralNetworkV1EngineClass     MLNeuralNetworkV1EngineClass
	_MLNeuralNetworkV1EngineClassOnce sync.Once
)

func getMLNeuralNetworkV1EngineClass() MLNeuralNetworkV1EngineClass {
	_MLNeuralNetworkV1EngineClassOnce.Do(func() {
		_MLNeuralNetworkV1EngineClass = MLNeuralNetworkV1EngineClass{class: objc.GetClass("MLNeuralNetworkV1Engine")}
	})
	return _MLNeuralNetworkV1EngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNeuralNetworkV1EngineClass returns the class object for MLNeuralNetworkV1Engine.
func GetMLNeuralNetworkV1EngineClass() MLNeuralNetworkV1EngineClass {
	return getMLNeuralNetworkV1EngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkV1EngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNeuralNetworkV1EngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNeuralNetworkV1EngineClass) Alloc() MLNeuralNetworkV1Engine {
	rv := objc.SendIfResponds[MLNeuralNetworkV1Engine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNeuralNetworkV1Engine struct {
	MLNeuralNetworkEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNeuralNetworkV1EngineFromID constructs a [MLNeuralNetworkV1Engine] from an objc.ID.
func MLNeuralNetworkV1EngineFromID(id objc.ID) MLNeuralNetworkV1Engine {
	return MLNeuralNetworkV1Engine{MLNeuralNetworkEngine: MLNeuralNetworkEngineFromID(id)}
}

// Ensure MLNeuralNetworkV1Engine implements IMLNeuralNetworkV1Engine.
var _ IMLNeuralNetworkV1Engine = MLNeuralNetworkV1Engine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNeuralNetworkV1Engine] class.
type IMLNeuralNetworkV1Engine interface {
	IMLNeuralNetworkEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNeuralNetworkV1Engine) Init() MLNeuralNetworkV1Engine {
	rv := objc.SendIfResponds[MLNeuralNetworkV1Engine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNeuralNetworkV1Engine) Autorelease() MLNeuralNetworkV1Engine {
	rv := objc.SendIfResponds[MLNeuralNetworkV1Engine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNeuralNetworkV1Engine creates a new MLNeuralNetworkV1Engine instance.
func NewMLNeuralNetworkV1Engine() MLNeuralNetworkV1Engine {
	class := getMLNeuralNetworkV1EngineClass()
	rv := objc.SendIfResponds[MLNeuralNetworkV1Engine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1EngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLNeuralNetworkV1Engine, error) {
	var errorPtr objc.ID
	instance := getMLNeuralNetworkV1EngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContainer:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Engine{}, &objc.UnrecognizedSelectorError{Selector: "initWithContainer:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContainer:configuration:error:"), container, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkV1Engine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNeuralNetworkV1Engine{}, objc.ErrInitFailed
	}
	return MLNeuralNetworkV1EngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1EngineWithContainerError(container objectivec.IObject) (MLNeuralNetworkV1Engine, error) {
	var errorPtr objc.ID
	instance := getMLNeuralNetworkV1EngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContainer:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Engine{}, &objc.UnrecognizedSelectorError{Selector: "initWithContainer:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContainer:error:"), container, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNeuralNetworkV1Engine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNeuralNetworkV1Engine{}, objc.ErrInitFailed
	}
	return MLNeuralNetworkV1EngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1EngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkV1Engine {
	instance := getMLNeuralNetworkV1EngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Engine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLNeuralNetworkV1EngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNeuralNetworkV1EngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNeuralNetworkV1Engine {
	instance := getMLNeuralNetworkV1EngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNeuralNetworkV1Engine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLNeuralNetworkV1EngineFromID(rv)
}
