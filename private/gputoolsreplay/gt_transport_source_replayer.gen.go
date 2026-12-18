// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportSourceReplayer] class.
var (
	_GTTransportSourceReplayerClass     GTTransportSourceReplayerClass
	_GTTransportSourceReplayerClassOnce sync.Once
)

func getGTTransportSourceReplayerClass() GTTransportSourceReplayerClass {
	_GTTransportSourceReplayerClassOnce.Do(func() {
		_GTTransportSourceReplayerClass = GTTransportSourceReplayerClass{class: objc.GetClass("GTTransportSource_replayer")}
	})
	return _GTTransportSourceReplayerClass
}

// GetGTTransportSourceReplayerClass returns the class object for GTTransportSource_replayer.
func GetGTTransportSourceReplayerClass() GTTransportSourceReplayerClass {
	return getGTTransportSourceReplayerClass()
}

type GTTransportSourceReplayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportSourceReplayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportSourceReplayerClass) Alloc() GTTransportSourceReplayer {
	rv := objc.SendIfResponds[GTTransportSourceReplayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportSourceReplayer._callCancellationHandler]
//   - [GTTransportSourceReplayer._callRegistrationHandler]
//   - [GTTransportSourceReplayer._cancel]
//   - [GTTransportSourceReplayer._dispatch]
//   - [GTTransportSourceReplayer._initWithQueueTransport]
//   - [GTTransportSourceReplayer._register]
//   - [GTTransportSourceReplayer.Cancel]
//   - [GTTransportSourceReplayer.CancellationHandler]
//   - [GTTransportSourceReplayer.Cancelled]
//   - [GTTransportSourceReplayer.Resume]
//   - [GTTransportSourceReplayer.SetCancellationHandler]
//   - [GTTransportSourceReplayer.SetMessageHandler]
//   - [GTTransportSourceReplayer.SetRegistrationHandler]
//   - [GTTransportSourceReplayer.Suspend]
type GTTransportSourceReplayer struct {
	objectivec.Object
}

// GTTransportSourceReplayerFromID constructs a [GTTransportSourceReplayer] from an objc.ID.
func GTTransportSourceReplayerFromID(id objc.ID) GTTransportSourceReplayer {
	return GTTransportSourceReplayer{objectivec.Object{ID: id}}
}

// GTTransportSource_replayerFromID is an alias for [GTTransportSourceReplayerFromID] for cross-framework compatibility.
func GTTransportSource_replayerFromID(id objc.ID) GTTransportSourceReplayer {
	return GTTransportSourceReplayerFromID(id)
}

// Ensure GTTransportSourceReplayer implements IGTTransportSourceReplayer.
var _ IGTTransportSourceReplayer = GTTransportSourceReplayer{}

// An interface definition for the [GTTransportSourceReplayer] class.
//
// # Methods
//
//   - [IGTTransportSourceReplayer._callCancellationHandler]
//   - [IGTTransportSourceReplayer._callRegistrationHandler]
//   - [IGTTransportSourceReplayer._cancel]
//   - [IGTTransportSourceReplayer._dispatch]
//   - [IGTTransportSourceReplayer._initWithQueueTransport]
//   - [IGTTransportSourceReplayer._register]
//   - [IGTTransportSourceReplayer.Cancel]
//   - [IGTTransportSourceReplayer.CancellationHandler]
//   - [IGTTransportSourceReplayer.Cancelled]
//   - [IGTTransportSourceReplayer.Resume]
//   - [IGTTransportSourceReplayer.SetCancellationHandler]
//   - [IGTTransportSourceReplayer.SetMessageHandler]
//   - [IGTTransportSourceReplayer.SetRegistrationHandler]
//   - [IGTTransportSourceReplayer.Suspend]
type IGTTransportSourceReplayer interface {
	objectivec.IObject

	// Topic: Methods

	_callCancellationHandler()
	_callRegistrationHandler()
	_cancel()
	_dispatch(_dispatch objectivec.IObject)
	_initWithQueueTransport(queue objectivec.IObject, transport objectivec.IObject) objectivec.IObject
	_register()
	Cancel()
	CancellationHandler()
	Cancelled() bool
	Resume()
	SetCancellationHandler(handler VoidHandler)
	SetMessageHandler(handler VoidHandler)
	SetRegistrationHandler(handler VoidHandler)
	Suspend()
}

// Init initializes the instance.
func (g GTTransportSourceReplayer) Init() GTTransportSourceReplayer {
	rv := objc.SendIfResponds[GTTransportSourceReplayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportSourceReplayer) Autorelease() GTTransportSourceReplayer {
	rv := objc.SendIfResponds[GTTransportSourceReplayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportSourceReplayer creates a new GTTransportSourceReplayer instance.
func NewGTTransportSourceReplayer() GTTransportSourceReplayer {
	class := getGTTransportSourceReplayerClass()
	rv := objc.SendIfResponds[GTTransportSourceReplayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTransportSourceReplayer) _callCancellationHandler() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_callCancellationHandler"))
}

// CallCancellationHandler is an exported wrapper for the private method _callCancellationHandler.
func (g GTTransportSourceReplayer) CallCancellationHandler() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_callCancellationHandler")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callCancellationHandler"}
		return err
	}
	g._callCancellationHandler()
	return nil
}

// CanCallCancellationHandler reports whether the receiver responds to the private selector _callCancellationHandler.
func (g GTTransportSourceReplayer) CanCallCancellationHandler() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_callCancellationHandler"))
}
func (g GTTransportSourceReplayer) _callRegistrationHandler() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_callRegistrationHandler"))
}

