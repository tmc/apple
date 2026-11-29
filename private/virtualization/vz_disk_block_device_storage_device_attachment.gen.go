// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDiskBlockDeviceStorageDeviceAttachment extends [publicapi.VZDiskBlockDeviceStorageDeviceAttachment] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZDiskBlockDeviceStorageDeviceAttachment{VZDiskBlockDeviceStorageDeviceAttachment: x}
//
// # Methods
//
//   - [VZDiskBlockDeviceStorageDeviceAttachment._initWithURLReadOnlySynchronizationModeError]
//   - [VZDiskBlockDeviceStorageDeviceAttachment.InitWithURLReadOnlySynchronizationModeError]
//   - [VZDiskBlockDeviceStorageDeviceAttachment.CanInitWithURLReadOnlySynchronizationModeError]
//   - [VZDiskBlockDeviceStorageDeviceAttachment._url]
//   - [VZDiskBlockDeviceStorageDeviceAttachment.CanUrl]
//   - [VZDiskBlockDeviceStorageDeviceAttachment.Url]
type VZDiskBlockDeviceStorageDeviceAttachment struct {
	publicapi.VZDiskBlockDeviceStorageDeviceAttachment
}

var _ publicapi.IVZDiskBlockDeviceStorageDeviceAttachment = VZDiskBlockDeviceStorageDeviceAttachment{}

func (v VZDiskBlockDeviceStorageDeviceAttachment) _initWithURLReadOnlySynchronizationModeError(url foundation.NSURL, only bool, mode int64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithURL:readOnly:synchronizationMode:error:"), url, only, mode, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithURLReadOnlySynchronizationModeError is an exported wrapper for the private method _initWithURLReadOnlySynchronizationModeError.
func (v VZDiskBlockDeviceStorageDeviceAttachment) InitWithURLReadOnlySynchronizationModeError(url foundation.NSURL, only bool, mode int64) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithURL:readOnly:synchronizationMode:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithURL:readOnly:synchronizationMode:error:"}
		return nil, err
	}
	return v._initWithURLReadOnlySynchronizationModeError(url, only, mode)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithURLReadOnlySynchronizationModeError reports whether the receiver responds to the private selector _initWithURL:readOnly:synchronizationMode:error:.
func (v VZDiskBlockDeviceStorageDeviceAttachment) CanInitWithURLReadOnlySynchronizationModeError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithURL:readOnly:synchronizationMode:error:"))
}

func (v VZDiskBlockDeviceStorageDeviceAttachment) _url() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_url"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUrl reports whether the receiver responds to the private selector _url.
func (v VZDiskBlockDeviceStorageDeviceAttachment) CanUrl() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_url"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Url is an exported wrapper for the private property _url.
func (v VZDiskBlockDeviceStorageDeviceAttachment) Url() (foundation.NSURL, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_url")) {
		return foundation.NSURL{}, &objc.UnrecognizedSelectorError{Selector: "_url"}
	}
	return v._url(), nil
}
