// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMetalBufferStorage] class.
var (
	_CoreMLMetalBufferStorageClass     CoreMLMetalBufferStorageClass
	_CoreMLMetalBufferStorageClassOnce sync.Once
)

func getCoreMLMetalBufferStorageClass() CoreMLMetalBufferStorageClass {
	_CoreMLMetalBufferStorageClassOnce.Do(func() {
		_CoreMLMetalBufferStorageClass = CoreMLMetalBufferStorageClass{class: objc.GetClass("CoreML.MetalBufferStorage")}
	})
	return _CoreMLMetalBufferStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMetalBufferStorageClass returns the class object for CoreML.MetalBufferStorage.
func GetCoreMLMetalBufferStorageClass() CoreMLMetalBufferStorageClass {
	return getCoreMLMetalBufferStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalBufferStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMetalBufferStorageClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMetalBufferStorageClass) Alloc() CoreMLMetalBufferStorage {
	rv := objc.SendIfResponds[CoreMLMetalBufferStorage](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMetalBufferStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMetalBufferStorageFromID constructs a [CoreMLMetalBufferStorage] from an objc.ID.
func CoreMLMetalBufferStorageFromID(id objc.ID) CoreMLMetalBufferStorage {
	return CoreMLMetalBufferStorage{objectivec.Object{ID: id}}
}

// Ensure CoreMLMetalBufferStorage implements ICoreMLMetalBufferStorage.
var _ ICoreMLMetalBufferStorage = CoreMLMetalBufferStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMetalBufferStorage] class.
type ICoreMLMetalBufferStorage interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMetalBufferStorage) Init() CoreMLMetalBufferStorage {
	rv := objc.SendIfResponds[CoreMLMetalBufferStorage](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMetalBufferStorage) Autorelease() CoreMLMetalBufferStorage {
	rv := objc.SendIfResponds[CoreMLMetalBufferStorage](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMetalBufferStorage creates a new CoreMLMetalBufferStorage instance.
func NewCoreMLMetalBufferStorage() CoreMLMetalBufferStorage {
	class := getCoreMLMetalBufferStorageClass()
	rv := objc.SendIfResponds[CoreMLMetalBufferStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
