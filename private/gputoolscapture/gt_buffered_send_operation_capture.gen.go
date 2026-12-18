// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBufferedSendOperationCapture] class.
var (
	_GTBufferedSendOperationCaptureClass     GTBufferedSendOperationCaptureClass
	_GTBufferedSendOperationCaptureClassOnce sync.Once
)

func getGTBufferedSendOperationCaptureClass() GTBufferedSendOperationCaptureClass {
	_GTBufferedSendOperationCaptureClassOnce.Do(func() {
		_GTBufferedSendOperationCaptureClass = GTBufferedSendOperationCaptureClass{class: objc.GetClass("GTBufferedSendOperation_capture")}
	})
	return _GTBufferedSendOperationCaptureClass
}

// GetGTBufferedSendOperationCaptureClass returns the class object for GTBufferedSendOperation_capture.
func GetGTBufferedSendOperationCaptureClass() GTBufferedSendOperationCaptureClass {
	return getGTBufferedSendOperationCaptureClass()
}

type GTBufferedSendOperationCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBufferedSendOperationCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBufferedSendOperationCaptureClass) Alloc() GTBufferedSendOperationCapture {
	rv := objc.SendIfResponds[GTBufferedSendOperationCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBufferedSendOperationCapture.Message]
//   - [GTBufferedSendOperationCapture.SetMessage]
//   - [GTBufferedSendOperationCapture.Queue]
//   - [GTBufferedSendOperationCapture.SetQueue]
//   - [GTBufferedSendOperationCapture.ReplyTo]
//   - [GTBufferedSendOperationCapture.SetReplyTo]
//   - [GTBufferedSendOperationCapture.SetReplyBlock]
//   - [GTBufferedSendOperationCapture.Timeout]
//   - [GTBufferedSendOperationCapture.SetTimeout]
type GTBufferedSendOperationCapture struct {
	objectivec.Object
}

// GTBufferedSendOperationCaptureFromID constructs a [GTBufferedSendOperationCapture] from an objc.ID.
func GTBufferedSendOperationCaptureFromID(id objc.ID) GTBufferedSendOperationCapture {
	return GTBufferedSendOperationCapture{objectivec.Object{ID: id}}
}

// GTBufferedSendOperation_captureFromID is an alias for [GTBufferedSendOperationCaptureFromID] for cross-framework compatibility.
func GTBufferedSendOperation_captureFromID(id objc.ID) GTBufferedSendOperationCapture {
	return GTBufferedSendOperationCaptureFromID(id)
}

// Ensure GTBufferedSendOperationCapture implements IGTBufferedSendOperationCapture.
var _ IGTBufferedSendOperationCapture = GTBufferedSendOperationCapture{}

// An interface definition for the [GTBufferedSendOperationCapture] class.
//
// # Methods
//
//   - [IGTBufferedSendOperationCapture.Message]
//   - [IGTBufferedSendOperationCapture.SetMessage]
//   - [IGTBufferedSendOperationCapture.Queue]
//   - [IGTBufferedSendOperationCapture.SetQueue]
//   - [IGTBufferedSendOperationCapture.ReplyTo]
//   - [IGTBufferedSendOperationCapture.SetReplyTo]
//   - [IGTBufferedSendOperationCapture.SetReplyBlock]
//   - [IGTBufferedSendOperationCapture.Timeout]
//   - [IGTBufferedSendOperationCapture.SetTimeout]
type IGTBufferedSendOperationCapture interface {
	objectivec.IObject

	// Topic: Methods

	Message() IGTTransportMessageCapture
	SetMessage(value IGTTransportMessageCapture)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	ReplyTo() IGTTransportMessageCapture
	SetReplyTo(value IGTTransportMessageCapture)
	SetReplyBlock(block VoidHandler)
	Timeout() uint64
	SetTimeout(value uint64)
}

// Init initializes the instance.
func (g GTBufferedSendOperationCapture) Init() GTBufferedSendOperationCapture {
	rv := objc.SendIfResponds[GTBufferedSendOperationCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBufferedSendOperationCapture) Autorelease() GTBufferedSendOperationCapture {
	rv := objc.SendIfResponds[GTBufferedSendOperationCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBufferedSendOperationCapture creates a new GTBufferedSendOperationCapture instance.
func NewGTBufferedSendOperationCapture() GTBufferedSendOperationCapture {
	class := getGTBufferedSendOperationCaptureClass()
	rv := objc.SendIfResponds[GTBufferedSendOperationCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

var _gtbufferedsendoperationcapture_setreplyblock_p0_key byte

func (g GTBufferedSendOperationCapture) SetReplyBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReplyBlock:"), _block0)
}

func (g GTBufferedSendOperationCapture) Message() IGTTransportMessageCapture {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("message"))
	return GTTransportMessageCaptureFromID(objc.ID(rv))
}
func (g GTBufferedSendOperationCapture) SetMessage(value IGTTransportMessageCapture) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMessage:"), value)
}
func (g GTBufferedSendOperationCapture) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTBufferedSendOperationCapture) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setQueue:"), value)
}
func (g GTBufferedSendOperationCapture) ReplyTo() IGTTransportMessageCapture {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("replyTo"))
	return GTTransportMessageCaptureFromID(objc.ID(rv))
}
func (g GTBufferedSendOperationCapture) SetReplyTo(value IGTTransportMessageCapture) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReplyTo:"), value)
}
func (g GTBufferedSendOperationCapture) Timeout() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("timeout"))
	return rv
}
func (g GTBufferedSendOperationCapture) SetTimeout(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTimeout:"), value)
}

// SetReplyBlockSync is a synchronous wrapper around [GTBufferedSendOperationCapture.SetReplyBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBufferedSendOperationCapture) SetReplyBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetReplyBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
