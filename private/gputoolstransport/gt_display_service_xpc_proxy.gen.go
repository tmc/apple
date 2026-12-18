// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"sync"

	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTDisplayServiceXPCProxy] class.
var (
	_GTDisplayServiceXPCProxyClass     GTDisplayServiceXPCProxyClass
	_GTDisplayServiceXPCProxyClassOnce sync.Once
)

func getGTDisplayServiceXPCProxyClass() GTDisplayServiceXPCProxyClass {
	_GTDisplayServiceXPCProxyClassOnce.Do(func() {
		_GTDisplayServiceXPCProxyClass = GTDisplayServiceXPCProxyClass{class: objc.GetClass("GTDisplayServiceXPCProxy")}
	})
	return _GTDisplayServiceXPCProxyClass
}

// GetGTDisplayServiceXPCProxyClass returns the class object for GTDisplayServiceXPCProxy.
func GetGTDisplayServiceXPCProxyClass() GTDisplayServiceXPCProxyClass {
	return getGTDisplayServiceXPCProxyClass()
}

type GTDisplayServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTDisplayServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTDisplayServiceXPCProxyClass) Alloc() GTDisplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTDisplayServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTDisplayServiceXPCProxy.ShowCompletionHandler]
//   - [GTDisplayServiceXPCProxy.TerminateProcess]
//   - [GTDisplayServiceXPCProxy.UpdateCompletionHandler]
//   - [GTDisplayServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTDisplayServiceXPCProxy struct {
	objectivec.Object
}

// GTDisplayServiceXPCProxyFromID constructs a [GTDisplayServiceXPCProxy] from an objc.ID.
func GTDisplayServiceXPCProxyFromID(id objc.ID) GTDisplayServiceXPCProxy {
	return GTDisplayServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTDisplayServiceXPCProxy implements IGTDisplayServiceXPCProxy.
var _ IGTDisplayServiceXPCProxy = GTDisplayServiceXPCProxy{}

// An interface definition for the [GTDisplayServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTDisplayServiceXPCProxy.ShowCompletionHandler]
//   - [IGTDisplayServiceXPCProxy.TerminateProcess]
//   - [IGTDisplayServiceXPCProxy.UpdateCompletionHandler]
//   - [IGTDisplayServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTDisplayServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	ShowCompletionHandler(show objectivec.IObject, handler ErrorHandler) objectivec.IObject
	TerminateProcess()
	UpdateCompletionHandler(update objectivec.IObject, handler ErrorHandler) objectivec.IObject
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTDisplayServiceXPCProxy
}

// Init initializes the instance.
func (g GTDisplayServiceXPCProxy) Init() GTDisplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTDisplayServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTDisplayServiceXPCProxy) Autorelease() GTDisplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTDisplayServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTDisplayServiceXPCProxy creates a new GTDisplayServiceXPCProxy instance.
func NewGTDisplayServiceXPCProxy() GTDisplayServiceXPCProxy {
	class := getGTDisplayServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTDisplayServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTDisplayServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTDisplayServiceXPCProxy {
	instance := getGTDisplayServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTDisplayServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTDisplayServiceXPCProxyFromID(rv)
}

func (g GTDisplayServiceXPCProxy) ShowCompletionHandler(show objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("show:completionHandler:"), show, _block1)
	return objectivec.Object{ID: rv}
}
func (g GTDisplayServiceXPCProxy) TerminateProcess() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("terminateProcess"))
}
func (g GTDisplayServiceXPCProxy) UpdateCompletionHandler(update objectivec.IObject, handler ErrorHandler) objectivec.IObject {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("update:completionHandler:"), update, _block1)
	return objectivec.Object{ID: rv}
}
func (g GTDisplayServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTDisplayServiceXPCProxy {
	rv := objc.SendIfResponds[GTDisplayServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// Show is a synchronous wrapper around [GTDisplayServiceXPCProxy.ShowCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDisplayServiceXPCProxy) Show(ctx context.Context, show objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := g.ShowCompletionHandler(show, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}

// Update is a synchronous wrapper around [GTDisplayServiceXPCProxy.UpdateCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTDisplayServiceXPCProxy) Update(ctx context.Context, update objectivec.IObject) (objectivec.IObject, error) {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	rv := g.UpdateCompletionHandler(update, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return rv, _err
	}
	return rv, *_errp
}
