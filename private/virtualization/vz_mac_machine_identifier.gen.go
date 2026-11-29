// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZMacMachineIdentifier] class.
var (
	_VZMacMachineIdentifierClass     VZMacMachineIdentifierClass
	_VZMacMachineIdentifierClassOnce sync.Once
)

func getVZMacMachineIdentifierClass() VZMacMachineIdentifierClass {
	_VZMacMachineIdentifierClassOnce.Do(func() {
		_VZMacMachineIdentifierClass = VZMacMachineIdentifierClass{class: objc.GetClass("VZMacMachineIdentifier")}
	})
	return _VZMacMachineIdentifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZMacMachineIdentifierClass returns the class object for VZMacMachineIdentifier.
func GetVZMacMachineIdentifierClass() VZMacMachineIdentifierClass {
	return getVZMacMachineIdentifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZMacMachineIdentifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZMacMachineIdentifierClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZMacMachineIdentifier extends [publicapi.VZMacMachineIdentifier] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZMacMachineIdentifier{VZMacMachineIdentifier: x}
//
// # Methods
//
//   - [VZMacMachineIdentifier._ECID]
//   - [VZMacMachineIdentifier.CanECID]
//   - [VZMacMachineIdentifier.ECID]
//   - [VZMacMachineIdentifier._ECIDChecksDisabled]
//   - [VZMacMachineIdentifier.CanECIDChecksDisabled]
//   - [VZMacMachineIdentifier.ECIDChecksDisabled]
//   - [VZMacMachineIdentifier._serialNumber]
//   - [VZMacMachineIdentifier.CanSerialNumber]
//   - [VZMacMachineIdentifier.SerialNumber]
//   - [VZMacMachineIdentifier.Hash]
//   - [VZMacMachineIdentifier.Superclass]
type VZMacMachineIdentifier struct {
	publicapi.VZMacMachineIdentifier
}

var _ publicapi.IVZMacMachineIdentifier = VZMacMachineIdentifier{}

func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) _machineIdentifierForVirtualMachineClone() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineClone"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MachineIdentifierForVirtualMachineClone is an exported wrapper for the private method _machineIdentifierForVirtualMachineClone.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) MachineIdentifierForVirtualMachineClone() (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineClone")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_machineIdentifierForVirtualMachineClone"}
		return nil, err
	}
	return _VZMacMachineIdentifierClass._machineIdentifierForVirtualMachineClone(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMachineIdentifierForVirtualMachineClone reports whether the receiver responds to the private selector _machineIdentifierForVirtualMachineClone.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) CanMachineIdentifierForVirtualMachineClone() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineClone"))
}
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) _machineIdentifierForVirtualMachineCloneWithECIDSerialNumber(ecid uint64, number objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineCloneWithECID:serialNumber:"), ecid, number)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MachineIdentifierForVirtualMachineCloneWithECIDSerialNumber is an exported wrapper for the private method _machineIdentifierForVirtualMachineCloneWithECIDSerialNumber.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) MachineIdentifierForVirtualMachineCloneWithECIDSerialNumber(ecid uint64, number objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineCloneWithECID:serialNumber:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_machineIdentifierForVirtualMachineCloneWithECID:serialNumber:"}
		return nil, err
	}
	return _VZMacMachineIdentifierClass._machineIdentifierForVirtualMachineCloneWithECIDSerialNumber(ecid, number), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMachineIdentifierForVirtualMachineCloneWithECIDSerialNumber reports whether the receiver responds to the private selector _machineIdentifierForVirtualMachineCloneWithECID:serialNumber:.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) CanMachineIdentifierForVirtualMachineCloneWithECIDSerialNumber() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineCloneWithECID:serialNumber:"))
}
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) _machineIdentifierForVirtualMachineCloneWithSerialNumber(number objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineCloneWithSerialNumber:"), number)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MachineIdentifierForVirtualMachineCloneWithSerialNumber is an exported wrapper for the private method _machineIdentifierForVirtualMachineCloneWithSerialNumber.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) MachineIdentifierForVirtualMachineCloneWithSerialNumber(number objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineCloneWithSerialNumber:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_machineIdentifierForVirtualMachineCloneWithSerialNumber:"}
		return nil, err
	}
	return _VZMacMachineIdentifierClass._machineIdentifierForVirtualMachineCloneWithSerialNumber(number), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMachineIdentifierForVirtualMachineCloneWithSerialNumber reports whether the receiver responds to the private selector _machineIdentifierForVirtualMachineCloneWithSerialNumber:.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) CanMachineIdentifierForVirtualMachineCloneWithSerialNumber() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierForVirtualMachineCloneWithSerialNumber:"))
}
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) _machineIdentifierWithECIDSerialNumber(ecid uint64, number objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierWithECID:serialNumber:"), ecid, number)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MachineIdentifierWithECIDSerialNumber is an exported wrapper for the private method _machineIdentifierWithECIDSerialNumber.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) MachineIdentifierWithECIDSerialNumber(ecid uint64, number objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierWithECID:serialNumber:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_machineIdentifierWithECID:serialNumber:"}
		return nil, err
	}
	return _VZMacMachineIdentifierClass._machineIdentifierWithECIDSerialNumber(ecid, number), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMachineIdentifierWithECIDSerialNumber reports whether the receiver responds to the private selector _machineIdentifierWithECID:serialNumber:.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) CanMachineIdentifierWithECIDSerialNumber() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierWithECID:serialNumber:"))
}
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) _machineIdentifierWithSerialNumber(number objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierWithSerialNumber:"), number)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MachineIdentifierWithSerialNumber is an exported wrapper for the private method _machineIdentifierWithSerialNumber.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) MachineIdentifierWithSerialNumber(number objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierWithSerialNumber:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_machineIdentifierWithSerialNumber:"}
		return nil, err
	}
	return _VZMacMachineIdentifierClass._machineIdentifierWithSerialNumber(number), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanMachineIdentifierWithSerialNumber reports whether the receiver responds to the private selector _machineIdentifierWithSerialNumber:.
