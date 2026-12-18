// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLOneHotEncoder] class.
var (
	_MLOneHotEncoderClass     MLOneHotEncoderClass
	_MLOneHotEncoderClassOnce sync.Once
)

func getMLOneHotEncoderClass() MLOneHotEncoderClass {
	_MLOneHotEncoderClassOnce.Do(func() {
		_MLOneHotEncoderClass = MLOneHotEncoderClass{class: objc.GetClass("MLOneHotEncoder")}
	})
	return _MLOneHotEncoderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLOneHotEncoderClass returns the class object for MLOneHotEncoder.
func GetMLOneHotEncoderClass() MLOneHotEncoderClass {
	return getMLOneHotEncoderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLOneHotEncoderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLOneHotEncoderClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLOneHotEncoderClass) Alloc() MLOneHotEncoder {
	rv := objc.SendIfResponds[MLOneHotEncoder](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLOneHotEncoder.EncodeFeatureValue]
//   - [MLOneHotEncoder.EncodeFeatureValueIntString]
//   - [MLOneHotEncoder.FeatureEncoding]
//   - [MLOneHotEncoder.HandleUnknown]
//   - [MLOneHotEncoder.OuputSparse]
//   - [MLOneHotEncoder.UnknownDenseVector]
//   - [MLOneHotEncoder.InitWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type MLOneHotEncoder struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLOneHotEncoderFromID constructs a [MLOneHotEncoder] from an objc.ID.
func MLOneHotEncoderFromID(id objc.ID) MLOneHotEncoder {
	return MLOneHotEncoder{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLOneHotEncoder implements IMLOneHotEncoder.
var _ IMLOneHotEncoder = MLOneHotEncoder{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLOneHotEncoder] class.
//
// # Methods
//
//   - [IMLOneHotEncoder.EncodeFeatureValue]
//   - [IMLOneHotEncoder.EncodeFeatureValueIntString]
//   - [IMLOneHotEncoder.FeatureEncoding]
//   - [IMLOneHotEncoder.HandleUnknown]
//   - [IMLOneHotEncoder.OuputSparse]
//   - [IMLOneHotEncoder.UnknownDenseVector]
//   - [IMLOneHotEncoder.InitWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type IMLOneHotEncoder interface {
	IMLModelEngine

	// Topic: Methods

	EncodeFeatureValue(value objectivec.IObject) objectivec.IObject
	EncodeFeatureValueIntString(string_ uint64) objectivec.IObject
	FeatureEncoding() foundation.INSOrderedSet
	HandleUnknown() bool
	OuputSparse() bool
	UnknownDenseVector() objectivec.IObject
	InitWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, name objectivec.IObject, sparse bool, unknown bool, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLOneHotEncoder) Init() MLOneHotEncoder {
	rv := objc.SendIfResponds[MLOneHotEncoder](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLOneHotEncoder) Autorelease() MLOneHotEncoder {
	rv := objc.SendIfResponds[MLOneHotEncoder](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLOneHotEncoder creates a new MLOneHotEncoder instance.
func NewMLOneHotEncoder() MLOneHotEncoder {
	class := getMLOneHotEncoderClass()
	rv := objc.SendIfResponds[MLOneHotEncoder](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLOneHotEncoderWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, name objectivec.IObject, sparse bool, unknown bool, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	instance := getMLOneHotEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:dataTransformerName:ouputSparse:handleUnknown:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLOneHotEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:dataTransformerName:ouputSparse:handleUnknown:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, name, sparse, unknown, description, description2, names, names2, configuration)
	return MLOneHotEncoderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLOneHotEncoderWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	instance := getMLOneHotEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLOneHotEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLOneHotEncoderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLOneHotEncoderWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	instance := getMLOneHotEncoderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLOneHotEncoder{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLOneHotEncoderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) EncodeFeatureValue(value objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("encodeFeatureValue:"), value)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) EncodeFeatureValueIntString(string_ uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("encodeFeatureValueIntString:"), string_)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) UnknownDenseVector() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("unknownDenseVector"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) InitWithDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, name objectivec.IObject, sparse bool, unknown bool, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLOneHotEncoder {
	rv := objc.SendIfResponds[MLOneHotEncoder](m.ID, objc.Sel("initWith:dataTransformerName:ouputSparse:handleUnknown:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, name, sparse, unknown, description, description2, names, names2, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLOneHotEncoderClass MLOneHotEncoderClass) FeatureEncoderFromDataTransformerNameOuputSparseHandleUnknownInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(from objectivec.IObject, name objectivec.IObject, sparse bool, unknown bool, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLOneHotEncoderClass.class), objc.Sel("featureEncoderFrom:dataTransformerName:ouputSparse:handleUnknown:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), from, name, sparse, unknown, description, description2, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLOneHotEncoderClass MLOneHotEncoderClass) FeatureEncoderFromInputDescriptionOrderedInputFeatureNames(from objectivec.IObject, description objectivec.IObject, names objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLOneHotEncoderClass.class), objc.Sel("featureEncoderFrom:inputDescription:orderedInputFeatureNames:"), from, description, names)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLOneHotEncoderClass MLOneHotEncoderClass) FeatureEncoderFromInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(from objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLOneHotEncoderClass.class), objc.Sel("featureEncoderFrom:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), from, description, description2, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLOneHotEncoderClass MLOneHotEncoderClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLOneHotEncoderClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) FeatureEncoding() foundation.INSOrderedSet {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureEncoding"))
	return foundation.NSOrderedSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) HandleUnknown() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("handleUnknown"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLOneHotEncoder) OuputSparse() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("ouputSparse"))
	return rv
}
