// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCustomVirtioDeviceDelegateProvider] class.
var (
	_VZCustomVirtioDeviceDelegateProviderClass     VZCustomVirtioDeviceDelegateProviderClass
	_VZCustomVirtioDeviceDelegateProviderClassOnce sync.Once
)

func getVZCustomVirtioDeviceDelegateProviderClass() VZCustomVirtioDeviceDelegateProviderClass {
	_VZCustomVirtioDeviceDelegateProviderClassOnce.Do(func() {
		_VZCustomVirtioDeviceDelegateProviderClass = VZCustomVirtioDeviceDelegateProviderClass{class: objc.GetClass("_VZCustomVirtioDeviceDelegateProvider")}
	})
	return _VZCustomVirtioDeviceDelegateProviderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCustomVirtioDeviceDelegateProviderClass returns the class object for _VZCustomVirtioDeviceDelegateProvider.
func GetVZCustomVirtioDeviceDelegateProviderClass() VZCustomVirtioDeviceDelegateProviderClass {
	return getVZCustomVirtioDeviceDelegateProviderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCustomVirtioDeviceDelegateProviderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCustomVirtioDeviceDelegateProviderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCustomVirtioDeviceDelegateProviderClass) Alloc() VZCustomVirtioDeviceDelegateProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceDelegateProvider](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCustomVirtioDeviceDelegateProvider.Delegate]
//   - [VZCustomVirtioDeviceDelegateProvider.DeviceQueue]
//   - [VZCustomVirtioDeviceDelegateProvider.InitWithDeviceQueueDelegate]
type VZCustomVirtioDeviceDelegateProvider struct {
	VZCustomVirtioDeviceProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCustomVirtioDeviceDelegateProviderFromID constructs a [VZCustomVirtioDeviceDelegateProvider] from an objc.ID.
func VZCustomVirtioDeviceDelegateProviderFromID(id objc.ID) VZCustomVirtioDeviceDelegateProvider {
	return VZCustomVirtioDeviceDelegateProvider{VZCustomVirtioDeviceProvider: VZCustomVirtioDeviceProviderFromID(id)}
}

// Ensure VZCustomVirtioDeviceDelegateProvider implements IVZCustomVirtioDeviceDelegateProvider.
var _ IVZCustomVirtioDeviceDelegateProvider = VZCustomVirtioDeviceDelegateProvider{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCustomVirtioDeviceDelegateProvider] class.
//
// # Methods
//
//   - [IVZCustomVirtioDeviceDelegateProvider.Delegate]
//   - [IVZCustomVirtioDeviceDelegateProvider.DeviceQueue]
//   - [IVZCustomVirtioDeviceDelegateProvider.InitWithDeviceQueueDelegate]
type IVZCustomVirtioDeviceDelegateProvider interface {
	IVZCustomVirtioDeviceProvider

	// Topic: Methods

	Delegate() unsafe.Pointer
	DeviceQueue() objectivec.Object
	InitWithDeviceQueueDelegate(queue objectivec.IObject, delegate objectivec.IObject) VZCustomVirtioDeviceDelegateProvider
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCustomVirtioDeviceDelegateProvider) Init() VZCustomVirtioDeviceDelegateProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceDelegateProvider](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCustomVirtioDeviceDelegateProvider) Autorelease() VZCustomVirtioDeviceDelegateProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceDelegateProvider](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCustomVirtioDeviceDelegateProvider creates a new VZCustomVirtioDeviceDelegateProvider instance.
func NewVZCustomVirtioDeviceDelegateProvider() VZCustomVirtioDeviceDelegateProvider {
	class := getVZCustomVirtioDeviceDelegateProviderClass()
	rv := objc.SendIfResponds[VZCustomVirtioDeviceDelegateProvider](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZCustomVirtioDeviceDelegateProviderWithDeviceQueueDelegate(queue objectivec.IObject, delegate objectivec.IObject) VZCustomVirtioDeviceDelegateProvider {
	instance := getVZCustomVirtioDeviceDelegateProviderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDeviceQueue:delegate:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZCustomVirtioDeviceDelegateProvider{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDeviceQueue:delegate:"), queue, delegate)
	return VZCustomVirtioDeviceDelegateProviderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceDelegateProvider) InitWithDeviceQueueDelegate(queue objectivec.IObject, delegate objectivec.IObject) VZCustomVirtioDeviceDelegateProvider {
	rv := objc.SendIfResponds[VZCustomVirtioDeviceDelegateProvider](v.ID, objc.Sel("initWithDeviceQueue:delegate:"), queue, delegate)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceDelegateProvider) Delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCustomVirtioDeviceDelegateProvider) DeviceQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("deviceQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
