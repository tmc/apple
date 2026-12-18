// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDebugServiceXPCProxy] class.
var (
	_GTDebugServiceXPCProxyClass     GTDebugServiceXPCProxyClass
	_GTDebugServiceXPCProxyClassOnce sync.Once
)

func getGTDebugServiceXPCProxyClass() GTDebugServiceXPCProxyClass {
	_GTDebugServiceXPCProxyClassOnce.Do(func() {
		_GTDebugServiceXPCProxyClass = GTDebugServiceXPCProxyClass{class: objc.GetClass("GTDebugServiceXPCProxy")}
	})
	return _GTDebugServiceXPCProxyClass
}

// GetGTDebugServiceXPCProxyClass returns the class object for GTDebugServiceXPCProxy.
func GetGTDebugServiceXPCProxyClass() GTDebugServiceXPCProxyClass {
	return getGTDebugServiceXPCProxyClass()
}

type GTDebugServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDebugServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDebugServiceXPCProxyClass) Alloc() GTDebugServiceXPCProxy {
	rv := objc.SendIfResponds[GTDebugServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDebugServiceXPCProxy.CompleteURL]
//   - [GTDebugServiceXPCProxy.DeregisterObserver]
//   - [GTDebugServiceXPCProxy.FetchCompletionHandler]
//   - [GTDebugServiceXPCProxy.Find]
//   - [GTDebugServiceXPCProxy.Go]
//   - [GTDebugServiceXPCProxy.Info]
//   - [GTDebugServiceXPCProxy.List]
//   - [GTDebugServiceXPCProxy.LoadTraceProgressHandlerCompletionHandler]
//   - [GTDebugServiceXPCProxy.ProfileEmbed]
//   - [GTDebugServiceXPCProxy.ProfileListSessions]
//   - [GTDebugServiceXPCProxy.ProfileLoad]
//   - [GTDebugServiceXPCProxy.ProfileRun]
//   - [GTDebugServiceXPCProxy.RegisterObserver]
//   - [GTDebugServiceXPCProxy.SessionStatus]
//   - [GTDebugServiceXPCProxy.SetAnchorPID]
//   - [GTDebugServiceXPCProxy.SetIdleTimeout]
//   - [GTDebugServiceXPCProxy.Terminate]
//   - [GTDebugServiceXPCProxy.InitWithConnectionServiceInfo]
//   - [GTDebugServiceXPCProxy.DebugDescription]
//   - [GTDebugServiceXPCProxy.Description]
//   - [GTDebugServiceXPCProxy.Hash]
//   - [GTDebugServiceXPCProxy.Superclass]
type GTDebugServiceXPCProxy struct {
	objectivec.Object
}

// GTDebugServiceXPCProxyFromID constructs a [GTDebugServiceXPCProxy] from an objc.ID.
func GTDebugServiceXPCProxyFromID(id objc.ID) GTDebugServiceXPCProxy {
	return GTDebugServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTDebugServiceXPCProxy implements IGTDebugServiceXPCProxy.
var _ IGTDebugServiceXPCProxy = GTDebugServiceXPCProxy{}

// An interface definition for the [GTDebugServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTDebugServiceXPCProxy.CompleteURL]
//   - [IGTDebugServiceXPCProxy.DeregisterObserver]
//   - [IGTDebugServiceXPCProxy.FetchCompletionHandler]
//   - [IGTDebugServiceXPCProxy.Find]
//   - [IGTDebugServiceXPCProxy.Go]
//   - [IGTDebugServiceXPCProxy.Info]
//   - [IGTDebugServiceXPCProxy.List]
//   - [IGTDebugServiceXPCProxy.LoadTraceProgressHandlerCompletionHandler]
//   - [IGTDebugServiceXPCProxy.ProfileEmbed]
//   - [IGTDebugServiceXPCProxy.ProfileListSessions]
//   - [IGTDebugServiceXPCProxy.ProfileLoad]
//   - [IGTDebugServiceXPCProxy.ProfileRun]
//   - [IGTDebugServiceXPCProxy.RegisterObserver]
//   - [IGTDebugServiceXPCProxy.SessionStatus]
//   - [IGTDebugServiceXPCProxy.SetAnchorPID]
//   - [IGTDebugServiceXPCProxy.SetIdleTimeout]
//   - [IGTDebugServiceXPCProxy.Terminate]
//   - [IGTDebugServiceXPCProxy.InitWithConnectionServiceInfo]
//   - [IGTDebugServiceXPCProxy.DebugDescription]
//   - [IGTDebugServiceXPCProxy.Description]
//   - [IGTDebugServiceXPCProxy.Hash]
//   - [IGTDebugServiceXPCProxy.Superclass]
type IGTDebugServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	CompleteURL(url foundation.NSURL) objectivec.IObject
	DeregisterObserver(observer uint64)
	FetchCompletionHandler(fetch objectivec.IObject, handler ErrorHandler)
	Find(find objectivec.IObject) objectivec.IObject
	Go(go_ objectivec.IObject) objectivec.IObject
	Info(info objectivec.IObject) objectivec.IObject
	List(list objectivec.IObject) objectivec.IObject
	LoadTraceProgressHandlerCompletionHandler(trace objectivec.IObject, handler ErrorHandler, handler2 ErrorHandler)
	ProfileEmbed() objectivec.IObject
	ProfileListSessions() objectivec.IObject
	ProfileLoad(load int64)
	ProfileRun(run objectivec.IObject)
	RegisterObserver(observer objectivec.IObject) uint64
	SessionStatus() objectivec.IObject
	SetAnchorPID(pid int32)
	SetIdleTimeout(timeout float64)
	Terminate()
	InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTDebugServiceXPCProxy
	DebugDescription() string
	Description() string
	Hash() uint64
	Superclass() objc.Class
}

// Init initializes the instance.
func (g GTDebugServiceXPCProxy) Init() GTDebugServiceXPCProxy {
	rv := objc.SendIfResponds[GTDebugServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDebugServiceXPCProxy) Autorelease() GTDebugServiceXPCProxy {
	rv := objc.SendIfResponds[GTDebugServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDebugServiceXPCProxy creates a new GTDebugServiceXPCProxy instance.
func NewGTDebugServiceXPCProxy() GTDebugServiceXPCProxy {
	class := getGTDebugServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTDebugServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDebugServiceXPCProxyWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTDebugServiceXPCProxy {
	instance := getGTDebugServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:serviceInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDebugServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return GTDebugServiceXPCProxyFromID(rv)
}

func (g GTDebugServiceXPCProxy) CompleteURL(url foundation.NSURL) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("completeURL:"), url)
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTDebugServiceXPCProxy) FetchCompletionHandler(fetch objectivec.IObject, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("fetch:completionHandler:"), fetch, _block1)
}
func (g GTDebugServiceXPCProxy) Find(find objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("find:"), find)
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) Go(go_ objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("go:"), go_)
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) Info(info objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("info:"), info)
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) List(list objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("list:"), list)
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) LoadTraceProgressHandlerCompletionHandler(trace objectivec.IObject, handler ErrorHandler, handler2 ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	_block2, _cleanup2 := NewErrorBlock(handler2)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("loadTrace:progressHandler:completionHandler:"), trace, _block1, _block2)
}
func (g GTDebugServiceXPCProxy) ProfileEmbed() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("profileEmbed"))
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) ProfileListSessions() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("profileListSessions"))
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) ProfileLoad(load int64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileLoad:"), load)
}
func (g GTDebugServiceXPCProxy) ProfileRun(run objectivec.IObject) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("profileRun:"), run)
}
func (g GTDebugServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTDebugServiceXPCProxy) SessionStatus() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("sessionStatus"))
	return objectivec.Object{ID: rv}
}
func (g GTDebugServiceXPCProxy) SetAnchorPID(pid int32) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setAnchorPID:"), pid)
}
func (g GTDebugServiceXPCProxy) SetIdleTimeout(timeout float64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setIdleTimeout:"), timeout)
}
func (g GTDebugServiceXPCProxy) Terminate() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("terminate"))
}
func (g GTDebugServiceXPCProxy) InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTDebugServiceXPCProxy {
	rv := objc.SendIfResponds[GTDebugServiceXPCProxy](g.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return rv
}

func (g GTDebugServiceXPCProxy) DebugDescription() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("debugDescription"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugServiceXPCProxy) Description() string {
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("description"))
	return foundation.NSStringFromID(rv).String()
}
func (g GTDebugServiceXPCProxy) Hash() uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("hash"))
	return rv
}
func (g GTDebugServiceXPCProxy) Superclass() objc.Class {
	rv := objc.SendIfResponds[objc.Class](g.ID, objc.Sel("superclass"))
	return rv
}

// Fetch is a synchronous wrapper around [GTDebugServiceXPCProxy.FetchCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDebugServiceXPCProxy) Fetch(ctx context.Context, fetch objectivec.IObject) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.FetchCompletionHandler(fetch, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// LoadTraceProgressHandler is a synchronous wrapper around [GTDebugServiceXPCProxy.LoadTraceProgressHandlerCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDebugServiceXPCProxy) LoadTraceProgressHandler(ctx context.Context, trace objectivec.IObject, handler ErrorHandler) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.LoadTraceProgressHandlerCompletionHandler(trace, handler, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
