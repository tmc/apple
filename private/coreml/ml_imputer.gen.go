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

// The class instance for the [MLImputer] class.
var (
	_MLImputerClass     MLImputerClass
	_MLImputerClassOnce sync.Once
)

func getMLImputerClass() MLImputerClass {
	_MLImputerClassOnce.Do(func() {
		_MLImputerClass = MLImputerClass{class: objc.GetClass("MLImputer")}
	})
	return _MLImputerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLImputerClass returns the class object for MLImputer.
func GetMLImputerClass() MLImputerClass {
	return getMLImputerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLImputerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLImputerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLImputerClass) Alloc() MLImputer {
	rv := objc.SendIfResponds[MLImputer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLImputer.ImputeValue]
//   - [MLImputer.ReplaceValue]
//   - [MLImputer.InitWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError]
type MLImputer struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLImputerFromID constructs a [MLImputer] from an objc.ID.
func MLImputerFromID(id objc.ID) MLImputer {
	return MLImputer{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLImputer implements IMLImputer.
var _ IMLImputer = MLImputer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLImputer] class.
//
// # Methods
//
//   - [IMLImputer.ImputeValue]
//   - [IMLImputer.ReplaceValue]
//   - [IMLImputer.InitWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError]
type IMLImputer interface {
	IMLModelEngine

	// Topic: Methods

	ImputeValue() publicapi.IMLFeatureValue
	ReplaceValue() publicapi.IMLFeatureValue
	InitWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLImputer, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLImputer) Init() MLImputer {
	rv := objc.SendIfResponds[MLImputer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLImputer) Autorelease() MLImputer {
	rv := objc.SendIfResponds[MLImputer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLImputer creates a new MLImputer instance.
func NewMLImputer() MLImputer {
	class := getMLImputerClass()
	rv := objc.SendIfResponds[MLImputer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLImputerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLImputer {
	instance := getMLImputerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLImputer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLImputerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLImputerWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLImputer, error) {
	var errorPtr objc.ID
	instance := getMLImputerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWith:imputeValue:replaceValue:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLImputer{}, &objc.UnrecognizedSelectorError{Selector: "initWith:imputeValue:replaceValue:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWith:imputeValue:replaceValue:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:"), with, value, value2, description, description2, names, names2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLImputer{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return MLImputer{}, objc.ErrInitFailed
	}
	return MLImputerFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLImputerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLImputer {
	instance := getMLImputerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLImputer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLImputerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImputer) InitWithImputeValueReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfigurationError(with objectivec.IObject, value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) (MLImputer, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("initWith:imputeValue:replaceValue:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:error:"), with, value, value2, description, description2, names, names2, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return MLImputer{}, foundation.NSErrorFrom(errorPtr)
	}
	return MLImputerFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImputerClass MLImputerClass) ImputeValueFromReplaceValueDataTransformerNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesError(from objectivec.IObject, value objectivec.IObject, name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImputerClass.class), objc.Sel("imputeValueFrom:replaceValue:dataTransformerName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:error:"), from, value, name, description, description2, names, names2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImputerClass MLImputerClass) ImputeValueFromReplaceValueInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesError(from objectivec.IObject, value objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImputerClass.class), objc.Sel("imputeValueFrom:replaceValue:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:error:"), from, value, description, description2, names, names2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLImputerClass MLImputerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLImputerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImputer) ImputeValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("imputeValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLImputer) ReplaceValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("replaceValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}
