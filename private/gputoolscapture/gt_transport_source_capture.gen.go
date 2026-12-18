// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTransportSourceCapture] class.
var (
	_GTTransportSourceCaptureClass     GTTransportSourceCaptureClass
	_GTTransportSourceCaptureClassOnce sync.Once
)

func getGTTransportSourceCaptureClass() GTTransportSourceCaptureClass {
	_GTTransportSourceCaptureClassOnce.Do(func() {
		_GTTransportSourceCaptureClass = GTTransportSourceCaptureClass{class: objc.GetClass("GTTransportSource_capture")}
	})
	return _GTTransportSourceCaptureClass
}

// GetGTTransportSourceCaptureClass returns the class object for GTTransportSource_capture.
func GetGTTransportSourceCaptureClass() GTTransportSourceCaptureClass {
	return getGTTransportSourceCaptureClass()
}

type GTTransportSourceCaptureClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTransportSourceCaptureClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTransportSourceCaptureClass) Alloc() GTTransportSourceCapture {
	rv := objc.SendIfResponds[GTTransportSourceCapture](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTransportSourceCapture._callCancellationHandler]
//   - [GTTransportSourceCapture._callRegistrationHandler]
//   - [GTTransportSourceCapture._cancel]
//   - [GTTransportSourceCapture._dispatch]
//   - [GTTransportSourceCapture._initWithQueueTransport]
//   - [GTTransportSourceCapture._register]
//   - [GTTransportSourceCapture.Cancel]
//   - [GTTransportSourceCapture.CancellationHandler]
//   - [GTTransportSourceCapture.Cancelled]
//   - [GTTransportSourceCapture.Resume]
//   - [GTTransportSourceCapture.SetCancellationHandler]
//   - [GTTransportSourceCapture.SetMessageHandler]
//   - [GTTransportSourceCapture.SetRegistrationHandler]
//   - [GTTransportSourceCapture.Suspend]
type GTTransportSourceCapture struct {
	objectivec.Object
}

// GTTransportSourceCaptureFromID constructs a [GTTransportSourceCapture] from an objc.ID.
func GTTransportSourceCaptureFromID(id objc.ID) GTTransportSourceCapture {
	return GTTransportSourceCapture{objectivec.Object{ID: id}}
}

// GTTransportSource_captureFromID is an alias for [GTTransportSourceCaptureFromID] for cross-framework compatibility.
func GTTransportSource_captureFromID(id objc.ID) GTTransportSourceCapture {
	return GTTransportSourceCaptureFromID(id)
}

// Ensure GTTransportSourceCapture implements IGTTransportSourceCapture.
var _ IGTTransportSourceCapture = GTTransportSourceCapture{}

// An interface definition for the [GTTransportSourceCapture] class.
//
// # Methods
//
//   - [IGTTransportSourceCapture._callCancellationHandler]
//   - [IGTTransportSourceCapture._callRegistrationHandler]
//   - [IGTTransportSourceCapture._cancel]
//   - [IGTTransportSourceCapture._dispatch]
//   - [IGTTransportSourceCapture._initWithQueueTransport]
//   - [IGTTransportSourceCapture._register]
//   - [IGTTransportSourceCapture.Cancel]
//   - [IGTTransportSourceCapture.CancellationHandler]
//   - [IGTTransportSourceCapture.Cancelled]
//   - [IGTTransportSourceCapture.Resume]
//   - [IGTTransportSourceCapture.SetCancellationHandler]
//   - [IGTTransportSourceCapture.SetMessageHandler]
//   - [IGTTransportSourceCapture.SetRegistrationHandler]
//   - [IGTTransportSourceCapture.Suspend]
type IGTTransportSourceCapture interface {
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
func (g GTTransportSourceCapture) Init() GTTransportSourceCapture {
	rv := objc.SendIfResponds[GTTransportSourceCapture](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTransportSourceCapture) Autorelease() GTTransportSourceCapture {
	rv := objc.SendIfResponds[GTTransportSourceCapture](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTransportSourceCapture creates a new GTTransportSourceCapture instance.
func NewGTTransportSourceCapture() GTTransportSourceCapture {
	class := getGTTransportSourceCaptureClass()
	rv := objc.SendIfResponds[GTTransportSourceCapture](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func (g GTTransportSourceCapture) _callCancellationHandler() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_callCancellationHandler"))
}

// CallCancellationHandler is an exported wrapper for the private method _callCancellationHandler.
func (g GTTransportSourceCapture) CallCancellationHandler() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_callCancellationHandler")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callCancellationHandler"}
		return err
	}
	g._callCancellationHandler()
	return nil
}

// CanCallCancellationHandler reports whether the receiver responds to the private selector _callCancellationHandler.
func (g GTTransportSourceCapture) CanCallCancellationHandler() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_callCancellationHandler"))
}
func (g GTTransportSourceCapture) _callRegistrationHandler() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_callRegistrationHandler"))
}

// CallRegistrationHandler is an exported wrapper for the private method _callRegistrationHandler.
func (g GTTransportSourceCapture) CallRegistrationHandler() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_callRegistrationHandler")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_callRegistrationHandler"}
		return err
	}
	g._callRegistrationHandler()
	return nil
}

