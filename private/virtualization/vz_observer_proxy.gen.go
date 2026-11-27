// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZObserverProxy] class.
var (
	_VZObserverProxyClass     VZObserverProxyClass
	_VZObserverProxyClassOnce sync.Once
)

func getVZObserverProxyClass() VZObserverProxyClass {
	_VZObserverProxyClassOnce.Do(func() {
		_VZObserverProxyClass = VZObserverProxyClass{class: objc.GetClass("VZObserverProxy")}
	})
	return _VZObserverProxyClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZObserverProxyClass returns the class object for VZObserverProxy.
func GetVZObserverProxyClass() VZObserverProxyClass {
	return getVZObserverProxyClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZObserverProxyClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZObserverProxyClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZObserverProxyClass) Alloc() VZObserverProxy {
	rv := objc.SendIfResponds[VZObserverProxy](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZObserverProxy struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZObserverProxyFromID constructs a [VZObserverProxy] from an objc.ID.
func VZObserverProxyFromID(id objc.ID) VZObserverProxy {
	return VZObserverProxy{objectivec.Object{ID: id}}
}

// Ensure VZObserverProxy implements IVZObserverProxy.
var _ IVZObserverProxy = VZObserverProxy{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZObserverProxy] class.
type IVZObserverProxy interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZObserverProxy) Init() VZObserverProxy {
	rv := objc.SendIfResponds[VZObserverProxy](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZObserverProxy) Autorelease() VZObserverProxy {
	rv := objc.SendIfResponds[VZObserverProxy](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZObserverProxy creates a new VZObserverProxy instance.
func NewVZObserverProxy() VZObserverProxy {
	class := getVZObserverProxyClass()
	rv := objc.SendIfResponds[VZObserverProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}
