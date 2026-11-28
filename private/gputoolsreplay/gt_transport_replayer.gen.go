// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportReplayer] class.
var (
	_GTTransportReplayerClass     GTTransportReplayerClass
	_GTTransportReplayerClassOnce sync.Once
)

func getGTTransportReplayerClass() GTTransportReplayerClass {
	_GTTransportReplayerClassOnce.Do(func() {
		_GTTransportReplayerClass = GTTransportReplayerClass{class: objc.GetClass("GTTransport_replayer")}
	})
	return _GTTransportReplayerClass
}

// GetGTTransportReplayerClass returns the class object for GTTransport_replayer.
func GetGTTransportReplayerClass() GTTransportReplayerClass {
	return getGTTransportReplayerClass()
}

type GTTransportReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportReplayerClass) Alloc() GTTransportReplayer {
	rv := objc.SendIfResponds[GTTransportReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportReplayer._activateSource]
//   - [GTTransportReplayer._cancelSource]
//   - [GTTransportReplayer._dispatchMessage]
//   - [GTTransportReplayer._handleReplyTimeoutCount]
//   - [GTTransportReplayer._invalidate]
//   - [GTTransportReplayer._nextMessageSerial]
//   - [GTTransportReplayer._packMessageError]
//   - [GTTransportReplayer._scheduleInvalidation]
//   - [GTTransportReplayer._sendMessageError]
//   - [GTTransportReplayer.Connect]
//   - [GTTransportReplayer.Connected]
//   - [GTTransportReplayer.DrainQueue]
//   - [GTTransportReplayer.Error]
//   - [GTTransportReplayer.Identifier]
//   - [GTTransportReplayer.SetIdentifier]
//   - [GTTransportReplayer.InterposerVersion]
//   - [GTTransportReplayer.SetInterposerVersion]
//   - [GTTransportReplayer.Invalid]
//   - [GTTransportReplayer.Invalidate]
//   - [GTTransportReplayer.NewSourceWithQueue]
//   - [GTTransportReplayer.PrioritizeOutgoingMessages]
//   - [GTTransportReplayer.SetPrioritizeOutgoingMessages]
//   - [GTTransportReplayer.RelayMessageError]
//   - [GTTransportReplayer.SendError]
//   - [GTTransportReplayer.SendErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SendInReplyToError]
//   - [GTTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SendNewMessageError]
//   - [GTTransportReplayer.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [GTTransportReplayer.SetTargetQueue]
//   - [GTTransportReplayer.Synchronous]
//   - [GTTransportReplayer.SetSynchronous]
//   - [GTTransportReplayer.Url]
type GTTransportReplayer struct {
	objectivec.Object
}

// GTTransportReplayerFromID constructs a [GTTransportReplayer] from an objc.ID.
func GTTransportReplayerFromID(id objc.ID) GTTransportReplayer {
	return GTTransportReplayer{objectivec.Object{ID: id}}
}

// GTTransport_replayerFromID is an alias for [GTTransportReplayerFromID] for cross-framework compatibility.
func GTTransport_replayerFromID(id objc.ID) GTTransportReplayer { return GTTransportReplayerFromID(id) }

// Ensure GTTransportReplayer implements IGTTransportReplayer.
var _ IGTTransportReplayer = GTTransportReplayer{}

// An interface definition for the [GTTransportReplayer] class.
//
// # Methods
//
//   - [IGTTransportReplayer._activateSource]
//   - [IGTTransportReplayer._cancelSource]
//   - [IGTTransportReplayer._dispatchMessage]
//   - [IGTTransportReplayer._handleReplyTimeoutCount]
//   - [IGTTransportReplayer._invalidate]
//   - [IGTTransportReplayer._nextMessageSerial]
//   - [IGTTransportReplayer._packMessageError]
//   - [IGTTransportReplayer._scheduleInvalidation]
//   - [IGTTransportReplayer._sendMessageError]
//   - [IGTTransportReplayer.Connect]
//   - [IGTTransportReplayer.Connected]
//   - [IGTTransportReplayer.DrainQueue]
//   - [IGTTransportReplayer.Error]
//   - [IGTTransportReplayer.Identifier]
//   - [IGTTransportReplayer.SetIdentifier]
//   - [IGTTransportReplayer.InterposerVersion]
//   - [IGTTransportReplayer.SetInterposerVersion]
//   - [IGTTransportReplayer.Invalid]
//   - [IGTTransportReplayer.Invalidate]
//   - [IGTTransportReplayer.NewSourceWithQueue]
//   - [IGTTransportReplayer.PrioritizeOutgoingMessages]
//   - [IGTTransportReplayer.SetPrioritizeOutgoingMessages]
//   - [IGTTransportReplayer.RelayMessageError]
//   - [IGTTransportReplayer.SendError]
//   - [IGTTransportReplayer.SendErrorReplyQueueTimeoutHandler]
//   - [IGTTransportReplayer.SendInReplyToError]
//   - [IGTTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [IGTTransportReplayer.SendNewMessageError]
//   - [IGTTransportReplayer.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [IGTTransportReplayer.SetTargetQueue]
//   - [IGTTransportReplayer.Synchronous]
//   - [IGTTransportReplayer.SetSynchronous]
//   - [IGTTransportReplayer.Url]
type IGTTransportReplayer interface {
	objectivec.IObject

	// Topic: Methods

	_activateSource(source objectivec.IObject) bool
	_cancelSource(source objectivec.IObject)
	_dispatchMessage(message objectivec.IObject)
	_handleReplyTimeoutCount(timeout uint32, count uint32)
	_invalidate()
	_nextMessageSerial() uint32
	_packMessageError(message objectivec.IObject) (bool, error)
	_scheduleInvalidation(invalidation objectivec.IObject)
	_sendMessageError(message objectivec.IObject) (int64, error)
	Connect() objectivec.IObject
	Connected() bool
	DrainQueue()
	Error() foundation.NSError
	Identifier() string
	SetIdentifier(value string)
	InterposerVersion() uint32
	SetInterposerVersion(value uint32)
	Invalid() bool
	Invalidate()
	NewSourceWithQueue(queue objectivec.IObject) objectivec.IObject
	PrioritizeOutgoingMessages() bool
	SetPrioritizeOutgoingMessages(value bool)
	RelayMessageError(message objectivec.IObject) (bool, error)
	SendError(send objectivec.IObject) (bool, error)
	SendErrorReplyQueueTimeoutHandler(send objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool
	SendInReplyToError(send objectivec.IObject, to objectivec.IObject) (bool, error)
	SendInReplyToErrorReplyQueueTimeoutHandler(send objectivec.IObject, to objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool
	SendNewMessageError(message int32) (bool, error)
	SendNewMessageErrorReplyQueueTimeoutHandler(message int32, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool
	SetTargetQueue(queue objectivec.IObject)
	Synchronous() bool
	SetSynchronous(value bool)
	Url() foundation.NSURL
}

// Init initializes the instance.
func (g GTTransportReplayer) Init() GTTransportReplayer {
	rv := objc.SendIfResponds[GTTransportReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportReplayer) Autorelease() GTTransportReplayer {
	rv := objc.SendIfResponds[GTTransportReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportReplayer creates a new GTTransportReplayer instance.
func NewGTTransportReplayer() GTTransportReplayer {
	class := getGTTransportReplayerClass()
	rv := objc.SendIfResponds[GTTransportReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTransportReplayer) _activateSource(source objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_activateSource:"), source)
	return rv
}

// ActivateSource is an exported wrapper for the private method _activateSource.
func (g GTTransportReplayer) ActivateSource(source objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_activateSource:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_activateSource:"}
		return false, err
	}
	return g._activateSource(source), nil
}

// CanActivateSource reports whether the receiver responds to the private selector _activateSource:.
func (g GTTransportReplayer) CanActivateSource() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_activateSource:"))
}
func (g GTTransportReplayer) _cancelSource(source objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_cancelSource:"), source)
}

// CancelSource is an exported wrapper for the private method _cancelSource.
func (g GTTransportReplayer) CancelSource(source objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_cancelSource:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cancelSource:"}
		return err
	}
	g._cancelSource(source)
	return nil
}

// CanCancelSource reports whether the receiver responds to the private selector _cancelSource:.
func (g GTTransportReplayer) CanCancelSource() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_cancelSource:"))
}
func (g GTTransportReplayer) _dispatchMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dispatchMessage:"), message)
}

// DispatchMessage is an exported wrapper for the private method _dispatchMessage.
func (g GTTransportReplayer) DispatchMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dispatchMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dispatchMessage:"}
		return err
	}
	g._dispatchMessage(message)
	return nil
}

// CanDispatchMessage reports whether the receiver responds to the private selector _dispatchMessage:.
func (g GTTransportReplayer) CanDispatchMessage() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dispatchMessage:"))
}
func (g GTTransportReplayer) _handleReplyTimeoutCount(timeout uint32, count uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_handleReplyTimeout:count:"), timeout, count)
}

