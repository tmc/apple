// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"context"
	"errors"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGraphicsDevice extends [publicapi.VZGraphicsDevice] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZGraphicsDevice{VZGraphicsDevice: x}
//
// # Methods
//
//   - [VZGraphicsDevice._attachDisplayCompletionHandler]
//   - [VZGraphicsDevice.AttachDisplayCompletionHandler]
//   - [VZGraphicsDevice.CanAttachDisplayCompletionHandler]
//   - [VZGraphicsDevice._detachDisplayCompletionHandler]
//   - [VZGraphicsDevice.DetachDisplayCompletionHandler]
//   - [VZGraphicsDevice.CanDetachDisplayCompletionHandler]
//   - [VZGraphicsDevice._initWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays]
//   - [VZGraphicsDevice.InitWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays]
//   - [VZGraphicsDevice.CanInitWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays]
//   - [VZGraphicsDevice._validateDisplayForHotPlugError]
//   - [VZGraphicsDevice.ValidateDisplayForHotPlugError]
//   - [VZGraphicsDevice.CanValidateDisplayForHotPlugError]
//   - [VZGraphicsDevice._displayPortCount]
//   - [VZGraphicsDevice.CanDisplayPortCount]
//   - [VZGraphicsDevice.DisplayPortCount]
//   - [VZGraphicsDevice._attachDisplay]
//   - [VZGraphicsDevice._detachDisplay]
type VZGraphicsDevice struct {
	publicapi.VZGraphicsDevice
}

var _ publicapi.IVZGraphicsDevice = VZGraphicsDevice{}

func (v VZGraphicsDevice) _attachDisplayCompletionHandler(display objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_attachDisplay:completionHandler:"), display, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AttachDisplayCompletionHandler is an exported wrapper for the private method _attachDisplayCompletionHandler.
func (v VZGraphicsDevice) AttachDisplayCompletionHandler(display objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_attachDisplay:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_attachDisplay:completionHandler:"}
		return err
	}
	v._attachDisplayCompletionHandler(display, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAttachDisplayCompletionHandler reports whether the receiver responds to the private selector _attachDisplay:completionHandler:.
func (v VZGraphicsDevice) CanAttachDisplayCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_attachDisplay:completionHandler:"))
}
func (v VZGraphicsDevice) _detachDisplayCompletionHandler(display objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_detachDisplay:completionHandler:"), display, _block1)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DetachDisplayCompletionHandler is an exported wrapper for the private method _detachDisplayCompletionHandler.
func (v VZGraphicsDevice) DetachDisplayCompletionHandler(display objectivec.IObject, handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_detachDisplay:completionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_detachDisplay:completionHandler:"}
		return err
	}
	v._detachDisplayCompletionHandler(display, handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDetachDisplayCompletionHandler reports whether the receiver responds to the private selector _detachDisplay:completionHandler:.
func (v VZGraphicsDevice) CanDetachDisplayCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_detachDisplay:completionHandler:"))
}
func (v VZGraphicsDevice) _initWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays(machine objectivec.IObject, index uint64, count uint64, displays objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithVirtualMachine:graphicsDeviceIndex:displayPortCount:displays:"), machine, index, count, displays)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays is an exported wrapper for the private method _initWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays.
func (v VZGraphicsDevice) InitWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays(machine objectivec.IObject, index uint64, count uint64, displays objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:graphicsDeviceIndex:displayPortCount:displays:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithVirtualMachine:graphicsDeviceIndex:displayPortCount:displays:"}
		return nil, err
	}
	return v._initWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays(machine, index, count, displays), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays reports whether the receiver responds to the private selector _initWithVirtualMachine:graphicsDeviceIndex:displayPortCount:displays:.
func (v VZGraphicsDevice) CanInitWithVirtualMachineGraphicsDeviceIndexDisplayPortCountDisplays() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithVirtualMachine:graphicsDeviceIndex:displayPortCount:displays:"))
}
func (v VZGraphicsDevice) _validateDisplayForHotPlugError(plug objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_validateDisplayForHotPlug:error:"), plug, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_validateDisplayForHotPlug:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
//
// ValidateDisplayForHotPlugError is an exported wrapper for the private method _validateDisplayForHotPlugError.
func (v VZGraphicsDevice) ValidateDisplayForHotPlugError(plug objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_validateDisplayForHotPlug:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_validateDisplayForHotPlug:error:"}
		return false, err
	}
	return v._validateDisplayForHotPlugError(plug)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanValidateDisplayForHotPlugError reports whether the receiver responds to the private selector _validateDisplayForHotPlug:error:.
func (v VZGraphicsDevice) CanValidateDisplayForHotPlugError() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_validateDisplayForHotPlug:error:"))
}

func (v VZGraphicsDevice) _displayPortCount() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_displayPortCount"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDisplayPortCount reports whether the receiver responds to the private selector _displayPortCount.
func (v VZGraphicsDevice) CanDisplayPortCount() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_displayPortCount"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DisplayPortCount is an exported wrapper for the private property _displayPortCount.
func (v VZGraphicsDevice) DisplayPortCount() (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_displayPortCount")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_displayPortCount"}
	}
	return v._displayPortCount(), nil
}

// _attachDisplay is a synchronous wrapper around [VZGraphicsDevice._attachDisplayCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZGraphicsDevice) _attachDisplay(ctx context.Context, display objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._attachDisplayCompletionHandler(display, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// _detachDisplay is a synchronous wrapper around [VZGraphicsDevice._detachDisplayCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZGraphicsDevice) _detachDisplay(ctx context.Context, display objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._detachDisplayCompletionHandler(display, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
