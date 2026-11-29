// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZHIDEventMonitor] class.
var (
	_VZHIDEventMonitorClass     VZHIDEventMonitorClass
	_VZHIDEventMonitorClassOnce sync.Once
)

func getVZHIDEventMonitorClass() VZHIDEventMonitorClass {
	_VZHIDEventMonitorClassOnce.Do(func() {
		_VZHIDEventMonitorClass = VZHIDEventMonitorClass{class: objc.GetClass("_VZHIDEventMonitor")}
	})
	return _VZHIDEventMonitorClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZHIDEventMonitorClass returns the class object for _VZHIDEventMonitor.
func GetVZHIDEventMonitorClass() VZHIDEventMonitorClass {
	return getVZHIDEventMonitorClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHIDEventMonitorClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZHIDEventMonitorClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZHIDEventMonitorClass) Alloc() VZHIDEventMonitor {
	rv := objc.SendIfResponds[VZHIDEventMonitor](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZHIDEventMonitor struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZHIDEventMonitorFromID constructs a [VZHIDEventMonitor] from an objc.ID.
func VZHIDEventMonitorFromID(id objc.ID) VZHIDEventMonitor {
	return VZHIDEventMonitor{objectivec.Object{ID: id}}
}

// Ensure VZHIDEventMonitor implements IVZHIDEventMonitor.
var _ IVZHIDEventMonitor = VZHIDEventMonitor{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZHIDEventMonitor] class.
type IVZHIDEventMonitor interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZHIDEventMonitor) Init() VZHIDEventMonitor {
	rv := objc.SendIfResponds[VZHIDEventMonitor](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZHIDEventMonitor) Autorelease() VZHIDEventMonitor {
	rv := objc.SendIfResponds[VZHIDEventMonitor](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZHIDEventMonitor creates a new VZHIDEventMonitor instance.
func NewVZHIDEventMonitor() VZHIDEventMonitor {
	class := getVZHIDEventMonitorClass()
	rv := objc.SendIfResponds[VZHIDEventMonitor](objc.ID(class.class), objc.Sel("new"))
	return rv
}
