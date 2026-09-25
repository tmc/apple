// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/objc"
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

// GetVZCoprocessorBootLoaderClass returns the class object for _VZCoprocessorBootLoader.
func GetVZCoprocessorBootLoaderClass() VZCoprocessorBootLoaderClass {
	return getVZCoprocessorBootLoaderClass()
}

type VZCoprocessorBootLoaderClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (vc VZCoprocessorBootLoaderClass) Class() objc.Class {
	return vc.class
}

// Alloc allocates memory for a new instance of the class.
func (vc VZCoprocessorBootLoaderClass) Alloc() VZCoprocessorBootLoader {
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

type VZCoprocessorBootLoader struct {
	VZBootLoader
}

// VZCoprocessorBootLoaderFromID constructs a [VZCoprocessorBootLoader] from an objc.ID.
func VZCoprocessorBootLoaderFromID(id objc.ID) VZCoprocessorBootLoader {
	return VZCoprocessorBootLoader{VZBootLoader: VZBootLoaderFromID(id)}
}

// Ensure VZCoprocessorBootLoader implements IVZCoprocessorBootLoader.
var _ IVZCoprocessorBootLoader = VZCoprocessorBootLoader{}

// An interface definition for the [VZCoprocessorBootLoader] class.
type IVZCoprocessorBootLoader interface {
	IVZBootLoader
}

// Init initializes the instance.
func (v VZCoprocessorBootLoader) Init() VZCoprocessorBootLoader {
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](v.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (v VZCoprocessorBootLoader) Autorelease() VZCoprocessorBootLoader {
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](v.ID, objc.Sel("autorelease"))
	return rv
}

// NewVZCoprocessorBootLoader creates a new VZCoprocessorBootLoader instance.
func NewVZCoprocessorBootLoader() VZCoprocessorBootLoader {
	class := getVZCoprocessorBootLoaderClass()
	rv := objc.SendIfResponds[VZCoprocessorBootLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}
