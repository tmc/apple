// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTUNIXDomainSocketTransportCapture] class.
var (
	_GTUNIXDomainSocketTransportCaptureClass     GTUNIXDomainSocketTransportCaptureClass
	_GTUNIXDomainSocketTransportCaptureClassOnce sync.Once
)

func getGTUNIXDomainSocketTransportCaptureClass() GTUNIXDomainSocketTransportCaptureClass {
	_GTUNIXDomainSocketTransportCaptureClassOnce.Do(func() {
		_GTUNIXDomainSocketTransportCaptureClass = GTUNIXDomainSocketTransportCaptureClass{class: objc.GetClass("GTUNIXDomainSocketTransport_capture")}
	})
	return _GTUNIXDomainSocketTransportCaptureClass
}

// GetGTUNIXDomainSocketTransportCaptureClass returns the class object for GTUNIXDomainSocketTransport_capture.
func GetGTUNIXDomainSocketTransportCaptureClass() GTUNIXDomainSocketTransportCaptureClass {
	return getGTUNIXDomainSocketTransportCaptureClass()
}

type GTUNIXDomainSocketTransportCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTUNIXDomainSocketTransportCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTUNIXDomainSocketTransportCaptureClass) Alloc() GTUNIXDomainSocketTransportCapture {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTUNIXDomainSocketTransportCapture._connectClientFuture]
//   - [GTUNIXDomainSocketTransportCapture._connectServerFuture]
//   - [GTUNIXDomainSocketTransportCapture.InitWithMode]
//   - [GTUNIXDomainSocketTransportCapture.SetUrl]
type GTUNIXDomainSocketTransportCapture struct {
	GTBaseSocketTransportCapture
}

// GTUNIXDomainSocketTransportCaptureFromID constructs a [GTUNIXDomainSocketTransportCapture] from an objc.ID.
func GTUNIXDomainSocketTransportCaptureFromID(id objc.ID) GTUNIXDomainSocketTransportCapture {
	return GTUNIXDomainSocketTransportCapture{GTBaseSocketTransportCapture: GTBaseSocketTransportCaptureFromID(id)}
}

// GTUNIXDomainSocketTransport_captureFromID is an alias for [GTUNIXDomainSocketTransportCaptureFromID] for cross-framework compatibility.
func GTUNIXDomainSocketTransport_captureFromID(id objc.ID) GTUNIXDomainSocketTransportCapture {
	return GTUNIXDomainSocketTransportCaptureFromID(id)
}

// Ensure GTUNIXDomainSocketTransportCapture implements IGTUNIXDomainSocketTransportCapture.
var _ IGTUNIXDomainSocketTransportCapture = GTUNIXDomainSocketTransportCapture{}

// An interface definition for the [GTUNIXDomainSocketTransportCapture] class.
//
// # Methods
//
//   - [IGTUNIXDomainSocketTransportCapture._connectClientFuture]
//   - [IGTUNIXDomainSocketTransportCapture._connectServerFuture]
//   - [IGTUNIXDomainSocketTransportCapture.InitWithMode]
//   - [IGTUNIXDomainSocketTransportCapture.SetUrl]
type IGTUNIXDomainSocketTransportCapture interface {
	IGTBaseSocketTransportCapture

	// Topic: Methods

	_connectClientFuture(client objectivec.IObject, future objectivec.IObject)
	_connectServerFuture(server objectivec.IObject, future objectivec.IObject)
	InitWithMode(mode int32) GTUNIXDomainSocketTransportCapture
	SetUrl(value foundation.NSURL)
}

// Init initializes the instance.
func (g GTUNIXDomainSocketTransportCapture) Init() GTUNIXDomainSocketTransportCapture {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTUNIXDomainSocketTransportCapture) Autorelease() GTUNIXDomainSocketTransportCapture {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTUNIXDomainSocketTransportCapture creates a new GTUNIXDomainSocketTransportCapture instance.
func NewGTUNIXDomainSocketTransportCapture() GTUNIXDomainSocketTransportCapture {
	class := getGTUNIXDomainSocketTransportCaptureClass()
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTUNIXDomainSocketTransportCaptureWithMode(mode int32) GTUNIXDomainSocketTransportCapture {
	instance := getGTUNIXDomainSocketTransportCaptureClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithMode:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTUNIXDomainSocketTransportCapture{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithMode:"), mode)
	return GTUNIXDomainSocketTransportCaptureFromID(rv)
}

func (g GTUNIXDomainSocketTransportCapture) _connectClientFuture(client objectivec.IObject, future objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_connectClient:future:"), client, future)
}

// ConnectClientFuture is an exported wrapper for the private method _connectClientFuture.
func (g GTUNIXDomainSocketTransportCapture) ConnectClientFuture(client objectivec.IObject, future objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_connectClient:future:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_connectClient:future:"}
		return err
	}
	g._connectClientFuture(client, future)
	return nil
}

// CanConnectClientFuture reports whether the receiver responds to the private selector _connectClient:future:.
func (g GTUNIXDomainSocketTransportCapture) CanConnectClientFuture() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_connectClient:future:"))
}
func (g GTUNIXDomainSocketTransportCapture) _connectServerFuture(server objectivec.IObject, future objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_connectServer:future:"), server, future)
}

// ConnectServerFuture is an exported wrapper for the private method _connectServerFuture.
func (g GTUNIXDomainSocketTransportCapture) ConnectServerFuture(server objectivec.IObject, future objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_connectServer:future:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_connectServer:future:"}
		return err
	}
	g._connectServerFuture(server, future)
	return nil
}

// CanConnectServerFuture reports whether the receiver responds to the private selector _connectServer:future:.
func (g GTUNIXDomainSocketTransportCapture) CanConnectServerFuture() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_connectServer:future:"))
}
func (g GTUNIXDomainSocketTransportCapture) InitWithMode(mode int32) GTUNIXDomainSocketTransportCapture {
	rv := objc.SendIfResponds[GTUNIXDomainSocketTransportCapture](g.ID, objc.Sel("initWithMode:"), mode)
	return rv
}

// SetUrl sets the url property. The superclass provides its getter.
//
// See: https://developer.apple.com/documentation/GPUToolsCapture/GTUNIXDomainSocketTransport_capture/url
func (g GTUNIXDomainSocketTransportCapture) SetUrl(value foundation.NSURL) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setUrl:"), value)
}
