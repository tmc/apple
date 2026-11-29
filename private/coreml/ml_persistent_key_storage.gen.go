// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLPersistentKeyStorage] class.
var (
	_MLPersistentKeyStorageClass     MLPersistentKeyStorageClass
	_MLPersistentKeyStorageClassOnce sync.Once
)

func getMLPersistentKeyStorageClass() MLPersistentKeyStorageClass {
	_MLPersistentKeyStorageClassOnce.Do(func() {
		_MLPersistentKeyStorageClass = MLPersistentKeyStorageClass{class: objc.GetClass("MLPersistentKeyStorage")}
	})
	return _MLPersistentKeyStorageClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLPersistentKeyStorageClass returns the class object for MLPersistentKeyStorage.
func GetMLPersistentKeyStorageClass() MLPersistentKeyStorageClass {
	return getMLPersistentKeyStorageClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPersistentKeyStorageClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLPersistentKeyStorageClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLPersistentKeyStorageClass) Alloc() MLPersistentKeyStorage {
	rv := objc.SendIfResponds[MLPersistentKeyStorage](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLPersistentKeyStorage struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLPersistentKeyStorageFromID constructs a [MLPersistentKeyStorage] from an objc.ID.
func MLPersistentKeyStorageFromID(id objc.ID) MLPersistentKeyStorage {
	return MLPersistentKeyStorage{objectivec.Object{ID: id}}
}

// Ensure MLPersistentKeyStorage implements IMLPersistentKeyStorage.
var _ IMLPersistentKeyStorage = MLPersistentKeyStorage{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLPersistentKeyStorage] class.
type IMLPersistentKeyStorage interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLPersistentKeyStorage) Init() MLPersistentKeyStorage {
	rv := objc.SendIfResponds[MLPersistentKeyStorage](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLPersistentKeyStorage) Autorelease() MLPersistentKeyStorage {
	rv := objc.SendIfResponds[MLPersistentKeyStorage](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLPersistentKeyStorage creates a new MLPersistentKeyStorage instance.
func NewMLPersistentKeyStorage() MLPersistentKeyStorage {
	class := getMLPersistentKeyStorageClass()
	rv := objc.SendIfResponds[MLPersistentKeyStorage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPersistentKeyStorageClass MLPersistentKeyStorageClass) PersistentKeyStorageURL() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPersistentKeyStorageClass.class), objc.Sel("persistentKeyStorageURL"))
	return foundation.NSURLFromID(rv)
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPersistentKeyStorageClass MLPersistentKeyStorageClass) RetrieveKeyBlobForKeyIdentifier(identifier objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPersistentKeyStorageClass.class), objc.Sel("retrieveKeyBlobForKeyIdentifier:"), identifier)
	return objectivec.Object{ID: rv}
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPersistentKeyStorageClass MLPersistentKeyStorageClass) StoreKeyBlobForKeyIdentifierError(blob objectivec.IObject, identifier objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](objc.ID(_MLPersistentKeyStorageClass.class), objc.Sel("storeKeyBlob:forKeyIdentifier:error:"), blob, identifier, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("storeKeyBlob:forKeyIdentifier:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLPersistentKeyStorageClass MLPersistentKeyStorageClass) SyncQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLPersistentKeyStorageClass.class), objc.Sel("syncQueue"))
	return objectivec.Object{ID: rv}
}
