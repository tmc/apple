// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// OS_dispatch_source_signal protocol.
type OS_dispatch_source_signal interface {
	objectivec.IObject
}

// OS_dispatch_source_signalObject wraps an existing Objective-C object that conforms to the OS_dispatch_source_signal protocol.
type OS_dispatch_source_signalObject struct {
	objectivec.Object
}

func (o OS_dispatch_source_signalObject) BaseObject() objectivec.Object {
	return o.Object
}

// OS_dispatch_source_signalObjectFromID constructs a [OS_dispatch_source_signalObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func OS_dispatch_source_signalObjectFromID(id objc.ID) OS_dispatch_source_signalObject {
	return OS_dispatch_source_signalObject{
		Object: objectivec.ObjectFromID(id),
	}
}
