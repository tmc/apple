// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZStorageDevice extends [publicapi.VZStorageDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZStorageDevice{VZStorageDevice: x}
//
// # Methods
//
//   - [VZStorageDevice._attachment]
//   - [VZStorageDevice.Attachment]
//   - [VZStorageDevice.CanAttachment]
//   - [VZStorageDevice._initWithAttachment]
//   - [VZStorageDevice.InitWithAttachment]
//   - [VZStorageDevice.CanInitWithAttachment]
//   - [VZStorageDevice._initWithVirtualMachineAttachment]
//   - [VZStorageDevice.InitWithVirtualMachineAttachment]
//   - [VZStorageDevice.CanInitWithVirtualMachineAttachment]
//   - [VZStorageDevice._initWithVirtualMachineStorageDeviceIndexAttachment]
//   - [VZStorageDevice.InitWithVirtualMachineStorageDeviceIndexAttachment]
//   - [VZStorageDevice.CanInitWithVirtualMachineStorageDeviceIndexAttachment]
//   - [VZStorageDevice._setAttachmentCompletionHandler]
//   - [VZStorageDevice.SetAttachmentCompletionHandler]
//   - [VZStorageDevice.CanSetAttachmentCompletionHandler]
//   - [VZStorageDevice._setVirtualMachine]
//   - [VZStorageDevice.SetVirtualMachine]
//   - [VZStorageDevice.CanSetVirtualMachine]
//   - [VZStorageDevice._setAttachment]
type VZStorageDevice struct {
	publicapi.VZStorageDevice
}

var _ publicapi.IVZStorageDevice = VZStorageDevice{}

func (v VZStorageDevice) _attachment() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_attachment"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Attachment is an exported wrapper for the private method _attachment.
func (v VZStorageDevice) Attachment() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_attachment")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_attachment"}
		return nil, err
	}
	return v._attachment(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAttachment reports whether the receiver responds to the private selector _attachment.
func (v VZStorageDevice) CanAttachment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_attachment"))
}
func (v VZStorageDevice) _initWithAttachment(attachment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithAttachment:"), attachment)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithAttachment is an exported wrapper for the private method _initWithAttachment.
func (v VZStorageDevice) InitWithAttachment(attachment objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithAttachment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithAttachment:"}
		return nil, err
	}
	return v._initWithAttachment(attachment), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithAttachment reports whether the receiver responds to the private selector _initWithAttachment:.
func (v VZStorageDevice) CanInitWithAttachment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithAttachment:"))
}
func (v VZStorageDevice) _initWithVirtualMachineAttachment(machine objectivec.IObject, attachment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithVirtualMachine:attachment:"), machine, attachment)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithVirtualMachineAttachment is an exported wrapper for the private method _initWithVirtualMachineAttachment.
func (v VZStorageDevice) InitWithVirtualMachineAttachment(machine objectivec.IObject, attachment objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:attachment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithVirtualMachine:attachment:"}
		return nil, err
	}
	return v._initWithVirtualMachineAttachment(machine, attachment), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithVirtualMachineAttachment reports whether the receiver responds to the private selector _initWithVirtualMachine:attachment:.
func (v VZStorageDevice) CanInitWithVirtualMachineAttachment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:attachment:"))
}
func (v VZStorageDevice) _initWithVirtualMachineStorageDeviceIndexAttachment(machine objectivec.IObject, index uint64, attachment objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithVirtualMachine:storageDeviceIndex:attachment:"), machine, index, attachment)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithVirtualMachineStorageDeviceIndexAttachment is an exported wrapper for the private method _initWithVirtualMachineStorageDeviceIndexAttachment.
func (v VZStorageDevice) InitWithVirtualMachineStorageDeviceIndexAttachment(machine objectivec.IObject, index uint64, attachment objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:storageDeviceIndex:attachment:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithVirtualMachine:storageDeviceIndex:attachment:"}
		return nil, err
	}
	return v._initWithVirtualMachineStorageDeviceIndexAttachment(machine, index, attachment), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithVirtualMachineStorageDeviceIndexAttachment reports whether the receiver responds to the private selector _initWithVirtualMachine:storageDeviceIndex:attachment:.
func (v VZStorageDevice) CanInitWithVirtualMachineStorageDeviceIndexAttachment() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:storageDeviceIndex:attachment:"))
}
func (v VZStorageDevice) _setAttachmentCompletionHandler(attachment objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setAttachment:completionHandler:"), attachment, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAttachmentCompletionHandler is an exported wrapper for the private method _setAttachmentCompletionHandler.
func (v VZStorageDevice) SetAttachmentCompletionHandler(attachment objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setAttachment:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setAttachment:completionHandler:"}
		return err
	}
	v._setAttachmentCompletionHandler(attachment, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetAttachmentCompletionHandler reports whether the receiver responds to the private selector _setAttachment:completionHandler:.
func (v VZStorageDevice) CanSetAttachmentCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setAttachment:completionHandler:"))
}
func (v VZStorageDevice) _setVirtualMachine(machine objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setVirtualMachine:"), machine)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetVirtualMachine is an exported wrapper for the private method _setVirtualMachine.
func (v VZStorageDevice) SetVirtualMachine(machine objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setVirtualMachine:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setVirtualMachine:"}
		return err
	}
	v._setVirtualMachine(machine)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetVirtualMachine reports whether the receiver responds to the private selector _setVirtualMachine:.
func (v VZStorageDevice) CanSetVirtualMachine() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setVirtualMachine:"))
}

// _setAttachment is a synchronous wrapper around [VZStorageDevice._setAttachmentCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZStorageDevice) _setAttachment(ctx context.Context, attachment objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._setAttachmentCompletionHandler(attachment, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
