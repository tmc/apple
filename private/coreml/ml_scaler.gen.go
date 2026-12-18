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

// The class instance for the [MLScaler] class.
var (
	_MLScalerClass     MLScalerClass
	_MLScalerClassOnce sync.Once
)

func getMLScalerClass() MLScalerClass {
	_MLScalerClassOnce.Do(func() {
		_MLScalerClass = MLScalerClass{class: objc.GetClass("MLScaler")}
	})
	return _MLScalerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLScalerClass returns the class object for MLScaler.
func GetMLScalerClass() MLScalerClass {
	return getMLScalerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLScalerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLScalerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLScalerClass) Alloc() MLScaler {
	rv := objc.SendIfResponds[MLScaler](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLScaler.ScaleValue]
//   - [MLScaler.ShiftValue]
//   - [MLScaler.InitWithShiftValueScaleValueDescriptionConfiguration]
type MLScaler struct {
	MLModelEngine
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLScalerFromID constructs a [MLScaler] from an objc.ID.
func MLScalerFromID(id objc.ID) MLScaler {
	return MLScaler{MLModelEngine: MLModelEngineFromID(id)}
}

// Ensure MLScaler implements IMLScaler.
var _ IMLScaler = MLScaler{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLScaler] class.
//
// # Methods
//
//   - [IMLScaler.ScaleValue]
//   - [IMLScaler.ShiftValue]
//   - [IMLScaler.InitWithShiftValueScaleValueDescriptionConfiguration]
type IMLScaler interface {
	IMLModelEngine

	// Topic: Methods

	ScaleValue() publicapi.IMLFeatureValue
	ShiftValue() publicapi.IMLFeatureValue
	InitWithShiftValueScaleValueDescriptionConfiguration(value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) MLScaler
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLScaler) Init() MLScaler {
	rv := objc.SendIfResponds[MLScaler](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLScaler) Autorelease() MLScaler {
	rv := objc.SendIfResponds[MLScaler](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLScaler creates a new MLScaler instance.
func NewMLScaler() MLScaler {
	class := getMLScalerClass()
	rv := objc.SendIfResponds[MLScaler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLScalerWithDescriptionConfiguration(description objectivec.IObject, configuration objectivec.IObject) MLScaler {
	instance := getMLScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescription:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescription:configuration:"), description, configuration)
	return MLScalerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLScalerWithNameInputDescriptionOutputDescriptionOrderedInputFeatureNamesOrderedOutputFeatureNamesConfiguration(name objectivec.IObject, description objectivec.IObject, description2 objectivec.IObject, names objectivec.IObject, names2 objectivec.IObject, configuration objectivec.IObject) MLScaler {
	instance := getMLScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithName:inputDescription:outputDescription:orderedInputFeatureNames:orderedOutputFeatureNames:configuration:"), name, description, description2, names, names2, configuration)
	return MLScalerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLScalerWithShiftValueScaleValueDescriptionConfiguration(value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) MLScaler {
	instance := getMLScalerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithShiftValue:scaleValue:description:configuration:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLScaler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithShiftValue:scaleValue:description:configuration:"), value, value2, description, configuration)
	return MLScalerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLScaler) InitWithShiftValueScaleValueDescriptionConfiguration(value objectivec.IObject, value2 objectivec.IObject, description objectivec.IObject, configuration objectivec.IObject) MLScaler {
	rv := objc.SendIfResponds[MLScaler](m.ID, objc.Sel("initWithShiftValue:scaleValue:description:configuration:"), value, value2, description, configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLScalerClass MLScalerClass) LoadModelFromSpecificationConfigurationError(specification unsafe.Pointer, configuration objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLScalerClass.class), objc.Sel("loadModelFromSpecification:configuration:error:"), specification, configuration, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLScaler) ScaleValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("scaleValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLScaler) ShiftValue() publicapi.IMLFeatureValue {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("shiftValue"))
	return publicapi.MLFeatureValueFromID(objc.ID(rv))
}
