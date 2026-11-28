// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportCapture] class.
var (
	_GTTransportCaptureClass     GTTransportCaptureClass
	_GTTransportCaptureClassOnce sync.Once
)

func getGTTransportCaptureClass() GTTransportCaptureClass {
	_GTTransportCaptureClassOnce.Do(func() {
		_GTTransportCaptureClass = GTTransportCaptureClass{class: objc.GetClass("GTTransport_capture")}
	})
	return _GTTransportCaptureClass
}

// GetGTTransportCaptureClass returns the class object for GTTransport_capture.
func GetGTTransportCaptureClass() GTTransportCaptureClass {
	return getGTTransportCaptureClass()
}

type GTTransportCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportCaptureClass) Alloc() GTTransportCapture {
	rv := objc.SendIfResponds[GTTransportCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportCapture._activateSource]
//   - [GTTransportCapture._cancelSource]
//   - [GTTransportCapture._dispatchMessage]
//   - [GTTransportCapture._handleReplyTimeoutCount]
//   - [GTTransportCapture._invalidate]
//   - [GTTransportCapture._nextMessageSerial]
//   - [GTTransportCapture._packMessageError]
//   - [GTTransportCapture._scheduleInvalidation]
//   - [GTTransportCapture._sendMessageError]
//   - [GTTransportCapture.Connect]
//   - [GTTransportCapture.Connected]
//   - [GTTransportCapture.DrainQueue]
//   - [GTTransportCapture.Error]
//   - [GTTransportCapture.Identifier]
//   - [GTTransportCapture.SetIdentifier]
//   - [GTTransportCapture.InterposerVersion]
//   - [GTTransportCapture.SetInterposerVersion]
//   - [GTTransportCapture.Invalid]
//   - [GTTransportCapture.Invalidate]
//   - [GTTransportCapture.NewSourceWithQueue]
//   - [GTTransportCapture.PrioritizeOutgoingMessages]
//   - [GTTransportCapture.SetPrioritizeOutgoingMessages]
//   - [GTTransportCapture.RelayMessageError]
//   - [GTTransportCapture.SendError]
//   - [GTTransportCapture.SendErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendInReplyToError]
//   - [GTTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SendNewMessageError]
//   - [GTTransportCapture.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [GTTransportCapture.SetTargetQueue]
//   - [GTTransportCapture.Synchronous]
//   - [GTTransportCapture.SetSynchronous]
//   - [GTTransportCapture.Url]
type GTTransportCapture struct {
	objectivec.Object
}

// GTTransportCaptureFromID constructs a [GTTransportCapture] from an objc.ID.
func GTTransportCaptureFromID(id objc.ID) GTTransportCapture {
	return GTTransportCapture{objectivec.Object{ID: id}}
}

// GTTransport_captureFromID is an alias for [GTTransportCaptureFromID] for cross-framework compatibility.
func GTTransport_captureFromID(id objc.ID) GTTransportCapture { return GTTransportCaptureFromID(id) }

// Ensure GTTransportCapture implements IGTTransportCapture.
var _ IGTTransportCapture = GTTransportCapture{}

// An interface definition for the [GTTransportCapture] class.
//
// # Methods
//
//   - [IGTTransportCapture._activateSource]
//   - [IGTTransportCapture._cancelSource]
//   - [IGTTransportCapture._dispatchMessage]
//   - [IGTTransportCapture._handleReplyTimeoutCount]
//   - [IGTTransportCapture._invalidate]
//   - [IGTTransportCapture._nextMessageSerial]
//   - [IGTTransportCapture._packMessageError]
//   - [IGTTransportCapture._scheduleInvalidation]
//   - [IGTTransportCapture._sendMessageError]
//   - [IGTTransportCapture.Connect]
//   - [IGTTransportCapture.Connected]
//   - [IGTTransportCapture.DrainQueue]
//   - [IGTTransportCapture.Error]
//   - [IGTTransportCapture.Identifier]
//   - [IGTTransportCapture.SetIdentifier]
//   - [IGTTransportCapture.InterposerVersion]
//   - [IGTTransportCapture.SetInterposerVersion]
//   - [IGTTransportCapture.Invalid]
//   - [IGTTransportCapture.Invalidate]
//   - [IGTTransportCapture.NewSourceWithQueue]
//   - [IGTTransportCapture.PrioritizeOutgoingMessages]
//   - [IGTTransportCapture.SetPrioritizeOutgoingMessages]
//   - [IGTTransportCapture.RelayMessageError]
//   - [IGTTransportCapture.SendError]
//   - [IGTTransportCapture.SendErrorReplyQueueTimeoutHandler]
//   - [IGTTransportCapture.SendInReplyToError]
//   - [IGTTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler]
//   - [IGTTransportCapture.SendNewMessageError]
//   - [IGTTransportCapture.SendNewMessageErrorReplyQueueTimeoutHandler]
//   - [IGTTransportCapture.SetTargetQueue]
//   - [IGTTransportCapture.Synchronous]
//   - [IGTTransportCapture.SetSynchronous]
//   - [IGTTransportCapture.Url]
type IGTTransportCapture interface {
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
func (g GTTransportCapture) Init() GTTransportCapture {
	rv := objc.SendIfResponds[GTTransportCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportCapture) Autorelease() GTTransportCapture {
	rv := objc.SendIfResponds[GTTransportCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportCapture creates a new GTTransportCapture instance.
func NewGTTransportCapture() GTTransportCapture {
	class := getGTTransportCaptureClass()
	rv := objc.SendIfResponds[GTTransportCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTransportCapture) _activateSource(source objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("_activateSource:"), source)
	return rv
}

// ActivateSource is an exported wrapper for the private method _activateSource.
func (g GTTransportCapture) ActivateSource(source objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_activateSource:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_activateSource:"}
		return false, err
	}
	return g._activateSource(source), nil
}

// CanActivateSource reports whether the receiver responds to the private selector _activateSource:.
func (g GTTransportCapture) CanActivateSource() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_activateSource:"))
}
func (g GTTransportCapture) _cancelSource(source objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_cancelSource:"), source)
}

// CancelSource is an exported wrapper for the private method _cancelSource.
func (g GTTransportCapture) CancelSource(source objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_cancelSource:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_cancelSource:"}
		return err
	}
	g._cancelSource(source)
	return nil
}

// CanCancelSource reports whether the receiver responds to the private selector _cancelSource:.
func (g GTTransportCapture) CanCancelSource() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_cancelSource:"))
}
func (g GTTransportCapture) _dispatchMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dispatchMessage:"), message)
}

