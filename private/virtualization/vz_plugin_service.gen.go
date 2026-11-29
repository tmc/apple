// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZPluginService] class.
var (
	_VZPluginServiceClass     VZPluginServiceClass
	_VZPluginServiceClassOnce sync.Once
)

func getVZPluginServiceClass() VZPluginServiceClass {
	_VZPluginServiceClassOnce.Do(func() {
		_VZPluginServiceClass = VZPluginServiceClass{class: objc.GetClass("_VZPluginService")}
	})
	return _VZPluginServiceClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZPluginServiceClass returns the class object for _VZPluginService.
func GetVZPluginServiceClass() VZPluginServiceClass {
	return getVZPluginServiceClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPluginServiceClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZPluginServiceClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZPluginServiceClass) Alloc() VZPluginService {
	rv := objc.SendIfResponds[VZPluginService](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZPluginService struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZPluginServiceFromID constructs a [VZPluginService] from an objc.ID.
func VZPluginServiceFromID(id objc.ID) VZPluginService {
	return VZPluginService{objectivec.Object{ID: id}}
}

// Ensure VZPluginService implements IVZPluginService.
var _ IVZPluginService = VZPluginService{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZPluginService] class.
type IVZPluginService interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZPluginService) Init() VZPluginService {
	rv := objc.SendIfResponds[VZPluginService](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZPluginService) Autorelease() VZPluginService {
	rv := objc.SendIfResponds[VZPluginService](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZPluginService creates a new VZPluginService instance.
func NewVZPluginService() VZPluginService {
	class := getVZPluginServiceClass()
	rv := objc.SendIfResponds[VZPluginService](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_VZPluginServiceClass VZPluginServiceClass) XpcMain() int32 {
	rv := objc.SendIfResponds[int32](objc.ID(_VZPluginServiceClass.class), objc.Sel("xpcMain"))
	return rv
}