// CanCallRegistrationHandler reports whether the receiver responds to the private selector _callRegistrationHandler.
func (g GTTransportSourceCapture) CanCallRegistrationHandler() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_callRegistrationHandler"))
}
func (g GTTransportSourceCapture) _cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_cancel"))
}
func (g GTTransportSourceCapture) _dispatch(_dispatch objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_dispatch:"), _dispatch)
}

// Dispatch is an exported wrapper for the private method _dispatch.
func (g GTTransportSourceCapture) Dispatch(_dispatch objectivec.IObject) error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_dispatch:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_dispatch:"}
		return err
	}
	g._dispatch(_dispatch)
	return nil
}

// CanDispatch reports whether the receiver responds to the private selector _dispatch:.
func (g GTTransportSourceCapture) CanDispatch() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_dispatch:"))
}
func (g GTTransportSourceCapture) _initWithQueueTransport(queue objectivec.IObject, transport objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("_initWithQueue:transport:"), queue, transport)
	return objectivec.Object{ID: rv}
}

// InitWithQueueTransport is an exported wrapper for the private method _initWithQueueTransport.
func (g GTTransportSourceCapture) InitWithQueueTransport(queue objectivec.IObject, transport objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_initWithQueue:transport:")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_initWithQueue:transport:"}
		return nil, err
	}
	return g._initWithQueueTransport(queue, transport), nil
}

// CanInitWithQueueTransport reports whether the receiver responds to the private selector _initWithQueue:transport:.
func (g GTTransportSourceCapture) CanInitWithQueueTransport() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_initWithQueue:transport:"))
}
func (g GTTransportSourceCapture) _register() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("_register"))
}

// Register is an exported wrapper for the private method _register.
func (g GTTransportSourceCapture) Register() error {
	if !objc.RespondsToSelector(g.ID, objc.Sel("_register")) {
		err := &objc.UnrecognizedSelectorError{Selector: "_register"}
		return err
	}
	g._register()
	return nil
}

// CanRegister reports whether the receiver responds to the private selector _register.
func (g GTTransportSourceCapture) CanRegister() bool {
	return objc.RespondsToSelector(g.ID, objc.Sel("_register"))
}
func (g GTTransportSourceCapture) Cancel() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancel"))
}
func (g GTTransportSourceCapture) CancellationHandler() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("cancellationHandler"))
}
func (g GTTransportSourceCapture) Cancelled() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("cancelled"))
	return rv
}
func (g GTTransportSourceCapture) Resume() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("resume"))
}
func (g GTTransportSourceCapture) SetCancellationHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setCancellationHandler:"), _block0)
}
func (g GTTransportSourceCapture) SetMessageHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setMessageHandler:"), _block0)
}
func (g GTTransportSourceCapture) SetRegistrationHandler(handler VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setRegistrationHandler:"), _block0)
}
func (g GTTransportSourceCapture) Suspend() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("suspend"))
}

// SetCancellationHandlerSync is a synchronous wrapper around [GTTransportSourceCapture.SetCancellationHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportSourceCapture) SetCancellationHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetCancellationHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetMessageHandlerSync is a synchronous wrapper around [GTTransportSourceCapture.SetMessageHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportSourceCapture) SetMessageHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetMessageHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetRegistrationHandlerSync is a synchronous wrapper around [GTTransportSourceCapture.SetRegistrationHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTTransportSourceCapture) SetRegistrationHandlerSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	g.SetRegistrationHandler(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
