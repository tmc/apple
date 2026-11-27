// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZVirtualMachineAccessorManager] class.
var (
	_VZVirtualMachineAccessorManagerClass     VZVirtualMachineAccessorManagerClass
	_VZVirtualMachineAccessorManagerClassOnce sync.Once
)

func getVZVirtualMachineAccessorManagerClass() VZVirtualMachineAccessorManagerClass {
	_VZVirtualMachineAccessorManagerClassOnce.Do(func() {
		_VZVirtualMachineAccessorManagerClass = VZVirtualMachineAccessorManagerClass{class: objc.GetClass("_VZVirtualMachineAccessorManager")}
	})
	return _VZVirtualMachineAccessorManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZVirtualMachineAccessorManagerClass returns the class object for _VZVirtualMachineAccessorManager.
func GetVZVirtualMachineAccessorManagerClass() VZVirtualMachineAccessorManagerClass {
	return getVZVirtualMachineAccessorManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtualMachineAccessorManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZVirtualMachineAccessorManagerClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZVirtualMachineAccessorManagerClass) Alloc() VZVirtualMachineAccessorManager {
	rv := objc.SendIfResponds[VZVirtualMachineAccessorManager](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZVirtualMachineAccessorManager struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZVirtualMachineAccessorManagerFromID constructs a [VZVirtualMachineAccessorManager] from an objc.ID.
func VZVirtualMachineAccessorManagerFromID(id objc.ID) VZVirtualMachineAccessorManager {
	return VZVirtualMachineAccessorManager{objectivec.Object{ID: id}}
}

// Ensure VZVirtualMachineAccessorManager implements IVZVirtualMachineAccessorManager.
var _ IVZVirtualMachineAccessorManager = VZVirtualMachineAccessorManager{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZVirtualMachineAccessorManager] class.
type IVZVirtualMachineAccessorManager interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZVirtualMachineAccessorManager) Init() VZVirtualMachineAccessorManager {
	rv := objc.SendIfResponds[VZVirtualMachineAccessorManager](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZVirtualMachineAccessorManager) Autorelease() VZVirtualMachineAccessorManager {
	rv := objc.SendIfResponds[VZVirtualMachineAccessorManager](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZVirtualMachineAccessorManager creates a new VZVirtualMachineAccessorManager instance.
func NewVZVirtualMachineAccessorManager() VZVirtualMachineAccessorManager {
	class := getVZVirtualMachineAccessorManagerClass()
	rv := objc.SendIfResponds[VZVirtualMachineAccessorManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
