// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLDictVectorizer] class.
var (
	_MLDictVectorizerClass     MLDictVectorizerClass
	_MLDictVectorizerClassOnce sync.Once
)

func getMLDictVectorizerClass() MLDictVectorizerClass {
	_MLDictVectorizerClassOnce.Do(func() {
		_MLDictVectorizerClass = MLDictVectorizerClass{class: objc.GetClass("MLDictVectorizer")}
	})
	return _MLDictVectorizerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLDictVectorizerClass returns the class object for MLDictVectorizer.
func GetMLDictVectorizerClass() MLDictVectorizerClass {
	return getMLDictVectorizerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLDictVectorizerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLDictVectorizerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLDictVectorizerClass) Alloc() MLDictVectorizer {
	rv := objc.SendIfResponds[MLDictVectorizer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLDictVectorizer.CategoryName]
//   - [MLDictVectorizer.ConstructDictionaryError]
//   - [MLDictVectorizer.InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError]
type MLDictVectorizer struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLDictVectorizerFromID constructs a [MLDictVectorizer] from an objc.ID.
func MLDictVectorizerFromID(id objc.ID) MLDictVectorizer {
	return MLDictVectorizer{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLDictVectorizer implements IMLDictVectorizer.
var _ IMLDictVectorizer = MLDictVectorizer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLDictVectorizer] class.
//
// # Methods
//
//   - [IMLDictVectorizer.CategoryName]
//   - [IMLDictVectorizer.ConstructDictionaryError]
//   - [IMLDictVectorizer.InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError]
type IMLDictVectorizer interface {
	IMLModelEngine

	// Topic: Methods

	CategoryName() foundation.INSOrderedSet
	ConstructDictionaryError(dictionary objectivec.IObject) (objectivec.IObject, error)
	InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLDictVectorizer, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLDictVectorizer) Init() MLDictVectorizer {
	rv := objc.SendIfResponds[MLDictVectorizer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLDictVectorizer) Autorelease() MLDictVectorizer {
	rv := objc.SendIfResponds[MLDictVectorizer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLDictVectorizer creates a new MLDictVectorizer instance.
func NewMLDictVectorizer() MLDictVectorizer {
	class := getMLDictVectorizerClass()
	rv := objc.SendIfResponds[MLDictVectorizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDictVectorizerWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLDictVectorizer, error) {
	var errorPtr objc.ID
	instance := getMLDictVectorizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDictVectorizer{}, &objc.UnrecognizedSelectorError{Selector: "initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:"), with, name, description, description2, names, names2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLDictVectorizer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLDictVectorizer{}, objc.ErrInitFailed
	}
	return MLDictVectorizerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDictVectorizerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLDictVectorizer {
	instance := getMLDictVectorizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDictVectorizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLDictVectorizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLDictVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLDictVectorizer {
	instance := getMLDictVectorizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLDictVectorizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLDictVectorizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictVectorizer) ConstructDictionaryError(dictionary objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("constructDictionary:error:"), dictionary, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictVectorizer) InitWithDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLDictVectorizer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWith:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:"), with, name, description, description2, names, names2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLDictVectorizer{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLDictVectorizerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictVectorizerClass MLDictVectorizerClass) CategoryNameDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesError(name objectivec.IObject, name2 objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDictVectorizerClass.class), objc.Sel("categoryName:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:error:"), name, name2, description, description2, names, names2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictVectorizerClass MLDictVectorizerClass) CategoryNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesError(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDictVectorizerClass.class), objc.Sel("categoryName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:error:"), name, description, description2, names, names2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLDictVectorizerClass MLDictVectorizerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLDictVectorizerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLDictVectorizer) CategoryName() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("categoryName"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}