func (_VZMacMachineIdentifierClass VZMacMachineIdentifierClass) CanMachineIdentifierWithSerialNumber() bool {
	return objc.RespondsToSelector(objc.ID(_VZMacMachineIdentifierClass.class), objc.Sel("_machineIdentifierWithSerialNumber:"))
}

func (v VZMacMachineIdentifier) _ECID() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("_ECID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanECID reports whether the receiver responds to the private selector _ECID.
func (v VZMacMachineIdentifier) CanECID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_ECID"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ECID is an exported wrapper for the private property _ECID.
func (v VZMacMachineIdentifier) ECID() (uint64, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_ECID")) {
		return 0, &objc.UnrecognizedSelectorError{Selector: "_ECID"}
	}
	return v._ECID(), nil
}
func (v VZMacMachineIdentifier) _ECIDChecksDisabled() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("_ECIDChecksDisabled"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanECIDChecksDisabled reports whether the receiver responds to the private selector _ECIDChecksDisabled.
func (v VZMacMachineIdentifier) CanECIDChecksDisabled() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_ECIDChecksDisabled"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// ECIDChecksDisabled is an exported wrapper for the private property _ECIDChecksDisabled.
func (v VZMacMachineIdentifier) ECIDChecksDisabled() (bool, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_ECIDChecksDisabled")) {
		return false, &objc.UnrecognizedSelectorError{Selector: "_ECIDChecksDisabled"}
	}
	return v._ECIDChecksDisabled(), nil
}
func (v VZMacMachineIdentifier) _serialNumber() IVZMacSerialNumber {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_serialNumber"))
	return VZMacSerialNumberFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSerialNumber reports whether the receiver responds to the private selector _serialNumber.
func (v VZMacMachineIdentifier) CanSerialNumber() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_serialNumber"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SerialNumber is an exported wrapper for the private property _serialNumber.
func (v VZMacMachineIdentifier) SerialNumber() (IVZMacSerialNumber, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_serialNumber")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "_serialNumber"}
	}
	return v._serialNumber(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacMachineIdentifier) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZMacMachineIdentifier) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
