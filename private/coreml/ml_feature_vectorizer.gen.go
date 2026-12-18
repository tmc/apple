// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFeatureVectorizer] class.
var (
	_MLFeatureVectorizerClass     MLFeatureVectorizerClass
	_MLFeatureVectorizerClassOnce sync.Once
)

func getMLFeatureVectorizerClass() MLFeatureVectorizerClass {
	_MLFeatureVectorizerClassOnce.Do(func() {
		_MLFeatureVectorizerClass = MLFeatureVectorizerClass{class: objc.GetClass("MLFeatureVectorizer")}
	})
	return _MLFeatureVectorizerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFeatureVectorizerClass returns the class object for MLFeatureVectorizer.
func GetMLFeatureVectorizerClass() MLFeatureVectorizerClass {
	return getMLFeatureVectorizerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFeatureVectorizerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFeatureVectorizerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFeatureVectorizerClass) Alloc() MLFeatureVectorizer {
	rv := objc.SendIfResponds[MLFeatureVectorizer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLFeatureVectorizer.ColumnNameEncoding]
//   - [MLFeatureVectorizer.DimensionEncoding]
//   - [MLFeatureVectorizer.VectorizeOneHotEncoderDictIndexError]
//   - [MLFeatureVectorizer.InitWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type MLFeatureVectorizer struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureVectorizerFromID constructs a [MLFeatureVectorizer] from an objc.ID.
func MLFeatureVectorizerFromID(id objc.ID) MLFeatureVectorizer {
	return MLFeatureVectorizer{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLFeatureVectorizer implements IMLFeatureVectorizer.
var _ IMLFeatureVectorizer = MLFeatureVectorizer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFeatureVectorizer] class.
//
// # Methods
//
//   - [IMLFeatureVectorizer.ColumnNameEncoding]
//   - [IMLFeatureVectorizer.DimensionEncoding]
//   - [IMLFeatureVectorizer.VectorizeOneHotEncoderDictIndexError]
//   - [IMLFeatureVectorizer.InitWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type IMLFeatureVectorizer interface {
	IMLModelEngine

	// Topic: Methods

	ColumnNameEncoding() foundation.INSArray
	DimensionEncoding() foundation.INSArray
	VectorizeOneHotEncoderDictIndexError(dict objectivec.IObject, index uint64) (objectivec.IObject, error)
	InitWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, encoding objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFeatureVectorizer) Init() MLFeatureVectorizer {
	rv := objc.SendIfResponds[MLFeatureVectorizer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFeatureVectorizer) Autorelease() MLFeatureVectorizer {
	rv := objc.SendIfResponds[MLFeatureVectorizer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFeatureVectorizer creates a new MLFeatureVectorizer instance.
func NewMLFeatureVectorizer() MLFeatureVectorizer {
	class := getMLFeatureVectorizerClass()
	rv := objc.SendIfResponds[MLFeatureVectorizer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLFeatureVectorizerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	instance := getMLFeatureVectorizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLFeatureVectorizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLFeatureVectorizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLFeatureVectorizerWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, encoding objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	instance := getMLFeatureVectorizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:dimensionEncoding:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLFeatureVectorizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:dimensionEncoding:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, encoding, name, description, description2, names, names2, configuration)
	return MLFeatureVectorizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLFeatureVectorizerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	instance := getMLFeatureVectorizerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLFeatureVectorizer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLFeatureVectorizerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureVectorizer) VectorizeOneHotEncoderDictIndexError(dict objectivec.IObject, index uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("vectorizeOneHotEncoderDict:index:error:"), dict, index, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureVectorizer) InitWithDimensionEncodingDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, encoding objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLFeatureVectorizer {
	rv := objc.SendIfResponds[MLFeatureVectorizer](m.ID, objc.Sel("initWith:dimensionEncoding:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, encoding, name, description, description2, names, names2, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureVectorizerClass MLFeatureVectorizerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureVectorizerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureVectorizer) ColumnNameEncoding() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("columnNameEncoding"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureVectorizer) DimensionEncoding() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dimensionEncoding"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
