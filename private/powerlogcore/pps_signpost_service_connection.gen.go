// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PPSSignpostServiceConnection] class.
var (
	_PPSSignpostServiceConnectionClass     PPSSignpostServiceConnectionClass
	_PPSSignpostServiceConnectionClassOnce sync.Once
)

func getPPSSignpostServiceConnectionClass() PPSSignpostServiceConnectionClass {
	_PPSSignpostServiceConnectionClassOnce.Do(func() {
		_PPSSignpostServiceConnectionClass = PPSSignpostServiceConnectionClass{class: objc.GetClass("PPSSignpostServiceConnection")}
	})
	return _PPSSignpostServiceConnectionClass
}

// GetPPSSignpostServiceConnectionClass returns the class object for PPSSignpostServiceConnection.
func GetPPSSignpostServiceConnectionClass() PPSSignpostServiceConnectionClass {
	return getPPSSignpostServiceConnectionClass()
}

type PPSSignpostServiceConnectionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PPSSignpostServiceConnectionClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PPSSignpostServiceConnectionClass) Alloc() PPSSignpostServiceConnection {
	rv := objc.SendIfResponds[PPSSignpostServiceConnection](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PPSSignpostServiceConnection.ConnectionToServer]
//   - [PPSSignpostServiceConnection.SetConnectionToServer]
//   - [PPSSignpostServiceConnection.Invalidate]
//   - [PPSSignpostServiceConnection.Service]
type PPSSignpostServiceConnection struct {
	objectivec.Object
}

// PPSSignpostServiceConnectionFromID constructs a [PPSSignpostServiceConnection] from an objc.ID.
func PPSSignpostServiceConnectionFromID(id objc.ID) PPSSignpostServiceConnection {
	return PPSSignpostServiceConnection{objectivec.Object{ID: id}}
}

// Ensure PPSSignpostServiceConnection implements IPPSSignpostServiceConnection.
var _ IPPSSignpostServiceConnection = PPSSignpostServiceConnection{}

// An interface definition for the [PPSSignpostServiceConnection] class.
//
// # Methods
//
//   - [IPPSSignpostServiceConnection.ConnectionToServer]
//   - [IPPSSignpostServiceConnection.SetConnectionToServer]
//   - [IPPSSignpostServiceConnection.Invalidate]
//   - [IPPSSignpostServiceConnection.Service]
type IPPSSignpostServiceConnection interface {
	objectivec.IObject

	// Topic: Methods

	ConnectionToServer() foundation.NSXPCConnection
	SetConnectionToServer(value foundation.NSXPCConnection)
	Invalidate()
	Service() unsafe.Pointer
}

// Init initializes the instance.
func (p PPSSignpostServiceConnection) Init() PPSSignpostServiceConnection {
	rv := objc.SendIfResponds[PPSSignpostServiceConnection](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PPSSignpostServiceConnection) Autorelease() PPSSignpostServiceConnection {
	rv := objc.SendIfResponds[PPSSignpostServiceConnection](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPPSSignpostServiceConnection creates a new PPSSignpostServiceConnection instance.
func NewPPSSignpostServiceConnection() PPSSignpostServiceConnection {
	class := getPPSSignpostServiceConnectionClass()
	rv := objc.SendIfResponds[PPSSignpostServiceConnection](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PPSSignpostServiceConnection) Invalidate() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("invalidate"))
}

func (p PPSSignpostServiceConnection) ConnectionToServer() foundation.NSXPCConnection {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("connectionToServer"))
	return foundation.NSXPCConnectionFromID(objc.ID(rv))
}
func (p PPSSignpostServiceConnection) SetConnectionToServer(value foundation.NSXPCConnection) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setConnectionToServer:"), value)
}
func (p PPSSignpostServiceConnection) Service() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](p.ID, objc.Sel("service"))
	return rv
}
