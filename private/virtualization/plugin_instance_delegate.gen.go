// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PluginInstanceDelegate] class.
var (
	_PluginInstanceDelegateClass     PluginInstanceDelegateClass
	_PluginInstanceDelegateClassOnce sync.Once
)

func getPluginInstanceDelegateClass() PluginInstanceDelegateClass {
	_PluginInstanceDelegateClassOnce.Do(func() {
		_PluginInstanceDelegateClass = PluginInstanceDelegateClass{class: objc.GetClass("PluginInstanceDelegate")}
	})
	return _PluginInstanceDelegateClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetPluginInstanceDelegateClass returns the class object for PluginInstanceDelegate.
func GetPluginInstanceDelegateClass() PluginInstanceDelegateClass {
	return getPluginInstanceDelegateClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type PluginInstanceDelegateClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (pc PluginInstanceDelegateClass) Class() objc.Class {
	return pc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (pc PluginInstanceDelegateClass) Alloc() PluginInstanceDelegate {
	rv := objc.SendIfResponds[PluginInstanceDelegate](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [PluginInstanceDelegate.HandleConnectionError]
//   - [PluginInstanceDelegate.InvalidateConnection]
//   - [PluginInstanceDelegate.DebugDescription]
//   - [PluginInstanceDelegate.Description]
//   - [PluginInstanceDelegate.Hash]
//   - [PluginInstanceDelegate.Superclass]
type PluginInstanceDelegate struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// PluginInstanceDelegateFromID constructs a [PluginInstanceDelegate] from an objc.ID.
func PluginInstanceDelegateFromID(id objc.ID) PluginInstanceDelegate {
	return PluginInstanceDelegate{objectivec.Object{ID: id}}
}

// Ensure PluginInstanceDelegate implements IPluginInstanceDelegate.
var _ IPluginInstanceDelegate = PluginInstanceDelegate{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [PluginInstanceDelegate] class.
//
// # Methods
//
//   - [IPluginInstanceDelegate.HandleConnectionError]
//   - [IPluginInstanceDelegate.InvalidateConnection]
//   - [IPluginInstanceDelegate.DebugDescription]
//   - [IPluginInstanceDelegate.Description]
//   - [IPluginInstanceDelegate.Hash]
//   - [IPluginInstanceDelegate.Superclass]
type IPluginInstanceDelegate interface {
	objectivec.IObject

	// Topic: Methods

	HandleConnectionError(error_ objectivec.IObject)
	InvalidateConnection()
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (p PluginInstanceDelegate) Init() PluginInstanceDelegate {
	rv := objc.SendIfResponds[PluginInstanceDelegate](p.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (p PluginInstanceDelegate) Autorelease() PluginInstanceDelegate {
	rv := objc.SendIfResponds[PluginInstanceDelegate](p.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewPluginInstanceDelegate creates a new PluginInstanceDelegate instance.
func NewPluginInstanceDelegate() PluginInstanceDelegate {
	class := getPluginInstanceDelegateClass()
	rv := objc.SendIfResponds[PluginInstanceDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PluginInstanceDelegate) HandleConnectionError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleConnectionError:"), error_)
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PluginInstanceDelegate) InvalidateConnection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("invalidateConnection"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PluginInstanceDelegate) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PluginInstanceDelegate) Description() string {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PluginInstanceDelegate) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](p.ID, objc.Sel("hash"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (p PluginInstanceDelegate) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](p.ID, objc.Sel("superclass"))
	return rv
}
