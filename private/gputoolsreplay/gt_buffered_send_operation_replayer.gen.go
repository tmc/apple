// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTBufferedSendOperationReplayer] class.
var (
	_GTBufferedSendOperationReplayerClass     GTBufferedSendOperationReplayerClass
	_GTBufferedSendOperationReplayerClassOnce sync.Once
)

func getGTBufferedSendOperationReplayerClass() GTBufferedSendOperationReplayerClass {
	_GTBufferedSendOperationReplayerClassOnce.Do(func() {
		_GTBufferedSendOperationReplayerClass = GTBufferedSendOperationReplayerClass{class: objc.GetClass("GTBufferedSendOperation_replayer")}
	})
	return _GTBufferedSendOperationReplayerClass
}

// GetGTBufferedSendOperationReplayerClass returns the class object for GTBufferedSendOperation_replayer.
func GetGTBufferedSendOperationReplayerClass() GTBufferedSendOperationReplayerClass {
	return getGTBufferedSendOperationReplayerClass()
}

type GTBufferedSendOperationReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTBufferedSendOperationReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTBufferedSendOperationReplayerClass) Alloc() GTBufferedSendOperationReplayer {
	rv := objc.SendIfResponds[GTBufferedSendOperationReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTBufferedSendOperationReplayer.Message]
//   - [GTBufferedSendOperationReplayer.SetMessage]
//   - [GTBufferedSendOperationReplayer.Queue]
//   - [GTBufferedSendOperationReplayer.SetQueue]
//   - [GTBufferedSendOperationReplayer.ReplyTo]
//   - [GTBufferedSendOperationReplayer.SetReplyTo]
//   - [GTBufferedSendOperationReplayer.SetReplyBlock]
//   - [GTBufferedSendOperationReplayer.Timeout]
//   - [GTBufferedSendOperationReplayer.SetTimeout]
type GTBufferedSendOperationReplayer struct {
	objectivec.Object
}

// GTBufferedSendOperationReplayerFromID constructs a [GTBufferedSendOperationReplayer] from an objc.ID.
func GTBufferedSendOperationReplayerFromID(id objc.ID) GTBufferedSendOperationReplayer {
	return GTBufferedSendOperationReplayer{objectivec.Object{ID: id}}
}

// GTBufferedSendOperation_replayerFromID is an alias for [GTBufferedSendOperationReplayerFromID] for cross-framework compatibility.
func GTBufferedSendOperation_replayerFromID(id objc.ID) GTBufferedSendOperationReplayer {
	return GTBufferedSendOperationReplayerFromID(id)
}

// Ensure GTBufferedSendOperationReplayer implements IGTBufferedSendOperationReplayer.
var _ IGTBufferedSendOperationReplayer = GTBufferedSendOperationReplayer{}

// An interface definition for the [GTBufferedSendOperationReplayer] class.
//
// # Methods
//
//   - [IGTBufferedSendOperationReplayer.Message]
//   - [IGTBufferedSendOperationReplayer.SetMessage]
//   - [IGTBufferedSendOperationReplayer.Queue]
//   - [IGTBufferedSendOperationReplayer.SetQueue]
//   - [IGTBufferedSendOperationReplayer.ReplyTo]
//   - [IGTBufferedSendOperationReplayer.SetReplyTo]
//   - [IGTBufferedSendOperationReplayer.SetReplyBlock]
//   - [IGTBufferedSendOperationReplayer.Timeout]
//   - [IGTBufferedSendOperationReplayer.SetTimeout]
type IGTBufferedSendOperationReplayer interface {
	objectivec.IObject

	// Topic: Methods

	Message() IGTTransportMessageReplayer
	SetMessage(value IGTTransportMessageReplayer)
	Queue() objectivec.Object
	SetQueue(value objectivec.Object)
	ReplyTo() IGTTransportMessageReplayer
	SetReplyTo(value IGTTransportMessageReplayer)
	SetReplyBlock(block VoidHandler)
	Timeout() uint64
	SetTimeout(value uint64)
}

// Init initializes the instance.
func (g GTBufferedSendOperationReplayer) Init() GTBufferedSendOperationReplayer {
	rv := objc.SendIfResponds[GTBufferedSendOperationReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTBufferedSendOperationReplayer) Autorelease() GTBufferedSendOperationReplayer {
	rv := objc.SendIfResponds[GTBufferedSendOperationReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTBufferedSendOperationReplayer creates a new GTBufferedSendOperationReplayer instance.
func NewGTBufferedSendOperationReplayer() GTBufferedSendOperationReplayer {
	class := getGTBufferedSendOperationReplayerClass()
	rv := objc.SendIfResponds[GTBufferedSendOperationReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

var _gtbufferedsendoperationreplayer_setreplyblock_p0_key byte

func (g GTBufferedSendOperationReplayer) SetReplyBlock(block VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(block)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReplyBlock:"), _block0)
}

func (g GTBufferedSendOperationReplayer) Message() IGTTransportMessageReplayer {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("message"))
	return GTTransportMessageReplayerFromID(objc.ID(rv))
}
func (g GTBufferedSendOperationReplayer) SetMessage(value IGTTransportMessageReplayer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMessage:"), value)
}
func (g GTBufferedSendOperationReplayer) Queue() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("queue"))
	return objectivec.ObjectFromID(objc.ID(rv))
}
func (g GTBufferedSendOperationReplayer) SetQueue(value objectivec.Object) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setQueue:"), value)
}
func (g GTBufferedSendOperationReplayer) ReplyTo() IGTTransportMessageReplayer {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("replyTo"))
	return GTTransportMessageReplayerFromID(objc.ID(rv))
}
func (g GTBufferedSendOperationReplayer) SetReplyTo(value IGTTransportMessageReplayer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setReplyTo:"), value)
}
func (g GTBufferedSendOperationReplayer) Timeout() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("timeout"))
	return rv
}
func (g GTBufferedSendOperationReplayer) SetTimeout(value uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setTimeout:"), value)
}

// SetReplyBlockSync is a synchronous wrapper around [GTBufferedSendOperationReplayer.SetReplyBlock].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTBufferedSendOperationReplayer) SetReplyBlockSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetReplyBlock(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
