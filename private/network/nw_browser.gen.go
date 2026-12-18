// Code generated from Apple documentation for Network. DO NOT EDIT.

package network

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [NWBrowser] class.
var (
	_NWBrowserClass     NWBrowserClass
	_NWBrowserClassOnce sync.Once
)

func getNWBrowserClass() NWBrowserClass {
	_NWBrowserClassOnce.Do(func() {
		_NWBrowserClass = NWBrowserClass{class: objc.GetClass("NWBrowser")}
	})
	return _NWBrowserClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetNWBrowserClass returns the class object for NWBrowser.
func GetNWBrowserClass() NWBrowserClass {
	return getNWBrowserClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type NWBrowserClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (nc NWBrowserClass) Class() objc.Class {
	return nc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (nc NWBrowserClass) Alloc() NWBrowser {
	rv := objc.SendIfResponds[NWBrowser](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [NWBrowser.Cancel]
//   - [NWBrowser.CopyDiscoveredEndpoints]
//   - [NWBrowser.Descriptor]
//   - [NWBrowser.DiscoveredEndpoints]
//   - [NWBrowser.InternalBrowser]
//   - [NWBrowser.InternalDiscoveredEndpoints]
//   - [NWBrowser.SetInternalDiscoveredEndpoints]
//   - [NWBrowser.Parameters]
//   - [NWBrowser.SetUpdateHandler]
//   - [NWBrowser.InitWithDescriptorParameters]
type NWBrowser struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NWBrowserFromID constructs a [NWBrowser] from an objc.ID.
func NWBrowserFromID(id objc.ID) NWBrowser {
	return NWBrowser{objectivec.Object{ID: id}}
}

// Ensure NWBrowser implements INWBrowser.
var _ INWBrowser = NWBrowser{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [NWBrowser] class.
//
// # Methods
//
//   - [INWBrowser.Cancel]
//   - [INWBrowser.CopyDiscoveredEndpoints]
//   - [INWBrowser.Descriptor]
//   - [INWBrowser.DiscoveredEndpoints]
//   - [INWBrowser.InternalBrowser]
//   - [INWBrowser.InternalDiscoveredEndpoints]
//   - [INWBrowser.SetInternalDiscoveredEndpoints]
//   - [INWBrowser.Parameters]
//   - [INWBrowser.SetUpdateHandler]
//   - [INWBrowser.InitWithDescriptorParameters]
type INWBrowser interface {
	objectivec.IObject

	// Topic: Methods

	Cancel()
	CopyDiscoveredEndpoints() objectivec.IObject
	Descriptor() INWBrowseDescriptor
	DiscoveredEndpoints() foundation.INSSet
	InternalBrowser() objectivec.Object
	InternalDiscoveredEndpoints() foundation.INSSet
	SetInternalDiscoveredEndpoints(value foundation.INSSet)
	Parameters() INWParameters
	SetUpdateHandler()
	InitWithDescriptorParameters(descriptor objectivec.IObject, parameters objectivec.IObject) NWBrowser
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (n NWBrowser) Init() NWBrowser {
	rv := objc.SendIfResponds[NWBrowser](n.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (n NWBrowser) Autorelease() NWBrowser {
	rv := objc.SendIfResponds[NWBrowser](n.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewNWBrowser creates a new NWBrowser instance.
func NewNWBrowser() NWBrowser {
	class := getNWBrowserClass()
	rv := objc.SendIfResponds[NWBrowser](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewNWBrowserWithDescriptorParameters(descriptor objectivec.IObject, parameters objectivec.IObject) NWBrowser {
	instance := getNWBrowserClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithDescriptor:parameters:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return NWBrowser{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithDescriptor:parameters:"), descriptor, parameters)
	return NWBrowserFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) Cancel() {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("cancel"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) CopyDiscoveredEndpoints() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("copyDiscoveredEndpoints"))
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) SetUpdateHandler() {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setUpdateHandler"))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) InitWithDescriptorParameters(descriptor objectivec.IObject, parameters objectivec.IObject) NWBrowser {
	rv := objc.SendIfResponds[NWBrowser](n.ID, objc.Sel("initWithDescriptor:parameters:"), descriptor, parameters)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_NWBrowserClass NWBrowserClass) AutomaticallyNotifiesObserversForKey(key objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_NWBrowserClass.class), objc.Sel("automaticallyNotifiesObserversForKey:"), key)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) Descriptor() INWBrowseDescriptor {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("descriptor"))
	return NWBrowseDescriptorFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) DiscoveredEndpoints() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("discoveredEndpoints"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) InternalBrowser() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalBrowser"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) InternalDiscoveredEndpoints() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("internalDiscoveredEndpoints"))
	return foundation.NSSetFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) SetInternalDiscoveredEndpoints(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](n.ID, objc.Sel("setInternalDiscoveredEndpoints:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (n NWBrowser) Parameters() INWParameters {
	rv := objc.SendIfResponds[objc.ID](n.ID, objc.Sel("parameters"))
	return NWParametersFromID(objc.ID(rv))
}
