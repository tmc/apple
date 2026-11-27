// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [CoreMLMultiArrayStorage] class.
var (
	_CoreMLMultiArrayStorageClass     CoreMLMultiArrayStorageClass
	_CoreMLMultiArrayStorageClassOnce sync.Once
)

func getCoreMLMultiArrayStorageClass() CoreMLMultiArrayStorageClass {
	_CoreMLMultiArrayStorageClassOnce.Do(func() {
		_CoreMLMultiArrayStorageClass = CoreMLMultiArrayStorageClass{class: objc.GetClass("CoreML.MultiArrayStorage")}
	})
	return _CoreMLMultiArrayStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetCoreMLMultiArrayStorageClass returns the class object for CoreML.MultiArrayStorage.
func GetCoreMLMultiArrayStorageClass() CoreMLMultiArrayStorageClass {
	return getCoreMLMultiArrayStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMultiArrayStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (cc CoreMLMultiArrayStorageClass) Class() objc.Class {
	return cc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (cc CoreMLMultiArrayStorageClass) Alloc() CoreMLMultiArrayStorage {
	rv := objc.SendIfResponds[CoreMLMultiArrayStorage](objc.ID(cc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type CoreMLMultiArrayStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// CoreMLMultiArrayStorageFromID constructs a [CoreMLMultiArrayStorage] from an objc.ID.
func CoreMLMultiArrayStorageFromID(id objc.ID) CoreMLMultiArrayStorage {
	return CoreMLMultiArrayStorage{objectivec.Object{ID: id}}
}

// Ensure CoreMLMultiArrayStorage implements ICoreMLMultiArrayStorage.
var _ ICoreMLMultiArrayStorage = CoreMLMultiArrayStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [CoreMLMultiArrayStorage] class.
type ICoreMLMultiArrayStorage interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (c CoreMLMultiArrayStorage) Init() CoreMLMultiArrayStorage {
	rv := objc.SendIfResponds[CoreMLMultiArrayStorage](c.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (c CoreMLMultiArrayStorage) Autorelease() CoreMLMultiArrayStorage {
	rv := objc.SendIfResponds[CoreMLMultiArrayStorage](c.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewCoreMLMultiArrayStorage creates a new CoreMLMultiArrayStorage instance.
func NewCoreMLMultiArrayStorage() CoreMLMultiArrayStorage {
	class := getCoreMLMultiArrayStorageClass()
	rv := objc.SendIfResponds[CoreMLMultiArrayStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}
