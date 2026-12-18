// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLArrayFeatureExtractor] class.
var (
	_MLArrayFeatureExtractorClass     MLArrayFeatureExtractorClass
	_MLArrayFeatureExtractorClassOnce sync.Once
)

func getMLArrayFeatureExtractorClass() MLArrayFeatureExtractorClass {
	_MLArrayFeatureExtractorClassOnce.Do(func() {
		_MLArrayFeatureExtractorClass = MLArrayFeatureExtractorClass{class: objc.GetClass("MLArrayFeatureExtractor")}
	})
	return _MLArrayFeatureExtractorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLArrayFeatureExtractorClass returns the class object for MLArrayFeatureExtractor.
func GetMLArrayFeatureExtractorClass() MLArrayFeatureExtractorClass {
	return getMLArrayFeatureExtractorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLArrayFeatureExtractorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLArrayFeatureExtractorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLArrayFeatureExtractorClass) Alloc() MLArrayFeatureExtractor {
	rv := objc.SendIfResponds[MLArrayFeatureExtractor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLArrayFeatureExtractor.ArrayColumnName]
//   - [MLArrayFeatureExtractor.ExtractIndices]
//   - [MLArrayFeatureExtractor.OutputType]
//   - [MLArrayFeatureExtractor.InitWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type MLArrayFeatureExtractor struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLArrayFeatureExtractorFromID constructs a [MLArrayFeatureExtractor] from an objc.ID.
func MLArrayFeatureExtractorFromID(id objc.ID) MLArrayFeatureExtractor {
	return MLArrayFeatureExtractor{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLArrayFeatureExtractor implements IMLArrayFeatureExtractor.
var _ IMLArrayFeatureExtractor = MLArrayFeatureExtractor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLArrayFeatureExtractor] class.
//
// # Methods
//
//   - [IMLArrayFeatureExtractor.ArrayColumnName]
//   - [IMLArrayFeatureExtractor.ExtractIndices]
//   - [IMLArrayFeatureExtractor.OutputType]
//   - [IMLArrayFeatureExtractor.InitWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type IMLArrayFeatureExtractor interface {
	publicapi.IMLModel

	// Topic: Methods

	ArrayColumnName() string
	ExtractIndices() foundation.INSArray
	OutputType() int64

	InitWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, indices objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLArrayFeatureExtractor) Init() MLArrayFeatureExtractor {
	rv := objc.SendIfResponds[MLArrayFeatureExtractor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLArrayFeatureExtractor) Autorelease() MLArrayFeatureExtractor {
	rv := objc.SendIfResponds[MLArrayFeatureExtractor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLArrayFeatureExtractor creates a new MLArrayFeatureExtractor instance.
func NewMLArrayFeatureExtractor() MLArrayFeatureExtractor {
	class := getMLArrayFeatureExtractorClass()
	rv := objc.SendIfResponds[MLArrayFeatureExtractor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLArrayFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLArrayFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLArrayFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLArrayFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLArrayFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLArrayFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLArrayFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLArrayFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorWithConfiguration(configuration objectivec.IObject) MLArrayFeatureExtractor {
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLArrayFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorWithDescription(description objectivec.IObject) MLArrayFeatureExtractor {
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLArrayFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLArrayFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, indices objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:indices:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:indices:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, indices, name, description, description2, names, names2, configuration)
	return MLArrayFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLArrayFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	instance := getMLArrayFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLArrayFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLArrayFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayFeatureExtractor) InitWithIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(with objectivec.IObject, indices objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLArrayFeatureExtractor {
	rv := objc.SendIfResponds[MLArrayFeatureExtractor](m.ID, objc.Sel("initWith:indices:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), with, indices, name, description, description2, names, names2, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArrayFeatureExtractorClass MLArrayFeatureExtractorClass) ExtractArrayElementIndicesDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(element objectivec.IObject, indices objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLArrayFeatureExtractorClass.class), objc.Sel("extractArrayElement:indices:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), element, indices, name, description, description2, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArrayFeatureExtractorClass MLArrayFeatureExtractorClass) ExtractArrayElementIndicesInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNames(element objectivec.IObject, indices objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLArrayFeatureExtractorClass.class), objc.Sel("extractArrayElement:indices:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:"), element, indices, description, description2, names, names2)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLArrayFeatureExtractorClass MLArrayFeatureExtractorClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLArrayFeatureExtractorClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayFeatureExtractor) ArrayColumnName() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("arrayColumnName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayFeatureExtractor) ExtractIndices() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("extractIndices"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLArrayFeatureExtractor) OutputType() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("outputType"))
	return rv
}
