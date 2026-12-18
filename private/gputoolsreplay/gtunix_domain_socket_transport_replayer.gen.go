// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTUNIXDomainSocketTransportReplayer] class.
var (
	_GTUNIXDomainSocketTransportReplayerClass     GTUNIXDomainSocketTransportReplayerClass
	_GTUNIXDomainSocketTransportReplayerClassOnce sync.Once
)

func getGTUNIXDomainSocketTransportReplayerClass() GTUNIXDomainSocketTransportReplayerClass {
	_GTUNIXDomainSocketTransportReplayerClassOnce.Do(func() {
		_GTUNIXDomainSocketTransportReplayerClass = GTUNIXDomainSocketTransportReplayerClass{class: objc.GetClass("GTUNIXDomainSocketTransport_replayer")}
	})
	return _GTUNIXDomainSocketTransportReplayerClass
}

// GetGTUNIXDomainSocketTransportReplayerClass returns the class object for GTUNIXDomainSocketTransport_replayer.
func GetGTUNIXDomainSocketTransportReplayerClass() GTUNIXDomainSocketTransportReplayerClass {
	return getGTUNIXDomainSocketTransportReplayerClass()
}

type GTUNIXDomainSocketTransportReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTUNIXDomainSocketTransportReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTUNIXDomainSocketTransportReplayerClass) Alloc() GTUNIXDomainSocketTransportReplayer {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTUNIXDomainSocketTransportReplayer._connectClientFuture]
//   - [GTUNIXDomainSocketTransportReplayer._connectServerFuture]
//   - [GTUNIXDomainSocketTransportReplayer.InitWithMode]
//   - [GTUNIXDomainSocketTransportReplayer.SetUrl]
type GTUNIXDomainSocketTransportReplayer struct {
	GTBaseSocketTransportReplayer
}

// GTUNIXDomainSocketTransportReplayerFromID constructs a [GTUNIXDomainSocketTransportReplayer] from an objc.ID.
func GTUNIXDomainSocketTransportReplayerFromID(id objc.ID) GTUNIXDomainSocketTransportReplayer {
	return GTUNIXDomainSocketTransportReplayer{GTBaseSocketTransportReplayer: GTBaseSocketTransportReplayerFromID(id)}
}

// GTUNIXDomainSocketTransport_replayerFromID is an alias for [GTUNIXDomainSocketTransportReplayerFromID] for cross-framework compatibility.
func GTUNIXDomainSocketTransport_replayerFromID(id objc.ID) GTUNIXDomainSocketTransportReplayer {
	return GTUNIXDomainSocketTransportReplayerFromID(id)
}

// Ensure GTUNIXDomainSocketTransportReplayer implements IGTUNIXDomainSocketTransportReplayer.
var _ IGTUNIXDomainSocketTransportReplayer = GTUNIXDomainSocketTransportReplayer{}

// An interface definition for the [GTUNIXDomainSocketTransportReplayer] class.
//
// # Methods
//
//   - [IGTUNIXDomainSocketTransportReplayer._connectClientFuture]
//   - [IGTUNIXDomainSocketTransportReplayer._connectServerFuture]
//   - [IGTUNIXDomainSocketTransportReplayer.InitWithMode]
//   - [IGTUNIXDomainSocketTransportReplayer.SetUrl]
type IGTUNIXDomainSocketTransportReplayer interface {
	IGTBaseSocketTransportReplayer

	// Topic: Methods

	_connectClientFuture(client objectivec.IObject, future objectivec.IObject)
	_connectServerFuture(server objectivec.IObject, future objectivec.IObject)
	InitWithMode(mode int32) GTUNIXDomainSocketTransportReplayer
	SetUrl(value foundation.NSURL)
}

// Init initializes the instance.
func (g GTUNIXDomainSocketTransportReplayer) Init() GTUNIXDomainSocketTransportReplayer {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTUNIXDomainSocketTransportReplayer) Autorelease() GTUNIXDomainSocketTransportReplayer {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTUNIXDomainSocketTransportReplayer creates a new GTUNIXDomainSocketTransportReplayer instance.
func NewGTUNIXDomainSocketTransportReplayer() GTUNIXDomainSocketTransportReplayer {
	class := getGTUNIXDomainSocketTransportReplayerClass()
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTUNIXDomainSocketTransportReplayerWithMode(mode int32) GTUNIXDomainSocketTransportReplayer {
	instance := getGTUNIXDomainSocketTransportReplayerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTUNIXDomainSocketTransportReplayer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMode:"), mode)
	return GTUNIXDomainSocketTransportReplayerFromID(rv)
}

func (g GTUNIXDomainSocketTransportReplayer) _connectClientFuture(client objectivec.IObject, future objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_connectClient:future:"), client, future)
}

// ConnectClientFuture is an exported wrapper for the private method _connectClientFuture.
func (g GTUNIXDomainSocketTransportReplayer) ConnectClientFuture(client objectivec.IObject, future objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_connectClient:future:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_connectClient:future:"}
		return err
	}
	g._connectClientFuture(client, future)
	return nil
}

// CanConnectClientFuture reports whether the receiver responds to the private selector _connectClient:future:.
func (g GTUNIXDomainSocketTransportReplayer) CanConnectClientFuture() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_connectClient:future:"))
}
func (g GTUNIXDomainSocketTransportReplayer) _connectServerFuture(server objectivec.IObject, future objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_connectServer:future:"), server, future)
}

// ConnectServerFuture is an exported wrapper for the private method _connectServerFuture.
func (g GTUNIXDomainSocketTransportReplayer) ConnectServerFuture(server objectivec.IObject, future objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_connectServer:future:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_connectServer:future:"}
		return err
	}
	g._connectServerFuture(server, future)
	return nil
}

// CanConnectServerFuture reports whether the receiver responds to the private selector _connectServer:future:.
func (g GTUNIXDomainSocketTransportReplayer) CanConnectServerFuture() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_connectServer:future:"))
}
func (g GTUNIXDomainSocketTransportReplayer) InitWithMode(mode int32) GTUNIXDomainSocketTransportReplayer {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportReplayer](g.ID, objc.Sel("initWithMode:"), mode)
	return rv
}

// SetUrl sets the url property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/GPUToolsReplay/GTUNIXDomainSocketTransport_replayer/url
func (g GTUNIXDomainSocketTransportReplayer) SetUrl(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUrl:"), value)
}
