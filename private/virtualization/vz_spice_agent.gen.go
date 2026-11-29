// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSpiceAgent] class.
var (
	_VZSpiceAgentClass     VZSpiceAgentClass
	_VZSpiceAgentClassOnce sync.Once
)

func getVZSpiceAgentClass() VZSpiceAgentClass {
	_VZSpiceAgentClassOnce.Do(func() {
		_VZSpiceAgentClass = VZSpiceAgentClass{class: objc.GetClass("VZSpiceAgent")}
	})
	return _VZSpiceAgentClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSpiceAgentClass returns the class object for VZSpiceAgent.
func GetVZSpiceAgentClass() VZSpiceAgentClass {
	return getVZSpiceAgentClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSpiceAgentClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSpiceAgentClass) Alloc() VZSpiceAgent {
	rv := objc.SendIfResponds[VZSpiceAgent](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSpiceAgent.ConsoleDeviceDidClosePort]
//   - [VZSpiceAgent.ConsoleDeviceDidOpenPort]
//   - [VZSpiceAgent.DebugDescription]
//   - [VZSpiceAgent.Description]
//   - [VZSpiceAgent.Hash]
//   - [VZSpiceAgent.Superclass]
type VZSpiceAgent struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSpiceAgentFromID constructs a [VZSpiceAgent] from an objc.ID.
func VZSpiceAgentFromID(id objc.ID) VZSpiceAgent {
	return VZSpiceAgent{objectivec.Object{ID: id}}
}

// Ensure VZSpiceAgent implements IVZSpiceAgent.
var _ IVZSpiceAgent = VZSpiceAgent{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSpiceAgent] class.
//
// # Methods
//
//   - [IVZSpiceAgent.ConsoleDeviceDidClosePort]
//   - [IVZSpiceAgent.ConsoleDeviceDidOpenPort]
//   - [IVZSpiceAgent.DebugDescription]
//   - [IVZSpiceAgent.Description]
//   - [IVZSpiceAgent.Hash]
//   - [IVZSpiceAgent.Superclass]
type IVZSpiceAgent interface {
	objectivec.IObject

	// Topic: Methods

	ConsoleDeviceDidClosePort(device objectivec.IObject, port objectivec.IObject)
	ConsoleDeviceDidOpenPort(device objectivec.IObject, port objectivec.IObject)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSpiceAgent) Init() VZSpiceAgent {
	rv := objc.SendIfResponds[VZSpiceAgent](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSpiceAgent) Autorelease() VZSpiceAgent {
	rv := objc.SendIfResponds[VZSpiceAgent](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSpiceAgent creates a new VZSpiceAgent instance.
func NewVZSpiceAgent() VZSpiceAgent {
	class := getVZSpiceAgentClass()
	rv := objc.SendIfResponds[VZSpiceAgent](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgent) ConsoleDeviceDidClosePort(device objectivec.IObject, port objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("consoleDevice:didClosePort:"), device, port)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgent) ConsoleDeviceDidOpenPort(device objectivec.IObject, port objectivec.IObject) {
	objc.SendIfResponds[struct{}](v.ID, objc.Sel("consoleDevice:didOpenPort:"), device, port)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgent) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgent) Description() string {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgent) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSpiceAgent) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](v.ID, objc.Sel("superclass"))
	return rv
}
