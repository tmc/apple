// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// OS_dispatch_source protocol.
type OS_dispatch_source interface {
	objectivec.IObject
}

// OS_dispatch_sourceObject wraps an existing Objective-C object that conforms to the OS_dispatch_source protocol.
type OS_dispatch_sourceObject struct {
	objectivec.Object
}

func (o OS_dispatch_sourceObject) BaseObject() objectivec.Object {
	return o.Object
}

// OS_dispatch_sourceObjectFromID constructs a [OS_dispatch_sourceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func OS_dispatch_sourceObjectFromID(id objc.ID) OS_dispatch_sourceObject {
	return OS_dispatch_sourceObject{
		Object: objectivec.ObjectFromID(id),
	}
}
