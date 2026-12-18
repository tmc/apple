// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [DTAssetHTTPRequestHandler] class.
var (
	_DTAssetHTTPRequestHandlerClass     DTAssetHTTPRequestHandlerClass
	_DTAssetHTTPRequestHandlerClassOnce sync.Once
)

func getDTAssetHTTPRequestHandlerClass() DTAssetHTTPRequestHandlerClass {
	_DTAssetHTTPRequestHandlerClassOnce.Do(func() {
		_DTAssetHTTPRequestHandlerClass = DTAssetHTTPRequestHandlerClass{class: objc.GetClass("DTAssetHTTPRequestHandler")}
	})
	return _DTAssetHTTPRequestHandlerClass
}

// GetDTAssetHTTPRequestHandlerClass returns the class object for DTAssetHTTPRequestHandler.
func GetDTAssetHTTPRequestHandlerClass() DTAssetHTTPRequestHandlerClass {
	return getDTAssetHTTPRequestHandlerClass()
}

type DTAssetHTTPRequestHandlerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (dc DTAssetHTTPRequestHandlerClass) Class() objc.Class {
	return dc.class
}

// Alloc allocates memory for a new instance of the class.
func (dc DTAssetHTTPRequestHandlerClass) Alloc() DTAssetHTTPRequestHandler {
	rv := objc.SendIfResponds[DTAssetHTTPRequestHandler](objc.ID(dc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [DTAssetHTTPRequestHandler.AllowedResources]
//   - [DTAssetHTTPRequestHandler.SetAllowedResources]
//   - [DTAssetHTTPRequestHandler.Channel]
//   - [DTAssetHTTPRequestHandler.SetChannel]
//   - [DTAssetHTTPRequestHandler.DataSent]
//   - [DTAssetHTTPRequestHandler.SetDataSent]
//   - [DTAssetHTTPRequestHandler.Identifier]
//   - [DTAssetHTTPRequestHandler.ReceivedMessage]
//   - [DTAssetHTTPRequestHandler.RequestAssetAtPath]
//   - [DTAssetHTTPRequestHandler.SendDataChunk]
//   - [DTAssetHTTPRequestHandler.SentHeader]
//   - [DTAssetHTTPRequestHandler.SetSentHeader]
//   - [DTAssetHTTPRequestHandler.ServeErrorMessageForError]
//   - [DTAssetHTTPRequestHandler.ServeResponseAndDisconnect]
//   - [DTAssetHTTPRequestHandler.SetCompletion]
//   - [DTAssetHTTPRequestHandler.Socket]
//   - [DTAssetHTTPRequestHandler.SetSocket]
//   - [DTAssetHTTPRequestHandler.SocketDidReadDataWithTag]
//   - [DTAssetHTTPRequestHandler.SocketDidDisconnectWithError]
//   - [DTAssetHTTPRequestHandler.StartReading]
//   - [DTAssetHTTPRequestHandler.InitWithSocketChannel]
type DTAssetHTTPRequestHandler struct {
	objectivec.Object
}

// DTAssetHTTPRequestHandlerFromID constructs a [DTAssetHTTPRequestHandler] from an objc.ID.
func DTAssetHTTPRequestHandlerFromID(id objc.ID) DTAssetHTTPRequestHandler {
	return DTAssetHTTPRequestHandler{objectivec.Object{ID: id}}
}

// Ensure DTAssetHTTPRequestHandler implements IDTAssetHTTPRequestHandler.
var _ IDTAssetHTTPRequestHandler = DTAssetHTTPRequestHandler{}

// An interface definition for the [DTAssetHTTPRequestHandler] class.
//
// # Methods
//
//   - [IDTAssetHTTPRequestHandler.AllowedResources]
//   - [IDTAssetHTTPRequestHandler.SetAllowedResources]
//   - [IDTAssetHTTPRequestHandler.Channel]
//   - [IDTAssetHTTPRequestHandler.SetChannel]
//   - [IDTAssetHTTPRequestHandler.DataSent]
//   - [IDTAssetHTTPRequestHandler.SetDataSent]
//   - [IDTAssetHTTPRequestHandler.Identifier]
//   - [IDTAssetHTTPRequestHandler.ReceivedMessage]
//   - [IDTAssetHTTPRequestHandler.RequestAssetAtPath]
//   - [IDTAssetHTTPRequestHandler.SendDataChunk]
//   - [IDTAssetHTTPRequestHandler.SentHeader]
//   - [IDTAssetHTTPRequestHandler.SetSentHeader]
//   - [IDTAssetHTTPRequestHandler.ServeErrorMessageForError]
//   - [IDTAssetHTTPRequestHandler.ServeResponseAndDisconnect]
//   - [IDTAssetHTTPRequestHandler.SetCompletion]
//   - [IDTAssetHTTPRequestHandler.Socket]
//   - [IDTAssetHTTPRequestHandler.SetSocket]
//   - [IDTAssetHTTPRequestHandler.SocketDidReadDataWithTag]
//   - [IDTAssetHTTPRequestHandler.SocketDidDisconnectWithError]
//   - [IDTAssetHTTPRequestHandler.StartReading]
//   - [IDTAssetHTTPRequestHandler.InitWithSocketChannel]
type IDTAssetHTTPRequestHandler interface {
	objectivec.IObject

	// Topic: Methods

	AllowedResources() foundation.INSSet
	SetAllowedResources(value foundation.INSSet)
	Channel() unsafe.Pointer
	SetChannel(value unsafe.Pointer)
	DataSent() uint64
	SetDataSent(value uint64)
	Identifier() string
	ReceivedMessage(message objectivec.IObject)
	RequestAssetAtPath(path objectivec.IObject)
	SendDataChunk(chunk objectivec.IObject)
	SentHeader() bool
	SetSentHeader(value bool)
	ServeErrorMessageForError(error_ objectivec.IObject)
	ServeResponseAndDisconnect(disconnect uintptr)
	SetCompletion(completion VoidHandler)
	Socket() IDtGCDAsyncSocket
	SetSocket(value IDtGCDAsyncSocket)
	SocketDidReadDataWithTag(socket objectivec.IObject, data objectivec.IObject, tag int64)
	SocketDidDisconnectWithError(disconnect objectivec.IObject, error_ objectivec.IObject)
	StartReading()
	InitWithSocketChannel(socket objectivec.IObject, channel objectivec.IObject) DTAssetHTTPRequestHandler
}

// Init initializes the instance.
func (d DTAssetHTTPRequestHandler) Init() DTAssetHTTPRequestHandler {
	rv := objc.SendIfResponds[DTAssetHTTPRequestHandler](d.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (d DTAssetHTTPRequestHandler) Autorelease() DTAssetHTTPRequestHandler {
	rv := objc.SendIfResponds[DTAssetHTTPRequestHandler](d.ID, objc.Sel("autorelease"))
	return rv
}

// NewDTAssetHTTPRequestHandler creates a new DTAssetHTTPRequestHandler instance.
func NewDTAssetHTTPRequestHandler() DTAssetHTTPRequestHandler {
	class := getDTAssetHTTPRequestHandlerClass()
	rv := objc.SendIfResponds[DTAssetHTTPRequestHandler](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewDTAssetHTTPRequestHandlerWithSocketChannel(socket objectivec.IObject, channel objectivec.IObject) DTAssetHTTPRequestHandler {
	instance := getDTAssetHTTPRequestHandlerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithSocket:channel:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return DTAssetHTTPRequestHandler{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithSocket:channel:"), socket, channel)
	return DTAssetHTTPRequestHandlerFromID(rv)
}

func (d DTAssetHTTPRequestHandler) ReceivedMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("receivedMessage:"), message)
}
func (d DTAssetHTTPRequestHandler) RequestAssetAtPath(path objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("requestAssetAtPath:"), path)
}
func (d DTAssetHTTPRequestHandler) SendDataChunk(chunk objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("sendDataChunk:"), chunk)
}
func (d DTAssetHTTPRequestHandler) ServeErrorMessageForError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serveErrorMessageForError:"), error_)
}
func (d DTAssetHTTPRequestHandler) ServeResponseAndDisconnect(disconnect uintptr) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("serveResponseAndDisconnect:"), disconnect)
}
func (d DTAssetHTTPRequestHandler) SetCompletion(completion VoidHandler) {
	_block0, _ := NewVoidBlock(completion)
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setCompletion:"), _block0)
}
func (d DTAssetHTTPRequestHandler) SocketDidReadDataWithTag(socket objectivec.IObject, data objectivec.IObject, tag int64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("socket:didReadData:withTag:"), socket, data, tag)
}
func (d DTAssetHTTPRequestHandler) SocketDidDisconnectWithError(disconnect objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("socketDidDisconnect:withError:"), disconnect, error_)
}
func (d DTAssetHTTPRequestHandler) StartReading() {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("startReading"))
}
func (d DTAssetHTTPRequestHandler) InitWithSocketChannel(socket objectivec.IObject, channel objectivec.IObject) DTAssetHTTPRequestHandler {
	rv := objc.SendIfResponds[DTAssetHTTPRequestHandler](d.ID, objc.Sel("initWithSocket:channel:"), socket, channel)
	return rv
}

