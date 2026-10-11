// Code generated from Apple documentation for powerlogcore. DO NOT EDIT.

package powerlogcore

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// rbdcConverterProtocol protocol.
type rbdcConverterProtocol interface {
	objectivec.IObject

	// GetHeatmapDataWithReply protocol.
	GetHeatmapDataWithReply(data objectivec.IObject, reply unsafe.Pointer)

	// GetRbdcDataWithReply protocol.
	GetRbdcDataWithReply(data objectivec.IObject, reply unsafe.Pointer)
}

// rbdcConverterProtocolObject wraps an existing Objective-C object that conforms to the rbdcConverterProtocol protocol.
type rbdcConverterProtocolObject struct {
	objectivec.Object
}

func (o rbdcConverterProtocolObject) BaseObject() objectivec.Object {
	return o.Object
}

// rbdcConverterProtocolObjectFromID constructs a [rbdcConverterProtocolObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func rbdcConverterProtocolObjectFromID(id objc.ID) rbdcConverterProtocolObject {
	return rbdcConverterProtocolObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o rbdcConverterProtocolObject) GetHeatmapDataWithReply(data objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getHeatmapData:withReply:"), data, reply)
}
func (o rbdcConverterProtocolObject) GetRbdcDataWithReply(data objectivec.IObject, reply unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("getRbdcData:withReply:"), data, reply)
}
