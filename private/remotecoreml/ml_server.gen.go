// Code generated from Apple documentation for remotecoreml. DO NOT EDIT.

package remotecoreml

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [MLServer] class.
var (
	_MLServerClass     MLServerClass
	_MLServerClassOnce sync.Once
)

func getMLServerClass() MLServerClass {
	_MLServerClassOnce.Do(func() {
		_MLServerClass = MLServerClass{class: objc.GetClass("_MLServer")}
	})
	return _MLServerClass
}

// GetMLServerClass returns the class object for _MLServer.
func GetMLServerClass() MLServerClass {
	return getMLServerClass()
}

type MLServerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (mc MLServerClass) Class() objc.Class {
	return mc.class
}

// Alloc allocates memory for a new instance of the class.
func (mc MLServerClass) Alloc() MLServer {
	rv := objc.SendIfResponds[MLServer](objc.ID(mc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [MLServer.DoReceiveContextIsCompleteError]
//   - [MLServer.NwObj]
//   - [MLServer.NwOptions]
//   - [MLServer.Packet]
//   - [MLServer.Q]
//   - [MLServer.SetLoadCommand]
//   - [MLServer.SetLoadFunction]
//   - [MLServer.SetPredictCommand]
//   - [MLServer.SetPredictFunction]
//   - [MLServer.SetTextCommand]
//   - [MLServer.SetTextFunction]
//   - [MLServer.SetUnLoadCommand]
//   - [MLServer.SetUnLoadFunction]
//   - [MLServer.Start]
//   - [MLServer.Stop]
//   - [MLServer.InitWithOptions]
type MLServer struct {
	objectivec.Object
}

// MLServerFromID constructs a [MLServer] from an objc.ID.
func MLServerFromID(id objc.ID) MLServer {
	return MLServer{objectivec.Object{ID: id}}
}

// Ensure MLServer implements IMLServer.
var _ IMLServer = MLServer{}

// An interface definition for the [MLServer] class.
//
// # Methods
//
//   - [IMLServer.DoReceiveContextIsCompleteError]
//   - [IMLServer.NwObj]
//   - [IMLServer.NwOptions]
//   - [IMLServer.Packet]
//   - [IMLServer.Q]
//   - [IMLServer.SetLoadCommand]
//   - [IMLServer.SetLoadFunction]
//   - [IMLServer.SetPredictCommand]
//   - [IMLServer.SetPredictFunction]
//   - [IMLServer.SetTextCommand]
//   - [IMLServer.SetTextFunction]
//   - [IMLServer.SetUnLoadCommand]
//   - [IMLServer.SetUnLoadFunction]
//   - [IMLServer.Start]
//   - [IMLServer.Stop]
//   - [IMLServer.InitWithOptions]
type IMLServer interface {
	objectivec.IObject

	// Topic: Methods

	DoReceiveContextIsCompleteError(receive objectivec.IObject, context objectivec.IObject, complete bool, error_ objectivec.IObject)
	NwObj() IMLNetworking
	NwOptions() uint
	Packet() IMLNetworkPacket
	Q() objectivec.Object
	SetLoadCommand(command VoidHandler)
	SetLoadFunction(function VoidHandler)
	SetPredictCommand(command VoidHandler)
	SetPredictFunction(function VoidHandler)
	SetTextCommand(command VoidHandler)
	SetTextFunction(function VoidHandler)
	SetUnLoadCommand(command VoidHandler)
	SetUnLoadFunction(function VoidHandler)
	Start()
	Stop()
	InitWithOptions(options objectivec.IObject) MLServer
}

// Init initializes the instance.
func (m MLServer) Init() MLServer {
	rv := objc.SendIfResponds[MLServer](m.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (m MLServer) Autorelease() MLServer {
	rv := objc.SendIfResponds[MLServer](m.ID, objc.Sel("autorelease"))
	return rv
}

// NewMLServer creates a new MLServer instance.
func NewMLServer() MLServer {
	class := getMLServerClass()
	rv := objc.SendIfResponds[MLServer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewMLServerWithOptions(options objectivec.IObject) MLServer {
	instance := getMLServerClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithOptions:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return MLServer{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithOptions:"), options)
	return MLServerFromID(rv)
}

func (m MLServer) DoReceiveContextIsCompleteError(receive objectivec.IObject, context objectivec.IObject, complete bool, error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("doReceive:context:isComplete:error:"), receive, context, complete, error_)
}
func (m MLServer) SetLoadCommand(command VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(command)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLoadCommand:"), _block0)
}
func (m MLServer) SetLoadFunction(function VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(function)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setLoadFunction:"), _block0)
}
func (m MLServer) SetPredictCommand(command VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(command)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPredictCommand:"), _block0)
}
func (m MLServer) SetPredictFunction(function VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(function)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setPredictFunction:"), _block0)
}
func (m MLServer) SetTextCommand(command VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(command)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTextCommand:"), _block0)
}
func (m MLServer) SetTextFunction(function VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(function)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setTextFunction:"), _block0)
}
func (m MLServer) SetUnLoadCommand(command VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(command)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUnLoadCommand:"), _block0)
}
func (m MLServer) SetUnLoadFunction(function VoidHandler) {
	_block0, _cleanup0 := NewVoidBlock(function)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("setUnLoadFunction:"), _block0)
}
func (m MLServer) Start() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("start"))
}
func (m MLServer) Stop() {
	objc.SendIfResponds[struct{}](m.ID, objc.Sel("stop"))
}
func (m MLServer) InitWithOptions(options objectivec.IObject) MLServer {
	rv := objc.SendIfResponds[MLServer](m.ID, objc.Sel("initWithOptions:"), options)
	return rv
}

func (m MLServer) NwObj() IMLNetworking {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("nwObj"))
	return MLNetworkingFromID(objc.ID(rv))
}
func (m MLServer) NwOptions() uint {
	rv := objc.SendIfResponds[uint](m.ID, objc.Sel("nwOptions"))
	return rv
}
func (m MLServer) Packet() IMLNetworkPacket {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("packet"))
	return MLNetworkPacketFromID(objc.ID(rv))
}
func (m MLServer) Q() objectivec.Object {
	rv := objc.SendIfResponds[objc.ID](m.ID, objc.Sel("q"))
	return objectivec.ObjectFromID(objc.ID(rv))
}

// SetLoadCommandSync is a synchronous wrapper around [MLServer.SetLoadCommand].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetLoadCommandSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetLoadCommand(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetLoadFunctionSync is a synchronous wrapper around [MLServer.SetLoadFunction].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetLoadFunctionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetLoadFunction(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetPredictCommandSync is a synchronous wrapper around [MLServer.SetPredictCommand].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetPredictCommandSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetPredictCommand(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetPredictFunctionSync is a synchronous wrapper around [MLServer.SetPredictFunction].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetPredictFunctionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetPredictFunction(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetTextCommandSync is a synchronous wrapper around [MLServer.SetTextCommand].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetTextCommandSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetTextCommand(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetTextFunctionSync is a synchronous wrapper around [MLServer.SetTextFunction].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetTextFunctionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetTextFunction(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetUnLoadCommandSync is a synchronous wrapper around [MLServer.SetUnLoadCommand].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetUnLoadCommandSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetUnLoadCommand(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}

// SetUnLoadFunctionSync is a synchronous wrapper around [MLServer.SetUnLoadFunction].
// It blocks until the completion handler fires or the context is cancelled.
func (m MLServer) SetUnLoadFunctionSync(ctx context.Context) error {
	done := objcresult.New(func(*struct{}) {})
	m.SetUnLoadFunction(func() {
		done.Deliver(&struct{}{})
	})
	_, _err := done.Wait(ctx, nil)
	return _err
}
