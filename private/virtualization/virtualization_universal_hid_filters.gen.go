// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VirtualizationUniversalHIDFilters] class.
var (
	_VirtualizationUniversalHIDFiltersClass     VirtualizationUniversalHIDFiltersClass
	_VirtualizationUniversalHIDFiltersClassOnce sync.Once
)

func getVirtualizationUniversalHIDFiltersClass() VirtualizationUniversalHIDFiltersClass {
	_VirtualizationUniversalHIDFiltersClassOnce.Do(func() {
		_VirtualizationUniversalHIDFiltersClass = VirtualizationUniversalHIDFiltersClass{class: objc.GetClass("Virtualization.UniversalHIDFilters")}
	})
	return _VirtualizationUniversalHIDFiltersClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVirtualizationUniversalHIDFiltersClass returns the class object for Virtualization.UniversalHIDFilters.
func GetVirtualizationUniversalHIDFiltersClass() VirtualizationUniversalHIDFiltersClass {
	return getVirtualizationUniversalHIDFiltersClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VirtualizationUniversalHIDFiltersClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VirtualizationUniversalHIDFiltersClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VirtualizationUniversalHIDFiltersClass) Alloc() VirtualizationUniversalHIDFilters {
	rv := objc.SendIfResponds[VirtualizationUniversalHIDFilters](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VirtualizationUniversalHIDFilters struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VirtualizationUniversalHIDFiltersFromID constructs a [VirtualizationUniversalHIDFilters] from an objc.ID.
func VirtualizationUniversalHIDFiltersFromID(id objc.ID) VirtualizationUniversalHIDFilters {
	return VirtualizationUniversalHIDFilters{objectivec.Object{ID: id}}
}

// Ensure VirtualizationUniversalHIDFilters implements IVirtualizationUniversalHIDFilters.
var _ IVirtualizationUniversalHIDFilters = VirtualizationUniversalHIDFilters{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VirtualizationUniversalHIDFilters] class.
type IVirtualizationUniversalHIDFilters interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VirtualizationUniversalHIDFilters) Init() VirtualizationUniversalHIDFilters {
	rv := objc.SendIfResponds[VirtualizationUniversalHIDFilters](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VirtualizationUniversalHIDFilters) Autorelease() VirtualizationUniversalHIDFilters {
	rv := objc.SendIfResponds[VirtualizationUniversalHIDFilters](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVirtualizationUniversalHIDFilters creates a new VirtualizationUniversalHIDFilters instance.
func NewVirtualizationUniversalHIDFilters() VirtualizationUniversalHIDFilters {
	class := getVirtualizationUniversalHIDFiltersClass()
	rv := objc.SendIfResponds[VirtualizationUniversalHIDFilters](objc.ID(class.class), objc.Sel("new"))
	return rv
}
