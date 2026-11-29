// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZFramebufferRemoteSessionNotifier] class.
var (
	_VZFramebufferRemoteSessionNotifierClass     VZFramebufferRemoteSessionNotifierClass
	_VZFramebufferRemoteSessionNotifierClassOnce sync.Once
)

func getVZFramebufferRemoteSessionNotifierClass() VZFramebufferRemoteSessionNotifierClass {
	_VZFramebufferRemoteSessionNotifierClassOnce.Do(func() {
		_VZFramebufferRemoteSessionNotifierClass = VZFramebufferRemoteSessionNotifierClass{class: objc.GetClass("_VZFramebufferRemoteSessionNotifier")}
	})
	return _VZFramebufferRemoteSessionNotifierClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZFramebufferRemoteSessionNotifierClass returns the class object for _VZFramebufferRemoteSessionNotifier.
func GetVZFramebufferRemoteSessionNotifierClass() VZFramebufferRemoteSessionNotifierClass {
	return getVZFramebufferRemoteSessionNotifierClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZFramebufferRemoteSessionNotifierClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZFramebufferRemoteSessionNotifierClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZFramebufferRemoteSessionNotifierClass) Alloc() VZFramebufferRemoteSessionNotifier {
	rv := objc.SendIfResponds[VZFramebufferRemoteSessionNotifier](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZFramebufferRemoteSessionNotifier struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZFramebufferRemoteSessionNotifierFromID constructs a [VZFramebufferRemoteSessionNotifier] from an objc.ID.
func VZFramebufferRemoteSessionNotifierFromID(id objc.ID) VZFramebufferRemoteSessionNotifier {
	return VZFramebufferRemoteSessionNotifier{objectivec.Object{ID: id}}
}

// Ensure VZFramebufferRemoteSessionNotifier implements IVZFramebufferRemoteSessionNotifier.
var _ IVZFramebufferRemoteSessionNotifier = VZFramebufferRemoteSessionNotifier{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZFramebufferRemoteSessionNotifier] class.
type IVZFramebufferRemoteSessionNotifier interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZFramebufferRemoteSessionNotifier) Init() VZFramebufferRemoteSessionNotifier {
	rv := objc.SendIfResponds[VZFramebufferRemoteSessionNotifier](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZFramebufferRemoteSessionNotifier) Autorelease() VZFramebufferRemoteSessionNotifier {
	rv := objc.SendIfResponds[VZFramebufferRemoteSessionNotifier](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZFramebufferRemoteSessionNotifier creates a new VZFramebufferRemoteSessionNotifier instance.
func NewVZFramebufferRemoteSessionNotifier() VZFramebufferRemoteSessionNotifier {
	class := getVZFramebufferRemoteSessionNotifierClass()
	rv := objc.SendIfResponds[VZFramebufferRemoteSessionNotifier](objc.ID(class.class), objc.Sel("new"))
	return rv
}
