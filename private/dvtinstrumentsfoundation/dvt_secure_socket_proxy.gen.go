// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DVTSecureSocketProxy] class.
var (
	_DVTSecureSocketProxyClass     DVTSecureSocketProxyClass
	_DVTSecureSocketProxyClassOnce sync.Once
)

func getDVTSecureSocketProxyClass() DVTSecureSocketProxyClass {
	_DVTSecureSocketProxyClassOnce.Do(func() {
		_DVTSecureSocketProxyClass = DVTSecureSocketProxyClass{class: objc.GetClass("DVTSecureSocketProxy")}
	})
	return _DVTSecureSocketProxyClass
}

// GetDVTSecureSocketProxyClass returns the class object for DVTSecureSocketProxy.
func GetDVTSecureSocketProxyClass() DVTSecureSocketProxyClass {
	return getDVTSecureSocketProxyClass()
}

type DVTSecureSocketProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DVTSecureSocketProxyClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DVTSecureSocketProxyClass) Alloc() DVTSecureSocketProxy {
	rv := objc.SendIfResponds[DVTSecureSocketProxy](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DVTSecureSocketProxy._onIOQueue_cancelProxy]
//   - [DVTSecureSocketProxy._onIOQueue_finishCleanup]
//   - [DVTSecureSocketProxy._onIOQueue_sendDataToConnection]
//   - [DVTSecureSocketProxy.CanReceiveFromConnection]
//   - [DVTSecureSocketProxy.SetCanReceiveFromConnection]
//   - [DVTSecureSocketProxy.CanSendToConnection]
//   - [DVTSecureSocketProxy.SetCanSendToConnection]
//   - [DVTSecureSocketProxy.Cancelled]
//   - [DVTSecureSocketProxy.SetCancelled]
//   - [DVTSecureSocketProxy.IoQueue]
//   - [DVTSecureSocketProxy.SetIoQueue]
//   - [DVTSecureSocketProxy.PendingWrites]
//   - [DVTSecureSocketProxy.SetPendingWrites]
//   - [DVTSecureSocketProxy.ReadDataFromSocketAndSendToConnection]
//   - [DVTSecureSocketProxy.ReceiveDataFromConnectionAndWriteToSocket]
//   - [DVTSecureSocketProxy.ReceiveFromConnectionBufferPool]
//   - [DVTSecureSocketProxy.SetReceiveFromConnectionBufferPool]
//   - [DVTSecureSocketProxy.ReceiveFromConnectionQueue]
//   - [DVTSecureSocketProxy.SetReceiveFromConnectionQueue]
//   - [DVTSecureSocketProxy.SendToConnectionCompleted]
//   - [DVTSecureSocketProxy.SetSendToConnectionCompleted]
//   - [DVTSecureSocketProxy.SendToConnectionQueue]
//   - [DVTSecureSocketProxy.SetSendToConnectionQueue]
//   - [DVTSecureSocketProxy.SetCleanupConnection]
//   - [DVTSecureSocketProxy.SetReceiveDataFromConnection]
//   - [DVTSecureSocketProxy.SetSendDataToConnection]
//   - [DVTSecureSocketProxy.SocketIOChannel]
//   - [DVTSecureSocketProxy.SetSocketIOChannel]
type DVTSecureSocketProxy struct {
	objectivec.Object
}

// DVTSecureSocketProxyFromID constructs a [DVTSecureSocketProxy] from an objc.ID.
func DVTSecureSocketProxyFromID(id objc.ID) DVTSecureSocketProxy {
	return DVTSecureSocketProxy{objectivec.Object{ID: id}}
}

// Ensure DVTSecureSocketProxy implements IDVTSecureSocketProxy.
var _ IDVTSecureSocketProxy = DVTSecureSocketProxy{}

// An interface definition for the [DVTSecureSocketProxy] class.
//
// # Methods
//
//   - [IDVTSecureSocketProxy._onIOQueue_cancelProxy]
//   - [IDVTSecureSocketProxy._onIOQueue_finishCleanup]
//   - [IDVTSecureSocketProxy._onIOQueue_sendDataToConnection]
//   - [IDVTSecureSocketProxy.CanReceiveFromConnection]
//   - [IDVTSecureSocketProxy.SetCanReceiveFromConnection]
//   - [IDVTSecureSocketProxy.CanSendToConnection]
//   - [IDVTSecureSocketProxy.SetCanSendToConnection]
//   - [IDVTSecureSocketProxy.Cancelled]
//   - [IDVTSecureSocketProxy.SetCancelled]
//   - [IDVTSecureSocketProxy.IoQueue]
//   - [IDVTSecureSocketProxy.SetIoQueue]
//   - [IDVTSecureSocketProxy.PendingWrites]
//   - [IDVTSecureSocketProxy.SetPendingWrites]
//   - [IDVTSecureSocketProxy.ReadDataFromSocketAndSendToConnection]
//   - [IDVTSecureSocketProxy.ReceiveDataFromConnectionAndWriteToSocket]
//   - [IDVTSecureSocketProxy.ReceiveFromConnectionBufferPool]
//   - [IDVTSecureSocketProxy.SetReceiveFromConnectionBufferPool]
//   - [IDVTSecureSocketProxy.ReceiveFromConnectionQueue]
//   - [IDVTSecureSocketProxy.SetReceiveFromConnectionQueue]
//   - [IDVTSecureSocketProxy.SendToConnectionCompleted]
//   - [IDVTSecureSocketProxy.SetSendToConnectionCompleted]
//   - [IDVTSecureSocketProxy.SendToConnectionQueue]
//   - [IDVTSecureSocketProxy.SetSendToConnectionQueue]
//   - [IDVTSecureSocketProxy.SetCleanupConnection]
//   - [IDVTSecureSocketProxy.SetReceiveDataFromConnection]
//   - [IDVTSecureSocketProxy.SetSendDataToConnection]
//   - [IDVTSecureSocketProxy.SocketIOChannel]
//   - [IDVTSecureSocketProxy.SetSocketIOChannel]
type IDVTSecureSocketProxy interface {
	objectivec.IObject

	// Topic: Methods

	_onIOQueue_cancelProxy()
	_onIOQueue_finishCleanup()
	_onIOQueue_sendDataToConnection(connection objectivec.IObject)
	CanReceiveFromConnection() objectivec.Object
	SetCanReceiveFromConnection(value objectivec.Object)
	CanSendToConnection() objectivec.Object
	SetCanSendToConnection(value objectivec.Object)
	Cancelled() bool
	SetCancelled(value bool)
	IoQueue() objectivec.Object
	SetIoQueue(value objectivec.Object)
	PendingWrites() uint64
	SetPendingWrites(value uint64)
	ReadDataFromSocketAndSendToConnection()
	ReceiveDataFromConnectionAndWriteToSocket()
	ReceiveFromConnectionBufferPool() IDVTSecureSocketProxyBufferPool
	SetReceiveFromConnectionBufferPool(value IDVTSecureSocketProxyBufferPool)
	ReceiveFromConnectionQueue() objectivec.Object
	SetReceiveFromConnectionQueue(value objectivec.Object)
	SendToConnectionCompleted() objectivec.Object
	SetSendToConnectionCompleted(value objectivec.Object)
	SendToConnectionQueue() objectivec.Object
	SetSendToConnectionQueue(value objectivec.Object)
	SetCleanupConnection(connection VoidHandler)
	SetReceiveDataFromConnection(connection VoidHandler)
	SetSendDataToConnection(connection VoidHandler)
	SocketIOChannel() objectivec.Object
	SetSocketIOChannel(value objectivec.Object)
}

// Init initializes the instance.
func (d DVTSecureSocketProxy) Init() DVTSecureSocketProxy {
	rv := objc.SendIfResponds[DVTSecureSocketProxy](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DVTSecureSocketProxy) Autorelease() DVTSecureSocketProxy {
	rv := objc.SendIfResponds[DVTSecureSocketProxy](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDVTSecureSocketProxy creates a new DVTSecureSocketProxy instance.
func NewDVTSecureSocketProxy() DVTSecureSocketProxy {
	class := getDVTSecureSocketProxyClass()
	rv := objc.SendIfResponds[DVTSecureSocketProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (d DVTSecureSocketProxy) _onIOQueue_cancelProxy() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_onIOQueue_cancelProxy"))
}

// OnIOQueue_cancelProxy is an exported wrapper for the private method _onIOQueue_cancelProxy.
func (d DVTSecureSocketProxy) OnIOQueue_cancelProxy() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_onIOQueue_cancelProxy")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_onIOQueue_cancelProxy"}
		return err
	}
	d._onIOQueue_cancelProxy()
	return nil
}

// CanOnIOQueue_cancelProxy reports whether the receiver responds to the private selector _onIOQueue_cancelProxy.
func (d DVTSecureSocketProxy) CanOnIOQueue_cancelProxy() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_onIOQueue_cancelProxy"))
}
func (d DVTSecureSocketProxy) _onIOQueue_finishCleanup() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_onIOQueue_finishCleanup"))
}

