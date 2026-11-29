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

// The class instance for the [MLFairPlayDecryptSessionManager] class.
var (
	_MLFairPlayDecryptSessionManagerClass     MLFairPlayDecryptSessionManagerClass
	_MLFairPlayDecryptSessionManagerClassOnce sync.Once
)

func getMLFairPlayDecryptSessionManagerClass() MLFairPlayDecryptSessionManagerClass {
	_MLFairPlayDecryptSessionManagerClassOnce.Do(func() {
		_MLFairPlayDecryptSessionManagerClass = MLFairPlayDecryptSessionManagerClass{class: objc.GetClass("MLFairPlayDecryptSessionManager")}
	})
	return _MLFairPlayDecryptSessionManagerClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFairPlayDecryptSessionManagerClass returns the class object for MLFairPlayDecryptSessionManager.
func GetMLFairPlayDecryptSessionManagerClass() MLFairPlayDecryptSessionManagerClass {
	return getMLFairPlayDecryptSessionManagerClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFairPlayDecryptSessionManagerClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFairPlayDecryptSessionManagerClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFairPlayDecryptSessionManagerClass) Alloc() MLFairPlayDecryptSessionManager {
	rv := objc.SendIfResponds[MLFairPlayDecryptSessionManager](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLFairPlayDecryptSessionManager.ModelPathToSessionID]
//   - [MLFairPlayDecryptSessionManager.SessionContext]
//   - [MLFairPlayDecryptSessionManager.StartDecryptionOfModelAtPathUsingKeyBlobTeamIdentifierError]
//   - [MLFairPlayDecryptSessionManager.StopDecryptionOfModelAtPath]
//   - [MLFairPlayDecryptSessionManager.StopDecryptionOfModelAtPathError]
//   - [MLFairPlayDecryptSessionManager.SyncQueue]
type MLFairPlayDecryptSessionManager struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFairPlayDecryptSessionManagerFromID constructs a [MLFairPlayDecryptSessionManager] from an objc.ID.
func MLFairPlayDecryptSessionManagerFromID(id objc.ID) MLFairPlayDecryptSessionManager {
	return MLFairPlayDecryptSessionManager{objectivec.Object{ID: id}}
}

// Ensure MLFairPlayDecryptSessionManager implements IMLFairPlayDecryptSessionManager.
var _ IMLFairPlayDecryptSessionManager = MLFairPlayDecryptSessionManager{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFairPlayDecryptSessionManager] class.
//
// # Methods
//
//   - [IMLFairPlayDecryptSessionManager.ModelPathToSessionID]
//   - [IMLFairPlayDecryptSessionManager.SessionContext]
//   - [IMLFairPlayDecryptSessionManager.StartDecryptionOfModelAtPathUsingKeyBlobTeamIdentifierError]
//   - [IMLFairPlayDecryptSessionManager.StopDecryptionOfModelAtPath]
//   - [IMLFairPlayDecryptSessionManager.StopDecryptionOfModelAtPathError]
//   - [IMLFairPlayDecryptSessionManager.SyncQueue]
type IMLFairPlayDecryptSessionManager interface {
	objectivec.IObject

	// Topic: Methods

	ModelPathToSessionID() foundation.INSDictionary
	SessionContext() unsafe.Pointer
	StartDecryptionOfModelAtPathUsingKeyBlobTeamIdentifierError(path objectivec.IObject, blob objectivec.IObject, identifier objectivec.IObject) (bool, error)
	StopDecryptionOfModelAtPath(path objectivec.IObject) int32
	StopDecryptionOfModelAtPathError(path objectivec.IObject) (bool, error)
	SyncQueue() objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFairPlayDecryptSessionManager) Init() MLFairPlayDecryptSessionManager {
	rv := objc.SendIfResponds[MLFairPlayDecryptSessionManager](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFairPlayDecryptSessionManager) Autorelease() MLFairPlayDecryptSessionManager {
	rv := objc.SendIfResponds[MLFairPlayDecryptSessionManager](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFairPlayDecryptSessionManager creates a new MLFairPlayDecryptSessionManager instance.
func NewMLFairPlayDecryptSessionManager() MLFairPlayDecryptSessionManager {
	class := getMLFairPlayDecryptSessionManagerClass()
	rv := objc.SendIfResponds[MLFairPlayDecryptSessionManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSessionManager) StartDecryptionOfModelAtPathUsingKeyBlobTeamIdentifierError(path objectivec.IObject, blob objectivec.IObject, identifier objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("startDecryptionOfModelAtPath:usingKeyBlob:teamIdentifier:error:"), path, blob, identifier, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startDecryptionOfModelAtPath:usingKeyBlob:teamIdentifier:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSessionManager) StopDecryptionOfModelAtPath(path objectivec.IObject) int32 {
	rv := objc.SendIfResponds[int32](m.ID, objc.Sel("stopDecryptionOfModelAtPath:"), path)
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSessionManager) StopDecryptionOfModelAtPathError(path objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](m.ID, objc.Sel("stopDecryptionOfModelAtPath:error:"), path, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopDecryptionOfModelAtPath:error: returned NO with nil NSError")
	}
	return rv, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSessionManager) ModelPathToSessionID() foundation.INSDictionary {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelPathToSessionID"))
	return foundation.NSDictionaryFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSessionManager) SessionContext() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("sessionContext"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSessionManager) SyncQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("syncQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
