// Code generated from Apple documentation for diskimages2. DO NOT EDIT.

package diskimages2

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DIBaseXPCHandler] class.
var (
	_DIBaseXPCHandlerClass     DIBaseXPCHandlerClass
	_DIBaseXPCHandlerClassOnce sync.Once
)

func getDIBaseXPCHandlerClass() DIBaseXPCHandlerClass {
	_DIBaseXPCHandlerClassOnce.Do(func() {
		_DIBaseXPCHandlerClass = DIBaseXPCHandlerClass{class: objc.GetClass("DIBaseXPCHandler")}
	})
	return _DIBaseXPCHandlerClass
}

// GetDIBaseXPCHandlerClass returns the class object for DIBaseXPCHandler.
func GetDIBaseXPCHandlerClass() DIBaseXPCHandlerClass {
	return getDIBaseXPCHandlerClass()
}

type DIBaseXPCHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DIBaseXPCHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DIBaseXPCHandlerClass) Alloc() DIBaseXPCHandler {
	rv := objc.SendIfResponds[DIBaseXPCHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DIBaseXPCHandler.ClearConnectionLostHandlers]
//   - [DIBaseXPCHandler.CloseConnection]
//   - [DIBaseXPCHandler.CompleteCommandWithError]
//   - [DIBaseXPCHandler.ConnectWithError]
//   - [DIBaseXPCHandler.Connection]
//   - [DIBaseXPCHandler.SetConnection]
//   - [DIBaseXPCHandler.CreateConnection]
//   - [DIBaseXPCHandler.DupStderrWithError]
//   - [DIBaseXPCHandler.InstallConnectionLostHandlers]
//   - [DIBaseXPCHandler.IsPrivileged]
//   - [DIBaseXPCHandler.SetIsPrivileged]
//   - [DIBaseXPCHandler.RemoteObjectInterface]
//   - [DIBaseXPCHandler.RemoteProxy]
//   - [DIBaseXPCHandler.SetRemoteProxy]
//   - [DIBaseXPCHandler.Semaphore]
//   - [DIBaseXPCHandler.SetSemaphore]
//   - [DIBaseXPCHandler.ServiceName]
//   - [DIBaseXPCHandler.SignalCommandCompletedWithXpcError]
//   - [DIBaseXPCHandler.XpcError]
//   - [DIBaseXPCHandler.SetXpcError]
type DIBaseXPCHandler struct {
	objectivec.Object
}

// DIBaseXPCHandlerFromID constructs a [DIBaseXPCHandler] from an objc.ID.
func DIBaseXPCHandlerFromID(id objc.ID) DIBaseXPCHandler {
	return DIBaseXPCHandler{objectivec.Object{ID: id}}
}

// Ensure DIBaseXPCHandler implements IDIBaseXPCHandler.
var _ IDIBaseXPCHandler = DIBaseXPCHandler{}

// An interface definition for the [DIBaseXPCHandler] class.
//
// # Methods
//
//   - [IDIBaseXPCHandler.ClearConnectionLostHandlers]
//   - [IDIBaseXPCHandler.CloseConnection]
//   - [IDIBaseXPCHandler.CompleteCommandWithError]
//   - [IDIBaseXPCHandler.ConnectWithError]
//   - [IDIBaseXPCHandler.Connection]
//   - [IDIBaseXPCHandler.SetConnection]
//   - [IDIBaseXPCHandler.CreateConnection]
//   - [IDIBaseXPCHandler.DupStderrWithError]
//   - [IDIBaseXPCHandler.InstallConnectionLostHandlers]
//   - [IDIBaseXPCHandler.IsPrivileged]
//   - [IDIBaseXPCHandler.SetIsPrivileged]
//   - [IDIBaseXPCHandler.RemoteObjectInterface]
//   - [IDIBaseXPCHandler.RemoteProxy]
//   - [IDIBaseXPCHandler.SetRemoteProxy]
//   - [IDIBaseXPCHandler.Semaphore]
//   - [IDIBaseXPCHandler.SetSemaphore]
//   - [IDIBaseXPCHandler.ServiceName]
//   - [IDIBaseXPCHandler.SignalCommandCompletedWithXpcError]
//   - [IDIBaseXPCHandler.XpcError]
//   - [IDIBaseXPCHandler.SetXpcError]
type IDIBaseXPCHandler interface {
	objectivec.IObject

	// Topic: Methods

	ClearConnectionLostHandlers()
	CloseConnection()
	CompleteCommandWithError() (bool, error)
	ConnectWithError() (bool, error)
	Connection() foundation.NSXPCConnection
	SetConnection(value foundation.NSXPCConnection)
	CreateConnection()
	DupStderrWithError() (bool, error)
	InstallConnectionLostHandlers()
	IsPrivileged() bool
	SetIsPrivileged(value bool)
	RemoteObjectInterface() objectivec.IObject
	RemoteProxy() objectivec.IObject
	SetRemoteProxy(value objectivec.IObject)
	Semaphore() objectivec.Object
	SetSemaphore(value objectivec.Object)
	ServiceName() objectivec.IObject
	SignalCommandCompletedWithXpcError(error_ objectivec.IObject)
	XpcError() foundation.NSError
	SetXpcError(value foundation.NSError)
}

// Init initializes the instance.
func (d DIBaseXPCHandler) Init() DIBaseXPCHandler {
	rv := objc.SendIfResponds[DIBaseXPCHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DIBaseXPCHandler) Autorelease() DIBaseXPCHandler {
	rv := objc.SendIfResponds[DIBaseXPCHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDIBaseXPCHandler creates a new DIBaseXPCHandler instance.
func NewDIBaseXPCHandler() DIBaseXPCHandler {
	class := getDIBaseXPCHandlerClass()
	rv := objc.SendIfResponds[DIBaseXPCHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DIBaseXPCHandler) ClearConnectionLostHandlers() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("clearConnectionLostHandlers"))
}
func (d DIBaseXPCHandler) CloseConnection() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("closeConnection"))
}
func (d DIBaseXPCHandler) CompleteCommandWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("completeCommandWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("completeCommandWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIBaseXPCHandler) ConnectWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("connectWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("connectWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIBaseXPCHandler) CreateConnection() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("createConnection"))
}
func (d DIBaseXPCHandler) DupStderrWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("dupStderrWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("dupStderrWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DIBaseXPCHandler) InstallConnectionLostHandlers() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("installConnectionLostHandlers"))
}
func (d DIBaseXPCHandler) RemoteObjectInterface() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("remoteObjectInterface"))
	return objectivec.Object{ID: rv}
}
func (d DIBaseXPCHandler) ServiceName() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("serviceName"))
	return objectivec.Object{ID: rv}
}
func (d DIBaseXPCHandler) SignalCommandCompletedWithXpcError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("signalCommandCompletedWithXpcError:"), error_)
}

func (d DIBaseXPCHandler) Connection() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("connection"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (d DIBaseXPCHandler) SetConnection(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setConnection:"), value)
}
func (d DIBaseXPCHandler) IsPrivileged() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("isPrivileged"))
	return rv
}
func (d DIBaseXPCHandler) SetIsPrivileged(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIsPrivileged:"), value)
}
func (d DIBaseXPCHandler) RemoteProxy() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("remoteProxy"))
	return objectivec.Object{ID: rv}
}
func (d DIBaseXPCHandler) SetRemoteProxy(value objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setRemoteProxy:"), value)
}
func (d DIBaseXPCHandler) Semaphore() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("semaphore"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DIBaseXPCHandler) SetSemaphore(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSemaphore:"), value)
}
func (d DIBaseXPCHandler) XpcError() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("xpcError"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (d DIBaseXPCHandler) SetXpcError(value foundation.NSError) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setXpcError:"), value)
}
