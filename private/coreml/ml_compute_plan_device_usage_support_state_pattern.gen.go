// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLComputePlanDeviceUsageSupportStatePattern] class.
var (
	_MLComputePlanDeviceUsageSupportStatePatternClass     MLComputePlanDeviceUsageSupportStatePatternClass
	_MLComputePlanDeviceUsageSupportStatePatternClassOnce sync.Once
)

func getMLComputePlanDeviceUsageSupportStatePatternClass() MLComputePlanDeviceUsageSupportStatePatternClass {
	_MLComputePlanDeviceUsageSupportStatePatternClassOnce.Do(func() {
		_MLComputePlanDeviceUsageSupportStatePatternClass = MLComputePlanDeviceUsageSupportStatePatternClass{class: objc.GetClass("MLComputePlanDeviceUsageSupportStatePattern")}
	})
	return _MLComputePlanDeviceUsageSupportStatePatternClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLComputePlanDeviceUsageSupportStatePatternClass returns the class object for MLComputePlanDeviceUsageSupportStatePattern.
func GetMLComputePlanDeviceUsageSupportStatePatternClass() MLComputePlanDeviceUsageSupportStatePatternClass {
	return getMLComputePlanDeviceUsageSupportStatePatternClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLComputePlanDeviceUsageSupportStatePatternClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLComputePlanDeviceUsageSupportStatePatternClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLComputePlanDeviceUsageSupportStatePatternClass) Alloc() MLComputePlanDeviceUsageSupportStatePattern {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportStatePattern](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLComputePlanDeviceUsageSupportStatePattern.IsMatchForValidationMessage]
//   - [MLComputePlanDeviceUsageSupportStatePattern.Regex]
//   - [MLComputePlanDeviceUsageSupportStatePattern.SupportState]
//   - [MLComputePlanDeviceUsageSupportStatePattern.InitWithPatternSupportState]
type MLComputePlanDeviceUsageSupportStatePattern struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputePlanDeviceUsageSupportStatePatternFromID constructs a [MLComputePlanDeviceUsageSupportStatePattern] from an objc.ID.
func MLComputePlanDeviceUsageSupportStatePatternFromID(id objc.ID) MLComputePlanDeviceUsageSupportStatePattern {
	return MLComputePlanDeviceUsageSupportStatePattern{objectivec.Object{ID: id}}
}

// Ensure MLComputePlanDeviceUsageSupportStatePattern implements IMLComputePlanDeviceUsageSupportStatePattern.
var _ IMLComputePlanDeviceUsageSupportStatePattern = MLComputePlanDeviceUsageSupportStatePattern{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLComputePlanDeviceUsageSupportStatePattern] class.
//
// # Methods
//
//   - [IMLComputePlanDeviceUsageSupportStatePattern.IsMatchForValidationMessage]
//   - [IMLComputePlanDeviceUsageSupportStatePattern.Regex]
//   - [IMLComputePlanDeviceUsageSupportStatePattern.SupportState]
//   - [IMLComputePlanDeviceUsageSupportStatePattern.InitWithPatternSupportState]
type IMLComputePlanDeviceUsageSupportStatePattern interface {
	objectivec.IObject

	// Topic: Methods

	IsMatchForValidationMessage(message objectivec.IObject) bool
	Regex() foundation.NSRegularExpression
	SupportState() int64
	InitWithPatternSupportState(pattern objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportStatePattern
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLComputePlanDeviceUsageSupportStatePattern) Init() MLComputePlanDeviceUsageSupportStatePattern {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportStatePattern](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLComputePlanDeviceUsageSupportStatePattern) Autorelease() MLComputePlanDeviceUsageSupportStatePattern {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportStatePattern](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLComputePlanDeviceUsageSupportStatePattern creates a new MLComputePlanDeviceUsageSupportStatePattern instance.
func NewMLComputePlanDeviceUsageSupportStatePattern() MLComputePlanDeviceUsageSupportStatePattern {
	class := getMLComputePlanDeviceUsageSupportStatePatternClass()
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportStatePattern](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLComputePlanDeviceUsageSupportStatePatternWithPatternSupportState(pattern objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportStatePattern {
	instance := getMLComputePlanDeviceUsageSupportStatePatternClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithPattern:supportState:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLComputePlanDeviceUsageSupportStatePattern{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithPattern:supportState:"), pattern, state)
	return MLComputePlanDeviceUsageSupportStatePatternFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportStatePattern) IsMatchForValidationMessage(message objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("isMatchForValidationMessage:"), message)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportStatePattern) InitWithPatternSupportState(pattern objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportStatePattern {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportStatePattern](m.ID, objc.Sel("initWithPattern:supportState:"), pattern, state)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLComputePlanDeviceUsageSupportStatePatternClass MLComputePlanDeviceUsageSupportStatePatternClass) DeviceUsageSupportStatePatternWithPatternSupportState(pattern objectivec.IObject, state int64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLComputePlanDeviceUsageSupportStatePatternClass.class), objc.Sel("deviceUsageSupportStatePatternWithPattern:supportState:"), pattern, state)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportStatePattern) Regex() foundation.NSRegularExpression {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("regex"))
	return foundation.NSRegularExpressionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportStatePattern) SupportState() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("supportState"))
	return rv
}
