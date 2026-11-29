// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// NSMutableCopying protocol.
type NSMutableCopying interface {
	objectivec.IObject
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSMutableCopyingObject wraps an existing Objective-C object that conforms to the NSMutableCopying protocol.
type NSMutableCopyingObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSMutableCopyingObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSMutableCopyingObjectFromID constructs a [NSMutableCopyingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSMutableCopyingObjectFromID(id objc.ID) NSMutableCopyingObject {
	return NSMutableCopyingObject{
		Object: objectivec.ObjectFromID(id),
	}
}
