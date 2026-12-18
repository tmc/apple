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
// VZGraphicsDisplay extends [publicapi.VZGraphicsDisplay] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZGraphicsDisplay{VZGraphicsDisplay: x}
//
// # Methods
//
//   - [VZGraphicsDisplay._supportsSinglePassHDR]
//   - [VZGraphicsDisplay.SupportsSinglePassHDR]
//   - [VZGraphicsDisplay.CanSupportsSinglePassHDR]
//   - [VZGraphicsDisplay._configuration]
//   - [VZGraphicsDisplay.Configuration]
//   - [VZGraphicsDisplay.CanConfiguration]
//   - [VZGraphicsDisplay._graphicsDevice]
//   - [VZGraphicsDisplay.GraphicsDevice]
//   - [VZGraphicsDisplay.CanGraphicsDevice]
//   - [VZGraphicsDisplay._graphicsOrientation]
//   - [VZGraphicsDisplay.GraphicsOrientation]
//   - [VZGraphicsDisplay.CanGraphicsOrientation]
//   - [VZGraphicsDisplay._initDetached]
//   - [VZGraphicsDisplay.InitDetached]
//   - [VZGraphicsDisplay.CanInitDetached]
//   - [VZGraphicsDisplay._matchesConfiguration]
//   - [VZGraphicsDisplay.MatchesConfiguration]
//   - [VZGraphicsDisplay.CanMatchesConfiguration]
//   - [VZGraphicsDisplay._setGraphicsDevice]
//   - [VZGraphicsDisplay.SetGraphicsDevice]
//   - [VZGraphicsDisplay.CanSetGraphicsDevice]
//   - [VZGraphicsDisplay._takeScreenshotWithCompletionHandler]
//   - [VZGraphicsDisplay.TakeScreenshotWithCompletionHandler]
//   - [VZGraphicsDisplay.CanTakeScreenshotWithCompletionHandler]
//   - [VZGraphicsDisplay._uuid]
//   - [VZGraphicsDisplay.Uuid]
//   - [VZGraphicsDisplay.CanUuid]
//   - [VZGraphicsDisplay.InitWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid]
//   - [VZGraphicsDisplay._takeScreenshot]
type VZGraphicsDisplay struct {
	publicapi.VZGraphicsDisplay
}

var _ publicapi.IVZGraphicsDisplay = VZGraphicsDisplay{}

