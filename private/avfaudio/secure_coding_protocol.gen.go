// Code generated from Apple documentation for AVFAudio. DO NOT EDIT.

package avfaudio

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// NSSecureCoding protocol.
type NSSecureCoding interface {
	objectivec.IObject

	// SupportsSecureCoding protocol.
	SupportsSecureCoding() bool
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSSecureCodingObject wraps an existing Objective-C object that conforms to the NSSecureCoding protocol.
type NSSecureCodingObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSSecureCodingObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// NSSecureCodingObjectFromID constructs a [NSSecureCodingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSSecureCodingObjectFromID(id objc.ID) NSSecureCodingObject {
	return NSSecureCodingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o NSSecureCodingObject) SupportsSecureCoding() bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("supportsSecureCoding"))
	return rv
}