// HandleReplyTimeoutCount is an exported wrapper for the private method _handleReplyTimeoutCount.
func (g GTTransportReplayer) HandleReplyTimeoutCount(timeout uint32, count uint32) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_handleReplyTimeout:count:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleReplyTimeout:count:"}
		return err
	}
	g._handleReplyTimeoutCount(timeout, count)
	return nil
}

// CanHandleReplyTimeoutCount reports whether the receiver responds to the private selector _handleReplyTimeout:count:.
func (g GTTransportReplayer) CanHandleReplyTimeoutCount() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_handleReplyTimeout:count:"))
}
func (g GTTransportReplayer) _invalidate() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_invalidate"))
}
func (g GTTransportReplayer) _nextMessageSerial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("_nextMessageSerial"))
	return rv
}

// NextMessageSerial is an exported wrapper for the private method _nextMessageSerial.
func (g GTTransportReplayer) NextMessageSerial() (uint32, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_nextMessageSerial")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nextMessageSerial"}
		return 0, err
	}
	return g._nextMessageSerial(), nil
}

// CanNextMessageSerial reports whether the receiver responds to the private selector _nextMessageSerial.
func (g GTTransportReplayer) CanNextMessageSerial() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_nextMessageSerial"))
}
func (g GTTransportReplayer) _packMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_packMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("_packMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}

// PackMessageError is an exported wrapper for the private method _packMessageError.
func (g GTTransportReplayer) PackMessageError(message objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_packMessage:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_packMessage:error:"}
		return false, err
	}
	return g._packMessageError(message)
}

