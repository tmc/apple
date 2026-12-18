// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNormalizer] class.
var (
	_MLNormalizerClass     MLNormalizerClass
	_MLNormalizerClassOnce sync.Once
)

func getMLNormalizerClass() MLNormalizerClass {
	_MLNormalizerClassOnce.Do(func() {
		_MLNormalizerClass = MLNormalizerClass{class: objc.GetClass("MLNormalizer")}
	})
	return _MLNormalizerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNormalizerClass returns the class object for MLNormalizer.
func GetMLNormalizerClass() MLNormalizerClass {
	return getMLNormalizerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNormalizerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNormalizerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNormalizerClass) Alloc() MLNormalizer {
	rv := objc.SendIfResponds[MLNormalizer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNormalizer.Norm]
//   - [MLNormalizer.InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type MLNormalizer struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNormalizerFromID constructs a [MLNormalizer] from an objc.ID.
func MLNormalizerFromID(id objc.ID) MLNormalizer {
	return MLNormalizer{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLNormalizer implements IMLNormalizer.
var _ IMLNormalizer = MLNormalizer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNormalizer] class.
//
// # Methods
//
//   - [IMLNormalizer.Norm]
//   - [IMLNormalizer.InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type IMLNormalizer interface {
	IMLModelEngine

	// Topic: Methods

	Norm() int32
	InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with int32, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNormalizer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNormalizer) Init() MLNormalizer {
	rv := objc.SendIfResponds[MLNormalizer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNormalizer) Autorelease() MLNormalizer {
	rv := objc.SendIfResponds[MLNormalizer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNormalizer creates a new MLNormalizer instance.
func NewMLNormalizer() MLNormalizer {
	class := getMLNormalizerClass()
	rv := objc.SendIfResponds[MLNormalizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNormalizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with int32, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	instance := getMLNormalizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNormalizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, name, description, description2, names, names2, configuration)
	return MLNormalizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNormalizerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	instance := getMLNormalizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNormalizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLNormalizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNormalizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	instance := getMLNormalizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNormalizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLNormalizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNormalizer) InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with int32, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNormalizer {
	rv := objc.SendIfResponds[MLNormalizer](m.ID, objc.Sel("initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, name, description, description2, names, names2, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNormalizerClass MLNormalizerClass) InputDescriptionFromOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(from objectivec.IObject, description objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNormalizerClass.class), objc.Sel("inputDescriptionFrom:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), from, description, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNormalizerClass MLNormalizerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNormalizerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNormalizerClass MLNormalizerClass) NormFromDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(from int32, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNormalizerClass.class), objc.Sel("normFrom:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), from, name, description, description2, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNormalizerClass MLNormalizerClass) NormFromInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(from int32, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNormalizerClass.class), objc.Sel("normFrom:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), from, description, description2, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNormalizer) Norm() int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("norm"))
	return rv
}
