// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PLXPCRelay] class.
var (
	_PLXPCRelayClass     PLXPCRelayClass
	_PLXPCRelayClassOnce sync.Once
)

func getPLXPCRelayClass() PLXPCRelayClass {
	_PLXPCRelayClassOnce.Do(func() {
		_PLXPCRelayClass = PLXPCRelayClass{class: objc.GetClass("PLXPCRelay")}
	})
	return _PLXPCRelayClass
}

// GetPLXPCRelayClass returns the class object for PLXPCRelay.
func GetPLXPCRelayClass() PLXPCRelayClass {
	return getPLXPCRelayClass()
}

type PLXPCRelayClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PLXPCRelayClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PLXPCRelayClass) Alloc() PLXPCRelay {
	rv := objc.SendIfResponds[PLXPCRelay](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [PLXPCRelay.CrashMoverQueue]
//   - [PLXPCRelay.SetCrashMoverQueue]
//   - [PLXPCRelay.HandleCrashMoverConnection]
//   - [PLXPCRelay.HandlePeerForEvent]
//   - [PLXPCRelay.IsDebugEnabled]
//   - [PLXPCRelay.MovePowerlogs]
//   - [PLXPCRelay.RelayActive]
//   - [PLXPCRelay.SetRelayActive]
//   - [PLXPCRelay.RelayConnection]
//   - [PLXPCRelay.SetRelayConnection]
//   - [PLXPCRelay.ResetRelayConnection]
//   - [PLXPCRelay.StartRelay]
//   - [PLXPCRelay.StopRelay]
//   - [PLXPCRelay.XpcConnection]
//   - [PLXPCRelay.SetXpcConnection]
//   - [PLXPCRelay.XpcCrashMoverConn]
//   - [PLXPCRelay.SetXpcCrashMoverConn]
type PLXPCRelay struct {
	objectivec.Object
}

// PLXPCRelayFromID constructs a [PLXPCRelay] from an objc.ID.
func PLXPCRelayFromID(id objc.ID) PLXPCRelay {
	return PLXPCRelay{objectivec.Object{ID: id}}
}

// Ensure PLXPCRelay implements IPLXPCRelay.
var _ IPLXPCRelay = PLXPCRelay{}

// An interface definition for the [PLXPCRelay] class.
//
// # Methods
//
//   - [IPLXPCRelay.CrashMoverQueue]
//   - [IPLXPCRelay.SetCrashMoverQueue]
//   - [IPLXPCRelay.HandleCrashMoverConnection]
//   - [IPLXPCRelay.HandlePeerForEvent]
//   - [IPLXPCRelay.IsDebugEnabled]
//   - [IPLXPCRelay.MovePowerlogs]
//   - [IPLXPCRelay.RelayActive]
//   - [IPLXPCRelay.SetRelayActive]
//   - [IPLXPCRelay.RelayConnection]
//   - [IPLXPCRelay.SetRelayConnection]
//   - [IPLXPCRelay.ResetRelayConnection]
//   - [IPLXPCRelay.StartRelay]
//   - [IPLXPCRelay.StopRelay]
//   - [IPLXPCRelay.XpcConnection]
//   - [IPLXPCRelay.SetXpcConnection]
//   - [IPLXPCRelay.XpcCrashMoverConn]
//   - [IPLXPCRelay.SetXpcCrashMoverConn]
type IPLXPCRelay interface {
	objectivec.IObject

	// Topic: Methods

	CrashMoverQueue() objectivec.Object
	SetCrashMoverQueue(value objectivec.Object)
	HandleCrashMoverConnection(connection objectivec.IObject)
	HandlePeerForEvent(peer objectivec.IObject, event objectivec.IObject)
	IsDebugEnabled() bool
	MovePowerlogs()
	RelayActive() bool
	SetRelayActive(value bool)
	RelayConnection() objectivec.Object
	SetRelayConnection(value objectivec.Object)
	ResetRelayConnection()
	StartRelay()
	StopRelay()
	XpcConnection() objectivec.Object
	SetXpcConnection(value objectivec.Object)
	XpcCrashMoverConn() objectivec.Object
	SetXpcCrashMoverConn(value objectivec.Object)
}

// Init initializes the instance.
func (p PLXPCRelay) Init() PLXPCRelay {
	rv := objc.SendIfResponds[PLXPCRelay](p.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PLXPCRelay) Autorelease() PLXPCRelay {
	rv := objc.SendIfResponds[PLXPCRelay](p.ID, objc.Sel("autorelease"))
	return rv
}

// NewPLXPCRelay creates a new PLXPCRelay instance.
func NewPLXPCRelay() PLXPCRelay {
	class := getPLXPCRelayClass()
	rv := objc.SendIfResponds[PLXPCRelay](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (p PLXPCRelay) HandleCrashMoverConnection(connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handleCrashMoverConnection:"), connection)
}
func (p PLXPCRelay) HandlePeerForEvent(peer objectivec.IObject, event objectivec.IObject) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("handlePeer:forEvent:"), peer, event)
}
func (p PLXPCRelay) IsDebugEnabled() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("isDebugEnabled"))
	return rv
}
func (p PLXPCRelay) MovePowerlogs() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("movePowerlogs"))
}
func (p PLXPCRelay) ResetRelayConnection() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("resetRelayConnection"))
}
func (p PLXPCRelay) StartRelay() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("startRelay"))
}
func (p PLXPCRelay) StopRelay() {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("stopRelay"))
}

func (_PLXPCRelayClass PLXPCRelayClass) SharedInstance() PLXPCRelay {
	rv := objc.SendIfResponds[objc.ID](objc.ID(_PLXPCRelayClass.class), objc.Sel("sharedInstance"))
	return PLXPCRelayFromID(rv)
}

func (p PLXPCRelay) CrashMoverQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("crashMoverQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLXPCRelay) SetCrashMoverQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setCrashMoverQueue:"), value)
}
func (p PLXPCRelay) RelayActive() bool {
	rv := objc.SendIfResponds[bool](p.ID, objc.Sel("relayActive"))
	return rv
}
func (p PLXPCRelay) SetRelayActive(value bool) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRelayActive:"), value)
}
func (p PLXPCRelay) RelayConnection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("relayConnection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLXPCRelay) SetRelayConnection(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setRelayConnection:"), value)
}
func (p PLXPCRelay) XpcConnection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("xpcConnection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLXPCRelay) SetXpcConnection(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXpcConnection:"), value)
}
func (p PLXPCRelay) XpcCrashMoverConn() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](p.ID, objc.Sel("xpcCrashMoverConn"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (p PLXPCRelay) SetXpcCrashMoverConn(value objectivec.Object) {
	objc.SendIfResponds[struct{}](p.ID, objc.Sel("setXpcCrashMoverConn:"), value)
}
