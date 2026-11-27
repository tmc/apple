// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZCoprocessorBootLoader] class.
var (
	_VZCoprocessorBootLoaderClass     VZCoprocessorBootLoaderClass
	_VZCoprocessorBootLoaderClassOnce sync.Once
)

func getVZCoprocessorBootLoaderClass() VZCoprocessorBootLoaderClass {
	_VZCoprocessorBootLoaderClassOnce.Do(func() {
		_VZCoprocessorBootLoaderClass = VZCoprocessorBootLoaderClass{class: objc.GetClass("_VZCoprocessorBootLoader")}
	})
	return _VZCoprocessorBootLoaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCoprocessorBootLoaderClass returns the class object for _VZCoprocessorBootLoader.
func GetVZCoprocessorBootLoaderClass() VZCoprocessorBootLoaderClass {
	return getVZCoprocessorBootLoaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCoprocessorBootLoaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCoprocessorBootLoaderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCoprocessorBootLoaderClass) Alloc() VZCoprocessorBootLoader {
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCoprocessorBootLoader struct {
	publicapi.VZBootLoader
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCoprocessorBootLoaderFromID constructs a [VZCoprocessorBootLoader] from an objc.ID.
func VZCoprocessorBootLoaderFromID(id objc.ID) VZCoprocessorBootLoader {
	return VZCoprocessorBootLoader{VZBootLoader: publicapi.VZBootLoaderFromID(id)}
}

// Ensure VZCoprocessorBootLoader implements IVZCoprocessorBootLoader.
var _ IVZCoprocessorBootLoader = VZCoprocessorBootLoader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCoprocessorBootLoader] class.
type IVZCoprocessorBootLoader interface {
	publicapi.IVZBootLoader
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCoprocessorBootLoader) Init() VZCoprocessorBootLoader {
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCoprocessorBootLoader) Autorelease() VZCoprocessorBootLoader {
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCoprocessorBootLoader creates a new VZCoprocessorBootLoader instance.
func NewVZCoprocessorBootLoader() VZCoprocessorBootLoader {
	class := getVZCoprocessorBootLoaderClass()
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}