// OnIOQueue_finishCleanup is an exported wrapper for the private method _onIOQueue_finishCleanup.
func (d DVTSecureSocketProxy) OnIOQueue_finishCleanup() error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_onIOQueue_finishCleanup")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_onIOQueue_finishCleanup"}
		return err
	}
	d._onIOQueue_finishCleanup()
	return nil
}

// CanOnIOQueue_finishCleanup reports whether the receiver responds to the private selector _onIOQueue_finishCleanup.
func (d DVTSecureSocketProxy) CanOnIOQueue_finishCleanup() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_onIOQueue_finishCleanup"))
}
func (d DVTSecureSocketProxy) _onIOQueue_sendDataToConnection(connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("_onIOQueue_sendDataToConnection:"), connection)
}

// OnIOQueue_sendDataToConnection is an exported wrapper for the private method _onIOQueue_sendDataToConnection.
func (d DVTSecureSocketProxy) OnIOQueue_sendDataToConnection(connection objectivec.IObject) error {
	if !objc.RespondsToSelector(d.ID, objc.Sel("_onIOQueue_sendDataToConnection:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_onIOQueue_sendDataToConnection:"}
		return err
	}
	d._onIOQueue_sendDataToConnection(connection)
	return nil
}

// CanOnIOQueue_sendDataToConnection reports whether the receiver responds to the private selector _onIOQueue_sendDataToConnection:.
func (d DVTSecureSocketProxy) CanOnIOQueue_sendDataToConnection() bool {
	return objc.RespondsToSelector(d.ID, objc.Sel("_onIOQueue_sendDataToConnection:"))
}
func (d DVTSecureSocketProxy) ReadDataFromSocketAndSendToConnection() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("readDataFromSocketAndSendToConnection"))
}
func (d DVTSecureSocketProxy) ReceiveDataFromConnectionAndWriteToSocket() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("receiveDataFromConnectionAndWriteToSocket"))
}
func (d DVTSecureSocketProxy) SetCleanupConnection(connection VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(connection)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCleanupConnection:"), _block0)
}
func (d DVTSecureSocketProxy) SetReceiveDataFromConnection(connection VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(connection)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReceiveDataFromConnection:"), _block0)
}
func (d DVTSecureSocketProxy) SetSendDataToConnection(connection VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(connection)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSendDataToConnection:"), _block0)
}

