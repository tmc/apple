// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
)

// The class instance for the [VZNetworkBlockDeviceStorageDeviceAttachment] class.
var (
	_VZNetworkBlockDeviceStorageDeviceAttachmentClass     VZNetworkBlockDeviceStorageDeviceAttachmentClass
	_VZNetworkBlockDeviceStorageDeviceAttachmentClassOnce sync.Once
)

func getVZNetworkBlockDeviceStorageDeviceAttachmentClass() VZNetworkBlockDeviceStorageDeviceAttachmentClass {
	_VZNetworkBlockDeviceStorageDeviceAttachmentClassOnce.Do(func() {
		_VZNetworkBlockDeviceStorageDeviceAttachmentClass = VZNetworkBlockDeviceStorageDeviceAttachmentClass{class: objc.GetClass("VZNetworkBlockDeviceStorageDeviceAttachment")}
	})
	return _VZNetworkBlockDeviceStorageDeviceAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZNetworkBlockDeviceStorageDeviceAttachmentClass returns the class object for VZNetworkBlockDeviceStorageDeviceAttachment.
func GetVZNetworkBlockDeviceStorageDeviceAttachmentClass() VZNetworkBlockDeviceStorageDeviceAttachmentClass {
	return getVZNetworkBlockDeviceStorageDeviceAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZNetworkBlockDeviceStorageDeviceAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZNetworkBlockDeviceStorageDeviceAttachmentClass) Class() objc.Class {
	return vc.class
}

func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) _defaultReadOnly() bool {
	rv := objc.SendIfResponds[bool](objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultReadOnly"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultReadOnly is an exported wrapper for the private method _defaultReadOnly.
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) DefaultReadOnly() (bool, error) {
	if !objc.RespondsToSelector(objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultReadOnly")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultReadOnly"}
		return false, err
	}
	return _VZNetworkBlockDeviceStorageDeviceAttachmentClass._defaultReadOnly(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultReadOnly reports whether the receiver responds to the private selector _defaultReadOnly.
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) CanDefaultReadOnly() bool {
	return objc.RespondsToSelector(objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultReadOnly"))
}
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) _defaultSynchronizationMode() int64 {
	rv := objc.SendIfResponds[int64](objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultSynchronizationMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultSynchronizationMode is an exported wrapper for the private method _defaultSynchronizationMode.
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) DefaultSynchronizationMode() (int64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultSynchronizationMode")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultSynchronizationMode"}
		return 0, err
	}
	return _VZNetworkBlockDeviceStorageDeviceAttachmentClass._defaultSynchronizationMode(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultSynchronizationMode reports whether the receiver responds to the private selector _defaultSynchronizationMode.
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) CanDefaultSynchronizationMode() bool {
	return objc.RespondsToSelector(objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultSynchronizationMode"))
}
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) _defaultTimeout() float64 {
	rv := objc.SendIfResponds[float64](objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultTimeout"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultTimeout is an exported wrapper for the private method _defaultTimeout.
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) DefaultTimeout() (float64, error) {
	if !objc.RespondsToSelector(objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultTimeout")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultTimeout"}
		return 0.0, err
	}
	return _VZNetworkBlockDeviceStorageDeviceAttachmentClass._defaultTimeout(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultTimeout reports whether the receiver responds to the private selector _defaultTimeout.
func (_VZNetworkBlockDeviceStorageDeviceAttachmentClass VZNetworkBlockDeviceStorageDeviceAttachmentClass) CanDefaultTimeout() bool {
	return objc.RespondsToSelector(objc.ID(_VZNetworkBlockDeviceStorageDeviceAttachmentClass.class), objc.Sel("_defaultTimeout"))
}
