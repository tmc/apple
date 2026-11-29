// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	publicapi "github.com/tmc/apple/coreml"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLParameterDescription] class.
var (
	_MLParameterDescriptionClass     MLParameterDescriptionClass
	_MLParameterDescriptionClassOnce sync.Once
)

func getMLParameterDescriptionClass() MLParameterDescriptionClass {
	_MLParameterDescriptionClassOnce.Do(func() {
		_MLParameterDescriptionClass = MLParameterDescriptionClass{class: objc.GetClass("MLParameterDescription")}
	})
	return _MLParameterDescriptionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLParameterDescriptionClass returns the class object for MLParameterDescription.
func GetMLParameterDescriptionClass() MLParameterDescriptionClass {
	return getMLParameterDescriptionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLParameterDescriptionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLParameterDescriptionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLParameterDescription extends [publicapi.MLParameterDescription] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privcoreml.MLParameterDescription{MLParameterDescription: x}
//
// # Methods
//
//   - [MLParameterDescription.SetDefaultValue]
//   - [MLParameterDescription.SetKey]
//   - [MLParameterDescription.SetNumericConstraint]
type MLParameterDescription struct {
	publicapi.MLParameterDescription
}

var _ publicapi.IMLParameterDescription = MLParameterDescription{}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterDescriptionClass MLParameterDescriptionClass) ParameterDescriptionForKeyBoolParameterSpec(key objectivec.IObject, spec unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterDescriptionClass.class), objc.Sel("parameterDescriptionForKey:boolParameterSpec:"), key, spec)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterDescriptionClass MLParameterDescriptionClass) ParameterDescriptionForKeyDefaultValueNumericConstraint(key objectivec.IObject, value objectivec.IObject, constraint objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterDescriptionClass.class), objc.Sel("parameterDescriptionForKey:defaultValue:numericConstraint:"), key, value, constraint)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterDescriptionClass MLParameterDescriptionClass) ParameterDescriptionForKeyDoubleParameterSpec(key objectivec.IObject, spec unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterDescriptionClass.class), objc.Sel("parameterDescriptionForKey:doubleParameterSpec:"), key, spec)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterDescriptionClass MLParameterDescriptionClass) ParameterDescriptionForKeyInt64ParameterSpec(key objectivec.IObject, spec unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterDescriptionClass.class), objc.Sel("parameterDescriptionForKey:int64ParameterSpec:"), key, spec)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterDescriptionClass MLParameterDescriptionClass) ParameterDescriptionForKeyStringParameterSpec(key objectivec.IObject, spec unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterDescriptionClass.class), objc.Sel("parameterDescriptionForKey:stringParameterSpec:"), key, spec)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterDescriptionClass MLParameterDescriptionClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLParameterDescriptionClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterDescription) SetDefaultValue(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setDefaultValue:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterDescription) SetKey(value publicapi.IMLParameterKey) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setKey:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterDescription) SetNumericConstraint(value publicapi.IMLNumericConstraint) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setNumericConstraint:"), value)
}
