// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/security"
)

// GCDAsyncSocketDelegate protocol.
type GCDAsyncSocketDelegate interface {
	objectivec.IObject

	// NewSocketQueueForConnectionFromAddressOnSocket protocol.
	NewSocketQueueForConnectionFromAddressOnSocket(address objectivec.IObject, socket objectivec.IObject) objectivec.IObject

	// SocketDidAcceptNewSocket protocol.
	SocketDidAcceptNewSocket(socket objectivec.IObject, socket2 objectivec.IObject)

	// SocketDidConnectToHostPort protocol.
	SocketDidConnectToHostPort(socket objectivec.IObject, host objectivec.IObject, port uint16)

	// SocketDidReadDataWithTag protocol.
	SocketDidReadDataWithTag(socket objectivec.IObject, data objectivec.IObject, tag int64)

	// SocketDidReadPartialDataOfLengthTag protocol.
	SocketDidReadPartialDataOfLengthTag(socket objectivec.IObject, length uint64, tag int64)

	// SocketDidReceiveTrustCompletionHandler protocol.
	SocketDidReceiveTrustCompletionHandler(socket objectivec.IObject, trust security.SecTrustRef, handler BoolHandler)

	// SocketDidWriteDataWithTag protocol.
	SocketDidWriteDataWithTag(socket objectivec.IObject, tag int64)

	// SocketDidWritePartialDataOfLengthTag protocol.
	SocketDidWritePartialDataOfLengthTag(socket objectivec.IObject, length uint64, tag int64)

	// SocketShouldTimeoutReadWithTagElapsedBytesDone protocol.
	SocketShouldTimeoutReadWithTagElapsedBytesDone(socket objectivec.IObject, tag int64, elapsed float64, done uint64) float64

	// SocketShouldTimeoutWriteWithTagElapsedBytesDone protocol.
	SocketShouldTimeoutWriteWithTagElapsedBytesDone(socket objectivec.IObject, tag int64, elapsed float64, done uint64) float64

	// SocketDidCloseReadStream protocol.
	SocketDidCloseReadStream(stream objectivec.IObject)

	// SocketDidDisconnectWithError protocol.
	SocketDidDisconnectWithError(disconnect objectivec.IObject, error_ objectivec.IObject)

	// SocketDidSecure protocol.
	SocketDidSecure(secure objectivec.IObject)
}

// GCDAsyncSocketDelegateObject wraps an existing Objective-C object that conforms to the GCDAsyncSocketDelegate protocol.
type GCDAsyncSocketDelegateObject struct {
	objectivec.Object
}

func (o GCDAsyncSocketDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// GCDAsyncSocketDelegateObjectFromID constructs a [GCDAsyncSocketDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GCDAsyncSocketDelegateObjectFromID(id objc.ID) GCDAsyncSocketDelegateObject {
	return GCDAsyncSocketDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GCDAsyncSocketDelegateObject) NewSocketQueueForConnectionFromAddressOnSocket(address objectivec.IObject, socket objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSocketQueueForConnectionFromAddress:onSocket:"), address, socket)
	return objectivec.Object{ID: rv}
}
func (o GCDAsyncSocketDelegateObject) SocketDidAcceptNewSocket(socket objectivec.IObject, socket2 objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didAcceptNewSocket:"), socket, socket2)
}
func (o GCDAsyncSocketDelegateObject) SocketDidConnectToHostPort(socket objectivec.IObject, host objectivec.IObject, port uint16) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didConnectToHost:port:"), socket, host, port)
}
func (o GCDAsyncSocketDelegateObject) SocketDidReadDataWithTag(socket objectivec.IObject, data objectivec.IObject, tag int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didReadData:withTag:"), socket, data, tag)
}
func (o GCDAsyncSocketDelegateObject) SocketDidReadPartialDataOfLengthTag(socket objectivec.IObject, length uint64, tag int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didReadPartialDataOfLength:tag:"), socket, length, tag)
}
func (o GCDAsyncSocketDelegateObject) SocketDidReceiveTrustCompletionHandler(socket objectivec.IObject, trust security.SecTrustRef, handler BoolHandler) {
	_block2, _ := NewBoolBlock(handler)
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didReceiveTrust:completionHandler:"), socket, trust, _block2)
}
func (o GCDAsyncSocketDelegateObject) SocketDidWriteDataWithTag(socket objectivec.IObject, tag int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didWriteDataWithTag:"), socket, tag)
}
func (o GCDAsyncSocketDelegateObject) SocketDidWritePartialDataOfLengthTag(socket objectivec.IObject, length uint64, tag int64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socket:didWritePartialDataOfLength:tag:"), socket, length, tag)
}
func (o GCDAsyncSocketDelegateObject) SocketShouldTimeoutReadWithTagElapsedBytesDone(socket objectivec.IObject, tag int64, elapsed float64, done uint64) float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("socket:shouldTimeoutReadWithTag:elapsed:bytesDone:"), socket, tag, elapsed, done)
	return rv
}
func (o GCDAsyncSocketDelegateObject) SocketShouldTimeoutWriteWithTagElapsedBytesDone(socket objectivec.IObject, tag int64, elapsed float64, done uint64) float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("socket:shouldTimeoutWriteWithTag:elapsed:bytesDone:"), socket, tag, elapsed, done)
	return rv
}
func (o GCDAsyncSocketDelegateObject) SocketDidCloseReadStream(stream objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socketDidCloseReadStream:"), stream)
}
func (o GCDAsyncSocketDelegateObject) SocketDidDisconnectWithError(disconnect objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socketDidDisconnect:withError:"), disconnect, error_)
}
func (o GCDAsyncSocketDelegateObject) SocketDidSecure(secure objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("socketDidSecure:"), secure)
}
