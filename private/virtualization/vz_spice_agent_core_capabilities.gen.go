// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSpiceAgentCoreCapabilities] class.
var (
	_VZSpiceAgentCoreCapabilitiesClass     VZSpiceAgentCoreCapabilitiesClass
	_VZSpiceAgentCoreCapabilitiesClassOnce sync.Once
)

func getVZSpiceAgentCoreCapabilitiesClass() VZSpiceAgentCoreCapabilitiesClass {
	_VZSpiceAgentCoreCapabilitiesClassOnce.Do(func() {
		_VZSpiceAgentCoreCapabilitiesClass = VZSpiceAgentCoreCapabilitiesClass{class: objc.GetClass("_VZSpiceAgentCoreCapabilities")}
	})
	return _VZSpiceAgentCoreCapabilitiesClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSpiceAgentCoreCapabilitiesClass returns the class object for _VZSpiceAgentCoreCapabilities.
func GetVZSpiceAgentCoreCapabilitiesClass() VZSpiceAgentCoreCapabilitiesClass {
	return getVZSpiceAgentCoreCapabilitiesClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCoreCapabilitiesClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSpiceAgentCoreCapabilitiesClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSpiceAgentCoreCapabilitiesClass) Alloc() VZSpiceAgentCoreCapabilities {
	rv := objc.SendIfResponds[VZSpiceAgentCoreCapabilities](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSpiceAgentCoreCapabilities.Clipboard]
//   - [VZSpiceAgentCoreCapabilities.SetClipboard]
type VZSpiceAgentCoreCapabilities struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSpiceAgentCoreCapabilitiesFromID constructs a [VZSpiceAgentCoreCapabilities] from an objc.ID.
func VZSpiceAgentCoreCapabilitiesFromID(id objc.ID) VZSpiceAgentCoreCapabilities {
	return VZSpiceAgentCoreCapabilities{objectivec.Object{ID: id}}
}

// Ensure VZSpiceAgentCoreCapabilities implements IVZSpiceAgentCoreCapabilities.
var _ IVZSpiceAgentCoreCapabilities = VZSpiceAgentCoreCapabilities{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSpiceAgentCoreCapabilities] class.
//
// # Methods
//
//   - [IVZSpiceAgentCoreCapabilities.Clipboard]
//   - [IVZSpiceAgentCoreCapabilities.SetClipboard]
type IVZSpiceAgentCoreCapabilities interface {
	objectivec.IObject

	// Topic: Methods

	Clipboard() bool
	SetClipboard(value bool)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSpiceAgentCoreCapabilities) Init() VZSpiceAgentCoreCapabilities {
	rv := objc.SendIfResponds[VZSpiceAgentCoreCapabilities](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSpiceAgentCoreCapabilities) Autorelease() VZSpiceAgentCoreCapabilities {
	rv := objc.SendIfResponds[VZSpiceAgentCoreCapabilities](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSpiceAgentCoreCapabilities creates a new VZSpiceAgentCoreCapabilities instance.
func NewVZSpiceAgentCoreCapabilities() VZSpiceAgentCoreCapabilities {
	class := getVZSpiceAgentCoreCapabilitiesClass()
	rv := objc.SendIfResponds[VZSpiceAgentCoreCapabilities](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCoreCapabilities) Clipboard() bool {
	rv := objc.SendIfResponds[bool](v.ID, objc.Sel("clipboard"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgentCoreCapabilities) SetClipboard(value bool) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("setClipboard:"), value)
}
