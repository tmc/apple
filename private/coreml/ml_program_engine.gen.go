// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLProgramEngine] class.
var (
	_MLProgramEngineClass     MLProgramEngineClass
	_MLProgramEngineClassOnce sync.Once
)

func getMLProgramEngineClass() MLProgramEngineClass {
	_MLProgramEngineClassOnce.Do(func() {
		_MLProgramEngineClass = MLProgramEngineClass{class: objc.GetClass("MLProgramEngine")}
	})
	return _MLProgramEngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLProgramEngineClass returns the class object for MLProgramEngine.
func GetMLProgramEngineClass() MLProgramEngineClass {
	return getMLProgramEngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramEngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLProgramEngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLProgramEngineClass) Alloc() MLProgramEngine {
	rv := objc.SendIfResponds[MLProgramEngine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLProgramEngine struct {
	MLNeuralNetworkEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLProgramEngineFromID constructs a [MLProgramEngine] from an objc.ID.
func MLProgramEngineFromID(id objc.ID) MLProgramEngine {
	return MLProgramEngine{MLNeuralNetworkEngine: MLNeuralNetworkEngineFromID(id)}
}

// Ensure MLProgramEngine implements IMLProgramEngine.
var _ IMLProgramEngine = MLProgramEngine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLProgramEngine] class.
type IMLProgramEngine interface {
	IMLNeuralNetworkEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLProgramEngine) Init() MLProgramEngine {
	rv := objc.SendIfResponds[MLProgramEngine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLProgramEngine) Autorelease() MLProgramEngine {
	rv := objc.SendIfResponds[MLProgramEngine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLProgramEngine creates a new MLProgramEngine instance.
func NewMLProgramEngine() MLProgramEngine {
	class := getMLProgramEngineClass()
	rv := objc.SendIfResponds[MLProgramEngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramEngineWithContainerConfigurationError(container objectivec.IObject, configuration objectivec.IObject) (MLProgramEngine, error) {
	var errorPtr objc.ID
	instance := getMLProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContainer:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramEngine{}, &objc.UnrecognizedSelectorError{Selector: "initWithContainer:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContainer:configuration:error:"), container, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLProgramEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLProgramEngine{}, objc.ErrInitFailed
	}
	return MLProgramEngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramEngineWithContainerError(container objectivec.IObject) (MLProgramEngine, error) {
	var errorPtr objc.ID
	instance := getMLProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithContainer:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramEngine{}, &objc.UnrecognizedSelectorError{Selector: "initWithContainer:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithContainer:error:"), container, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLProgramEngine{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLProgramEngine{}, objc.ErrInitFailed
	}
	return MLProgramEngineFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLProgramEngine {
	instance := getMLProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLProgramEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLProgramEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLProgramEngine {
	instance := getMLProgramEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLProgramEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLProgramEngineFromID(rv)
}
