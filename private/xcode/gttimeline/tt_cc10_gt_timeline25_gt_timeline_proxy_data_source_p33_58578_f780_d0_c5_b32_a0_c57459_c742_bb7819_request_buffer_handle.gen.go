// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [RequestBufferHandle] class.
var (
	_RequestBufferHandleClass     RequestBufferHandleClass
	_RequestBufferHandleClassOnce sync.Once
)

func getRequestBufferHandleClass() RequestBufferHandleClass {
	_RequestBufferHandleClassOnce.Do(func() {
		_RequestBufferHandleClass = RequestBufferHandleClass{class: objc.GetClass("_TtCC10GTTimeline25GTTimelineProxyDataSourceP33_58578F780D0C5B32A0C57459C742BB7819RequestBufferHandle")}
	})
	return _RequestBufferHandleClass
}

// GetRequestBufferHandleClass returns the class object for _TtCC10GTTimeline25GTTimelineProxyDataSourceP33_58578F780D0C5B32A0C57459C742BB7819RequestBufferHandle.
func GetRequestBufferHandleClass() RequestBufferHandleClass {
	return getRequestBufferHandleClass()
}

type RequestBufferHandleClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (rc RequestBufferHandleClass) Class() objc.Class {
	return rc.class
}

// Alloc allocates memory for a new instance of the class.
func (rc RequestBufferHandleClass) Alloc() RequestBufferHandle {
	rv := objc.SendIfResponds[RequestBufferHandle](objc.ID(rc.class), objc.Sel("alloc"))
	return rv
}

type RequestBufferHandle struct {
	objectivec.Object
}

// RequestBufferHandleFromID constructs a [RequestBufferHandle] from an objc.ID.
func RequestBufferHandleFromID(id objc.ID) RequestBufferHandle {
	return RequestBufferHandle{objectivec.Object{ID: id}}
}

// NOTE: RequestBufferHandle struct embeds objectivec.Object (parent type unavailable) but
// IRequestBufferHandle embeds the parent interface; skip compile-time assertion.

// An interface definition for the [RequestBufferHandle] class.
type IRequestBufferHandle interface {
	objectivec.IObject
}

// Init initializes the instance.
func (r RequestBufferHandle) Init() RequestBufferHandle {
	rv := objc.SendIfResponds[RequestBufferHandle](r.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (r RequestBufferHandle) Autorelease() RequestBufferHandle {
	rv := objc.SendIfResponds[RequestBufferHandle](r.ID, objc.Sel("autorelease"))
	return rv
}

// NewRequestBufferHandle creates a new RequestBufferHandle instance.
func NewRequestBufferHandle() RequestBufferHandle {
	class := getRequestBufferHandleClass()
	rv := objc.SendIfResponds[RequestBufferHandle](objc.ID(class.class), objc.Sel("new"))
	return rv
}
