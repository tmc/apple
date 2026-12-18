// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	publicapi "github.com/tmc/apple/virtualization"
)

// The class instance for the [VZBinaryBootLoader] class.
var (
	_VZBinaryBootLoaderClass     VZBinaryBootLoaderClass
	_VZBinaryBootLoaderClassOnce sync.Once
)

func getVZBinaryBootLoaderClass() VZBinaryBootLoaderClass {
	_VZBinaryBootLoaderClassOnce.Do(func() {
		_VZBinaryBootLoaderClass = VZBinaryBootLoaderClass{class: objc.GetClass("_VZBinaryBootLoader")}
	})
	return _VZBinaryBootLoaderClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZBinaryBootLoaderClass returns the class object for _VZBinaryBootLoader.
func GetVZBinaryBootLoaderClass() VZBinaryBootLoaderClass {
	return getVZBinaryBootLoaderClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZBinaryBootLoaderClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZBinaryBootLoaderClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZBinaryBootLoaderClass) Alloc() VZBinaryBootLoader {
	rv := objc.SendIfResponds[VZBinaryBootLoader](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZBinaryBootLoader.EntryPointAddress]
//   - [VZBinaryBootLoader.Segments]
//   - [VZBinaryBootLoader.InitWithSegmentsEntryPointAddress]
type VZBinaryBootLoader struct {
	publicapi.VZBootLoader
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZBinaryBootLoaderFromID constructs a [VZBinaryBootLoader] from an objc.ID.
func VZBinaryBootLoaderFromID(id objc.ID) VZBinaryBootLoader {
	return VZBinaryBootLoader{VZBootLoader: publicapi.VZBootLoaderFromID(id)}
}

// Ensure VZBinaryBootLoader implements IVZBinaryBootLoader.
var _ IVZBinaryBootLoader = VZBinaryBootLoader{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZBinaryBootLoader] class.
//
// # Methods
//
//   - [IVZBinaryBootLoader.EntryPointAddress]
//   - [IVZBinaryBootLoader.Segments]
//   - [IVZBinaryBootLoader.InitWithSegmentsEntryPointAddress]
type IVZBinaryBootLoader interface {
	publicapi.IVZBootLoader

	// Topic: Methods

	EntryPointAddress() uint64
	Segments() foundation.INSArray
	InitWithSegmentsEntryPointAddress(segments objectivec.IObject, address uint64) VZBinaryBootLoader
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZBinaryBootLoader) Init() VZBinaryBootLoader {
	rv := objc.SendIfResponds[VZBinaryBootLoader](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZBinaryBootLoader) Autorelease() VZBinaryBootLoader {
	rv := objc.SendIfResponds[VZBinaryBootLoader](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZBinaryBootLoader creates a new VZBinaryBootLoader instance.
func NewVZBinaryBootLoader() VZBinaryBootLoader {
	class := getVZBinaryBootLoaderClass()
	rv := objc.SendIfResponds[VZBinaryBootLoader](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZBinaryBootLoaderWithSegmentsEntryPointAddress(segments objectivec.IObject, address uint64) VZBinaryBootLoader {
	instance := getVZBinaryBootLoaderClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSegments:entryPointAddress:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZBinaryBootLoader{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSegments:entryPointAddress:"), segments, address)
	return VZBinaryBootLoaderFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBinaryBootLoader) InitWithSegmentsEntryPointAddress(segments objectivec.IObject, address uint64) VZBinaryBootLoader {
	rv := objc.SendIfResponds[VZBinaryBootLoader](v.ID, objc.Sel("initWithSegments:entryPointAddress:"), segments, address)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBinaryBootLoader) EntryPointAddress() uint64 {
	rv := objc.SendIfResponds[uint64](v.ID, objc.Sel("entryPointAddress"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZBinaryBootLoader) Segments() foundation.INSArray {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("segments"))
	return foundation.NSArrayFromID(objc.ID(rv))
}
