// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// PPSFeatureFlagReaderProtocol protocol.
type PPSFeatureFlagReaderProtocol interface {
	objectivec.IObject

	// GetFeatureFlags protocol.
	GetFeatureFlags(flags unsafe.Pointer)
}

// PPSFeatureFlagReaderProtocolObject wraps an existing Objective-C object that conforms to the PPSFeatureFlagReaderProtocol protocol.
type PPSFeatureFlagReaderProtocolObject struct {
	objectivec.Object
}

func (o PPSFeatureFlagReaderProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// PPSFeatureFlagReaderProtocolObjectFromID constructs a [PPSFeatureFlagReaderProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func PPSFeatureFlagReaderProtocolObjectFromID(id objc.ID) PPSFeatureFlagReaderProtocolObject {
	return PPSFeatureFlagReaderProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o PPSFeatureFlagReaderProtocolObject) GetFeatureFlags(flags unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getFeatureFlags:"), flags)
}
