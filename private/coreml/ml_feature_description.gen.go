// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFeatureDescription] class.
var (
	_MLFeatureDescriptionClass     MLFeatureDescriptionClass
	_MLFeatureDescriptionClassOnce sync.Once
)

func getMLFeatureDescriptionClass() MLFeatureDescriptionClass {
	_MLFeatureDescriptionClassOnce.Do(func() {
		_MLFeatureDescriptionClass = MLFeatureDescriptionClass{class: objc.GetClass("MLFeatureDescription")}
	})
	return _MLFeatureDescriptionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFeatureDescriptionClass returns the class object for MLFeatureDescription.
func GetMLFeatureDescriptionClass() MLFeatureDescriptionClass {
	return getMLFeatureDescriptionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFeatureDescriptionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFeatureDescriptionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFeatureDescription extends [publicapi.MLFeatureDescription] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLFeatureDescription{MLFeatureDescription: x}
//
// # Methods
//
//   - [MLFeatureDescription.AllowsValuesWithDescription]
//   - [MLFeatureDescription.DebugQuickLookObject]
//   - [MLFeatureDescription.IsAllowedValueError]
//   - [MLFeatureDescription.InitWithNameTypeOptionalContraints]
//   - [MLFeatureDescription.DictionaryConstraintCached]
//   - [MLFeatureDescription.ImageConstraintCached]
//   - [MLFeatureDescription.MultiArrayConstraintCached]
//   - [MLFeatureDescription.SequenceConstraintCached]
//   - [MLFeatureDescription.ValueConstraints]
//   - [MLFeatureDescription.SetValueConstraints]
type MLFeatureDescription struct {
	publicapi.MLFeatureDescription
}

var _ publicapi.IMLFeatureDescription = MLFeatureDescription{}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) AllowsValuesWithDescription(description objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("allowsValuesWithDescription:"), description)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) DebugQuickLookObject() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("debugQuickLookObject"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) IsAllowedValueError(value objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isAllowedValue:error:"), value, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("isAllowedValue:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) InitWithNameTypeOptionalContraints(name objectivec.IObject, type_ int64, optional bool, contraints objectivec.IObject) publicapi.MLFeatureDescription {
	rv := objc.SendIfResponds[publicapi.MLFeatureDescription](m.ID, objc.Sel("initWithName:type:optional:contraints:"), name, type_, optional, contraints)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureDescriptionClass MLFeatureDescriptionClass) FeatureDescriptionWithNameTypeOptionalConstraints(name objectivec.IObject, type_ int64, optional bool, constraints objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFeatureDescriptionClass.class), objc.Sel("featureDescriptionWithName:type:optional:constraints:"), name, type_, optional, constraints)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFeatureDescriptionClass MLFeatureDescriptionClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLFeatureDescriptionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) DictionaryConstraintCached() publicapi.IMLDictionaryConstraint {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("dictionaryConstraintCached"))
	return publicapi.MLDictionaryConstraintFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) ImageConstraintCached() publicapi.IMLImageConstraint {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("imageConstraintCached"))
	return publicapi.MLImageConstraintFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) MultiArrayConstraintCached() publicapi.IMLMultiArrayConstraint {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("multiArrayConstraintCached"))
	return publicapi.MLMultiArrayConstraintFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) SequenceConstraintCached() publicapi.IMLSequenceConstraint {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("sequenceConstraintCached"))
	return publicapi.MLSequenceConstraintFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) ValueConstraints() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("valueConstraints"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFeatureDescription) SetValueConstraints(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setValueConstraints:"), value)
}