// CallRegistrationHandler is an exported wrapper for the private method _callRegistrationHandler.
func (g GTTransportSourceReplayer) CallRegistrationHandler() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_callRegistrationHandler")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callRegistrationHandler"}
		return err
	}
	g._callRegistrationHandler()
	return nil
}

// CanCallRegistrationHandler reports whether the receiver responds to the private selector _callRegistrationHandler.
func (g GTTransportSourceReplayer) CanCallRegistrationHandler() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_callRegistrationHandler"))
}
func (g GTTransportSourceReplayer) _cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_cancel"))
}
func (g GTTransportSourceReplayer) _dispatch(_dispatch objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dispatch:"), _dispatch)
}

// Dispatch is an exported wrapper for the private method _dispatch.
func (g GTTransportSourceReplayer) Dispatch(_dispatch objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dispatch:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dispatch:"}
		return err
	}
	g._dispatch(_dispatch)
	return nil
}

// CanDispatch reports whether the receiver responds to the private selector _dispatch:.
func (g GTTransportSourceReplayer) CanDispatch() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dispatch:"))
}
func (g GTTransportSourceReplayer) _initWithQueueTransport(queue objectivec.IObject, transport objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_initWithQueue:transport:"), queue, transport)
	return objectivec.Object{ID: rv}
}

// InitWithQueueTransport is an exported wrapper for the private method _initWithQueueTransport.
func (g GTTransportSourceReplayer) InitWithQueueTransport(queue objectivec.IObject, transport objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initWithQueue:transport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithQueue:transport:"}
		return nil, err
	}
	return g._initWithQueueTransport(queue, transport), nil
}

// CanInitWithQueueTransport reports whether the receiver responds to the private selector _initWithQueue:transport:.
func (g GTTransportSourceReplayer) CanInitWithQueueTransport() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initWithQueue:transport:"))
}
func (g GTTransportSourceReplayer) _register() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_register"))
}

// Register is an exported wrapper for the private method _register.
func (g GTTransportSourceReplayer) Register() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_register")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_register"}
		return err
	}
	g._register()
	return nil
}

// CanRegister reports whether the receiver responds to the private selector _register.
func (g GTTransportSourceReplayer) CanRegister() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_register"))
}
func (g GTTransportSourceReplayer) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GTTransportSourceReplayer) CancellationHandler() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancellationHandler"))
}
func (g GTTransportSourceReplayer) Cancelled() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cancelled"))
	return rv
}
func (g GTTransportSourceReplayer) Resume() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resume"))
}
func (g GTTransportSourceReplayer) SetCancellationHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCancellationHandler:"), _block0)
}
func (g GTTransportSourceReplayer) SetMessageHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMessageHandler:"), _block0)
}
func (g GTTransportSourceReplayer) SetRegistrationHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRegistrationHandler:"), _block0)
}
func (g GTTransportSourceReplayer) Suspend() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("suspend"))
}

// SetCancellationHandlerSync is a synchronous wrapper around [GTTransportSourceReplayer.SetCancellationHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportSourceReplayer) SetCancellationHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetCancellationHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetMessageHandlerSync is a synchronous wrapper around [GTTransportSourceReplayer.SetMessageHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportSourceReplayer) SetMessageHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetMessageHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRegistrationHandlerSync is a synchronous wrapper around [GTTransportSourceReplayer.SetRegistrationHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportSourceReplayer) SetRegistrationHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetRegistrationHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
