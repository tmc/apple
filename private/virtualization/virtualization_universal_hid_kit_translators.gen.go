// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VirtualizationUniversalHIDKitTranslators] class.
var (
	_VirtualizationUniversalHIDKitTranslatorsClass     VirtualizationUniversalHIDKitTranslatorsClass
	_VirtualizationUniversalHIDKitTranslatorsClassOnce sync.Once
)

func getVirtualizationUniversalHIDKitTranslatorsClass() VirtualizationUniversalHIDKitTranslatorsClass {
	_VirtualizationUniversalHIDKitTranslatorsClassOnce.Do(func() {
		_VirtualizationUniversalHIDKitTranslatorsClass = VirtualizationUniversalHIDKitTranslatorsClass{class: objc.GetClass("Virtualization.UniversalHIDKitTranslators")}
	})
	return _VirtualizationUniversalHIDKitTranslatorsClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVirtualizationUniversalHIDKitTranslatorsClass returns the class object for Virtualization.UniversalHIDKitTranslators.
func GetVirtualizationUniversalHIDKitTranslatorsClass() VirtualizationUniversalHIDKitTranslatorsClass {
	return getVirtualizationUniversalHIDKitTranslatorsClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VirtualizationUniversalHIDKitTranslatorsClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VirtualizationUniversalHIDKitTranslatorsClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VirtualizationUniversalHIDKitTranslatorsClass) Alloc() VirtualizationUniversalHIDKitTranslators {
	rv := objc.SendIfResponds[VirtualizationUniversalHIDKitTranslators](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VirtualizationUniversalHIDKitTranslators struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VirtualizationUniversalHIDKitTranslatorsFromID constructs a [VirtualizationUniversalHIDKitTranslators] from an objc.ID.
func VirtualizationUniversalHIDKitTranslatorsFromID(id objc.ID) VirtualizationUniversalHIDKitTranslators {
	return VirtualizationUniversalHIDKitTranslators{objectivec.Object{ID: id}}
}

// Ensure VirtualizationUniversalHIDKitTranslators implements IVirtualizationUniversalHIDKitTranslators.
var _ IVirtualizationUniversalHIDKitTranslators = VirtualizationUniversalHIDKitTranslators{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VirtualizationUniversalHIDKitTranslators] class.
type IVirtualizationUniversalHIDKitTranslators interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VirtualizationUniversalHIDKitTranslators) Init() VirtualizationUniversalHIDKitTranslators {
	rv := objc.SendIfResponds[VirtualizationUniversalHIDKitTranslators](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VirtualizationUniversalHIDKitTranslators) Autorelease() VirtualizationUniversalHIDKitTranslators {
	rv := objc.SendIfResponds[VirtualizationUniversalHIDKitTranslators](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVirtualizationUniversalHIDKitTranslators creates a new VirtualizationUniversalHIDKitTranslators instance.
func NewVirtualizationUniversalHIDKitTranslators() VirtualizationUniversalHIDKitTranslators {
	class := getVirtualizationUniversalHIDKitTranslatorsClass()
	rv := objc.SendIfResponds[VirtualizationUniversalHIDKitTranslators](objc.ID(class.class), objc.Sel("new"))
	return rv
}
