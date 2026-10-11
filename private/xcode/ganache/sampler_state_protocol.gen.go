// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLSamplerState protocol.
type MTLSamplerState interface {
	objectivec.IObject
}

// MTLSamplerStateObject wraps an existing Objective-C object that conforms to the MTLSamplerState protocol.
type MTLSamplerStateObject struct {
	objectivec.Object
}

func (o MTLSamplerStateObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLSamplerStateObjectFromID constructs a [MTLSamplerStateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLSamplerStateObjectFromID(id objc.ID) MTLSamplerStateObject {
	return MTLSamplerStateObject{
		Object: objectivec.ObjectFromID(id),
	}
}
