// Code generated from Apple documentation for gputoolscapture. DO NOT EDIT.

package gputoolscapture

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDeadlineProfile protocol.
type MTLDeadlineProfile interface {
	objectivec.IObject
}

// MTLDeadlineProfileObject wraps an existing Objective-C object that conforms to the MTLDeadlineProfile protocol.
type MTLDeadlineProfileObject struct {
	objectivec.Object
}

func (o MTLDeadlineProfileObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeadlineProfileObjectFromID constructs a [MTLDeadlineProfileObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeadlineProfileObjectFromID(id objc.ID) MTLDeadlineProfileObject {
	return MTLDeadlineProfileObject{
		Object: objectivec.ObjectFromID(id),
	}
}
