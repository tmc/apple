// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [VZSEPStorage] class.
var (
	_VZSEPStorageClass     VZSEPStorageClass
	_VZSEPStorageClassOnce sync.Once
)

func getVZSEPStorageClass() VZSEPStorageClass {
	_VZSEPStorageClassOnce.Do(func() {
		_VZSEPStorageClass = VZSEPStorageClass{class: objc.GetClass("_VZSEPStorage")}
	})
	return _VZSEPStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetVZSEPStorageClass returns the class object for _VZSEPStorage.
func GetVZSEPStorageClass() VZSEPStorageClass {
	return getVZSEPStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type VZSEPStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (vc VZSEPStorageClass) Class() objc.Class {
	return vc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (vc VZSEPStorageClass) Alloc() VZSEPStorage {
	rv := objc.SendIfResponds[VZSEPStorage](objc.ID(vc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [VZSEPStorage.InitCreatingStorageAtURLError]
//   - [VZSEPStorage.InitWithURL]
//   - [VZSEPStorage.URL]
type VZSEPStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZSEPStorageFromID constructs a [VZSEPStorage] from an objc.ID.
func VZSEPStorageFromID(id objc.ID) VZSEPStorage {
	return VZSEPStorage{objectivec.Object{ID: id}}
}

// Ensure VZSEPStorage implements IVZSEPStorage.
var _ IVZSEPStorage = VZSEPStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [VZSEPStorage] class.
//
// # Methods
//
//   - [IVZSEPStorage.InitCreatingStorageAtURLError]
//   - [IVZSEPStorage.InitWithURL]
//   - [IVZSEPStorage.URL]
type IVZSEPStorage interface {
	objectivec.IObject

	// Topic: Methods

	InitCreatingStorageAtURLError(url foundation.NSURL) (VZSEPStorage, error)
	InitWithURL(url foundation.NSURL) VZSEPStorage
	URL() foundation.NSURL
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (v VZSEPStorage) Init() VZSEPStorage {
	rv := objc.SendIfResponds[VZSEPStorage](v.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (v VZSEPStorage) Autorelease() VZSEPStorage {
	rv := objc.SendIfResponds[VZSEPStorage](v.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewVZSEPStorage creates a new VZSEPStorage instance.
func NewVZSEPStorage() VZSEPStorage {
	class := getVZSEPStorageClass()
	rv := objc.SendIfResponds[VZSEPStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZSEPStorageCreatingStorageAtURLError(url foundation.NSURL) (VZSEPStorage, error) {
	var errorPtr objc.ID
	instance := getVZSEPStorageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initCreatingStorageAtURL:error:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZSEPStorage{}, &objc.UnrecognizedSelectorError{Selector: "initCreatingStorageAtURL:error:"}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initCreatingStorageAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return VZSEPStorage{}, foundation.NSErrorFrom(errorPtr)
	}
	if rv == 0 {
		return VZSEPStorage{}, objc.ErrInitFailed
	}
	return VZSEPStorageFromID(rv), nil
}

// SPI: undocumented; may change or disappear between OS releases.
func NewVZSEPStorageWithURL(url foundation.NSURL) VZSEPStorage {
	instance := getVZSEPStorageClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithURL:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return VZSEPStorage{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithURL:"), url)
	return VZSEPStorageFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPStorage) InitCreatingStorageAtURLError(url foundation.NSURL) (VZSEPStorage, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("initCreatingStorageAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return *new(VZSEPStorage), foundation.NSErrorFrom(errorPtr)
	}
	return VZSEPStorageFromID(rv), nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPStorage) InitWithURL(url foundation.NSURL) VZSEPStorage {
	rv := objc.SendIfResponds[VZSEPStorage](v.ID, objc.Sel("initWithURL:"), url)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (v VZSEPStorage) URL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](v.ID, objc.Sel("URL"))
	return foundation.NSURLFromID(objc.ID(rv))
}
