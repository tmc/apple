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
// VZGraphicsDisplayConfiguration extends [publicapi.VZGraphicsDisplayConfiguration] with undocumented selectors.
// Documented methods are promoted from the embedded value.
// Widen a documented value with a keyed literal:
//
//	v := privvirtualization.VZGraphicsDisplayConfiguration{VZGraphicsDisplayConfiguration: x}
//
// # Methods
//
//   - [VZGraphicsDisplayConfiguration._init]
//   - [VZGraphicsDisplayConfiguration._initWithConfiguration]
//   - [VZGraphicsDisplayConfiguration.InitWithConfiguration]
//   - [VZGraphicsDisplayConfiguration.CanInitWithConfiguration]
//   - [VZGraphicsDisplayConfiguration._setUUID]
//   - [VZGraphicsDisplayConfiguration.SetUUID]
//   - [VZGraphicsDisplayConfiguration.CanSetUUID]
//   - [VZGraphicsDisplayConfiguration._uuid]
//   - [VZGraphicsDisplayConfiguration.CanUuid]
//   - [VZGraphicsDisplayConfiguration.Uuid]
//   - [VZGraphicsDisplayConfiguration.Set_uuid]
//   - [VZGraphicsDisplayConfiguration.CanSetUuid]
//   - [VZGraphicsDisplayConfiguration.SetUuid]
type VZGraphicsDisplayConfiguration struct {
	publicapi.VZGraphicsDisplayConfiguration
}

var _ publicapi.IVZGraphicsDisplayConfiguration = VZGraphicsDisplayConfiguration{}

func (v VZGraphicsDisplayConfiguration) _init() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_init"))
	return objectivec.Object{ID: rv}
}
func (v VZGraphicsDisplayConfiguration) _initWithConfiguration(configuration unsafe.Pointer) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_initWithConfiguration:"), configuration)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
//
// InitWithConfiguration is an exported wrapper for the private method _initWithConfiguration.
func (v VZGraphicsDisplayConfiguration) InitWithConfiguration(configuration unsafe.Pointer) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_initWithConfiguration:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithConfiguration:"}
		return nil, err
	}
	return v._initWithConfiguration(configuration), nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanInitWithConfiguration reports whether the receiver responds to the private selector _initWithConfiguration:.
func (v VZGraphicsDisplayConfiguration) CanInitWithConfiguration() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_initWithConfiguration:"))
}
func (v VZGraphicsDisplayConfiguration) _setUUID(uuid objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setUUID:"), uuid)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetUUID is an exported wrapper for the private method _setUUID.
func (v VZGraphicsDisplayConfiguration) SetUUID(uuid objectivec.IObject) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setUUID:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_setUUID:"}
		return err
	}
	v._setUUID(uuid)
	return nil
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetUUID reports whether the receiver responds to the private selector _setUUID:.
func (v VZGraphicsDisplayConfiguration) CanSetUUID() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setUUID:"))
}

func (v VZGraphicsDisplayConfiguration) _uuid() foundation.NSUUID {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("_uuid"))
	return foundation.NSUUIDFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanUuid reports whether the receiver responds to the private selector _uuid.
func (v VZGraphicsDisplayConfiguration) CanUuid() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_uuid"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Uuid is an exported wrapper for the private property _uuid.
func (v VZGraphicsDisplayConfiguration) Uuid() (foundation.NSUUID, error) {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_uuid")) {
		return foundation.NSUUID{}, &objc.UnrecognizedSelectorError{Selector: "_uuid"}
	}
	return v._uuid(), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZGraphicsDisplayConfiguration) Set_uuid(value foundation.NSUUID) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("_setUUID:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CanSetUuid reports whether the receiver responds to the private selector _setUUID:.
func (v VZGraphicsDisplayConfiguration) CanSetUuid() bool {
	return objc.RespondsToSelector(v.ID, objc.Sel("_setUUID:"))
}

// SPI: undocumented; may change or disappear between OS releases.
//
// SetUuid is an exported wrapper for the private property setter Set_uuid.
func (v VZGraphicsDisplayConfiguration) SetUuid(value foundation.NSUUID) error {
	if !objc.RespondsToSelector(v.ID, objc.Sel("_setUUID:")) {
		return &objc.UnrecognizedSelectorError{Selector: "_setUUID:"}
	}
	v.Set_uuid(value)
	return nil
}
