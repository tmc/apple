// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"errors"
	"sync"
	"unsafe"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTStashServiceXPCProxy] class.
var (
	_GTStashServiceXPCProxyClass     GTStashServiceXPCProxyClass
	_GTStashServiceXPCProxyClassOnce sync.Once
)

func getGTStashServiceXPCProxyClass() GTStashServiceXPCProxyClass {
	_GTStashServiceXPCProxyClassOnce.Do(func() {
		_GTStashServiceXPCProxyClass = GTStashServiceXPCProxyClass{class: objc.GetClass("GTStashServiceXPCProxy")}
	})
	return _GTStashServiceXPCProxyClass
}

// GetGTStashServiceXPCProxyClass returns the class object for GTStashServiceXPCProxy.
func GetGTStashServiceXPCProxyClass() GTStashServiceXPCProxyClass {
	return getGTStashServiceXPCProxyClass()
}

type GTStashServiceXPCProxyClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTStashServiceXPCProxyClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTStashServiceXPCProxyClass) Alloc() GTStashServiceXPCProxy {
	rv := objc.SendIfResponds[GTStashServiceXPCProxy](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTStashServiceXPCProxy.AddItemPathError]
//   - [GTStashServiceXPCProxy.ClearStash]
//   - [GTStashServiceXPCProxy.DeregisterObserver]
//   - [GTStashServiceXPCProxy.ListItemsWithError]
//   - [GTStashServiceXPCProxy.ListItemsWithSessionIdError]
//   - [GTStashServiceXPCProxy.RegisterObserver]
//   - [GTStashServiceXPCProxy.RegisterObserverForSessionId]
//   - [GTStashServiceXPCProxy.ReleaseItemError]
//   - [GTStashServiceXPCProxy.RetainItemError]
//   - [GTStashServiceXPCProxy.StartSessionWithDescriptorError]
//   - [GTStashServiceXPCProxy.StopSessionWithSessionIdError]
//   - [GTStashServiceXPCProxy.UrlForItemError]
//   - [GTStashServiceXPCProxy.InitWithConnectionServiceInfo]
type GTStashServiceXPCProxy struct {
	objectivec.Object
}

// GTStashServiceXPCProxyFromID constructs a [GTStashServiceXPCProxy] from an objc.ID.
func GTStashServiceXPCProxyFromID(id objc.ID) GTStashServiceXPCProxy {
	return GTStashServiceXPCProxy{objectivec.Object{ID: id}}
}

// Ensure GTStashServiceXPCProxy implements IGTStashServiceXPCProxy.
var _ IGTStashServiceXPCProxy = GTStashServiceXPCProxy{}

// An interface definition for the [GTStashServiceXPCProxy] class.
//
// # Methods
//
//   - [IGTStashServiceXPCProxy.AddItemPathError]
//   - [IGTStashServiceXPCProxy.ClearStash]
//   - [IGTStashServiceXPCProxy.DeregisterObserver]
//   - [IGTStashServiceXPCProxy.ListItemsWithError]
//   - [IGTStashServiceXPCProxy.ListItemsWithSessionIdError]
//   - [IGTStashServiceXPCProxy.RegisterObserver]
//   - [IGTStashServiceXPCProxy.RegisterObserverForSessionId]
//   - [IGTStashServiceXPCProxy.ReleaseItemError]
//   - [IGTStashServiceXPCProxy.RetainItemError]
//   - [IGTStashServiceXPCProxy.StartSessionWithDescriptorError]
//   - [IGTStashServiceXPCProxy.StopSessionWithSessionIdError]
//   - [IGTStashServiceXPCProxy.UrlForItemError]
//   - [IGTStashServiceXPCProxy.InitWithConnectionServiceInfo]
type IGTStashServiceXPCProxy interface {
	objectivec.IObject

	// Topic: Methods

	AddItemPathError(item objectivec.IObject, path objectivec.IObject) (bool, error)
	ClearStash(stash *objc.ID) bool
	DeregisterObserver(observer uint64)
	ListItemsWithError() (objectivec.IObject, error)
	ListItemsWithSessionIdError(id uint64) (objectivec.IObject, error)
	RegisterObserver(observer objectivec.IObject) uint64
	RegisterObserverForSessionId(observer objectivec.IObject, id uint64) uint64
	ReleaseItemError(item objectivec.IObject) (bool, error)
	RetainItemError(item objectivec.IObject) (bool, error)
	StartSessionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error)
	StopSessionWithSessionIdError(id uint64) (bool, error)
	UrlForItemError(item objectivec.IObject) (objectivec.IObject, error)
	InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTStashServiceXPCProxy
}

