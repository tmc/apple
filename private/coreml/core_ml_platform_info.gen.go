// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLPlatformInfo] class.
var (
	_CoreMLPlatformInfoClass     CoreMLPlatformInfoClass
	_CoreMLPlatformInfoClassOnce sync.Once
)

func getCoreMLPlatformInfoClass() CoreMLPlatformInfoClass {
	_CoreMLPlatformInfoClassOnce.Do(func() {
		_CoreMLPlatformInfoClass = CoreMLPlatformInfoClass{class: objc.GetClass("CoreML.PlatformInfo")}
	})
	return _CoreMLPlatformInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLPlatformInfoClass returns the class object for CoreML.PlatformInfo.
func GetCoreMLPlatformInfoClass() CoreMLPlatformInfoClass {
	return getCoreMLPlatformInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLPlatformInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLPlatformInfoClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLPlatformInfoClass) Alloc() CoreMLPlatformInfo {
	rv := objc.SendIfResponds[CoreMLPlatformInfo](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLPlatformInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLPlatformInfoFromID constructs a [CoreMLPlatformInfo] from an objc.ID.
func CoreMLPlatformInfoFromID(id objc.ID) CoreMLPlatformInfo {
	return CoreMLPlatformInfo{objectivec.Object{ID: id}}
}

// Ensure CoreMLPlatformInfo implements ICoreMLPlatformInfo.
var _ ICoreMLPlatformInfo = CoreMLPlatformInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLPlatformInfo] class.
type ICoreMLPlatformInfo interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLPlatformInfo) Init() CoreMLPlatformInfo {
	rv := objc.SendIfResponds[CoreMLPlatformInfo](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLPlatformInfo) Autorelease() CoreMLPlatformInfo {
	rv := objc.SendIfResponds[CoreMLPlatformInfo](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLPlatformInfo creates a new CoreMLPlatformInfo instance.
func NewCoreMLPlatformInfo() CoreMLPlatformInfo {
	class := getCoreMLPlatformInfoClass()
	rv := objc.SendIfResponds[CoreMLPlatformInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
