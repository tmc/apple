// Code generated from Apple documentation for gputoolsreplay. DO NOT EDIT.

package gputoolsreplay

import (
	"sync"
	"unsafe"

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
//   - [GTTransportSourceReplayer.Suspend]
//   - [GTTransportSourceReplayer.Resume]
//   - [GTTransportSourceReplayer.Cancel]
//   - [GTTransportSourceReplayer.Cancelled]
//   - [GTTransportSourceReplayer.CancellationHandler]
//   - [GTTransportSourceReplayer.Dealloc]
//   - [GTTransportSourceReplayer._cancel]
//   - [GTTransportSourceReplayer.SetCancellationHandler]
//   - [GTTransportSourceReplayer._register]
//   - [GTTransportSourceReplayer._callCancellationHandler]
//   - [GTTransportSourceReplayer._callRegistrationHandler]
//   - [GTTransportSourceReplayer._dispatch]
//   - [GTTransportSourceReplayer._initWithQueueTransport]
//   - [GTTransportSourceReplayer.MessageHandler]
//   - [GTTransportSourceReplayer.SetMessageHandler]
//   - [GTTransportSourceReplayer.RegistrationHandler]
//   - [GTTransportSourceReplayer.SetRegistrationHandler]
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
//   - [IGTTransportSourceReplayer.Suspend]
//   - [IGTTransportSourceReplayer.Resume]
//   - [IGTTransportSourceReplayer.Cancel]
//   - [IGTTransportSourceReplayer.Cancelled]
//   - [IGTTransportSourceReplayer.CancellationHandler]
//   - [IGTTransportSourceReplayer.Dealloc]
//   - [IGTTransportSourceReplayer._cancel]
//   - [IGTTransportSourceReplayer.SetCancellationHandler]
//   - [IGTTransportSourceReplayer._register]
//   - [IGTTransportSourceReplayer._callCancellationHandler]
//   - [IGTTransportSourceReplayer._callRegistrationHandler]
//   - [IGTTransportSourceReplayer._dispatch]
//   - [IGTTransportSourceReplayer._initWithQueueTransport]
//   - [IGTTransportSourceReplayer.MessageHandler]
//   - [IGTTransportSourceReplayer.SetMessageHandler]
//   - [IGTTransportSourceReplayer.RegistrationHandler]
//   - [IGTTransportSourceReplayer.SetRegistrationHandler]
type IGTTransportSourceReplayer interface {
	objectivec.IObject

	// Topic: Methods

	Suspend()
	Resume()
	Cancel()
	Cancelled() bool
	CancellationHandler() unsafe.Pointer
	Dealloc()
	_cancel()
	SetCancellationHandler(handler unsafe.Pointer)
	_register()
	_callCancellationHandler()
	_callRegistrationHandler()
	_dispatch(_dispatch objectivec.IObject)
	_initWithQueueTransport(queue objectivec.IObject, transport objectivec.IObject) objectivec.IObject
	MessageHandler() unsafe.Pointer
	SetMessageHandler(value unsafe.Pointer)
	RegistrationHandler() unsafe.Pointer
	SetRegistrationHandler(value unsafe.Pointer)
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

func (g GTTransportSourceReplayer) Suspend() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("suspend"))
}
func (g GTTransportSourceReplayer) Resume() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("resume"))
}
func (g GTTransportSourceReplayer) Cancel() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("cancel"))
}
func (g GTTransportSourceReplayer) Cancelled() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cancelled"))
	return rv
}
func (g GTTransportSourceReplayer) CancellationHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("cancellationHandler"))
	return rv
}
func (g GTTransportSourceReplayer) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
func (g GTTransportSourceReplayer) _cancel() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_cancel"))
}
func (g GTTransportSourceReplayer) SetCancellationHandler(handler unsafe.Pointer) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("setCancellationHandler:"), handler)
}
func (g GTTransportSourceReplayer) _register() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_register"))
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
func (g GTTransportSourceReplayer) _callCancellationHandler() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_callCancellationHandler"))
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
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_callRegistrationHandler"))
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
func (g GTTransportSourceReplayer) _dispatch(_dispatch objectivec.IObject) {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_dispatch:"), _dispatch)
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

func (g GTTransportSourceReplayer) MessageHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("messageHandler"))
	return rv
}
func (g GTTransportSourceReplayer) SetMessageHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMessageHandler:"), value)
}
func (g GTTransportSourceReplayer) RegistrationHandler() unsafe.Pointer {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("registrationHandler"))
	return rv
}
func (g GTTransportSourceReplayer) SetRegistrationHandler(value unsafe.Pointer) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRegistrationHandler:"), value)
}