// Init initializes the instance.
func (g GTStashServiceXPCProxy) Init() GTStashServiceXPCProxy {
	rv := objc.SendIfResponds[GTStashServiceXPCProxy](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTStashServiceXPCProxy) Autorelease() GTStashServiceXPCProxy {
	rv := objc.SendIfResponds[GTStashServiceXPCProxy](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTStashServiceXPCProxy creates a new GTStashServiceXPCProxy instance.
func NewGTStashServiceXPCProxy() GTStashServiceXPCProxy {
	class := getGTStashServiceXPCProxyClass()
	rv := objc.SendIfResponds[GTStashServiceXPCProxy](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTStashServiceXPCProxyWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTStashServiceXPCProxy {
	instance := getGTStashServiceXPCProxyClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithConnection:serviceInfo:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GTStashServiceXPCProxy{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return GTStashServiceXPCProxyFromID(rv)
}

func (g GTStashServiceXPCProxy) AddItemPathError(item objectivec.IObject, path objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("addItem:path:error:"), item, path, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("addItem:path:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTStashServiceXPCProxy) ClearStash(stash *objc.ID) bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("clearStash:"), unsafe.Pointer(stash))
	return rv
}
func (g GTStashServiceXPCProxy) DeregisterObserver(observer uint64) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("deregisterObserver:"), observer)
}
func (g GTStashServiceXPCProxy) ListItemsWithError() (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("listItemsWithError:"), unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTStashServiceXPCProxy) ListItemsWithSessionIdError(id uint64) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("listItemsWithSessionId:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTStashServiceXPCProxy) RegisterObserver(observer objectivec.IObject) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:"), observer)
	return rv
}
func (g GTStashServiceXPCProxy) RegisterObserverForSessionId(observer objectivec.IObject, id uint64) uint64 {
	rv := objc.SendIfResponds[uint64](g.ID, objc.Sel("registerObserver:forSessionId:"), observer, id)
	return rv
}
func (g GTStashServiceXPCProxy) ReleaseItemError(item objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("releaseItem:error:"), item, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("releaseItem:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTStashServiceXPCProxy) RetainItemError(item objectivec.IObject) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("retainItem:error:"), item, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("retainItem:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTStashServiceXPCProxy) StartSessionWithDescriptorError(descriptor objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("startSessionWithDescriptor:error:"), descriptor, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTStashServiceXPCProxy) StopSessionWithSessionIdError(id uint64) (bool, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("stopSessionWithSessionId:error:"), id, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return false, foundation.NSErrorFrom(errorPtr)
	}
	if !rv {
		return false, errors.New("stopSessionWithSessionId:error: returned NO with nil NSError")
	}
	return rv, nil

}
func (g GTStashServiceXPCProxy) UrlForItemError(item objectivec.IObject) (objectivec.IObject, error) {
	var errorPtr objc.ID
	rv := objc.SendIfResponds[objc.ID](g.ID, objc.Sel("urlForItem:error:"), item, unsafe.Pointer(&errorPtr))
	if errorPtr != 0 {
		return nil, foundation.NSErrorFrom(errorPtr)
	}
	return objectivec.Object{ID: rv}, nil

}
func (g GTStashServiceXPCProxy) InitWithConnectionServiceInfo(connection objectivec.IObject, info objectivec.IObject) GTStashServiceXPCProxy {
	rv := objc.SendIfResponds[GTStashServiceXPCProxy](g.ID, objc.Sel("initWithConnection:serviceInfo:"), connection, info)
	return rv
}
