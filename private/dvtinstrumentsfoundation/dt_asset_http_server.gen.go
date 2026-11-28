// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetHTTPServer] class.
var (
	_DTAssetHTTPServerClass     DTAssetHTTPServerClass
	_DTAssetHTTPServerClassOnce sync.Once
)

func getDTAssetHTTPServerClass() DTAssetHTTPServerClass {
	_DTAssetHTTPServerClassOnce.Do(func() {
		_DTAssetHTTPServerClass = DTAssetHTTPServerClass{class: objc.GetClass("DTAssetHTTPServer")}
	})
	return _DTAssetHTTPServerClass
}

// GetDTAssetHTTPServerClass returns the class object for DTAssetHTTPServer.
func GetDTAssetHTTPServerClass() DTAssetHTTPServerClass {
	return getDTAssetHTTPServerClass()
}

type DTAssetHTTPServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetHTTPServerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetHTTPServerClass) Alloc() DTAssetHTTPServer {
	rv := objc.SendIfResponds[DTAssetHTTPServer](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetHTTPServer.AllowedResources]
//   - [DTAssetHTTPServer.SetAllowedResources]
//   - [DTAssetHTTPServer.Channel]
//   - [DTAssetHTTPServer.SetChannel]
//   - [DTAssetHTTPServer.Port]
//   - [DTAssetHTTPServer.Socket]
//   - [DTAssetHTTPServer.SetSocket]
//   - [DTAssetHTTPServer.SocketDidAcceptNewSocket]
//   - [DTAssetHTTPServer.SocketDelegateQueue]
//   - [DTAssetHTTPServer.SetSocketDelegateQueue]
//   - [DTAssetHTTPServer.StartListeningWithError]
//   - [DTAssetHTTPServer.StopListening]
type DTAssetHTTPServer struct {
	objectivec.Object
}

// DTAssetHTTPServerFromID constructs a [DTAssetHTTPServer] from an objc.ID.
func DTAssetHTTPServerFromID(id objc.ID) DTAssetHTTPServer {
	return DTAssetHTTPServer{objectivec.Object{ID: id}}
}

// Ensure DTAssetHTTPServer implements IDTAssetHTTPServer.
var _ IDTAssetHTTPServer = DTAssetHTTPServer{}

// An interface definition for the [DTAssetHTTPServer] class.
//
// # Methods
//
//   - [IDTAssetHTTPServer.AllowedResources]
//   - [IDTAssetHTTPServer.SetAllowedResources]
//   - [IDTAssetHTTPServer.Channel]
//   - [IDTAssetHTTPServer.SetChannel]
//   - [IDTAssetHTTPServer.Port]
//   - [IDTAssetHTTPServer.Socket]
//   - [IDTAssetHTTPServer.SetSocket]
//   - [IDTAssetHTTPServer.SocketDidAcceptNewSocket]
//   - [IDTAssetHTTPServer.SocketDelegateQueue]
//   - [IDTAssetHTTPServer.SetSocketDelegateQueue]
//   - [IDTAssetHTTPServer.StartListeningWithError]
//   - [IDTAssetHTTPServer.StopListening]
type IDTAssetHTTPServer interface {
	objectivec.IObject

	// Topic: Methods

	AllowedResources() foundation.INSSet
	SetAllowedResources(value foundation.INSSet)
	Channel() unsafe.Pointer
	SetChannel(value unsafe.Pointer)
	Port() uint64
	Socket() IDtGCDAsyncSocket
	SetSocket(value IDtGCDAsyncSocket)
	SocketDidAcceptNewSocket(socket objectivec.IObject, socket2 objectivec.IObject)
	SocketDelegateQueue() objectivec.Object
	SetSocketDelegateQueue(value objectivec.Object)
	StartListeningWithError() (bool, error)
	StopListening()
}

// Init initializes the instance.
func (d DTAssetHTTPServer) Init() DTAssetHTTPServer {
	rv := objc.SendIfResponds[DTAssetHTTPServer](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetHTTPServer) Autorelease() DTAssetHTTPServer {
	rv := objc.SendIfResponds[DTAssetHTTPServer](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetHTTPServer creates a new DTAssetHTTPServer instance.
func NewDTAssetHTTPServer() DTAssetHTTPServer {
	class := getDTAssetHTTPServerClass()
	rv := objc.SendIfResponds[DTAssetHTTPServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DTAssetHTTPServer) SocketDidAcceptNewSocket(socket objectivec.IObject, socket2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("socket:didAcceptNewSocket:"), socket, socket2)
}
func (d DTAssetHTTPServer) StartListeningWithError() (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("startListeningWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("startListeningWithError: returned NO with nil NSError")
	}
	return rv, nil

}
func (d DTAssetHTTPServer) StopListening() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("stopListening"))
}

func (d DTAssetHTTPServer) AllowedResources() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allowedResources"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DTAssetHTTPServer) SetAllowedResources(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAllowedResources:"), value)
}
func (d DTAssetHTTPServer) Channel() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("channel"))
	return rv
}
func (d DTAssetHTTPServer) SetChannel(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setChannel:"), value)
}
func (d DTAssetHTTPServer) Port() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("port"))
	return rv
}
func (d DTAssetHTTPServer) Socket() IDtGCDAsyncSocket {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("socket"))
	return DtGCDAsyncSocketFromID(objc.ID(rv))
}
func (d DTAssetHTTPServer) SetSocket(value IDtGCDAsyncSocket) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSocket:"), value)
}
func (d DTAssetHTTPServer) SocketDelegateQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("socketDelegateQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DTAssetHTTPServer) SetSocketDelegateQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSocketDelegateQueue:"), value)
}
