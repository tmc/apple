// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZMacHardwareModel] class.
var (
	_VZMacHardwareModelClass     VZMacHardwareModelClass
	_VZMacHardwareModelClassOnce sync.Once
)

func getVZMacHardwareModelClass() VZMacHardwareModelClass {
	_VZMacHardwareModelClassOnce.Do(func() {
		_VZMacHardwareModelClass = VZMacHardwareModelClass{class: objc.GetClass("VZMacHardwareModel")}
	})
	return _VZMacHardwareModelClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacHardwareModelClass returns the class object for VZMacHardwareModel.
func GetVZMacHardwareModelClass() VZMacHardwareModelClass {
	return getVZMacHardwareModelClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacHardwareModelClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacHardwareModelClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacHardwareModel extends [publicapi.VZMacHardwareModel] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacHardwareModel{VZMacHardwareModel: x}
//
// # Methods
//
//   - [VZMacHardwareModel._boardID]
//   - [VZMacHardwareModel.CanBoardID]
//   - [VZMacHardwareModel.BoardID]
//   - [VZMacHardwareModel._isa]
//   - [VZMacHardwareModel.CanIsa]
//   - [VZMacHardwareModel.Isa]
//   - [VZMacHardwareModel._variantID]
//   - [VZMacHardwareModel.CanVariantID]
//   - [VZMacHardwareModel.VariantID]
//   - [VZMacHardwareModel._variantName]
//   - [VZMacHardwareModel.CanVariantName]
//   - [VZMacHardwareModel.VariantName]
type VZMacHardwareModel struct {
	publicapi.VZMacHardwareModel
}

var _ publicapi.IVZMacHardwareModel = VZMacHardwareModel{}

func (_VZMacHardwareModelClass VZMacHardwareModelClass) _defaultBoardIDForPlatformVersion(version uint32) uint32 {
	rv := objc.SendIfResponds[uint32](objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_defaultBoardIDForPlatformVersion:"), version)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultBoardIDForPlatformVersion is an exported wrapper for the private method _defaultBoardIDForPlatformVersion.
func (_VZMacHardwareModelClass VZMacHardwareModelClass) DefaultBoardIDForPlatformVersion(version uint32) (uint32, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_defaultBoardIDForPlatformVersion:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultBoardIDForPlatformVersion:"}
		return 0, err
	}
	return _VZMacHardwareModelClass._defaultBoardIDForPlatformVersion(version), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultBoardIDForPlatformVersion reports whether the receiver responds to the private selector _defaultBoardIDForPlatformVersion:.
func (_VZMacHardwareModelClass VZMacHardwareModelClass) CanDefaultBoardIDForPlatformVersion() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_defaultBoardIDForPlatformVersion:"))
}
func (_VZMacHardwareModelClass VZMacHardwareModelClass) _defaultHardwareModel() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_defaultHardwareModel"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// DefaultHardwareModel is an exported wrapper for the private method _defaultHardwareModel.
func (_VZMacHardwareModelClass VZMacHardwareModelClass) DefaultHardwareModel() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_defaultHardwareModel")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_defaultHardwareModel"}
		return nil, err
	}
	return _VZMacHardwareModelClass._defaultHardwareModel(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanDefaultHardwareModel reports whether the receiver responds to the private selector _defaultHardwareModel.
func (_VZMacHardwareModelClass VZMacHardwareModelClass) CanDefaultHardwareModel() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_defaultHardwareModel"))
}
func (_VZMacHardwareModelClass VZMacHardwareModelClass) _hardwareModelWithDescriptor(descriptor objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_hardwareModelWithDescriptor:"), descriptor)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// HardwareModelWithDescriptor is an exported wrapper for the private method _hardwareModelWithDescriptor.
func (_VZMacHardwareModelClass VZMacHardwareModelClass) HardwareModelWithDescriptor(descriptor objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_hardwareModelWithDescriptor:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_hardwareModelWithDescriptor:"}
		return nil, err
	}
	return _VZMacHardwareModelClass._hardwareModelWithDescriptor(descriptor), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanHardwareModelWithDescriptor reports whether the receiver responds to the private selector _hardwareModelWithDescriptor:.
func (_VZMacHardwareModelClass VZMacHardwareModelClass) CanHardwareModelWithDescriptor() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacHardwareModelClass.class), objc.Sel("_hardwareModelWithDescriptor:"))
}

func (v VZMacHardwareModel) _boardID() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_boardID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanBoardID reports whether the receiver responds to the private selector _boardID.
func (v VZMacHardwareModel) CanBoardID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_boardID"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// BoardID is an exported wrapper for the private property _boardID.
func (v VZMacHardwareModel) BoardID() (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_boardID")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_boardID"}
	}
	return v._boardID(), nil
}
func (v VZMacHardwareModel) _isa() int64 {
	rv := objc.SendIfResponds[int64](v.ID, objc.Sel("_isa"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanIsa reports whether the receiver responds to the private selector _isa.
func (v VZMacHardwareModel) CanIsa() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_isa"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Isa is an exported wrapper for the private property _isa.
func (v VZMacHardwareModel) Isa() (int64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_isa")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_isa"}
	}
	return v._isa(), nil
}
func (v VZMacHardwareModel) _variantID() uint32 {
	rv := objc.SendIfResponds[uint32](v.ID, objc.Sel("_variantID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVariantID reports whether the receiver responds to the private selector _variantID.
func (v VZMacHardwareModel) CanVariantID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_variantID"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VariantID is an exported wrapper for the private property _variantID.
func (v VZMacHardwareModel) VariantID() (uint32, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_variantID")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_variantID"}
	}
	return v._variantID(), nil
}
func (v VZMacHardwareModel) _variantName() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_variantName"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanVariantName reports whether the receiver responds to the private selector _variantName.
func (v VZMacHardwareModel) CanVariantName() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_variantName"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VariantName is an exported wrapper for the private property _variantName.
func (v VZMacHardwareModel) VariantName() (string, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_variantName")) {
		return "", &objc.UnrecognizedSelectorError{Selector: "_variantName"}
	}
	return v._variantName(), nil
}
