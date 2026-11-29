// Code generated from Apple documentation for CoreML. DO NOT EDIT.

package coreml

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLFairPlayDecryptSession] class.
var (
	_MLFairPlayDecryptSessionClass     MLFairPlayDecryptSessionClass
	_MLFairPlayDecryptSessionClassOnce sync.Once
)

func getMLFairPlayDecryptSessionClass() MLFairPlayDecryptSessionClass {
	_MLFairPlayDecryptSessionClassOnce.Do(func() {
		_MLFairPlayDecryptSessionClass = MLFairPlayDecryptSessionClass{class: objc.GetClass("MLFairPlayDecryptSession")}
	})
	return _MLFairPlayDecryptSessionClass
}

// SPI: undocumented; may change or disappear between OS releases.
//
// GetMLFairPlayDecryptSessionClass returns the class object for MLFairPlayDecryptSession.
func GetMLFairPlayDecryptSessionClass() MLFairPlayDecryptSessionClass {
	return getMLFairPlayDecryptSessionClass()
}

// SPI: undocumented; may change or disappear between OS releases.
type MLFairPlayDecryptSessionClass struct {
	class objc.Class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Class returns the underlying Objective-C class pointer.
func (mc MLFairPlayDecryptSessionClass) Class() objc.Class {
	return mc.class
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Alloc allocates memory for a new instance of the class.
func (mc MLFairPlayDecryptSessionClass) Alloc() MLFairPlayDecryptSession {
	rv := objc.SendIfResponds[MLFairPlayDecryptSession](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// # Methods
//
//   - [MLFairPlayDecryptSession.ModelPath]
//   - [MLFairPlayDecryptSession.SetModelPath]
//   - [MLFairPlayDecryptSession.XpcConnection]
//   - [MLFairPlayDecryptSession.SetXpcConnection]
//   - [MLFairPlayDecryptSession.XpcProxy]
//   - [MLFairPlayDecryptSession.SetXpcProxy]
type MLFairPlayDecryptSession struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// MLFairPlayDecryptSessionFromID constructs a [MLFairPlayDecryptSession] from an objc.ID.
func MLFairPlayDecryptSessionFromID(id objc.ID) MLFairPlayDecryptSession {
	return MLFairPlayDecryptSession{objectivec.Object{ID: id}}
}

// Ensure MLFairPlayDecryptSession implements IMLFairPlayDecryptSession.
var _ IMLFairPlayDecryptSession = MLFairPlayDecryptSession{}

// SPI: undocumented; may change or disappear between OS releases.
//
// An interface definition for the [MLFairPlayDecryptSession] class.
//
// # Methods
//
//   - [IMLFairPlayDecryptSession.ModelPath]
//   - [IMLFairPlayDecryptSession.SetModelPath]
//   - [IMLFairPlayDecryptSession.XpcConnection]
//   - [IMLFairPlayDecryptSession.SetXpcConnection]
//   - [IMLFairPlayDecryptSession.XpcProxy]
//   - [IMLFairPlayDecryptSession.SetXpcProxy]
type IMLFairPlayDecryptSession interface {
	objectivec.IObject

	// Topic: Methods

	ModelPath() string
	SetModelPath(value string)
	XpcConnection() foundation.NSXPCConnection
	SetXpcConnection(value foundation.NSXPCConnection)
	XpcProxy() objectivec.Object
	SetXpcProxy(value objectivec.Object)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Init initializes the instance.
func (m MLFairPlayDecryptSession) Init() MLFairPlayDecryptSession {
	rv := objc.SendIfResponds[MLFairPlayDecryptSession](m.ID, objc.Sel("init"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// Autorelease adds the receiver to the current autorelease pool.
func (m MLFairPlayDecryptSession) Autorelease() MLFairPlayDecryptSession {
	rv := objc.SendIfResponds[MLFairPlayDecryptSession](m.ID, objc.Sel("autorelease"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NewMLFairPlayDecryptSession creates a new MLFairPlayDecryptSession instance.
func NewMLFairPlayDecryptSession() MLFairPlayDecryptSession {
	class := getMLFairPlayDecryptSessionClass()
	rv := objc.SendIfResponds[MLFairPlayDecryptSession](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// SPI: undocumented; may change or disappear between OS releases.
func (_MLFairPlayDecryptSessionClass MLFairPlayDecryptSessionClass) DecryptSessionForModelAtPathUsesCodeSigningIdentityForEncryptionKeyBlobError(path objectivec.IObject, encryption bool, blob objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](objc.ID(_MLFairPlayDecryptSessionClass.class), objc.Sel("decryptSessionForModelAtPath:usesCodeSigningIdentityForEncryption:keyBlob:error:"), path, encryption, blob, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSession) ModelPath() string {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("modelPath"))
	return foundation.NSStringFromID(rv).String()
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSession) SetModelPath(value string) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setModelPath:"), objc.String(value))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSession) XpcConnection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("xpcConnection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSession) SetXpcConnection(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setXpcConnection:"), value)
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSession) XpcProxy() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("xpcProxy"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SPI: undocumented; may change or disappear between OS releases.
func (m MLFairPlayDecryptSession) SetXpcProxy(value objectivec.Object) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setXpcProxy:"), value)
}
