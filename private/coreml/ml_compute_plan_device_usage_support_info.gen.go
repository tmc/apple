// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLComputePlanDeviceUsageSupportInfo] class.
var (
	_MLComputePlanDeviceUsageSupportInfoClass     MLComputePlanDeviceUsageSupportInfoClass
	_MLComputePlanDeviceUsageSupportInfoClassOnce sync.Once
)

func getMLComputePlanDeviceUsageSupportInfoClass() MLComputePlanDeviceUsageSupportInfoClass {
	_MLComputePlanDeviceUsageSupportInfoClassOnce.Do(func() {
		_MLComputePlanDeviceUsageSupportInfoClass = MLComputePlanDeviceUsageSupportInfoClass{class: objc.GetClass("MLComputePlanDeviceUsageSupportInfo")}
	})
	return _MLComputePlanDeviceUsageSupportInfoClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLComputePlanDeviceUsageSupportInfoClass returns the class object for MLComputePlanDeviceUsageSupportInfo.
func GetMLComputePlanDeviceUsageSupportInfoClass() MLComputePlanDeviceUsageSupportInfoClass {
	return getMLComputePlanDeviceUsageSupportInfoClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLComputePlanDeviceUsageSupportInfoClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLComputePlanDeviceUsageSupportInfoClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLComputePlanDeviceUsageSupportInfoClass) Alloc() MLComputePlanDeviceUsageSupportInfo {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportInfo](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLComputePlanDeviceUsageSupportInfo.ComputeDevice]
//   - [MLComputePlanDeviceUsageSupportInfo.State]
//   - [MLComputePlanDeviceUsageSupportInfo.InitWithComputeDeviceSupportState]
type MLComputePlanDeviceUsageSupportInfo struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLComputePlanDeviceUsageSupportInfoFromID constructs a [MLComputePlanDeviceUsageSupportInfo] from an objc.ID.
func MLComputePlanDeviceUsageSupportInfoFromID(id objc.ID) MLComputePlanDeviceUsageSupportInfo {
	return MLComputePlanDeviceUsageSupportInfo{objectivec.Object{ID: id}}
}

// Ensure MLComputePlanDeviceUsageSupportInfo implements IMLComputePlanDeviceUsageSupportInfo.
var _ IMLComputePlanDeviceUsageSupportInfo = MLComputePlanDeviceUsageSupportInfo{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLComputePlanDeviceUsageSupportInfo] class.
//
// # Methods
//
//   - [IMLComputePlanDeviceUsageSupportInfo.ComputeDevice]
//   - [IMLComputePlanDeviceUsageSupportInfo.State]
//   - [IMLComputePlanDeviceUsageSupportInfo.InitWithComputeDeviceSupportState]
type IMLComputePlanDeviceUsageSupportInfo interface {
	objectivec.IObject

	// Topic: Methods

	ComputeDevice() unsafe.Pointer
	State() int64
	InitWithComputeDeviceSupportState(device objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportInfo
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLComputePlanDeviceUsageSupportInfo) Init() MLComputePlanDeviceUsageSupportInfo {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportInfo](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLComputePlanDeviceUsageSupportInfo) Autorelease() MLComputePlanDeviceUsageSupportInfo {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportInfo](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLComputePlanDeviceUsageSupportInfo creates a new MLComputePlanDeviceUsageSupportInfo instance.
func NewMLComputePlanDeviceUsageSupportInfo() MLComputePlanDeviceUsageSupportInfo {
	class := getMLComputePlanDeviceUsageSupportInfoClass()
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewMLComputePlanDeviceUsageSupportInfoWithComputeDeviceSupportState(device objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportInfo {
	instance := getMLComputePlanDeviceUsageSupportInfoClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithComputeDevice:supportState:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLComputePlanDeviceUsageSupportInfo{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithComputeDevice:supportState:"), device, state)
	return MLComputePlanDeviceUsageSupportInfoFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportInfo) InitWithComputeDeviceSupportState(device objectivec.IObject, state int64) MLComputePlanDeviceUsageSupportInfo {
	rv := objc.SendIfResponds[MLComputePlanDeviceUsageSupportInfo](m.ID, objc.Sel("initWithComputeDevice:supportState:"), device, state)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportInfo) ComputeDevice() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("computeDevice"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLComputePlanDeviceUsageSupportInfo) State() int64 {
	rv := objc.SendIfResponds[int64](m.ID, objc.Sel("state"))
	return rv
}
