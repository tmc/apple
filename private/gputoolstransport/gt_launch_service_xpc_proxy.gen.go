// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"context"
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/internal/objcresult"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTLaunchServiceXPCProxy] class.
var (
	_GTLaunchServiceXPCProxyClass     GTLaunchServiceXPCProxyClass
	_GTLaunchServiceXPCProxyClassOnce sync.Once
)

func getGTLaunchServiceXPCProxyClass() GTLaunchServiceXPCProxyClass {
	_GTLaunchServiceXPCProxyClassOnce.Do(func() {
		_GTLaunchServiceXPCProxyClass = GTLaunchServiceXPCProxyClass{class: objc.GetClass("GTLaunchServiceXPCProxy")}
	})
	return _GTLaunchServiceXPCProxyClass
}

// GetGTLaunchServiceXPCProxyClass returns the class object for GTLaunchServiceXPCProxy.
func GetGTLaunchServiceXPCProxyClass() GTLaunchServiceXPCProxyClass {
	return getGTLaunchServiceXPCProxyClass()
}

type GTLaunchServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTLaunchServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTLaunchServiceXPCProxyClass) Alloc() GTLaunchServiceXPCProxy {
	rv := objc.SendIfResponds[GTLaunchServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTLaunchServiceXPCProxy.ForegroundServiceError]
//   - [GTLaunchServiceXPCProxy.LaunchDebugServiceError]
//   - [GTLaunchServiceXPCProxy.LaunchMLReplayServiceError]
//   - [GTLaunchServiceXPCProxy.LaunchReplayServiceError]
//   - [GTLaunchServiceXPCProxy.ProcessStateForServiceCompletionHandler]
//   - [GTLaunchServiceXPCProxy.ResumeServiceError]
//   - [GTLaunchServiceXPCProxy.SymbolicatorForServiceCompletionHandler]
//   - [GTLaunchServiceXPCProxy.InitWithConnectionRemoteProperties]
type GTLaunchServiceXPCProxy struct {
	objectivec.Object
}

// GTLaunchServiceXPCProxyFromID constructs a [GTLaunchServiceXPCProxy] from an objc.ID.
func GTLaunchServiceXPCProxyFromID(id objc.ID) GTLaunchServiceXPCProxy {
	return GTLaunchServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTLaunchServiceXPCProxy implements IGTLaunchServiceXPCProxy.
var _ IGTLaunchServiceXPCProxy = GTLaunchServiceXPCProxy{}

// An interface definition for the [GTLaunchServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTLaunchServiceXPCProxy.ForegroundServiceError]
//   - [IGTLaunchServiceXPCProxy.LaunchDebugServiceError]
//   - [IGTLaunchServiceXPCProxy.LaunchMLReplayServiceError]
//   - [IGTLaunchServiceXPCProxy.LaunchReplayServiceError]
//   - [IGTLaunchServiceXPCProxy.ProcessStateForServiceCompletionHandler]
//   - [IGTLaunchServiceXPCProxy.ResumeServiceError]
//   - [IGTLaunchServiceXPCProxy.SymbolicatorForServiceCompletionHandler]
//   - [IGTLaunchServiceXPCProxy.InitWithConnectionRemoteProperties]
type IGTLaunchServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	ForegroundServiceError(service uint64) (bool, error)
	LaunchDebugServiceError(service objectivec.IObject) (bool, error)
	LaunchMLReplayServiceError(service objectivec.IObject) (bool, error)
	LaunchReplayServiceError(service objectivec.IObject) (bool, error)
	ProcessStateForServiceCompletionHandler(service uint64, handler ErrorHandler)
	ResumeServiceError(service uint64) (bool, error)
	SymbolicatorForServiceCompletionHandler(service uint64, handler ErrorHandler)
	InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTLaunchServiceXPCProxy
}

// Init initializes the instance.
func (g GTLaunchServiceXPCProxy) Init() GTLaunchServiceXPCProxy {
	rv := objc.SendIfResponds[GTLaunchServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTLaunchServiceXPCProxy) Autorelease() GTLaunchServiceXPCProxy {
	rv := objc.SendIfResponds[GTLaunchServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTLaunchServiceXPCProxy creates a new GTLaunchServiceXPCProxy instance.
func NewGTLaunchServiceXPCProxy() GTLaunchServiceXPCProxy {
	class := getGTLaunchServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTLaunchServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTLaunchServiceXPCProxyWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTLaunchServiceXPCProxy {
	instance := getGTLaunchServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:remoteProperties:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTLaunchServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return GTLaunchServiceXPCProxyFromID(rv)
}

func (g GTLaunchServiceXPCProxy) ForegroundServiceError(service uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("foregroundService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("foregroundService:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTLaunchServiceXPCProxy) LaunchDebugServiceError(service objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("launchDebugService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("launchDebugService:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTLaunchServiceXPCProxy) LaunchMLReplayServiceError(service objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("launchMLReplayService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("launchMLReplayService:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTLaunchServiceXPCProxy) LaunchReplayServiceError(service objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("launchReplayService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("launchReplayService:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTLaunchServiceXPCProxy) ProcessStateForServiceCompletionHandler(service uint64, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("processStateForService:completionHandler:"), service, _block1)
}
func (g GTLaunchServiceXPCProxy) ResumeServiceError(service uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("resumeService:error:"), service, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("resumeService:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTLaunchServiceXPCProxy) SymbolicatorForServiceCompletionHandler(service uint64, handler ErrorHandler) {
	_block1, _cleanup1 := NewErrorBlock(handler)
	defer _cleanup1()
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("symbolicatorForService:completionHandler:"), service, _block1)
}
func (g GTLaunchServiceXPCProxy) InitWithConnectionRemoteProperties(connection objectivec.IObject, properties objectivec.IObject) GTLaunchServiceXPCProxy {
	rv := objc.SendIfResponds[GTLaunchServiceXPCProxy](g.ID, objc.Sel("initWithConnection:remoteProperties:"), connection, properties)
	return rv
}

// ProcessStateForService is a synchronous wrapper around [GTLaunchServiceXPCProxy.ProcessStateForServiceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTLaunchServiceXPCProxy) ProcessStateForService(ctx context.Context, service uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.ProcessStateForServiceCompletionHandler(service, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}

// SymbolicatorForService is a synchronous wrapper around [GTLaunchServiceXPCProxy.SymbolicatorForServiceCompletionHandler].
// It blocks until the completion handler fires or the context is cancelled.
func (g GTLaunchServiceXPCProxy) SymbolicatorForService(ctx context.Context, service uint64) error {
	done := objcresult.New(func(errp *error) {
		if *errp != nil {
			if rel, ok := (*errp).(interface{ Release() }); ok {
				rel.Release()
			}
		}
	})
	g.SymbolicatorForServiceCompletionHandler(service, func(err error) {
		done.Deliver(&err)
	})
	_errp, _err := done.Wait(ctx, nil)
	if _err != nil {
		return _err
	}
	return *_errp
}
