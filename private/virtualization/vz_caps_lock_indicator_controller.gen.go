// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCapsLockIndicatorController] class.
var (
	_VZCapsLockIndicatorControllerClass     VZCapsLockIndicatorControllerClass
	_VZCapsLockIndicatorControllerClassOnce sync.Once
)

func getVZCapsLockIndicatorControllerClass() VZCapsLockIndicatorControllerClass {
	_VZCapsLockIndicatorControllerClassOnce.Do(func() {
		_VZCapsLockIndicatorControllerClass = VZCapsLockIndicatorControllerClass{class: objc.GetClass("VZCapsLockIndicatorController")}
	})
	return _VZCapsLockIndicatorControllerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCapsLockIndicatorControllerClass returns the class object for VZCapsLockIndicatorController.
func GetVZCapsLockIndicatorControllerClass() VZCapsLockIndicatorControllerClass {
	return getVZCapsLockIndicatorControllerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCapsLockIndicatorControllerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCapsLockIndicatorControllerClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCapsLockIndicatorControllerClass) Alloc() VZCapsLockIndicatorController {
	rv := objc.SendIfResponds[VZCapsLockIndicatorController](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCapsLockIndicatorController struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCapsLockIndicatorControllerFromID constructs a [VZCapsLockIndicatorController] from an objc.ID.
func VZCapsLockIndicatorControllerFromID(id objc.ID) VZCapsLockIndicatorController {
	return VZCapsLockIndicatorController{objectivec.Object{ID: id}}
}

// Ensure VZCapsLockIndicatorController implements IVZCapsLockIndicatorController.
var _ IVZCapsLockIndicatorController = VZCapsLockIndicatorController{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCapsLockIndicatorController] class.
type IVZCapsLockIndicatorController interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCapsLockIndicatorController) Init() VZCapsLockIndicatorController {
	rv := objc.SendIfResponds[VZCapsLockIndicatorController](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCapsLockIndicatorController) Autorelease() VZCapsLockIndicatorController {
	rv := objc.SendIfResponds[VZCapsLockIndicatorController](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCapsLockIndicatorController creates a new VZCapsLockIndicatorController instance.
func NewVZCapsLockIndicatorController() VZCapsLockIndicatorController {
	class := getVZCapsLockIndicatorControllerClass()
	rv := objc.SendIfResponds[VZCapsLockIndicatorController](objc.ID(class.class), objc.Sel("new"))
	return rv
}
