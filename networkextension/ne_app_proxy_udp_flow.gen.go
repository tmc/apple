// Code generated from Apple documentation for NetworkExtension. DO NOT EDIT.

package networkextension

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/network"
	"github.com/tmc/apple/objc"
)

// The class instance for the [NEAppProxyUDPFlow] class.
var (
	_NEAppProxyUDPFlowClass     NEAppProxyUDPFlowClass
	_NEAppProxyUDPFlowClassOnce sync.Once
)

func getNEAppProxyUDPFlowClass() NEAppProxyUDPFlowClass {
	_NEAppProxyUDPFlowClassOnce.Do(func() {
		_NEAppProxyUDPFlowClass = NEAppProxyUDPFlowClass{class: objc.GetClass("NEAppProxyUDPFlow")}
	})
	return _NEAppProxyUDPFlowClass
}

// GetNEAppProxyUDPFlowClass returns the class object for NEAppProxyUDPFlow.
func GetNEAppProxyUDPFlowClass() NEAppProxyUDPFlowClass {
	return getNEAppProxyUDPFlowClass()
}

type NEAppProxyUDPFlowClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (nc NEAppProxyUDPFlowClass) Class() objc.Class {
	return nc.class
}

// Alloc allocates memory for a new instance of the class.
func (nc NEAppProxyUDPFlowClass) Alloc() NEAppProxyUDPFlow {
	rv := objc.Send[NEAppProxyUDPFlow](objc.ID(nc.class), objc.Sel("alloc"))
	return rv
}

// An object for reading and writing data to and from a UDP conversation being
// proxied by the provider.
//
// # Overview
//
// App Proxy Providers receive UDP connections to be proxied in the form of
// [NEAppProxyUDPFlow] objects.
//
// # Getting flow information
//
//   - [NEAppProxyUDPFlow.LocalEndpoint]: An [NWEndpoint](<https://developer.apple.com/documentation/NetworkExtension/NWEndpoint>) object containing information about the local endpoint of the flow.
//
// # Instance Properties
//
//   - [NEAppProxyUDPFlow.LocalFlowEndpoint]
//
// See: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyUDPFlow
type NEAppProxyUDPFlow struct {
	NEAppProxyFlow
}

// NEAppProxyUDPFlowFromID constructs a [NEAppProxyUDPFlow] from an objc.ID.
//
// An object for reading and writing data to and from a UDP conversation being
// proxied by the provider.
func NEAppProxyUDPFlowFromID(id objc.ID) NEAppProxyUDPFlow {
	return NEAppProxyUDPFlow{NEAppProxyFlow: NEAppProxyFlowFromID(id)}
}

// NOTE: NEAppProxyUDPFlow adopts protocols; skip strict compile-time interface assertion.
// Protocol method surfaces are generated separately and may include optional methods.

// An interface definition for the [NEAppProxyUDPFlow] class.
//
// # Getting flow information
//
//   - [INEAppProxyUDPFlow.LocalEndpoint]: An [NWEndpoint](<https://developer.apple.com/documentation/NetworkExtension/NWEndpoint>) object containing information about the local endpoint of the flow.
//
// # Instance Properties
//
//   - [INEAppProxyUDPFlow.LocalFlowEndpoint]
//
// See: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyUDPFlow
type INEAppProxyUDPFlow interface {
	INEAppProxyFlow

	// Topic: Getting flow information

	// An [NWEndpoint](<https://developer.apple.com/documentation/NetworkExtension/NWEndpoint>) object containing information about the local endpoint of the flow.
	LocalEndpoint() INWEndpoint

	// Topic: Instance Properties

	LocalFlowEndpoint() network.NWEndpoint

	ReadDatagramsAndFlowEndpointsWithCompletionHandler(completionHandler NSDataArrayObjectArrayErrorHandler)
	WriteDatagramsSentByFlowEndpointsCompletionHandler(datagrams []foundation.NSData, remoteEndpoints NWEndpointArray, completionHandler ErrorHandler)
}

// Init initializes the instance.
func (a NEAppProxyUDPFlow) Init() NEAppProxyUDPFlow {
	rv := objc.Send[NEAppProxyUDPFlow](a.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (a NEAppProxyUDPFlow) Autorelease() NEAppProxyUDPFlow {
	rv := objc.Send[NEAppProxyUDPFlow](a.ID, objc.Sel("autorelease"))
	return rv
}

// NewNEAppProxyUDPFlow creates a new NEAppProxyUDPFlow instance.
func NewNEAppProxyUDPFlow() NEAppProxyUDPFlow {
	class := getNEAppProxyUDPFlowClass()
	rv := objc.Send[NEAppProxyUDPFlow](objc.ID(class.class), objc.Sel("new"))
	return rv
}

// Deprecated: Use [NewNEAppProxyUDPFlow] instead.
//
//go:fix inline
func NewAppProxyUDPFlow() NEAppProxyUDPFlow {
	return NewNEAppProxyUDPFlow()
}

// See: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyUDPFlow/readDatagramsAndFlowEndpointsWithCompletionHandler:
func (a NEAppProxyUDPFlow) ReadDatagramsAndFlowEndpointsWithCompletionHandler(completionHandler NSDataArrayObjectArrayErrorHandler) {
	_block0, _cleanup0 := NewNSDataArrayObjectArrayErrorBlock(completionHandler)
	defer _cleanup0()
	objc.Send[struct{}](a.ID, objc.Sel("readDatagramsAndFlowEndpointsWithCompletionHandler:"), _block0)
}

// See: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyUDPFlow/writeDatagrams:sentByFlowEndpoints:completionHandler:
func (a NEAppProxyUDPFlow) WriteDatagramsSentByFlowEndpointsCompletionHandler(datagrams []foundation.NSData, remoteEndpoints NWEndpointArray, completionHandler ErrorHandler) {
	_block2, _cleanup2 := NewErrorBlock(completionHandler)
	defer _cleanup2()
	objc.Send[struct{}](a.ID, objc.Sel("writeDatagrams:sentByFlowEndpoints:completionHandler:"), datagrams, remoteEndpoints, _block2)
}

// An [NWEndpoint] object containing information about the local endpoint of
// the flow.
//
// # Discussion
//
// This property may be nil if the corresponding UDP socket was not bound to a
// port by the application and the App Proxy Provider did not set a local
// endpoint in [open(withLocalEndpoint:completionHandler:)].
//
// See: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyUDPFlow/localEndpoint
//
// [open(withLocalEndpoint:completionHandler:)]: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyFlow/open(withLocalEndpoint:completionHandler:)
func (a NEAppProxyUDPFlow) LocalEndpoint() INWEndpoint {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("localEndpoint"))
	return NWEndpointFromID(objc.ID(rv))
}

// See: https://developer.apple.com/documentation/NetworkExtension/NEAppProxyUDPFlow/localFlowEndpoint-9a8gj
func (a NEAppProxyUDPFlow) LocalFlowEndpoint() network.NWEndpoint {
	rv := objc.Send[objc.ID](a.ID, objc.Sel("localFlowEndpoint"))
	return network.NWEndpointFromID(objc.ID(rv))
}
