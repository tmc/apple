// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// OS_dispatch_source_data_add protocol.
type OS_dispatch_source_data_add interface {
	objectivec.IObject
}

// OS_dispatch_source_data_addObject wraps an existing Objective-C object that conforms to the OS_dispatch_source_data_add protocol.
type OS_dispatch_source_data_addObject struct {
	objectivec.Object
}

func (o OS_dispatch_source_data_addObject) BaseObject() objectivec.Object {
	return o.Object
}

// OS_dispatch_source_data_addObjectFromID constructs a [OS_dispatch_source_data_addObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func OS_dispatch_source_data_addObjectFromID(id objc.ID) OS_dispatch_source_data_addObject {
	return OS_dispatch_source_data_addObject{
		Object: objectivec.ObjectFromID(id),
	}
}
