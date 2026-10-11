// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// NSCoding protocol.
type NSCoding interface {
	objectivec.IObject

	// EncodeWithCoder protocol.
	EncodeWithCoder(coder objectivec.IObject)
}

// NSCodingObject wraps an existing Objective-C object that conforms to the NSCoding protocol.
type NSCodingObject struct {
	objectivec.Object
}

func (o NSCodingObject) BaseObject() objectivec.Object {
	return o.Object
}

// NSCodingObjectFromID constructs a [NSCodingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func NSCodingObjectFromID(id objc.ID) NSCodingObject {
	return NSCodingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o NSCodingObject) EncodeWithCoder(coder objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("encodeWithCoder:"), coder)
}
