// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZDiskImageStorageDeviceAttachment] class.
var (
	_VZDiskImageStorageDeviceAttachmentClass     VZDiskImageStorageDeviceAttachmentClass
	_VZDiskImageStorageDeviceAttachmentClassOnce sync.Once
)

func getVZDiskImageStorageDeviceAttachmentClass() VZDiskImageStorageDeviceAttachmentClass {
	_VZDiskImageStorageDeviceAttachmentClassOnce.Do(func() {
		_VZDiskImageStorageDeviceAttachmentClass = VZDiskImageStorageDeviceAttachmentClass{class: objc.GetClass("VZDiskImageStorageDeviceAttachment")}
	})
	return _VZDiskImageStorageDeviceAttachmentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZDiskImageStorageDeviceAttachmentClass returns the class object for VZDiskImageStorageDeviceAttachment.
func GetVZDiskImageStorageDeviceAttachmentClass() VZDiskImageStorageDeviceAttachmentClass {
	return getVZDiskImageStorageDeviceAttachmentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZDiskImageStorageDeviceAttachmentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZDiskImageStorageDeviceAttachmentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZDiskImageStorageDeviceAttachment extends [publicapi.VZDiskImageStorageDeviceAttachment] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZDiskImageStorageDeviceAttachment{VZDiskImageStorageDeviceAttachment: x}
//
// # Methods
//
//   - [VZDiskImageStorageDeviceAttachment._updateDiskSize]
//   - [VZDiskImageStorageDeviceAttachment.UpdateDiskSize]
//   - [VZDiskImageStorageDeviceAttachment.CanUpdateDiskSize]
type VZDiskImageStorageDeviceAttachment struct {
	publicapi.VZDiskImageStorageDeviceAttachment
}

var _ publicapi.IVZDiskImageStorageDeviceAttachment = VZDiskImageStorageDeviceAttachment{}

func (v VZDiskImageStorageDeviceAttachment) _updateDiskSize(size uint64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_updateDiskSize:"), size)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// UpdateDiskSize is an exported wrapper for the private method _updateDiskSize.
func (v VZDiskImageStorageDeviceAttachment) UpdateDiskSize(size uint64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_updateDiskSize:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_updateDiskSize:"}
		return err
	}
	v._updateDiskSize(size)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUpdateDiskSize reports whether the receiver responds to the private selector _updateDiskSize:.
func (v VZDiskImageStorageDeviceAttachment) CanUpdateDiskSize() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_updateDiskSize:"))
}

func (_VZDiskImageStorageDeviceAttachmentClass VZDiskImageStorageDeviceAttachmentClass) _diskImageStorageDeviceAttachmentWithDiskImage(image objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZDiskImageStorageDeviceAttachmentClass.class), objc.Sel("_diskImageStorageDeviceAttachmentWithDiskImage:"), image)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DiskImageStorageDeviceAttachmentWithDiskImage is an exported wrapper for the private method _diskImageStorageDeviceAttachmentWithDiskImage.
func (_VZDiskImageStorageDeviceAttachmentClass VZDiskImageStorageDeviceAttachmentClass) DiskImageStorageDeviceAttachmentWithDiskImage(image objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZDiskImageStorageDeviceAttachmentClass.class), objc.Sel("_diskImageStorageDeviceAttachmentWithDiskImage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_diskImageStorageDeviceAttachmentWithDiskImage:"}
		return nil, err
	}
	return _VZDiskImageStorageDeviceAttachmentClass._diskImageStorageDeviceAttachmentWithDiskImage(image), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDiskImageStorageDeviceAttachmentWithDiskImage reports whether the receiver responds to the private selector _diskImageStorageDeviceAttachmentWithDiskImage:.
func (_VZDiskImageStorageDeviceAttachmentClass VZDiskImageStorageDeviceAttachmentClass) CanDiskImageStorageDeviceAttachmentWithDiskImage() bool {
	return objc.RespondsToSelector(objc.ID(_VZDiskImageStorageDeviceAttachmentClass.class), objc.Sel("_diskImageStorageDeviceAttachmentWithDiskImage:"))
}
