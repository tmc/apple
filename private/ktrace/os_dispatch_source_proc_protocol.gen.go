// Code generated from Apple documentation for ktrace. DO NOT EDIT.

package ktrace

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// OS_dispatch_source_proc protocol.
type OS_dispatch_source_proc interface {
	objectivec.IObject
}

// OS_dispatch_source_procObject wraps an existing Objective-C object that conforms to the OS_dispatch_source_proc protocol.
type OS_dispatch_source_procObject struct {
	objectivec.Object
}

func (o OS_dispatch_source_procObject) BaseObject() objectivec.Object {
	return o.Object
}

// OS_dispatch_source_procObjectFromID constructs a [OS_dispatch_source_procObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func OS_dispatch_source_procObjectFromID(id objc.ID) OS_dispatch_source_procObject {
	return OS_dispatch_source_procObject{
		Object: objectivec.ObjectFromID(id),
	}
}