func (d DTAssetHTTPRequestHandler) AllowedResources() foundation.INSSet {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("allowedResources"))
	return foundation.NSSetFromID(objc.ID(rv))
}
func (d DTAssetHTTPRequestHandler) SetAllowedResources(value foundation.INSSet) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setAllowedResources:"), value)
}
func (d DTAssetHTTPRequestHandler) Channel() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](d.ID, objc.Sel("channel"))
	return rv
}
func (d DTAssetHTTPRequestHandler) SetChannel(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setChannel:"), value)
}
func (d DTAssetHTTPRequestHandler) DataSent() uint64 {
	rv := objc.SendIfResponds[uint64](d.ID, objc.Sel("dataSent"))
	return rv
}
func (d DTAssetHTTPRequestHandler) SetDataSent(value uint64) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setDataSent:"), value)
}
func (d DTAssetHTTPRequestHandler) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}
func (d DTAssetHTTPRequestHandler) SentHeader() bool {
	rv := objc.SendIfResponds[bool](d.ID, objc.Sel("sentHeader"))
	return rv
}
func (d DTAssetHTTPRequestHandler) SetSentHeader(value bool) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSentHeader:"), value)
}
func (d DTAssetHTTPRequestHandler) Socket() IDtGCDAsyncSocket {
	rv := objc.SendIfResponds[objc.ID](d.ID, objc.Sel("socket"))
	return DtGCDAsyncSocketFromID(objc.ID(rv))
}
func (d DTAssetHTTPRequestHandler) SetSocket(value IDtGCDAsyncSocket) {
	objc.SendIfResponds[struct{}](d.ID, objc.Sel("setSocket:"), value)
}

// SetCompletionSync is a synchronous wrapper around [DTAssetHTTPRequestHandler.SetCompletion].
// It blocks until the completion handler fires or the context is cancelled.
func (d DTAssetHTTPRequestHandler) SetCompletionSync(ctx context.Context) error {
	done := make(chan struct{}, 1)
	d.SetCompletion(func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
