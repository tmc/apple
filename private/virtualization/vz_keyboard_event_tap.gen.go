// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZKeyboardEventTap] class.
var (
	_VZKeyboardEventTapClass     VZKeyboardEventTapClass
	_VZKeyboardEventTapClassOnce sync.Once
)

func getVZKeyboardEventTapClass() VZKeyboardEventTapClass {
	_VZKeyboardEventTapClassOnce.Do(func() {
		_VZKeyboardEventTapClass = VZKeyboardEventTapClass{class: objc.GetClass("VZKeyboardEventTap")}
	})
	return _VZKeyboardEventTapClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZKeyboardEventTapClass returns the class object for VZKeyboardEventTap.
func GetVZKeyboardEventTapClass() VZKeyboardEventTapClass {
	return getVZKeyboardEventTapClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZKeyboardEventTapClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZKeyboardEventTapClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZKeyboardEventTapClass) Alloc() VZKeyboardEventTap {
	rv := objc.SendIfResponds[VZKeyboardEventTap](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZKeyboardEventTap struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZKeyboardEventTapFromID constructs a [VZKeyboardEventTap] from an objc.ID.
func VZKeyboardEventTapFromID(id objc.ID) VZKeyboardEventTap {
	return VZKeyboardEventTap{objectivec.Object{ID: id}}
}

// Ensure VZKeyboardEventTap implements IVZKeyboardEventTap.
var _ IVZKeyboardEventTap = VZKeyboardEventTap{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZKeyboardEventTap] class.
type IVZKeyboardEventTap interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZKeyboardEventTap) Init() VZKeyboardEventTap {
	rv := objc.SendIfResponds[VZKeyboardEventTap](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZKeyboardEventTap) Autorelease() VZKeyboardEventTap {
	rv := objc.SendIfResponds[VZKeyboardEventTap](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZKeyboardEventTap creates a new VZKeyboardEventTap instance.
func NewVZKeyboardEventTap() VZKeyboardEventTap {
	class := getVZKeyboardEventTapClass()
	rv := objc.SendIfResponds[VZKeyboardEventTap](objc.ID(class.class), objc.Sel("new"))
	return rv
}
