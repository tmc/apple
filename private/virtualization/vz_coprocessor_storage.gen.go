// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZCoprocessorStorage] class.
var (
	_VZCoprocessorStorageClass     VZCoprocessorStorageClass
	_VZCoprocessorStorageClassOnce sync.Once
)

func getVZCoprocessorStorageClass() VZCoprocessorStorageClass {
	_VZCoprocessorStorageClassOnce.Do(func() {
		_VZCoprocessorStorageClass = VZCoprocessorStorageClass{class: objc.GetClass("_VZCoprocessorStorage")}
	})
	return _VZCoprocessorStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZCoprocessorStorageClass returns the class object for _VZCoprocessorStorage.
func GetVZCoprocessorStorageClass() VZCoprocessorStorageClass {
	return getVZCoprocessorStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZCoprocessorStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZCoprocessorStorageClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZCoprocessorStorageClass) Alloc() VZCoprocessorStorage {
	rv := objc.SendIfResponds[VZCoprocessorStorage](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZCoprocessorStorage.InitWithURL]
//   - [VZCoprocessorStorage.URL]
type VZCoprocessorStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZCoprocessorStorageFromID constructs a [VZCoprocessorStorage] from an objc.ID.
func VZCoprocessorStorageFromID(id objc.ID) VZCoprocessorStorage {
	return VZCoprocessorStorage{objectivec.Object{ID: id}}
}

// Ensure VZCoprocessorStorage implements IVZCoprocessorStorage.
var _ IVZCoprocessorStorage = VZCoprocessorStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZCoprocessorStorage] class.
//
// # Methods
//
//   - [IVZCoprocessorStorage.InitWithURL]
//   - [IVZCoprocessorStorage.URL]
type IVZCoprocessorStorage interface {
	objectivec.IObject

	// Topic: Methods

	InitWithURL(url foundation.NSURL) VZCoprocessorStorage
	URL() foundation.NSURL
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZCoprocessorStorage) Init() VZCoprocessorStorage {
	rv := objc.SendIfResponds[VZCoprocessorStorage](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZCoprocessorStorage) Autorelease() VZCoprocessorStorage {
	rv := objc.SendIfResponds[VZCoprocessorStorage](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZCoprocessorStorage creates a new VZCoprocessorStorage instance.
func NewVZCoprocessorStorage() VZCoprocessorStorage {
	class := getVZCoprocessorStorageClass()
	rv := objc.SendIfResponds[VZCoprocessorStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZCoprocessorStorageWithURL(url foundation.NSURL) VZCoprocessorStorage {
	instance := getVZCoprocessorStorageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZCoprocessorStorage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:"), url)
	return VZCoprocessorStorageFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorStorage) InitWithURL(url foundation.NSURL) VZCoprocessorStorage {
	rv := objc.SendIfResponds[VZCoprocessorStorage](v.ID, objc.Sel("initWithURL:"), url)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZCoprocessorStorage) URL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("URL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
