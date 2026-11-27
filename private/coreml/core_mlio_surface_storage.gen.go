// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLIOSurfaceStorage] class.
var (
	_CoreMLIOSurfaceStorageClass     CoreMLIOSurfaceStorageClass
	_CoreMLIOSurfaceStorageClassOnce sync.Once
)

func getCoreMLIOSurfaceStorageClass() CoreMLIOSurfaceStorageClass {
	_CoreMLIOSurfaceStorageClassOnce.Do(func() {
		_CoreMLIOSurfaceStorageClass = CoreMLIOSurfaceStorageClass{class: objc.GetClass("CoreML.IOSurfaceStorage")}
	})
	return _CoreMLIOSurfaceStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLIOSurfaceStorageClass returns the class object for CoreML.IOSurfaceStorage.
func GetCoreMLIOSurfaceStorageClass() CoreMLIOSurfaceStorageClass {
	return getCoreMLIOSurfaceStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLIOSurfaceStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLIOSurfaceStorageClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLIOSurfaceStorageClass) Alloc() CoreMLIOSurfaceStorage {
	rv := objc.SendIfResponds[CoreMLIOSurfaceStorage](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLIOSurfaceStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLIOSurfaceStorageFromID constructs a [CoreMLIOSurfaceStorage] from an objc.ID.
func CoreMLIOSurfaceStorageFromID(id objc.ID) CoreMLIOSurfaceStorage {
	return CoreMLIOSurfaceStorage{objectivec.Object{ID: id}}
}

// Ensure CoreMLIOSurfaceStorage implements ICoreMLIOSurfaceStorage.
var _ ICoreMLIOSurfaceStorage = CoreMLIOSurfaceStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLIOSurfaceStorage] class.
type ICoreMLIOSurfaceStorage interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLIOSurfaceStorage) Init() CoreMLIOSurfaceStorage {
	rv := objc.SendIfResponds[CoreMLIOSurfaceStorage](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLIOSurfaceStorage) Autorelease() CoreMLIOSurfaceStorage {
	rv := objc.SendIfResponds[CoreMLIOSurfaceStorage](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLIOSurfaceStorage creates a new CoreMLIOSurfaceStorage instance.
func NewCoreMLIOSurfaceStorage() CoreMLIOSurfaceStorage {
	class := getCoreMLIOSurfaceStorageClass()
	rv := objc.SendIfResponds[CoreMLIOSurfaceStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
