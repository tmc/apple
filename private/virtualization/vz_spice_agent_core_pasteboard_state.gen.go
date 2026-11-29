// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSpiceAgentCorePasteboardState] class.
var (
	_VZSpiceAgentCorePasteboardStateClass     VZSpiceAgentCorePasteboardStateClass
	_VZSpiceAgentCorePasteboardStateClassOnce sync.Once
)

func getVZSpiceAgentCorePasteboardStateClass() VZSpiceAgentCorePasteboardStateClass {
	_VZSpiceAgentCorePasteboardStateClassOnce.Do(func() {
		_VZSpiceAgentCorePasteboardStateClass = VZSpiceAgentCorePasteboardStateClass{class: objc.GetClass("_VZSpiceAgentCorePasteboardState")}
	})
	return _VZSpiceAgentCorePasteboardStateClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSpiceAgentCorePasteboardStateClass returns the class object for _VZSpiceAgentCorePasteboardState.
func GetVZSpiceAgentCorePasteboardStateClass() VZSpiceAgentCorePasteboardStateClass {
	return getVZSpiceAgentCorePasteboardStateClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCorePasteboardStateClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSpiceAgentCorePasteboardStateClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSpiceAgentCorePasteboardStateClass) Alloc() VZSpiceAgentCorePasteboardState {
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardState](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCorePasteboardState struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSpiceAgentCorePasteboardStateFromID constructs a [VZSpiceAgentCorePasteboardState] from an objc.ID.
func VZSpiceAgentCorePasteboardStateFromID(id objc.ID) VZSpiceAgentCorePasteboardState {
	return VZSpiceAgentCorePasteboardState{objectivec.Object{ID: id}}
}

// Ensure VZSpiceAgentCorePasteboardState implements IVZSpiceAgentCorePasteboardState.
var _ IVZSpiceAgentCorePasteboardState = VZSpiceAgentCorePasteboardState{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSpiceAgentCorePasteboardState] class.
type IVZSpiceAgentCorePasteboardState interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSpiceAgentCorePasteboardState) Init() VZSpiceAgentCorePasteboardState {
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardState](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSpiceAgentCorePasteboardState) Autorelease() VZSpiceAgentCorePasteboardState {
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardState](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSpiceAgentCorePasteboardState creates a new VZSpiceAgentCorePasteboardState instance.
func NewVZSpiceAgentCorePasteboardState() VZSpiceAgentCorePasteboardState {
	class := getVZSpiceAgentCorePasteboardStateClass()
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardState](objc.ID(class.class), objc.Sel("new"))
	return rv
}
