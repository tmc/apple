// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SSCAMLTimeInterval protocol.
type SSCAMLTimeIntervalProtocol interface {
	objectivec.IObject
}

// SSCAMLTimeIntervalProtocolObject wraps an existing Objective-C object that conforms to the SSCAMLTimeIntervalProtocol protocol.
type SSCAMLTimeIntervalProtocolObject struct {
	objectivec.Object
}

func (o SSCAMLTimeIntervalProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// SSCAMLTimeIntervalProtocolObjectFromID constructs a [SSCAMLTimeIntervalProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SSCAMLTimeIntervalProtocolObjectFromID(id objc.ID) SSCAMLTimeIntervalProtocolObject {
	return SSCAMLTimeIntervalProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}
