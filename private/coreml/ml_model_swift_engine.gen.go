// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLModelSwiftEngine] class.
var (
	_MLModelSwiftEngineClass     MLModelSwiftEngineClass
	_MLModelSwiftEngineClassOnce sync.Once
)

func getMLModelSwiftEngineClass() MLModelSwiftEngineClass {
	_MLModelSwiftEngineClassOnce.Do(func() {
		_MLModelSwiftEngineClass = MLModelSwiftEngineClass{class: objc.GetClass("MLModelSwiftEngine")}
	})
	return _MLModelSwiftEngineClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLModelSwiftEngineClass returns the class object for MLModelSwiftEngine.
func GetMLModelSwiftEngineClass() MLModelSwiftEngineClass {
	return getMLModelSwiftEngineClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelSwiftEngineClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLModelSwiftEngineClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLModelSwiftEngineClass) Alloc() MLModelSwiftEngine {
	rv := objc.SendIfResponds[MLModelSwiftEngine](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLModelSwiftEngine struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLModelSwiftEngineFromID constructs a [MLModelSwiftEngine] from an objc.ID.
func MLModelSwiftEngineFromID(id objc.ID) MLModelSwiftEngine {
	return MLModelSwiftEngine{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLModelSwiftEngine implements IMLModelSwiftEngine.
var _ IMLModelSwiftEngine = MLModelSwiftEngine{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLModelSwiftEngine] class.
type IMLModelSwiftEngine interface {
	IMLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLModelSwiftEngine) Init() MLModelSwiftEngine {
	rv := objc.SendIfResponds[MLModelSwiftEngine](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLModelSwiftEngine) Autorelease() MLModelSwiftEngine {
	rv := objc.SendIfResponds[MLModelSwiftEngine](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLModelSwiftEngine creates a new MLModelSwiftEngine instance.
func NewMLModelSwiftEngine() MLModelSwiftEngine {
	class := getMLModelSwiftEngineClass()
	rv := objc.SendIfResponds[MLModelSwiftEngine](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelSwiftEngineWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLModelSwiftEngine {
	instance := getMLModelSwiftEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelSwiftEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLModelSwiftEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLModelSwiftEngineWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLModelSwiftEngine {
	instance := getMLModelSwiftEngineClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLModelSwiftEngine{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLModelSwiftEngineFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLModelSwiftEngineClass MLModelSwiftEngineClass) LoadModelFromCompiledArchiveModelVersionInfoCompilerVersionInfoConfigurationError(archive unsafe.Pointer, info objectivec.IObject, info2 objectivec.IObject, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLModelSwiftEngineClass.class), objc.Sel("loadModelFromCompiledArchive:modelVersionInfo:compilerVersionInfo:configuration:error:"), archive, info, info2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
