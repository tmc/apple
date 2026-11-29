// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSpiceAgentCorePasteboardItemState] class.
var (
	_VZSpiceAgentCorePasteboardItemStateClass     VZSpiceAgentCorePasteboardItemStateClass
	_VZSpiceAgentCorePasteboardItemStateClassOnce sync.Once
)

func getVZSpiceAgentCorePasteboardItemStateClass() VZSpiceAgentCorePasteboardItemStateClass {
	_VZSpiceAgentCorePasteboardItemStateClassOnce.Do(func() {
		_VZSpiceAgentCorePasteboardItemStateClass = VZSpiceAgentCorePasteboardItemStateClass{class: objc.GetClass("_VZSpiceAgentCorePasteboardItemState")}
	})
	return _VZSpiceAgentCorePasteboardItemStateClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSpiceAgentCorePasteboardItemStateClass returns the class object for _VZSpiceAgentCorePasteboardItemState.
func GetVZSpiceAgentCorePasteboardItemStateClass() VZSpiceAgentCorePasteboardItemStateClass {
	return getVZSpiceAgentCorePasteboardItemStateClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCorePasteboardItemStateClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSpiceAgentCorePasteboardItemStateClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSpiceAgentCorePasteboardItemStateClass) Alloc() VZSpiceAgentCorePasteboardItemState {
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardItemState](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSpiceAgentCorePasteboardItemState struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSpiceAgentCorePasteboardItemStateFromID constructs a [VZSpiceAgentCorePasteboardItemState] from an objc.ID.
func VZSpiceAgentCorePasteboardItemStateFromID(id objc.ID) VZSpiceAgentCorePasteboardItemState {
	return VZSpiceAgentCorePasteboardItemState{objectivec.Object{ID: id}}
}

// Ensure VZSpiceAgentCorePasteboardItemState implements IVZSpiceAgentCorePasteboardItemState.
var _ IVZSpiceAgentCorePasteboardItemState = VZSpiceAgentCorePasteboardItemState{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSpiceAgentCorePasteboardItemState] class.
type IVZSpiceAgentCorePasteboardItemState interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSpiceAgentCorePasteboardItemState) Init() VZSpiceAgentCorePasteboardItemState {
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardItemState](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSpiceAgentCorePasteboardItemState) Autorelease() VZSpiceAgentCorePasteboardItemState {
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardItemState](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSpiceAgentCorePasteboardItemState creates a new VZSpiceAgentCorePasteboardItemState instance.
func NewVZSpiceAgentCorePasteboardItemState() VZSpiceAgentCorePasteboardItemState {
	class := getVZSpiceAgentCorePasteboardItemStateClass()
	rv := objc.SendIfResponds[VZSpiceAgentCorePasteboardItemState](objc.ID(class.class), objc.Sel("new"))
	return rv
}
