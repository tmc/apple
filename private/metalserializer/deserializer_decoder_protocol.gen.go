// Code generated from Apple documentation for metalserializer. DO NOT EDIT.

package metalserializer

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// MTLDeserializerDecoder protocol.
type MTLDeserializerDecoder interface {
	objectivec.IObject

	// Fault protocol.
	Fault()

	// DecodeWithHeaderWithIterator protocol.
	DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject)
}

// MTLDeserializerDecoderObject wraps an existing Objective-C object that conforms to the MTLDeserializerDecoder protocol.
type MTLDeserializerDecoderObject struct {
	objectivec.Object
}

func (o MTLDeserializerDecoderObject) BaseObject() objectivec.Object {
	return o.Object
}

// MTLDeserializerDecoderObjectFromID constructs a [MTLDeserializerDecoderObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func MTLDeserializerDecoderObjectFromID(id objc.ID) MTLDeserializerDecoderObject {
	return MTLDeserializerDecoderObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o MTLDeserializerDecoderObject) Fault() {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fault"))
}
func (o MTLDeserializerDecoderObject) DecodeWithHeaderWithIterator(header unsafe.Pointer, iterator objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("decodeWithHeader:withIterator:"), header, iterator)
}
