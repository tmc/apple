// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLMetalDeviceChangeInfo] class.
var (
	_MLMetalDeviceChangeInfoClass     MLMetalDeviceChangeInfoClass
	_MLMetalDeviceChangeInfoClassOnce sync.Once
)

func getMLMetalDeviceChangeInfoClass() MLMetalDeviceChangeInfoClass {
	_MLMetalDeviceChangeInfoClassOnce.Do(func() {
		_MLMetalDeviceChangeInfoClass = MLMetalDeviceChangeInfoClass{class: objc.GetClass("MLMetalDeviceChangeInfo")}
	})
	return _MLMetalDeviceChangeInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLMetalDeviceChangeInfoClass returns the class object for MLMetalDeviceChangeInfo.
func GetMLMetalDeviceChangeInfoClass() MLMetalDeviceChangeInfoClass {
	return getMLMetalDeviceChangeInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLMetalDeviceChangeInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLMetalDeviceChangeInfoClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLMetalDeviceChangeInfoClass) Alloc() MLMetalDeviceChangeInfo {
	rv := objc.SendIfResponds[MLMetalDeviceChangeInfo](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLMetalDeviceChangeInfo.ChangeType]
//   - [MLMetalDeviceChangeInfo.MetalDevice]
//   - [MLMetalDeviceChangeInfo.InitWithMetalDeviceChangeType]
type MLMetalDeviceChangeInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLMetalDeviceChangeInfoFromID constructs a [MLMetalDeviceChangeInfo] from an objc.ID.
func MLMetalDeviceChangeInfoFromID(id objc.ID) MLMetalDeviceChangeInfo {
	return MLMetalDeviceChangeInfo{objectivec.Object{ID: id}}
}

// Ensure MLMetalDeviceChangeInfo implements IMLMetalDeviceChangeInfo.
var _ IMLMetalDeviceChangeInfo = MLMetalDeviceChangeInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLMetalDeviceChangeInfo] class.
//
// # Methods
//
//   - [IMLMetalDeviceChangeInfo.ChangeType]
//   - [IMLMetalDeviceChangeInfo.MetalDevice]
//   - [IMLMetalDeviceChangeInfo.InitWithMetalDeviceChangeType]
type IMLMetalDeviceChangeInfo interface {
	objectivec.IObject

	// Topic: Methods

	ChangeType() int64
	MetalDevice() unsafe.Pointer
	InitWithMetalDeviceChangeType(device objectivec.IObject, type_ int64) MLMetalDeviceChangeInfo
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLMetalDeviceChangeInfo) Init() MLMetalDeviceChangeInfo {
	rv := objc.SendIfResponds[MLMetalDeviceChangeInfo](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLMetalDeviceChangeInfo) Autorelease() MLMetalDeviceChangeInfo {
	rv := objc.SendIfResponds[MLMetalDeviceChangeInfo](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLMetalDeviceChangeInfo creates a new MLMetalDeviceChangeInfo instance.
func NewMLMetalDeviceChangeInfo() MLMetalDeviceChangeInfo {
	class := getMLMetalDeviceChangeInfoClass()
	rv := objc.SendIfResponds[MLMetalDeviceChangeInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLMetalDeviceChangeInfoWithMetalDeviceChangeType(device objectivec.IObject, type_ int64) MLMetalDeviceChangeInfo {
	instance := getMLMetalDeviceChangeInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMetalDevice:changeType:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLMetalDeviceChangeInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMetalDevice:changeType:"), device, type_)
	return MLMetalDeviceChangeInfoFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMetalDeviceChangeInfo) InitWithMetalDeviceChangeType(device objectivec.IObject, type_ int64) MLMetalDeviceChangeInfo {
	rv := objc.SendIfResponds[MLMetalDeviceChangeInfo](m.ID, objc.Sel("initWithMetalDevice:changeType:"), device, type_)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMetalDeviceChangeInfo) ChangeType() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("changeType"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLMetalDeviceChangeInfo) MetalDevice() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("metalDevice"))
	return rv
}
