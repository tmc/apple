// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"
	"unsafe"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTMLReplayXPCMessage] class.
var (
	_GTMLReplayXPCMessageClass     GTMLReplayXPCMessageClass
	_GTMLReplayXPCMessageClassOnce sync.Once
)

func getGTMLReplayXPCMessageClass() GTMLReplayXPCMessageClass {
	_GTMLReplayXPCMessageClassOnce.Do(func() {
		_GTMLReplayXPCMessageClass = GTMLReplayXPCMessageClass{class: objc.GetClass("GTMLReplayXPCMessage")}
	})
	return _GTMLReplayXPCMessageClass
}

// GetGTMLReplayXPCMessageClass returns the class object for GTMLReplayXPCMessage.
func GetGTMLReplayXPCMessageClass() GTMLReplayXPCMessageClass {
	return getGTMLReplayXPCMessageClass()
}

type GTMLReplayXPCMessageClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTMLReplayXPCMessageClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTMLReplayXPCMessageClass) Alloc() GTMLReplayXPCMessage {
	rv := objc.SendIfResponds[GTMLReplayXPCMessage](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTMLReplayXPCMessage.Finish]
//   - [GTMLReplayXPCMessage.HandleError]
//   - [GTMLReplayXPCMessage.HandleReplyError]
//   - [GTMLReplayXPCMessage.Request]
//   - [GTMLReplayXPCMessage.SetRequest]
//   - [GTMLReplayXPCMessage.Send]
//   - [GTMLReplayXPCMessage.SendWithReplyStreamIdRawReplyHandler]
//   - [GTMLReplayXPCMessage.SerializeRequest]
//   - [GTMLReplayXPCMessage.Token]
//   - [GTMLReplayXPCMessage.SetToken]
//   - [GTMLReplayXPCMessage.InitWithRequestCompletionHandlerResponseServiceSelectorName]
type GTMLReplayXPCMessage struct {
	objectivec.Object
}

// GTMLReplayXPCMessageFromID constructs a [GTMLReplayXPCMessage] from an objc.ID.
func GTMLReplayXPCMessageFromID(id objc.ID) GTMLReplayXPCMessage {
	return GTMLReplayXPCMessage{objectivec.Object{ID: id}}
}

// Ensure GTMLReplayXPCMessage implements IGTMLReplayXPCMessage.
var _ IGTMLReplayXPCMessage = GTMLReplayXPCMessage{}

// An interface definition for the [GTMLReplayXPCMessage] class.
//
// # Methods
//
//   - [IGTMLReplayXPCMessage.Finish]
//   - [IGTMLReplayXPCMessage.HandleError]
//   - [IGTMLReplayXPCMessage.HandleReplyError]
//   - [IGTMLReplayXPCMessage.Request]
//   - [IGTMLReplayXPCMessage.SetRequest]
//   - [IGTMLReplayXPCMessage.Send]
//   - [IGTMLReplayXPCMessage.SendWithReplyStreamIdRawReplyHandler]
//   - [IGTMLReplayXPCMessage.SerializeRequest]
//   - [IGTMLReplayXPCMessage.Token]
//   - [IGTMLReplayXPCMessage.SetToken]
//   - [IGTMLReplayXPCMessage.InitWithRequestCompletionHandlerResponseServiceSelectorName]
type IGTMLReplayXPCMessage interface {
	objectivec.IObject

	// Topic: Methods

	Finish()
	HandleError(error_ objectivec.IObject)
	HandleReplyError(reply objectivec.IObject, error_ objectivec.IObject)
	Request() IGTMLReplayRequest
	SetRequest(value IGTMLReplayRequest)
	Send(send objectivec.IObject)
	SendWithReplyStreamIdRawReplyHandler(send objectivec.IObject, id uint64, handler VoidHandler)
	SerializeRequest()
	Token() IGTMLReplayToken
	SetToken(value IGTMLReplayToken)
	InitWithRequestCompletionHandlerResponseServiceSelectorName(request objectivec.IObject, handler ErrorHandler, response objectivec.IObject, service objectivec.IObject, name string) GTMLReplayXPCMessage
}

// Init initializes the instance.
func (g GTMLReplayXPCMessage) Init() GTMLReplayXPCMessage {
	rv := objc.SendIfResponds[GTMLReplayXPCMessage](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTMLReplayXPCMessage) Autorelease() GTMLReplayXPCMessage {
	rv := objc.SendIfResponds[GTMLReplayXPCMessage](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTMLReplayXPCMessage creates a new GTMLReplayXPCMessage instance.
func NewGTMLReplayXPCMessage() GTMLReplayXPCMessage {
	class := getGTMLReplayXPCMessageClass()
	rv := objc.SendIfResponds[GTMLReplayXPCMessage](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTMLReplayXPCMessage) Finish() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("finish"))
}
func (g GTMLReplayXPCMessage) HandleError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handleError:"), error_)
}
func (g GTMLReplayXPCMessage) HandleReplyError(reply objectivec.IObject, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("handleReply:error:"), reply, error_)
}
func (g GTMLReplayXPCMessage) Send(send objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("send:"), send)
}
func (g GTMLReplayXPCMessage) SendWithReplyStreamIdRawReplyHandler(send objectivec.IObject, id uint64, handler VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(handler)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("send:withReplyStreamId:rawReplyHandler:"), send, id, _block2)
}
func (g GTMLReplayXPCMessage) SerializeRequest() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("serializeRequest"))
}
func (g GTMLReplayXPCMessage) InitWithRequestCompletionHandlerResponseServiceSelectorName(request objectivec.IObject, handler ErrorHandler, response objectivec.IObject, service objectivec.IObject, name string) GTMLReplayXPCMessage {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[GTMLReplayXPCMessage](g.ID, objc.Sel("initWithRequest:completionHandler:response:service:selectorName:"), request, _block1, response, service, unsafe.Pointer(unsafe.StringData(name+"\x00")))
	return rv
}

func (g GTMLReplayXPCMessage) Request() IGTMLReplayRequest {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("request"))
	return GTMLReplayRequestFromID(objc.ID(rv))
}
func (g GTMLReplayXPCMessage) SetRequest(value IGTMLReplayRequest) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRequest:"), value)
}
func (g GTMLReplayXPCMessage) Token() IGTMLReplayToken {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("token"))
	return GTMLReplayTokenFromID(objc.ID(rv))
}
func (g GTMLReplayXPCMessage) SetToken(value IGTMLReplayToken) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setToken:"), value)
}

// SendWithReplyStreamIdRawReplyHandlerSync is a synchronous wrapper around [GTMLReplayXPCMessage.SendWithReplyStreamIdRawReplyHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTMLReplayXPCMessage) SendWithReplyStreamIdRawReplyHandlerSync(ctx context.Context, send objectivec.IObject, id uint64) error {
	done := objcresult.New(func(*struct{}) {})
	g.SendWithReplyStreamIdRawReplyHandler(send, id, func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
