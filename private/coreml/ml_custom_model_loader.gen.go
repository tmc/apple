// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLCustomModelLoader] class.
var (
	_MLCustomModelLoaderClass     MLCustomModelLoaderClass
	_MLCustomModelLoaderClassOnce sync.Once
)

func getMLCustomModelLoaderClass() MLCustomModelLoaderClass {
	_MLCustomModelLoaderClassOnce.Do(func() {
		_MLCustomModelLoaderClass = MLCustomModelLoaderClass{class: objc.GetClass("MLCustomModelLoader")}
	})
	return _MLCustomModelLoaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCustomModelLoaderClass returns the class object for MLCustomModelLoader.
func GetMLCustomModelLoaderClass() MLCustomModelLoaderClass {
	return getMLCustomModelLoaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCustomModelLoaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCustomModelLoaderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCustomModelLoaderClass) Alloc() MLCustomModelLoader {
	rv := objc.SendIfResponds[MLCustomModelLoader](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCustomModelLoader.DebugDescription]
//   - [MLCustomModelLoader.Description]
//   - [MLCustomModelLoader.Hash]
//   - [MLCustomModelLoader.Superclass]
type MLCustomModelLoader struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCustomModelLoaderFromID constructs a [MLCustomModelLoader] from an objc.ID.
func MLCustomModelLoaderFromID(id objc.ID) MLCustomModelLoader {
	return MLCustomModelLoader{objectivec.Object{ID: id}}
}

// Ensure MLCustomModelLoader implements IMLCustomModelLoader.
var _ IMLCustomModelLoader = MLCustomModelLoader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCustomModelLoader] class.
//
// # Methods
//
//   - [IMLCustomModelLoader.DebugDescription]
//   - [IMLCustomModelLoader.Description]
//   - [IMLCustomModelLoader.Hash]
//   - [IMLCustomModelLoader.Superclass]
type IMLCustomModelLoader interface {
	objectivec.IObject

	// Topic: Methods

	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCustomModelLoader) Init() MLCustomModelLoader {
	rv := objc.SendIfResponds[MLCustomModelLoader](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCustomModelLoader) Autorelease() MLCustomModelLoader {
	rv := objc.SendIfResponds[MLCustomModelLoader](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCustomModelLoader creates a new MLCustomModelLoader instance.
func NewMLCustomModelLoader() MLCustomModelLoader {
	class := getMLCustomModelLoaderClass()
	rv := objc.SendIfResponds[MLCustomModelLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCustomModelLoaderClass MLCustomModelLoaderClass) CustomModelWithNameModelDescriptionModelConfigurationParameterDictionaryError(name objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject, dictionary objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCustomModelLoaderClass.class), objc.Sel("customModelWithName:modelDescription:modelConfiguration:parameterDictionary:error:"), name, description, configuration, dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCustomModelLoaderClass MLCustomModelLoaderClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCustomModelLoaderClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCustomModelLoaderClass MLCustomModelLoaderClass) ParametersFromCustomModelSpecError(spec unsafe.Pointer) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCustomModelLoaderClass.class), objc.Sel("parametersFromCustomModelSpec:error:"), spec, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelLoader) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelLoader) Description() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelLoader) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](m.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCustomModelLoader) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](m.ID, objc.Sel("superclass"))
	return rv
}
