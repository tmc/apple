// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLLogState protocol.
type MTLLogState interface {
	objectivec.IObject

	// AddLogHandler protocol.
	AddLogHandler(handler StringStringInt64StringHandler)
}

// MTLLogStateObject wraps an existing Objective-C object that conforms to the MTLLogState protocol.
type MTLLogStateObject struct {
	objectivec.Object
}

func (o MTLLogStateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLLogStateObjectFromID constructs a [MTLLogStateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLLogStateObjectFromID(id objc.ID) MTLLogStateObject {
	return MTLLogStateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLLogStateObject) AddLogHandler(handler StringStringInt64StringHandler) {
	_block0, _cleanup0 := NewStringStringInt64StringBlock(handler)
	defer _cleanup0()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("addLogHandler:"), _block0)
}
