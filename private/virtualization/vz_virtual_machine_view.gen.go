// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineView extends [publicapi.VZVirtualMachineView] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZVirtualMachineView{VZVirtualMachineView: x}
//
// # Methods
//
//   - [VZVirtualMachineView._automaticallyRotatesContent]
//   - [VZVirtualMachineView.AutomaticallyRotatesContent]
//   - [VZVirtualMachineView.CanAutomaticallyRotatesContent]
//   - [VZVirtualMachineView._setAutomaticallyRotatesContent]
//   - [VZVirtualMachineView.SetAutomaticallyRotatesContent]
//   - [VZVirtualMachineView.CanSetAutomaticallyRotatesContent]
//   - [VZVirtualMachineView._grabMouseInput]
//   - [VZVirtualMachineView.GrabMouseInput]
//   - [VZVirtualMachineView.CanGrabMouseInput]
//   - [VZVirtualMachineView._releaseMouseInput]
//   - [VZVirtualMachineView.ReleaseMouseInput]
//   - [VZVirtualMachineView.CanReleaseMouseInput]
//   - [VZVirtualMachineView._setDelegate]
//   - [VZVirtualMachineView.SetDelegate]
//   - [VZVirtualMachineView.CanSetDelegate]
//   - [VZVirtualMachineView._setGraphicsDisplay]
//   - [VZVirtualMachineView.SetGraphicsDisplay]
//   - [VZVirtualMachineView.CanSetGraphicsDisplay]
//   - [VZVirtualMachineView._setScaleMode]
//   - [VZVirtualMachineView.SetScaleMode]
//   - [VZVirtualMachineView.CanSetScaleMode]
//   - [VZVirtualMachineView.DisplayDidBeginReconfiguration]
//   - [VZVirtualMachineView.DisplayDidEndReconfiguration]
//   - [VZVirtualMachineView._canGrabMouseInput]
//   - [VZVirtualMachineView._canReleaseMouseInput]
//   - [VZVirtualMachineView._delegate]
//   - [VZVirtualMachineView.CanDelegate]
//   - [VZVirtualMachineView.Delegate]
//   - [VZVirtualMachineView.Set_delegate]
//   - [VZVirtualMachineView._graphicsDisplay]
//   - [VZVirtualMachineView.CanGraphicsDisplay]
//   - [VZVirtualMachineView.GraphicsDisplay]
//   - [VZVirtualMachineView.Set_graphicsDisplay]
//   - [VZVirtualMachineView._scaleMode]
//   - [VZVirtualMachineView.CanScaleMode]
//   - [VZVirtualMachineView.ScaleMode]
//   - [VZVirtualMachineView.Set_scaleMode]
//   - [VZVirtualMachineView.Hash]
//   - [VZVirtualMachineView.Superclass]
type VZVirtualMachineView struct {
	publicapi.VZVirtualMachineView
}

var _ publicapi.IVZVirtualMachineView = VZVirtualMachineView{}

func (v VZVirtualMachineView) _automaticallyRotatesContent() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_automaticallyRotatesContent"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// AutomaticallyRotatesContent is an exported wrapper for the private method _automaticallyRotatesContent.
func (v VZVirtualMachineView) AutomaticallyRotatesContent() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_automaticallyRotatesContent")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_automaticallyRotatesContent"}
		return false, err
	}
	return v._automaticallyRotatesContent(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanAutomaticallyRotatesContent reports whether the receiver responds to the private selector _automaticallyRotatesContent.
func (v VZVirtualMachineView) CanAutomaticallyRotatesContent() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_automaticallyRotatesContent"))
}
func (v VZVirtualMachineView) _setAutomaticallyRotatesContent(content bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setAutomaticallyRotatesContent:"), content)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetAutomaticallyRotatesContent is an exported wrapper for the private method _setAutomaticallyRotatesContent.
func (v VZVirtualMachineView) SetAutomaticallyRotatesContent(content bool) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setAutomaticallyRotatesContent:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setAutomaticallyRotatesContent:"}
		return err
	}
	v._setAutomaticallyRotatesContent(content)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetAutomaticallyRotatesContent reports whether the receiver responds to the private selector _setAutomaticallyRotatesContent:.
