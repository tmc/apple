// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// NSCopying protocol.
type NSCopying interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSCopyingObject wraps an existing Objective-C object that conforms to the NSCopying protocol.
type NSCopyingObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSCopyingObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSCopyingObjectFromID constructs a [NSCopyingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSCopyingObjectFromID(id objc.ID) NSCopyingObject {
	return NSCopyingObject{
		Object: objectivec.ObjectFromID(id),
	}
}
