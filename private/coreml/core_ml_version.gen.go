// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLVersion] class.
var (
	_CoreMLVersionClass     CoreMLVersionClass
	_CoreMLVersionClassOnce sync.Once
)

func getCoreMLVersionClass() CoreMLVersionClass {
	_CoreMLVersionClassOnce.Do(func() {
		_CoreMLVersionClass = CoreMLVersionClass{class: objc.GetClass("CoreMLVersion")}
	})
	return _CoreMLVersionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLVersionClass returns the class object for CoreMLVersion.
func GetCoreMLVersionClass() CoreMLVersionClass {
	return getCoreMLVersionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLVersionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLVersionClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLVersionClass) Alloc() CoreMLVersion {
	rv := objc.SendIfResponds[CoreMLVersion](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [CoreMLVersion.FrameworkVersionNumber]
//   - [CoreMLVersion.SetFrameworkVersionNumber]
type CoreMLVersion struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLVersionFromID constructs a [CoreMLVersion] from an objc.ID.
func CoreMLVersionFromID(id objc.ID) CoreMLVersion {
	return CoreMLVersion{objectivec.Object{ID: id}}
}

// Ensure CoreMLVersion implements ICoreMLVersion.
var _ ICoreMLVersion = CoreMLVersion{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLVersion] class.
//
// # Methods
//
//   - [ICoreMLVersion.FrameworkVersionNumber]
//   - [ICoreMLVersion.SetFrameworkVersionNumber]
type ICoreMLVersion interface {
	objectivec.IObject

	// Topic: Methods

	FrameworkVersionNumber() foundation.NSNumber
	SetFrameworkVersionNumber(value foundation.NSNumber)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLVersion) Init() CoreMLVersion {
	rv := objc.SendIfResponds[CoreMLVersion](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLVersion) Autorelease() CoreMLVersion {
	rv := objc.SendIfResponds[CoreMLVersion](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLVersion creates a new CoreMLVersion instance.
func NewCoreMLVersion() CoreMLVersion {
	class := getCoreMLVersionClass()
	rv := objc.SendIfResponds[CoreMLVersion](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_CoreMLVersionClass CoreMLVersionClass) GetInternalFrameworkVersion() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_CoreMLVersionClass.class), objc.Sel("getInternalFrameworkVersion"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLVersion) FrameworkVersionNumber() foundation.NSNumber {
	rv := objc.SendIfResponds[objc.ID](c.ID, objc.Sel("frameworkVersionNumber"))
	return foundation.NSNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (c CoreMLVersion) SetFrameworkVersionNumber(value foundation.NSNumber) {
	objc.SendIfResponds[struct{}](c.ID, objc.Sel("setFrameworkVersionNumber:"), value)
}
