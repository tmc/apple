// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLKeyManager] class.
var (
	_MLKeyManagerClass     MLKeyManagerClass
	_MLKeyManagerClassOnce sync.Once
)

func getMLKeyManagerClass() MLKeyManagerClass {
	_MLKeyManagerClassOnce.Do(func() {
		_MLKeyManagerClass = MLKeyManagerClass{class: objc.GetClass("MLKeyManager")}
	})
	return _MLKeyManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLKeyManagerClass returns the class object for MLKeyManager.
func GetMLKeyManagerClass() MLKeyManagerClass {
	return getMLKeyManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLKeyManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLKeyManagerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLKeyManagerClass) Alloc() MLKeyManager {
	rv := objc.SendIfResponds[MLKeyManager](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
type MLKeyManager struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLKeyManagerFromID constructs a [MLKeyManager] from an objc.ID.
func MLKeyManagerFromID(id objc.ID) MLKeyManager {
	return MLKeyManager{objectivec.Object{ID: id}}
}

// Ensure MLKeyManager implements IMLKeyManager.
var _ IMLKeyManager = MLKeyManager{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLKeyManager] class.
type IMLKeyManager interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLKeyManager) Init() MLKeyManager {
	rv := objc.SendIfResponds[MLKeyManager](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLKeyManager) Autorelease() MLKeyManager {
	rv := objc.SendIfResponds[MLKeyManager](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLKeyManager creates a new MLKeyManager instance.
func NewMLKeyManager() MLKeyManager {
	class := getMLKeyManagerClass()
	rv := objc.SendIfResponds[MLKeyManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyManagerClass MLKeyManagerClass) CreatePersistentKeyBlobForKeyIDUsesCodeSigningIdentityForEncryptionError(id objectivec.IObject, encryption bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLKeyManagerClass.class), objc.Sel("createPersistentKeyBlobForKeyID:usesCodeSigningIdentityForEncryption:error:"), id, encryption, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyManagerClass MLKeyManagerClass) DecryptSessionForModelAtURLError(url foundation.NSURL) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLKeyManagerClass.class), objc.Sel("decryptSessionForModelAtURL:error:"), url, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyManagerClass MLKeyManagerClass) ExtractKeyIdentifierFromModelAtURLUsesCodeSigningIdentityForEncryptionError(url foundation.NSURL, encryption *bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLKeyManagerClass.class), objc.Sel("extractKeyIdentifierFromModelAtURL:usesCodeSigningIdentityForEncryption:error:"), url, encryption, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyManagerClass MLKeyManagerClass) IsModelEncrypted(encrypted objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](objc.ID(_MLKeyManagerClass.class), objc.Sel("isModelEncrypted:"), encrypted)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyManagerClass MLKeyManagerClass) LoadDecryptionKeyForModelAtURLRetUsesCodeSigningIdentityForEncryptionError(url foundation.NSURL, encryption *bool) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLKeyManagerClass.class), objc.Sel("loadDecryptionKeyForModelAtURL:retUsesCodeSigningIdentityForEncryption:error:"), url, encryption, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLKeyManagerClass MLKeyManagerClass) SyncQueue() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLKeyManagerClass.class), objc.Sel("syncQueue"))
	return objectivec.Object{ID: rv}
}