// DispatchMessage is an exported wrapper for the private method _dispatchMessage.
func (g GTTransportCapture) DispatchMessage(message objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dispatchMessage:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dispatchMessage:"}
		return err
	}
	g._dispatchMessage(message)
	return nil
}

// CanDispatchMessage reports whether the receiver responds to the private selector _dispatchMessage:.
func (g GTTransportCapture) CanDispatchMessage() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dispatchMessage:"))
}
func (g GTTransportCapture) _handleReplyTimeoutCount(timeout uint32, count uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_handleReplyTimeout:count:"), timeout, count)
}

// HandleReplyTimeoutCount is an exported wrapper for the private method _handleReplyTimeoutCount.
func (g GTTransportCapture) HandleReplyTimeoutCount(timeout uint32, count uint32) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_handleReplyTimeout:count:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_handleReplyTimeout:count:"}
		return err
	}
	g._handleReplyTimeoutCount(timeout, count)
	return nil
}

// CanHandleReplyTimeoutCount reports whether the receiver responds to the private selector _handleReplyTimeout:count:.
func (g GTTransportCapture) CanHandleReplyTimeoutCount() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_handleReplyTimeout:count:"))
}
func (g GTTransportCapture) _invalidate() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_invalidate"))
}
func (g GTTransportCapture) _nextMessageSerial() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("_nextMessageSerial"))
	return rv
}

// NextMessageSerial is an exported wrapper for the private method _nextMessageSerial.
func (g GTTransportCapture) NextMessageSerial() (uint32, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_nextMessageSerial")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_nextMessageSerial"}
		return 0, err
	}
	return g._nextMessageSerial(), nil
}

// CanNextMessageSerial reports whether the receiver responds to the private selector _nextMessageSerial.
func (g GTTransportCapture) CanNextMessageSerial() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_nextMessageSerial"))
}
func (g GTTransportCapture) _packMessageError(message objectivec.IObject) (bool, error) {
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
func (g GTTransportCapture) PackMessageError(message objectivec.IObject) (bool, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_packMessage:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_packMessage:error:"}
		return false, err
	}
	return g._packMessageError(message)
}

// CanPackMessageError reports whether the receiver responds to the private selector _packMessage:error:.
func (g GTTransportCapture) CanPackMessageError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_packMessage:error:"))
}
func (g GTTransportCapture) _scheduleInvalidation(invalidation objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_scheduleInvalidation:"), invalidation)
}

// ScheduleInvalidation is an exported wrapper for the private method _scheduleInvalidation.
func (g GTTransportCapture) ScheduleInvalidation(invalidation objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_scheduleInvalidation:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_scheduleInvalidation:"}
		return err
	}
	g._scheduleInvalidation(invalidation)
	return nil
}

// CanScheduleInvalidation reports whether the receiver responds to the private selector _scheduleInvalidation:.
func (g GTTransportCapture) CanScheduleInvalidation() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_scheduleInvalidation:"))
}
func (g GTTransportCapture) _sendMessageError(message objectivec.IObject) (int64, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[int64](g.ID, objc.Sel("_sendMessage:error:"), message, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		objc.Send[objc.ID](errorPtr, objc.Sel("retain"))
		return 0, foundation.NSErrorFrom(errorPtr)
	}
	return rv, nil

}

