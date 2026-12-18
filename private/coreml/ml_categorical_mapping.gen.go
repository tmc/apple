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

// The class instance for the [MLCategoricalMapping] class.
var (
	_MLCategoricalMappingClass     MLCategoricalMappingClass
	_MLCategoricalMappingClassOnce sync.Once
)

func getMLCategoricalMappingClass() MLCategoricalMappingClass {
	_MLCategoricalMappingClassOnce.Do(func() {
		_MLCategoricalMappingClass = MLCategoricalMappingClass{class: objc.GetClass("MLCategoricalMapping")}
	})
	return _MLCategoricalMappingClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLCategoricalMappingClass returns the class object for MLCategoricalMapping.
func GetMLCategoricalMappingClass() MLCategoricalMappingClass {
	return getMLCategoricalMappingClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLCategoricalMappingClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLCategoricalMappingClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLCategoricalMappingClass) Alloc() MLCategoricalMapping {
	rv := objc.SendIfResponds[MLCategoricalMapping](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLCategoricalMapping.MapFeatureError]
//   - [MLCategoricalMapping.Mapping]
//   - [MLCategoricalMapping.ValueOnUnknown]
//   - [MLCategoricalMapping.InitWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type MLCategoricalMapping struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLCategoricalMappingFromID constructs a [MLCategoricalMapping] from an objc.ID.
func MLCategoricalMappingFromID(id objc.ID) MLCategoricalMapping {
	return MLCategoricalMapping{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLCategoricalMapping implements IMLCategoricalMapping.
var _ IMLCategoricalMapping = MLCategoricalMapping{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLCategoricalMapping] class.
//
// # Methods
//
//   - [IMLCategoricalMapping.MapFeatureError]
//   - [IMLCategoricalMapping.Mapping]
//   - [IMLCategoricalMapping.ValueOnUnknown]
//   - [IMLCategoricalMapping.InitWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration]
type IMLCategoricalMapping interface {
	IMLModelEngine

	// Topic: Methods

	MapFeatureError(feature objectivec.IObject) (objectivec.IObject, error)
	Mapping() foundation.INSDictionary
	ValueOnUnknown() publicapi.IMLFeatureValue
	InitWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(mapping objectivec.IObject, unknown objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLCategoricalMapping) Init() MLCategoricalMapping {
	rv := objc.SendIfResponds[MLCategoricalMapping](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLCategoricalMapping) Autorelease() MLCategoricalMapping {
	rv := objc.SendIfResponds[MLCategoricalMapping](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLCategoricalMapping creates a new MLCategoricalMapping instance.
func NewMLCategoricalMapping() MLCategoricalMapping {
	class := getMLCategoricalMappingClass()
	rv := objc.SendIfResponds[MLCategoricalMapping](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCategoricalMappingWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	instance := getMLCategoricalMappingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCategoricalMapping{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLCategoricalMappingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCategoricalMappingWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(mapping objectivec.IObject, unknown objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	instance := getMLCategoricalMappingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMapping:valueOnUnknown:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCategoricalMapping{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMapping:valueOnUnknown:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), mapping, unknown, name, description, description2, names, names2, configuration)
	return MLCategoricalMappingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLCategoricalMappingWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	instance := getMLCategoricalMappingClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLCategoricalMapping{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLCategoricalMappingFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCategoricalMapping) MapFeatureError(feature objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("mapFeature:error:"), feature, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCategoricalMapping) InitWithMappingValueOnUnknownDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(mapping objectivec.IObject, unknown objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLCategoricalMapping {
	rv := objc.SendIfResponds[MLCategoricalMapping](m.ID, objc.Sel("initWithMapping:valueOnUnknown:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), mapping, unknown, name, description, description2, names, names2, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLCategoricalMappingClass MLCategoricalMappingClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLCategoricalMappingClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCategoricalMapping) Mapping() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("mapping"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLCategoricalMapping) ValueOnUnknown() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("valueOnUnknown"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}
