// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/corevideo"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLAppleImageFeatureExtractor] class.
var (
	_MLAppleImageFeatureExtractorClass     MLAppleImageFeatureExtractorClass
	_MLAppleImageFeatureExtractorClassOnce sync.Once
)

func getMLAppleImageFeatureExtractorClass() MLAppleImageFeatureExtractorClass {
	_MLAppleImageFeatureExtractorClassOnce.Do(func() {
		_MLAppleImageFeatureExtractorClass = MLAppleImageFeatureExtractorClass{class: objc.GetClass("MLAppleImageFeatureExtractor")}
	})
	return _MLAppleImageFeatureExtractorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLAppleImageFeatureExtractorClass returns the class object for MLAppleImageFeatureExtractor.
func GetMLAppleImageFeatureExtractorClass() MLAppleImageFeatureExtractorClass {
	return getMLAppleImageFeatureExtractorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLAppleImageFeatureExtractorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLAppleImageFeatureExtractorClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLAppleImageFeatureExtractorClass) Alloc() MLAppleImageFeatureExtractor {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractor](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLAppleImageFeatureExtractor.ComputeScenePrintFeaturesHandleUseCPUOnlyError]
//   - [MLAppleImageFeatureExtractor.FeatureValueFromObjectPrintKeyShape]
//   - [MLAppleImageFeatureExtractor.FeatureValueFromScenePrintElementSize]
//   - [MLAppleImageFeatureExtractor.Parameters]
//   - [MLAppleImageFeatureExtractor.InitWithParametersModelDescriptionFeatureExtractorTypeConfigurationError]
type MLAppleImageFeatureExtractor struct {
	publicapi.MLModel
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLAppleImageFeatureExtractorFromID constructs a [MLAppleImageFeatureExtractor] from an objc.ID.
func MLAppleImageFeatureExtractorFromID(id objc.ID) MLAppleImageFeatureExtractor {
	return MLAppleImageFeatureExtractor{MLModel: publicapi.MLModelFromID(id)}
}

// Ensure MLAppleImageFeatureExtractor implements IMLAppleImageFeatureExtractor.
var _ IMLAppleImageFeatureExtractor = MLAppleImageFeatureExtractor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLAppleImageFeatureExtractor] class.
//
// # Methods
//
//   - [IMLAppleImageFeatureExtractor.ComputeScenePrintFeaturesHandleUseCPUOnlyError]
//   - [IMLAppleImageFeatureExtractor.FeatureValueFromObjectPrintKeyShape]
//   - [IMLAppleImageFeatureExtractor.FeatureValueFromScenePrintElementSize]
//   - [IMLAppleImageFeatureExtractor.Parameters]
//   - [IMLAppleImageFeatureExtractor.InitWithParametersModelDescriptionFeatureExtractorTypeConfigurationError]
type IMLAppleImageFeatureExtractor interface {
	publicapi.IMLModel

	// Topic: Methods

	ComputeScenePrintFeaturesHandleUseCPUOnlyError(features corevideo.CVImageBufferRef, handle objectivec.IObject, cPUOnly bool) (objectivec.IObject, error)
	FeatureValueFromObjectPrintKeyShape(print_ objectivec.IObject, key objectivec.IObject, shape objectivec.IObject) objectivec.IObject
	FeatureValueFromScenePrintElementSize(print_ objectivec.IObject, size uint64) objectivec.IObject
	Parameters() IMLAppleImageFeatureExtractorParameters

	InitWithParametersModelDescriptionFeatureExtractorTypeConfigurationError(parameters objectivec.IObject, description objectivec.IObject, type_ int32, configuration objectivec.IObject) (MLAppleImageFeatureExtractor, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLAppleImageFeatureExtractor) Init() MLAppleImageFeatureExtractor {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractor](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLAppleImageFeatureExtractor) Autorelease() MLAppleImageFeatureExtractor {
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractor](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLAppleImageFeatureExtractor creates a new MLAppleImageFeatureExtractor instance.
func NewMLAppleImageFeatureExtractor() MLAppleImageFeatureExtractor {
	class := getMLAppleImageFeatureExtractorClass()
	rv := objc.SendIfResponds[MLAppleImageFeatureExtractor](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorDescriptionOnlyWithSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (MLAppleImageFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initDescriptionOnlyWithSpecification:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initDescriptionOnlyWithSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleImageFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLAppleImageFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorInterfaceAndMetadataWithCompiledArchiveError(archive unsafe.Pointer) (MLAppleImageFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initInterfaceAndMetadataWithCompiledArchive:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initInterfaceAndMetadataWithCompiledArchive:error:"), archive, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleImageFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLAppleImageFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorWithConfiguration(configuration objectivec.IObject) MLAppleImageFeatureExtractor {
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConfiguration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConfiguration:"), configuration)
	return MLAppleImageFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorWithDescription(description objectivec.IObject) MLAppleImageFeatureExtractor {
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:"), description)
	return MLAppleImageFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLAppleImageFeatureExtractor {
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLAppleImageFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLAppleImageFeatureExtractor {
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLAppleImageFeatureExtractorFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLAppleImageFeatureExtractorWithParametersModelDescriptionFeatureExtractorTypeConfigurationError(parameters objectivec.IObject, description objectivec.IObject, type_ int32, configuration objectivec.IObject) (MLAppleImageFeatureExtractor, error) {
	var errorPtr objc.ID
	instance := getMLAppleImageFeatureExtractorClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:featureExtractorType:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLAppleImageFeatureExtractor{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:featureExtractorType:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:featureExtractorType:configuration:error:"), parameters, description, type_, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLAppleImageFeatureExtractor{}, objc.ErrInitFailed
	}
	return MLAppleImageFeatureExtractorFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractor) ComputeScenePrintFeaturesHandleUseCPUOnlyError(features corevideo.CVImageBufferRef, handle objectivec.IObject, cPUOnly bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("computeScenePrintFeatures:handle:useCPUOnly:error:"), features, handle, cPUOnly, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractor) FeatureValueFromObjectPrintKeyShape(print_ objectivec.IObject, key objectivec.IObject, shape objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValueFromObjectPrint:key:shape:"), print_, key, shape)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractor) FeatureValueFromScenePrintElementSize(print_ objectivec.IObject, size uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureValueFromScenePrint:elementSize:"), print_, size)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractor) InitWithParametersModelDescriptionFeatureExtractorTypeConfigurationError(parameters objectivec.IObject, description objectivec.IObject, type_ int32, configuration objectivec.IObject) (MLAppleImageFeatureExtractor, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:featureExtractorType:configuration:error:"), parameters, description, type_, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLAppleImageFeatureExtractor{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLAppleImageFeatureExtractorFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLAppleImageFeatureExtractorClass MLAppleImageFeatureExtractorClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLAppleImageFeatureExtractorClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLAppleImageFeatureExtractor) Parameters() IMLAppleImageFeatureExtractorParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLAppleImageFeatureExtractorParametersFromID(objc.ID(rv))
}
