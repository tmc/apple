// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLNonMaximumSuppression] class.
var (
	_MLNonMaximumSuppressionClass     MLNonMaximumSuppressionClass
	_MLNonMaximumSuppressionClassOnce sync.Once
)

func getMLNonMaximumSuppressionClass() MLNonMaximumSuppressionClass {
	_MLNonMaximumSuppressionClassOnce.Do(func() {
		_MLNonMaximumSuppressionClass = MLNonMaximumSuppressionClass{class: objc.GetClass("MLNonMaximumSuppression")}
	})
	return _MLNonMaximumSuppressionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLNonMaximumSuppressionClass returns the class object for MLNonMaximumSuppression.
func GetMLNonMaximumSuppressionClass() MLNonMaximumSuppressionClass {
	return getMLNonMaximumSuppressionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLNonMaximumSuppressionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLNonMaximumSuppressionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLNonMaximumSuppressionClass) Alloc() MLNonMaximumSuppression {
	rv := objc.SendIfResponds[MLNonMaximumSuppression](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLNonMaximumSuppression.Parameters]
//   - [MLNonMaximumSuppression.InitWithParametersModelDescriptionConfigurationError]
type MLNonMaximumSuppression struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLNonMaximumSuppressionFromID constructs a [MLNonMaximumSuppression] from an objc.ID.
func MLNonMaximumSuppressionFromID(id objc.ID) MLNonMaximumSuppression {
	return MLNonMaximumSuppression{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLNonMaximumSuppression implements IMLNonMaximumSuppression.
var _ IMLNonMaximumSuppression = MLNonMaximumSuppression{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLNonMaximumSuppression] class.
//
// # Methods
//
//   - [IMLNonMaximumSuppression.Parameters]
//   - [IMLNonMaximumSuppression.InitWithParametersModelDescriptionConfigurationError]
type IMLNonMaximumSuppression interface {
	IMLModelEngine

	// Topic: Methods

	Parameters() IMLNonMaximumSuppressionParameters
	InitWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLNonMaximumSuppression, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLNonMaximumSuppression) Init() MLNonMaximumSuppression {
	rv := objc.SendIfResponds[MLNonMaximumSuppression](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLNonMaximumSuppression) Autorelease() MLNonMaximumSuppression {
	rv := objc.SendIfResponds[MLNonMaximumSuppression](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLNonMaximumSuppression creates a new MLNonMaximumSuppression instance.
func NewMLNonMaximumSuppression() MLNonMaximumSuppression {
	class := getMLNonMaximumSuppressionClass()
	rv := objc.SendIfResponds[MLNonMaximumSuppression](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNonMaximumSuppressionWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLNonMaximumSuppression {
	instance := getMLNonMaximumSuppressionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNonMaximumSuppression{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLNonMaximumSuppressionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNonMaximumSuppressionWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLNonMaximumSuppression {
	instance := getMLNonMaximumSuppressionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNonMaximumSuppression{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLNonMaximumSuppressionFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLNonMaximumSuppressionWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLNonMaximumSuppression, error) {
	var errorPtr objc.ID
	instance := getMLNonMaximumSuppressionClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithParameters:modelDescription:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLNonMaximumSuppression{}, &objc.UnrecognizedSelectorError{Selector: "initWithParameters:modelDescription:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithParameters:modelDescription:configuration:error:"), parameters, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNonMaximumSuppression{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLNonMaximumSuppression{}, objc.ErrInitFailed
	}
	return MLNonMaximumSuppressionFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppression) InitWithParametersModelDescriptionConfigurationError(parameters objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) (MLNonMaximumSuppression, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWithParameters:modelDescription:configuration:error:"), parameters, description, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLNonMaximumSuppression{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLNonMaximumSuppressionFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLNonMaximumSuppressionClass MLNonMaximumSuppressionClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLNonMaximumSuppressionClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLNonMaximumSuppression) Parameters() IMLNonMaximumSuppressionParameters {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameters"))
	return MLNonMaximumSuppressionParametersFromID(objc.ID(rv))
}
