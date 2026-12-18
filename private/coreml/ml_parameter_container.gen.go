// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLParameterContainer] class.
var (
	_MLParameterContainerClass     MLParameterContainerClass
	_MLParameterContainerClassOnce sync.Once
)

func getMLParameterContainerClass() MLParameterContainerClass {
	_MLParameterContainerClassOnce.Do(func() {
		_MLParameterContainerClass = MLParameterContainerClass{class: objc.GetClass("MLParameterContainer")}
	})
	return _MLParameterContainerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLParameterContainerClass returns the class object for MLParameterContainer.
func GetMLParameterContainerClass() MLParameterContainerClass {
	return getMLParameterContainerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLParameterContainerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLParameterContainerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLParameterContainerClass) Alloc() MLParameterContainer {
	rv := objc.SendIfResponds[MLParameterContainer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLParameterContainer.CurrentParameterValues]
//   - [MLParameterContainer.SetCurrentParameterValues]
//   - [MLParameterContainer.EncodeWithCoder]
//   - [MLParameterContainer.ParameterDescriptions]
//   - [MLParameterContainer.SetParameterDescriptions]
//   - [MLParameterContainer.ParameterKeys]
//   - [MLParameterContainer.SetParameterKeys]
//   - [MLParameterContainer.SetCurrentValueForKeyError]
//   - [MLParameterContainer.ValidateParameterValueGivenConstraint]
//   - [MLParameterContainer.InitWithCoder]
type MLParameterContainer struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLParameterContainerFromID constructs a [MLParameterContainer] from an objc.ID.
func MLParameterContainerFromID(id objc.ID) MLParameterContainer {
	return MLParameterContainer{objectivec.Object{ID: id}}
}

// Ensure MLParameterContainer implements IMLParameterContainer.
var _ IMLParameterContainer = MLParameterContainer{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLParameterContainer] class.
//
// # Methods
//
//   - [IMLParameterContainer.CurrentParameterValues]
//   - [IMLParameterContainer.SetCurrentParameterValues]
//   - [IMLParameterContainer.EncodeWithCoder]
//   - [IMLParameterContainer.ParameterDescriptions]
//   - [IMLParameterContainer.SetParameterDescriptions]
//   - [IMLParameterContainer.ParameterKeys]
//   - [IMLParameterContainer.SetParameterKeys]
//   - [IMLParameterContainer.SetCurrentValueForKeyError]
//   - [IMLParameterContainer.ValidateParameterValueGivenConstraint]
//   - [IMLParameterContainer.InitWithCoder]
type IMLParameterContainer interface {
	objectivec.IObject

	// Topic: Methods

	CurrentParameterValues() foundation.INSDictionary
	SetCurrentParameterValues(value foundation.INSDictionary)
	EncodeWithCoder(coder foundation.INSCoder)
	ParameterDescriptions() foundation.INSDictionary
	SetParameterDescriptions(value foundation.INSDictionary)
	ParameterKeys() foundation.INSArray
	SetParameterKeys(value foundation.INSArray)
	SetCurrentValueForKeyError(value objectivec.IObject, key objectivec.IObject) (bool, error)
	ValidateParameterValueGivenConstraint(value objectivec.IObject, constraint objectivec.IObject) bool
	InitWithCoder(coder foundation.INSCoder) MLParameterContainer
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLParameterContainer) Init() MLParameterContainer {
	rv := objc.SendIfResponds[MLParameterContainer](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLParameterContainer) Autorelease() MLParameterContainer {
	rv := objc.SendIfResponds[MLParameterContainer](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLParameterContainer creates a new MLParameterContainer instance.
func NewMLParameterContainer() MLParameterContainer {
	class := getMLParameterContainerClass()
	rv := objc.SendIfResponds[MLParameterContainer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLParameterContainerWithCoder(coder objectivec.IObject) MLParameterContainer {
	instance := getMLParameterContainerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLParameterContainer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return MLParameterContainerFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) EncodeWithCoder(coder foundation.INSCoder) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("encodeWithCoder:"), coder)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) SetCurrentValueForKeyError(value objectivec.IObject, key objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("setCurrentValue:forKey:error:"), value, key, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("setCurrentValue:forKey:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) ValidateParameterValueGivenConstraint(value objectivec.IObject, constraint objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("validateParameterValue:givenConstraint:"), value, constraint)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) InitWithCoder(coder foundation.INSCoder) MLParameterContainer {
	rv := objc.SendIfResponds[MLParameterContainer](m.ID, objc.Sel("initWithCoder:"), coder)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterContainerClass MLParameterContainerClass) ParameterContainerForDescriptions(for_ objectivec.IObject, descriptions objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLParameterContainerClass.class), objc.Sel("parameterContainerFor:descriptions:"), for_, descriptions)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLParameterContainerClass MLParameterContainerClass) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLParameterContainerClass.class), objc.Sel("supportsSecureCoding"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) CurrentParameterValues() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("currentParameterValues"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) SetCurrentParameterValues(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setCurrentParameterValues:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) ParameterDescriptions() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterDescriptions"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) SetParameterDescriptions(value foundation.INSDictionary) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParameterDescriptions:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) ParameterKeys() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("parameterKeys"))
	return foundation.NSArrayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLParameterContainer) SetParameterKeys(value foundation.INSArray) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setParameterKeys:"), value)
}