func (d DVTSecureSocketProxy) CanReceiveFromConnection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("canReceiveFromConnection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetCanReceiveFromConnection(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCanReceiveFromConnection:"), value)
}
func (d DVTSecureSocketProxy) CanSendToConnection() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("canSendToConnection"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetCanSendToConnection(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCanSendToConnection:"), value)
}
func (d DVTSecureSocketProxy) Cancelled() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("cancelled"))
	return rv
}
func (d DVTSecureSocketProxy) SetCancelled(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCancelled:"), value)
}
func (d DVTSecureSocketProxy) IoQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("ioQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetIoQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setIoQueue:"), value)
}
func (d DVTSecureSocketProxy) PendingWrites() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("pendingWrites"))
	return rv
}
func (d DVTSecureSocketProxy) SetPendingWrites(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setPendingWrites:"), value)
}
func (d DVTSecureSocketProxy) ReceiveFromConnectionBufferPool() IDVTSecureSocketProxyBufferPool {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("receiveFromConnectionBufferPool"))
	return DVTSecureSocketProxyBufferPoolFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetReceiveFromConnectionBufferPool(value IDVTSecureSocketProxyBufferPool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReceiveFromConnectionBufferPool:"), value)
}
func (d DVTSecureSocketProxy) ReceiveFromConnectionQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("receiveFromConnectionQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetReceiveFromConnectionQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setReceiveFromConnectionQueue:"), value)
}
func (d DVTSecureSocketProxy) SendToConnectionCompleted() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sendToConnectionCompleted"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetSendToConnectionCompleted(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSendToConnectionCompleted:"), value)
}
func (d DVTSecureSocketProxy) SendToConnectionQueue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("sendToConnectionQueue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetSendToConnectionQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSendToConnectionQueue:"), value)
}
func (d DVTSecureSocketProxy) SocketIOChannel() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("socketIOChannel"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (d DVTSecureSocketProxy) SetSocketIOChannel(value objectivec.Object) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSocketIOChannel:"), value)
}

// SetCleanupConnectionSync is a synchronous wrapper around [DVTSecureSocketProxy.SetCleanupConnection].
// It blocks until the completion handler fires or the context is cancelled.
func (d DVTSecureSocketProxy) SetCleanupConnectionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetCleanupConnection(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetReceiveDataFromConnectionSync is a synchronous wrapper around [DVTSecureSocketProxy.SetReceiveDataFromConnection].
// It blocks until the completion handler fires or the context is cancelled.
func (d DVTSecureSocketProxy) SetReceiveDataFromConnectionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetReceiveDataFromConnection(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetSendDataToConnectionSync is a synchronous wrapper around [DVTSecureSocketProxy.SetSendDataToConnection].
// It blocks until the completion handler fires or the context is cancelled.
func (d DVTSecureSocketProxy) SetSendDataToConnectionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	d.SetSendDataToConnection(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
