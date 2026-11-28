// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLSharedEvent protocol.
type MTLSharedEvent interface {
	objectivec.IObject

	// NewSharedEventHandle protocol.
	NewSharedEventHandle() objectivec.IObject

	// SetSignaledValue protocol.
	SetSignaledValue(value uint64)

	// SignaledValue protocol.
	SignaledValue() uint64

	// WaitUntilSignaledValueTimeoutMS protocol.
	WaitUntilSignaledValueTimeoutMS(value uint64, ms uint64) bool
}

// MTLSharedEventObject wraps an existing Objective-C object that conforms to the MTLSharedEvent protocol.
type MTLSharedEventObject struct {
	objectivec.Object
}

func (o MTLSharedEventObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLSharedEventObjectFromID constructs a [MTLSharedEventObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLSharedEventObjectFromID(id objc.ID) MTLSharedEventObject {
	return MTLSharedEventObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLSharedEventObject) NewSharedEventHandle() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("newSharedEventHandle"))
	return objectivec.Object{ID: rv}
}
func (o MTLSharedEventObject) SetSignaledValue(value uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("setSignaledValue:"), value)
}
func (o MTLSharedEventObject) SignaledValue() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("signaledValue"))
	return rv
}
func (o MTLSharedEventObject) WaitUntilSignaledValueTimeoutMS(value uint64, ms uint64) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("waitUntilSignaledValue:timeoutMS:"), value, ms)
	return rv
}
