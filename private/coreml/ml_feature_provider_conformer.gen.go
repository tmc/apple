// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFeatureProviderConformer] class.
var (
	_MLFeatureProviderConformerClass     MLFeatureProviderConformerClass
	_MLFeatureProviderConformerClassOnce sync.Once
)

func getMLFeatureProviderConformerClass() MLFeatureProviderConformerClass {
	_MLFeatureProviderConformerClassOnce.Do(func() {
		_MLFeatureProviderConformerClass = MLFeatureProviderConformerClass{class: objc.GetClass("MLFeatureProviderConformer")}
	})
	return _MLFeatureProviderConformerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFeatureProviderConformerClass returns the class object for MLFeatureProviderConformer.
func GetMLFeatureProviderConformerClass() MLFeatureProviderConformerClass {
	return getMLFeatureProviderConformerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFeatureProviderConformerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFeatureProviderConformerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFeatureProviderConformerClass) Alloc() MLFeatureProviderConformer {
	rv := objc.SendIfResponds[MLFeatureProviderConformer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLFeatureProviderConformer._fabricateFeatureForDescriptionError]
//   - [MLFeatureProviderConformer._sequenceConcatConsumesOptionalInputNamed]
//   - [MLFeatureProviderConformer.ConformFeaturesError]
//   - [MLFeatureProviderConformer.DefaultValues]
//   - [MLFeatureProviderConformer.FeatureDescriptions]
//   - [MLFeatureProviderConformer.OptionalInputTypes]
//   - [MLFeatureProviderConformer.PassthroughStateFeatures]
//   - [MLFeatureProviderConformer.UsingRank5Mapping]
//   - [MLFeatureProviderConformer.InitWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures]
type MLFeatureProviderConformer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureProviderConformerFromID constructs a [MLFeatureProviderConformer] from an objc.ID.
func MLFeatureProviderConformerFromID(id objc.ID) MLFeatureProviderConformer {
	return MLFeatureProviderConformer{objectivec.Object{ID: id}}
}

// Ensure MLFeatureProviderConformer implements IMLFeatureProviderConformer.
var _ IMLFeatureProviderConformer = MLFeatureProviderConformer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFeatureProviderConformer] class.
//
// # Methods
//
//   - [IMLFeatureProviderConformer._fabricateFeatureForDescriptionError]
//   - [IMLFeatureProviderConformer._sequenceConcatConsumesOptionalInputNamed]
//   - [IMLFeatureProviderConformer.ConformFeaturesError]
//   - [IMLFeatureProviderConformer.DefaultValues]
//   - [IMLFeatureProviderConformer.FeatureDescriptions]
//   - [IMLFeatureProviderConformer.OptionalInputTypes]
//   - [IMLFeatureProviderConformer.PassthroughStateFeatures]
//   - [IMLFeatureProviderConformer.UsingRank5Mapping]
//   - [IMLFeatureProviderConformer.InitWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures]
type IMLFeatureProviderConformer interface {
	objectivec.IObject

	// Topic: Methods

	_fabricateFeatureForDescriptionError(description objectivec.IObject) (objectivec.IObject, error)
	_sequenceConcatConsumesOptionalInputNamed(named objectivec.IObject) bool
	ConformFeaturesError(features objectivec.IObject) (objectivec.IObject, error)
	DefaultValues() foundation.INSDictionary
	FeatureDescriptions() foundation.INSArray
	OptionalInputTypes() foundation.INSDictionary
	PassthroughStateFeatures() bool
	UsingRank5Mapping() bool
	InitWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures(descriptions objectivec.IObject, values objectivec.IObject, rank5Mapping bool, types objectivec.IObject, features bool) MLFeatureProviderConformer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFeatureProviderConformer) Init() MLFeatureProviderConformer {
	rv := objc.SendIfResponds[MLFeatureProviderConformer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFeatureProviderConformer) Autorelease() MLFeatureProviderConformer {
	rv := objc.SendIfResponds[MLFeatureProviderConformer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFeatureProviderConformer creates a new MLFeatureProviderConformer instance.
func NewMLFeatureProviderConformer() MLFeatureProviderConformer {
	class := getMLFeatureProviderConformerClass()
	rv := objc.SendIfResponds[MLFeatureProviderConformer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLFeatureProviderConformerWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures(descriptions objectivec.IObject, values objectivec.IObject, rank5Mapping bool, types objectivec.IObject, features bool) MLFeatureProviderConformer {
	instance := getMLFeatureProviderConformerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFeatureDescriptions:defaultValues:usingRank5Mapping:optionalInputTypes:passthroughStateFeatures:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLFeatureProviderConformer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFeatureDescriptions:defaultValues:usingRank5Mapping:optionalInputTypes:passthroughStateFeatures:"), descriptions, values, rank5Mapping, types, features)
	return MLFeatureProviderConformerFromID(rv)
}

func (m MLFeatureProviderConformer) _fabricateFeatureForDescriptionError(description objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("_fabricateFeatureForDescription:error:"), description, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// FabricateFeatureForDescriptionError is an exported wrapper for the private method _fabricateFeatureForDescriptionError.
func (m MLFeatureProviderConformer) FabricateFeatureForDescriptionError(description objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_fabricateFeatureForDescription:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_fabricateFeatureForDescription:error:"}
		return nil, err
	}
	return m._fabricateFeatureForDescriptionError(description)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanFabricateFeatureForDescriptionError reports whether the receiver responds to the private selector _fabricateFeatureForDescription:error:.
func (m MLFeatureProviderConformer) CanFabricateFeatureForDescriptionError() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_fabricateFeatureForDescription:error:"))
}
func (m MLFeatureProviderConformer) _sequenceConcatConsumesOptionalInputNamed(named objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("_sequenceConcatConsumesOptionalInputNamed:"), named)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SequenceConcatConsumesOptionalInputNamed is an exported wrapper for the private method _sequenceConcatConsumesOptionalInputNamed.
func (m MLFeatureProviderConformer) SequenceConcatConsumesOptionalInputNamed(named objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(m.ID, objc.Sel("_sequenceConcatConsumesOptionalInputNamed:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sequenceConcatConsumesOptionalInputNamed:"}
		return false, err
	}
	return m._sequenceConcatConsumesOptionalInputNamed(named), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSequenceConcatConsumesOptionalInputNamed reports whether the receiver responds to the private selector _sequenceConcatConsumesOptionalInputNamed:.
func (m MLFeatureProviderConformer) CanSequenceConcatConsumesOptionalInputNamed() bool {
	return objc.RespondsToSelector(m.ID, objc.Sel("_sequenceConcatConsumesOptionalInputNamed:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) ConformFeaturesError(features objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("conformFeatures:error:"), features, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) InitWithFeatureDescriptionsDefaultValuesUsingRank5MappingOptionalInputTypesPassthroughStateFeatures(descriptions objectivec.IObject, values objectivec.IObject, rank5Mapping bool, types objectivec.IObject, features bool) MLFeatureProviderConformer {
	rv := objc.SendIfResponds[MLFeatureProviderConformer](m.ID, objc.Sel("initWithFeatureDescriptions:defaultValues:usingRank5Mapping:optionalInputTypes:passthroughStateFeatures:"), descriptions, values, rank5Mapping, types, features)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) DefaultValues() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("defaultValues"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) FeatureDescriptions() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("featureDescriptions"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) OptionalInputTypes() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("optionalInputTypes"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) PassthroughStateFeatures() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("passthroughStateFeatures"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureProviderConformer) UsingRank5Mapping() bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("usingRank5Mapping"))
	return rv
}