// CanPackMessageError reports whether the receiver responds to the private selector _packMessage:error:.
func (g GTTransportReplayer) CanPackMessageError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_packMessage:error:"))
}
func (g GTTransportReplayer) _scheduleInvalidation(invalidation objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_scheduleInvalidation:"), invalidation)
}

// ScheduleInvalidation is an exported wrapper for the private method _scheduleInvalidation.
func (g GTTransportReplayer) ScheduleInvalidation(invalidation objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_scheduleInvalidation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_scheduleInvalidation:"}
		return err
	}
	g._scheduleInvalidation(invalidation)
	return nil
}

// CanScheduleInvalidation reports whether the receiver responds to the private selector _scheduleInvalidation:.
func (g GTTransportReplayer) CanScheduleInvalidation() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_scheduleInvalidation:"))
}
func (g GTTransportReplayer) _sendMessageError(message objectivec.IObject) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_sendMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SendMessageError is an exported wrapper for the private method _sendMessageError.
func (g GTTransportReplayer) SendMessageError(message objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_sendMessage:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendMessage:error:"}
		return 0, err
	}
	return g._sendMessageError(message)
}

// CanSendMessageError reports whether the receiver responds to the private selector _sendMessage:error:.
func (g GTTransportReplayer) CanSendMessageError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_sendMessage:error:"))
}
func (g GTTransportReplayer) Connect() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connect"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportReplayer) DrainQueue() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("drainQueue"))
}
func (g GTTransportReplayer) Invalidate() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("invalidate"))
}
func (g GTTransportReplayer) NewSourceWithQueue(queue objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newSourceWithQueue:"), queue)
	return objectivec.Object{ID: rv}
}
func (g GTTransportReplayer) RelayMessageError(message objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("relayMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("relayMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTTransportReplayer) SendError(send objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("send:error:"), send, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("send:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTTransportReplayer) SendErrorReplyQueueTimeoutHandler(send objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool {
	_block4, _ := NewVoidBlock(handler)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("send:error:replyQueue:timeout:handler:"), send, error_, queue, timeout, _block4)
	return rv
}
func (g GTTransportReplayer) SendInReplyToError(send objectivec.IObject, to objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("send:inReplyTo:error:"), send, to, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("send:inReplyTo:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTTransportReplayer) SendInReplyToErrorReplyQueueTimeoutHandler(send objectivec.IObject, to objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool {
	_block5, _ := NewVoidBlock(handler)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("send:inReplyTo:error:replyQueue:timeout:handler:"), send, to, error_, queue, timeout, _block5)
	return rv
}
func (g GTTransportReplayer) SendNewMessageError(message int32) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("sendNewMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("sendNewMessage:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTTransportReplayer) SendNewMessageErrorReplyQueueTimeoutHandler(message int32, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool {
	_block4, _ := NewVoidBlock(handler)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("sendNewMessage:error:replyQueue:timeout:handler:"), message, error_, queue, timeout, _block4)
	return rv
}
func (g GTTransportReplayer) SetTargetQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTargetQueue:"), queue)
}

