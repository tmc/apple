// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFairPlayKeyLoadingSession] class.
var (
	_MLFairPlayKeyLoadingSessionClass     MLFairPlayKeyLoadingSessionClass
	_MLFairPlayKeyLoadingSessionClassOnce sync.Once
)

func getMLFairPlayKeyLoadingSessionClass() MLFairPlayKeyLoadingSessionClass {
	_MLFairPlayKeyLoadingSessionClassOnce.Do(func() {
		_MLFairPlayKeyLoadingSessionClass = MLFairPlayKeyLoadingSessionClass{class: objc.GetClass("MLFairPlayKeyLoadingSession")}
	})
	return _MLFairPlayKeyLoadingSessionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFairPlayKeyLoadingSessionClass returns the class object for MLFairPlayKeyLoadingSession.
func GetMLFairPlayKeyLoadingSessionClass() MLFairPlayKeyLoadingSessionClass {
	return getMLFairPlayKeyLoadingSessionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFairPlayKeyLoadingSessionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFairPlayKeyLoadingSessionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFairPlayKeyLoadingSessionClass) Alloc() MLFairPlayKeyLoadingSession {
	rv := objc.SendIfResponds[MLFairPlayKeyLoadingSession](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLFairPlayKeyLoadingSession.GenerateKeyRequestForKeyIdentifierTeamIdentifierError]
//   - [MLFairPlayKeyLoadingSession.GeneratePersistentKeyBlobFromKeyResponseError]
//   - [MLFairPlayKeyLoadingSession.KeyIdentifier]
//   - [MLFairPlayKeyLoadingSession.SetKeyIdentifier]
//   - [MLFairPlayKeyLoadingSession.SessionContext]
//   - [MLFairPlayKeyLoadingSession.SetSessionContext]
//   - [MLFairPlayKeyLoadingSession.SessionID]
//   - [MLFairPlayKeyLoadingSession.SetSessionID]
//   - [MLFairPlayKeyLoadingSession.TransformKeyIdentifierError]
type MLFairPlayKeyLoadingSession struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFairPlayKeyLoadingSessionFromID constructs a [MLFairPlayKeyLoadingSession] from an objc.ID.
func MLFairPlayKeyLoadingSessionFromID(id objc.ID) MLFairPlayKeyLoadingSession {
	return MLFairPlayKeyLoadingSession{objectivec.Object{ID: id}}
}

// Ensure MLFairPlayKeyLoadingSession implements IMLFairPlayKeyLoadingSession.
var _ IMLFairPlayKeyLoadingSession = MLFairPlayKeyLoadingSession{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFairPlayKeyLoadingSession] class.
//
// # Methods
//
//   - [IMLFairPlayKeyLoadingSession.GenerateKeyRequestForKeyIdentifierTeamIdentifierError]
//   - [IMLFairPlayKeyLoadingSession.GeneratePersistentKeyBlobFromKeyResponseError]
//   - [IMLFairPlayKeyLoadingSession.KeyIdentifier]
//   - [IMLFairPlayKeyLoadingSession.SetKeyIdentifier]
//   - [IMLFairPlayKeyLoadingSession.SessionContext]
//   - [IMLFairPlayKeyLoadingSession.SetSessionContext]
//   - [IMLFairPlayKeyLoadingSession.SessionID]
//   - [IMLFairPlayKeyLoadingSession.SetSessionID]
//   - [IMLFairPlayKeyLoadingSession.TransformKeyIdentifierError]
type IMLFairPlayKeyLoadingSession interface {
	objectivec.IObject

	// Topic: Methods

	GenerateKeyRequestForKeyIdentifierTeamIdentifierError(identifier objectivec.IObject, identifier2 objectivec.IObject) (objectivec.IObject, error)
	GeneratePersistentKeyBlobFromKeyResponseError(response objectivec.IObject) (objectivec.IObject, error)
	KeyIdentifier() string
	SetKeyIdentifier(value string)
	SessionContext() unsafe.Pointer
	SetSessionContext(value unsafe.Pointer)
	SessionID() uint32
	SetSessionID(value uint32)
	TransformKeyIdentifierError(identifier objectivec.IObject) (objectivec.IObject, error)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFairPlayKeyLoadingSession) Init() MLFairPlayKeyLoadingSession {
	rv := objc.SendIfResponds[MLFairPlayKeyLoadingSession](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFairPlayKeyLoadingSession) Autorelease() MLFairPlayKeyLoadingSession {
	rv := objc.SendIfResponds[MLFairPlayKeyLoadingSession](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFairPlayKeyLoadingSession creates a new MLFairPlayKeyLoadingSession instance.
func NewMLFairPlayKeyLoadingSession() MLFairPlayKeyLoadingSession {
	class := getMLFairPlayKeyLoadingSessionClass()
	rv := objc.SendIfResponds[MLFairPlayKeyLoadingSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) GenerateKeyRequestForKeyIdentifierTeamIdentifierError(identifier objectivec.IObject, identifier2 objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("generateKeyRequestForKeyIdentifier:teamIdentifier:error:"), identifier, identifier2, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) GeneratePersistentKeyBlobFromKeyResponseError(response objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("generatePersistentKeyBlobFromKeyResponse:error:"), response, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) TransformKeyIdentifierError(identifier objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("transformKeyIdentifier:error:"), identifier, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) KeyIdentifier() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("keyIdentifier"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) SetKeyIdentifier(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setKeyIdentifier:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) SessionContext() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](m.ID, objc.Sel("sessionContext"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) SetSessionContext(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSessionContext:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) SessionID() uint32 {
	rv := objc.SendIfResponds[uint32](m.ID, objc.Sel("sessionID"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayKeyLoadingSession) SetSessionID(value uint32) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setSessionID:"), value)
}
