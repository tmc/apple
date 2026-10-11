// Code generated from Apple documentation for performancetrace. DO NOT EDIT.

package performancetrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// PTTraceSessionDelegatePrivate protocol.
type PTTraceSessionDelegatePrivate interface {
	objectivec.IObject

	// _didPingService protocol.
	_didPingService(service objectivec.IObject)
}

// PTTraceSessionDelegatePrivateObject wraps an existing Objective-C object that conforms to the PTTraceSessionDelegatePrivate protocol.
type PTTraceSessionDelegatePrivateObject struct {
	objectivec.Object
}

func (o PTTraceSessionDelegatePrivateObject) BaseObject() objectivec.Object {
	return o.Object
}

// PTTraceSessionDelegatePrivateObjectFromID constructs a [PTTraceSessionDelegatePrivateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PTTraceSessionDelegatePrivateObjectFromID(id objc.ID) PTTraceSessionDelegatePrivateObject {
	return PTTraceSessionDelegatePrivateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PTTraceSessionDelegatePrivateObject) _didPingService(service objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("_didPingService:"), service)
}