func (g GTTransportReplayer) Connected() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("connected"))
	return rv
}
func (g GTTransportReplayer) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTTransportReplayer) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTransportReplayer) SetIdentifier(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIdentifier:"), objc.String(value))
}
func (g GTTransportReplayer) InterposerVersion() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("interposerVersion"))
	return rv
}
func (g GTTransportReplayer) SetInterposerVersion(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInterposerVersion:"), value)
}
func (g GTTransportReplayer) Invalid() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("invalid"))
	return rv
}
func (g GTTransportReplayer) PrioritizeOutgoingMessages() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("prioritizeOutgoingMessages"))
	return rv
}
func (g GTTransportReplayer) SetPrioritizeOutgoingMessages(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPrioritizeOutgoingMessages:"), value)
}
func (g GTTransportReplayer) Synchronous() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("synchronous"))
	return rv
}
func (g GTTransportReplayer) SetSynchronous(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSynchronous:"), value)
}
func (g GTTransportReplayer) Url() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("url"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SendErrorReplyQueueTimeoutHandlerSync is a synchronous wrapper around [GTTransportReplayer.SendErrorReplyQueueTimeoutHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportReplayer) SendErrorReplyQueueTimeoutHandlerSync(ctx context.Context, send objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64) error {
	done := make(chan struct{}, 1)
	g.SendErrorReplyQueueTimeoutHandler(send, error_, queue, timeout, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SendInReplyToErrorReplyQueueTimeoutHandlerSync is a synchronous wrapper around [GTTransportReplayer.SendInReplyToErrorReplyQueueTimeoutHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportReplayer) SendInReplyToErrorReplyQueueTimeoutHandlerSync(ctx context.Context, send objectivec.IObject, to objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64) error {
	done := make(chan struct{}, 1)
	g.SendInReplyToErrorReplyQueueTimeoutHandler(send, to, error_, queue, timeout, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// SendNewMessageErrorReplyQueueTimeoutHandlerSync is a synchronous wrapper around [GTTransportReplayer.SendNewMessageErrorReplyQueueTimeoutHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportReplayer) SendNewMessageErrorReplyQueueTimeoutHandlerSync(ctx context.Context, message int32, error_ *objc.ID, queue objectivec.IObject, timeout uint64) error {
	done := make(chan struct{}, 1)
	g.SendNewMessageErrorReplyQueueTimeoutHandler(message, error_, queue, timeout, func() {
		done <- struct{}{}
	})
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