// SendMessageError is an exported wrapper for the private method _sendMessageError.
func (g GTTransportCapture) SendMessageError(message objectivec.IObject) (int64, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_sendMessage:error:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_sendMessage:error:"}
		return 0, err
	}
	return g._sendMessageError(message)
}

// CanSendMessageError reports whether the receiver responds to the private selector _sendMessage:error:.
func (g GTTransportCapture) CanSendMessageError() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_sendMessage:error:"))
}
func (g GTTransportCapture) Connect() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("connect"))
	return objectivec.Object{ID: rv}
}
func (g GTTransportCapture) DrainQueue() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("drainQueue"))
}
func (g GTTransportCapture) Invalidate() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("invalidate"))
}
func (g GTTransportCapture) NewSourceWithQueue(queue objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("newSourceWithQueue:"), queue)
	return objectivec.Object{ID: rv}
}
func (g GTTransportCapture) RelayMessageError(message objectivec.IObject) (bool, error) {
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
func (g GTTransportCapture) SendError(send objectivec.IObject) (bool, error) {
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
func (g GTTransportCapture) SendErrorReplyQueueTimeoutHandler(send objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool {
	_block4, _ := NewVoidBlock(handler)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("send:error:replyQueue:timeout:handler:"), send, error_, queue, timeout, _block4)
	return rv
}
func (g GTTransportCapture) SendInReplyToError(send objectivec.IObject, to objectivec.IObject) (bool, error) {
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
func (g GTTransportCapture) SendInReplyToErrorReplyQueueTimeoutHandler(send objectivec.IObject, to objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool {
	_block5, _ := NewVoidBlock(handler)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("send:inReplyTo:error:replyQueue:timeout:handler:"), send, to, error_, queue, timeout, _block5)
	return rv
}
func (g GTTransportCapture) SendNewMessageError(message int32) (bool, error) {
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
func (g GTTransportCapture) SendNewMessageErrorReplyQueueTimeoutHandler(message int32, error_ *objc.ID, queue objectivec.IObject, timeout uint64, handler VoidHandler) bool {
	_block4, _ := NewVoidBlock(handler)
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("sendNewMessage:error:replyQueue:timeout:handler:"), message, error_, queue, timeout, _block4)
	return rv
}
func (g GTTransportCapture) SetTargetQueue(queue objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTargetQueue:"), queue)
}

func (g GTTransportCapture) Connected() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("connected"))
	return rv
}
func (g GTTransportCapture) Error() foundation.NSError {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("error"))
	return foundation.NSErrorFromID(objc.ID(rv))
}
func (g GTTransportCapture) Identifier() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("identifier"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTTransportCapture) SetIdentifier(value string) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIdentifier:"), objc.String(value))
}
func (g GTTransportCapture) InterposerVersion() uint32 {
	rv := objc.SendIfResponds[uint32](g.ID, objc.Sel("interposerVersion"))
	return rv
}
func (g GTTransportCapture) SetInterposerVersion(value uint32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setInterposerVersion:"), value)
}
func (g GTTransportCapture) Invalid() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("invalid"))
	return rv
}
func (g GTTransportCapture) PrioritizeOutgoingMessages() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("prioritizeOutgoingMessages"))
	return rv
}
func (g GTTransportCapture) SetPrioritizeOutgoingMessages(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setPrioritizeOutgoingMessages:"), value)
}
func (g GTTransportCapture) Synchronous() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("synchronous"))
	return rv
}
func (g GTTransportCapture) SetSynchronous(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setSynchronous:"), value)
}
func (g GTTransportCapture) Url() foundation.NSURL {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("url"))
	return foundation.NSURLFromID(objc.ID(rv))
}

// SendErrorReplyQueueTimeoutHandlerSync is a synchronous wrapper around [GTTransportCapture.SendErrorReplyQueueTimeoutHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportCapture) SendErrorReplyQueueTimeoutHandlerSync(ctx context.Context, send objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64) error {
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

// SendInReplyToErrorReplyQueueTimeoutHandlerSync is a synchronous wrapper around [GTTransportCapture.SendInReplyToErrorReplyQueueTimeoutHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportCapture) SendInReplyToErrorReplyQueueTimeoutHandlerSync(ctx context.Context, send objectivec.IObject, to objectivec.IObject, error_ *objc.ID, queue objectivec.IObject, timeout uint64) error {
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

// SendNewMessageErrorReplyQueueTimeoutHandlerSync is a synchronous wrapper around [GTTransportCapture.SendNewMessageErrorReplyQueueTimeoutHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportCapture) SendNewMessageErrorReplyQueueTimeoutHandlerSync(ctx context.Context, message int32, error_ *objc.ID, queue objectivec.IObject, timeout uint64) error {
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