func (v VZGraphicsDisplay) _supportsSinglePassHDR() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_supportsSinglePassHDR"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SupportsSinglePassHDR is an exported wrapper for the private method _supportsSinglePassHDR.
func (v VZGraphicsDisplay) SupportsSinglePassHDR() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_supportsSinglePassHDR")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_supportsSinglePassHDR"}
		return false, err
	}
	return v._supportsSinglePassHDR(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSupportsSinglePassHDR reports whether the receiver responds to the private selector _supportsSinglePassHDR.
func (v VZGraphicsDisplay) CanSupportsSinglePassHDR() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_supportsSinglePassHDR"))
}
func (v VZGraphicsDisplay) _configuration() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_configuration"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Configuration is an exported wrapper for the private method _configuration.
func (v VZGraphicsDisplay) Configuration() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_configuration")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_configuration"}
		return nil, err
	}
	return v._configuration(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanConfiguration reports whether the receiver responds to the private selector _configuration.
func (v VZGraphicsDisplay) CanConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_configuration"))
}
func (v VZGraphicsDisplay) _graphicsDevice() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_graphicsDevice"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GraphicsDevice is an exported wrapper for the private method _graphicsDevice.
func (v VZGraphicsDisplay) GraphicsDevice() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_graphicsDevice")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_graphicsDevice"}
		return nil, err
	}
	return v._graphicsDevice(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGraphicsDevice reports whether the receiver responds to the private selector _graphicsDevice.
func (v VZGraphicsDisplay) CanGraphicsDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_graphicsDevice"))
}
func (v VZGraphicsDisplay) _graphicsOrientation() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_graphicsOrientation"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GraphicsOrientation is an exported wrapper for the private method _graphicsOrientation.
func (v VZGraphicsDisplay) GraphicsOrientation() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_graphicsOrientation")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_graphicsOrientation"}
		return 0, err
	}
	return v._graphicsOrientation(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGraphicsOrientation reports whether the receiver responds to the private selector _graphicsOrientation.
func (v VZGraphicsDisplay) CanGraphicsOrientation() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_graphicsOrientation"))
}
func (v VZGraphicsDisplay) _initDetached() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initDetached"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitDetached is an exported wrapper for the private method _initDetached.
func (v VZGraphicsDisplay) InitDetached() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initDetached")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initDetached"}
		return nil, err
	}
	return v._initDetached(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitDetached reports whether the receiver responds to the private selector _initDetached.
func (v VZGraphicsDisplay) CanInitDetached() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initDetached"))
}
func (v VZGraphicsDisplay) _matchesConfiguration(configuration objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_matchesConfiguration:"), configuration)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MatchesConfiguration is an exported wrapper for the private method _matchesConfiguration.
func (v VZGraphicsDisplay) MatchesConfiguration(configuration objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_matchesConfiguration:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_matchesConfiguration:"}
		return false, err
	}
	return v._matchesConfiguration(configuration), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMatchesConfiguration reports whether the receiver responds to the private selector _matchesConfiguration:.
func (v VZGraphicsDisplay) CanMatchesConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_matchesConfiguration:"))
}
func (v VZGraphicsDisplay) _setGraphicsDevice(device objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGraphicsDevice:"), device)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetGraphicsDevice is an exported wrapper for the private method _setGraphicsDevice.
func (v VZGraphicsDisplay) SetGraphicsDevice(device objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setGraphicsDevice:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setGraphicsDevice:"}
		return err
	}
	v._setGraphicsDevice(device)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetGraphicsDevice reports whether the receiver responds to the private selector _setGraphicsDevice:.
func (v VZGraphicsDisplay) CanSetGraphicsDevice() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setGraphicsDevice:"))
}
func (v VZGraphicsDisplay) _takeScreenshotWithCompletionHandler(handler ErrorHandler) {
	_block0, _cleanup0 := NewErrorBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_takeScreenshotWithCompletionHandler:"), _block0)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// TakeScreenshotWithCompletionHandler is an exported wrapper for the private method _takeScreenshotWithCompletionHandler.
func (v VZGraphicsDisplay) TakeScreenshotWithCompletionHandler(handler ErrorHandler) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_takeScreenshotWithCompletionHandler:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_takeScreenshotWithCompletionHandler:"}
		return err
	}
	v._takeScreenshotWithCompletionHandler(handler)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanTakeScreenshotWithCompletionHandler reports whether the receiver responds to the private selector _takeScreenshotWithCompletionHandler:.
func (v VZGraphicsDisplay) CanTakeScreenshotWithCompletionHandler() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_takeScreenshotWithCompletionHandler:"))
}
func (v VZGraphicsDisplay) _uuid() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_uuid"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Uuid is an exported wrapper for the private method _uuid.
func (v VZGraphicsDisplay) Uuid() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_uuid")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_uuid"}
		return nil, err
	}
	return v._uuid(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUuid reports whether the receiver responds to the private selector _uuid.
func (v VZGraphicsDisplay) CanUuid() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_uuid"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGraphicsDisplay) InitWithVirtualMachineGraphicsDeviceIndexFramebufferIndexUuid(machine objectivec.IObject, index uint64, index2 uint64, uuid objectivec.IObject) publicapi.VZGraphicsDisplay {
	rv := objc.SendIfResponds[publicapi.VZGraphicsDisplay](v.ID, objc.Sel("initWithVirtualMachine:graphicsDeviceIndex:framebufferIndex:uuid:"), machine, index, index2, uuid)
	return rv
}

// _takeScreenshot is a synchronous wrapper around [VZGraphicsDisplay._takeScreenshotWithCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (v VZGraphicsDisplay) _takeScreenshot(ctx context.Context) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	v._takeScreenshotWithCompletionHandler(func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
