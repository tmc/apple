// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"errors"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGraphicsDeviceConfiguration extends [publicapi.VZGraphicsDeviceConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZGraphicsDeviceConfiguration{VZGraphicsDeviceConfiguration: x}
//
// # Methods
//
//   - [VZGraphicsDeviceConfiguration._init]
//   - [VZGraphicsDeviceConfiguration._initWithConfiguration]
//   - [VZGraphicsDeviceConfiguration.InitWithConfiguration]
//   - [VZGraphicsDeviceConfiguration.CanInitWithConfiguration]
//   - [VZGraphicsDeviceConfiguration.MakeGraphicsDeviceForVirtualMachineGraphicsDeviceIndex]
//   - [VZGraphicsDeviceConfiguration.ValidateWithError]
//   - [VZGraphicsDeviceConfiguration.Hash]
//   - [VZGraphicsDeviceConfiguration.Superclass]
type VZGraphicsDeviceConfiguration struct {
	publicapi.VZGraphicsDeviceConfiguration
}

var _ publicapi.IVZGraphicsDeviceConfiguration = VZGraphicsDeviceConfiguration{}

func (v VZGraphicsDeviceConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (v VZGraphicsDeviceConfiguration) _initWithConfiguration(configuration unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithConfiguration:"), configuration)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithConfiguration is an exported wrapper for the private method _initWithConfiguration.
func (v VZGraphicsDeviceConfiguration) InitWithConfiguration(configuration unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithConfiguration:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithConfiguration:"}
		return nil, err
	}
	return v._initWithConfiguration(configuration), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithConfiguration reports whether the receiver responds to the private selector _initWithConfiguration:.
func (v VZGraphicsDeviceConfiguration) CanInitWithConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithConfiguration:"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGraphicsDeviceConfiguration) MakeGraphicsDeviceForVirtualMachineGraphicsDeviceIndex(machine objectivec.IObject, index uint64) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("makeGraphicsDeviceForVirtualMachine:graphicsDeviceIndex:"), machine, index)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGraphicsDeviceConfiguration) ValidateWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("validateWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("validateWithError: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGraphicsDeviceConfiguration) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGraphicsDeviceConfiguration) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