func (v VZVirtualMachineView) CanSetAutomaticallyRotatesContent() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setAutomaticallyRotatesContent:"))
}
func (v VZVirtualMachineView) _grabMouseInput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_grabMouseInput"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GrabMouseInput is an exported wrapper for the private method _grabMouseInput.
func (v VZVirtualMachineView) GrabMouseInput() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_grabMouseInput")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_grabMouseInput"}
		return false, err
	}
	return v._grabMouseInput(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGrabMouseInput reports whether the receiver responds to the private selector _grabMouseInput.
func (v VZVirtualMachineView) CanGrabMouseInput() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_grabMouseInput"))
}
func (v VZVirtualMachineView) _releaseMouseInput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_releaseMouseInput"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ReleaseMouseInput is an exported wrapper for the private method _releaseMouseInput.
func (v VZVirtualMachineView) ReleaseMouseInput() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_releaseMouseInput")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_releaseMouseInput"}
		return false, err
	}
	return v._releaseMouseInput(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanReleaseMouseInput reports whether the receiver responds to the private selector _releaseMouseInput.
func (v VZVirtualMachineView) CanReleaseMouseInput() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_releaseMouseInput"))
}
func (v VZVirtualMachineView) _setDelegate(delegate objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDelegate:"), delegate)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetDelegate is an exported wrapper for the private method _setDelegate.
func (v VZVirtualMachineView) SetDelegate(delegate objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setDelegate:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setDelegate:"}
		return err
	}
	v._setDelegate(delegate)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetDelegate reports whether the receiver responds to the private selector _setDelegate:.
func (v VZVirtualMachineView) CanSetDelegate() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setDelegate:"))
}
func (v VZVirtualMachineView) _setGraphicsDisplay(display objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGraphicsDisplay:"), display)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetGraphicsDisplay is an exported wrapper for the private method _setGraphicsDisplay.
func (v VZVirtualMachineView) SetGraphicsDisplay(display objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setGraphicsDisplay:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setGraphicsDisplay:"}
		return err
	}
	v._setGraphicsDisplay(display)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetGraphicsDisplay reports whether the receiver responds to the private selector _setGraphicsDisplay:.
func (v VZVirtualMachineView) CanSetGraphicsDisplay() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setGraphicsDisplay:"))
}
func (v VZVirtualMachineView) _setScaleMode(mode int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setScaleMode:"), mode)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetScaleMode is an exported wrapper for the private method _setScaleMode.
func (v VZVirtualMachineView) SetScaleMode(mode int64) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setScaleMode:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setScaleMode:"}
		return err
	}
	v._setScaleMode(mode)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetScaleMode reports whether the receiver responds to the private selector _setScaleMode:.
func (v VZVirtualMachineView) CanSetScaleMode() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setScaleMode:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) DisplayDidBeginReconfiguration(reconfiguration objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("displayDidBeginReconfiguration:"), reconfiguration)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) DisplayDidEndReconfiguration(reconfiguration objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("displayDidEndReconfiguration:"), reconfiguration)
}

func (v VZVirtualMachineView) _canGrabMouseInput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_canGrabMouseInput"))
	return rv
}
func (v VZVirtualMachineView) _canReleaseMouseInput() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_canReleaseMouseInput"))
	return rv
}
func (v VZVirtualMachineView) _delegate() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](v.ID, objc.Sel("_delegate"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDelegate reports whether the receiver responds to the private selector _delegate.
func (v VZVirtualMachineView) CanDelegate() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_delegate"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Delegate is an exported wrapper for the private property _delegate.
func (v VZVirtualMachineView) Delegate() (unsafe.Pointer, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_delegate")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_delegate"}
	}
	return v._delegate(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) Set_delegate(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setDelegate:"), value)
}
func (v VZVirtualMachineView) _graphicsDisplay() publicapi.IVZGraphicsDisplay {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_graphicsDisplay"))
	return publicapi.VZGraphicsDisplayFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanGraphicsDisplay reports whether the receiver responds to the private selector _graphicsDisplay.
func (v VZVirtualMachineView) CanGraphicsDisplay() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_graphicsDisplay"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GraphicsDisplay is an exported wrapper for the private property _graphicsDisplay.
func (v VZVirtualMachineView) GraphicsDisplay() (publicapi.IVZGraphicsDisplay, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_graphicsDisplay")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_graphicsDisplay"}
	}
	return v._graphicsDisplay(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) Set_graphicsDisplay(value publicapi.IVZGraphicsDisplay) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setGraphicsDisplay:"), value)
}
func (v VZVirtualMachineView) _scaleMode() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_scaleMode"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanScaleMode reports whether the receiver responds to the private selector _scaleMode.
func (v VZVirtualMachineView) CanScaleMode() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_scaleMode"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ScaleMode is an exported wrapper for the private property _scaleMode.
func (v VZVirtualMachineView) ScaleMode() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_scaleMode")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_scaleMode"}
	}
	return v._scaleMode(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) Set_scaleMode(value int64) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setScaleMode:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZVirtualMachineView) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
