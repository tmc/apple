// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugServiceXPCObserver] class.
var (
	_GTDebugServiceXPCObserverClass     GTDebugServiceXPCObserverClass
	_GTDebugServiceXPCObserverClassOnce sync.Once
)

func getGTDebugServiceXPCObserverClass() GTDebugServiceXPCObserverClass {
	_GTDebugServiceXPCObserverClassOnce.Do(func() {
		_GTDebugServiceXPCObserverClass = GTDebugServiceXPCObserverClass{class: objc.GetClass("GTDebugServiceXPCObserver")}
	})
	return _GTDebugServiceXPCObserverClass
}

// GetGTDebugServiceXPCObserverClass returns the class object for GTDebugServiceXPCObserver.
func GetGTDebugServiceXPCObserverClass() GTDebugServiceXPCObserverClass {
	return getGTDebugServiceXPCObserverClass()
}

type GTDebugServiceXPCObserverClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugServiceXPCObserverClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugServiceXPCObserverClass) Alloc() GTDebugServiceXPCObserver {
	rv := objc.SendIfResponds[GTDebugServiceXPCObserver](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugServiceXPCObserver.DidEmitWarning]
//   - [GTDebugServiceXPCObserver.OperationDidComplete]
//   - [GTDebugServiceXPCObserver.ProfileStateDidChangeMessage]
//   - [GTDebugServiceXPCObserver.ReplayerStateDidChange]
//   - [GTDebugServiceXPCObserver.SessionWillTerminate]
//   - [GTDebugServiceXPCObserver.DebugDescription]
//   - [GTDebugServiceXPCObserver.Description]
//   - [GTDebugServiceXPCObserver.Hash]
//   - [GTDebugServiceXPCObserver.Superclass]
type GTDebugServiceXPCObserver struct {
	GTServiceObserver
}

// GTDebugServiceXPCObserverFromID constructs a [GTDebugServiceXPCObserver] from an objc.ID.
func GTDebugServiceXPCObserverFromID(id objc.ID) GTDebugServiceXPCObserver {
	return GTDebugServiceXPCObserver{GTServiceObserver: GTServiceObserverFromID(id)}
}

// Ensure GTDebugServiceXPCObserver implements IGTDebugServiceXPCObserver.
var _ IGTDebugServiceXPCObserver = GTDebugServiceXPCObserver{}

// An interface definition for the [GTDebugServiceXPCObserver] class.
//
// # Methods
//
//   - [IGTDebugServiceXPCObserver.DidEmitWarning]
//   - [IGTDebugServiceXPCObserver.OperationDidComplete]
//   - [IGTDebugServiceXPCObserver.ProfileStateDidChangeMessage]
//   - [IGTDebugServiceXPCObserver.ReplayerStateDidChange]
//   - [IGTDebugServiceXPCObserver.SessionWillTerminate]
//   - [IGTDebugServiceXPCObserver.DebugDescription]
//   - [IGTDebugServiceXPCObserver.Description]
//   - [IGTDebugServiceXPCObserver.Hash]
//   - [IGTDebugServiceXPCObserver.Superclass]
type IGTDebugServiceXPCObserver interface {
	IGTServiceObserver

	// Topic: Methods

	DidEmitWarning(warning objectivec.IObject)
	OperationDidComplete(complete int32)
	ProfileStateDidChangeMessage(change int64, message objectivec.IObject)
	ReplayerStateDidChange(change objectivec.IObject)
	SessionWillTerminate(terminate int64)
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTDebugServiceXPCObserver) Init() GTDebugServiceXPCObserver {
	rv := objc.SendIfResponds[GTDebugServiceXPCObserver](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugServiceXPCObserver) Autorelease() GTDebugServiceXPCObserver {
	rv := objc.SendIfResponds[GTDebugServiceXPCObserver](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugServiceXPCObserver creates a new GTDebugServiceXPCObserver instance.
func NewGTDebugServiceXPCObserver() GTDebugServiceXPCObserver {
	class := getGTDebugServiceXPCObserverClass()
	rv := objc.SendIfResponds[GTDebugServiceXPCObserver](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugServiceXPCObserverWithMessageNotifyConnection(message objectivec.IObject, connection objectivec.IObject) GTDebugServiceXPCObserver {
	instance := getGTDebugServiceXPCObserverClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMessage:notifyConnection:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugServiceXPCObserver{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMessage:notifyConnection:"), message, connection)
	return GTDebugServiceXPCObserverFromID(rv)
}

func (g GTDebugServiceXPCObserver) DidEmitWarning(warning objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("didEmitWarning:"), warning)
}
func (g GTDebugServiceXPCObserver) OperationDidComplete(complete int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("operationDidComplete:"), complete)
}
func (g GTDebugServiceXPCObserver) ProfileStateDidChangeMessage(change int64, message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileStateDidChange:message:"), change, message)
}
func (g GTDebugServiceXPCObserver) ReplayerStateDidChange(change objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("replayerStateDidChange:"), change)
}
func (g GTDebugServiceXPCObserver) SessionWillTerminate(terminate int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("sessionWillTerminate:"), terminate)
}

func (g GTDebugServiceXPCObserver) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugServiceXPCObserver) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugServiceXPCObserver) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTDebugServiceXPCObserver) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}
