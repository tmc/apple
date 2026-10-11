// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTTapBulkDataReceiver protocol.
type DTTapBulkDataReceiver interface {
	objectivec.IObject

	// HandleBulkData protocol.
	HandleBulkData(data objectivec.IObject)

	// HandleBulkDataSizeDestructor protocol.
	HandleBulkDataSizeDestructor(data unsafe.Pointer, size uint64, destructor VoidHandler)

	// SendFrameMessage protocol.
	SendFrameMessage(message objectivec.IObject)

	// SendHeartbeatTime protocol.
	SendHeartbeatTime(time uint64)
}

// DTTapBulkDataReceiverObject wraps an existing Objective-C object that conforms to the DTTapBulkDataReceiver protocol.
type DTTapBulkDataReceiverObject struct {
	objectivec.Object
}

func (o DTTapBulkDataReceiverObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTTapBulkDataReceiverObjectFromID constructs a [DTTapBulkDataReceiverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTTapBulkDataReceiverObjectFromID(id objc.ID) DTTapBulkDataReceiverObject {
	return DTTapBulkDataReceiverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTTapBulkDataReceiverObject) HandleBulkData(data objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("handleBulkData:"), data)
}
func (o DTTapBulkDataReceiverObject) HandleBulkDataSizeDestructor(data unsafe.Pointer, size uint64, destructor VoidHandler) {
	_block2, _cleanup2 := NewVoidBlock(destructor)
	defer _cleanup2()
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("handleBulkData:size:destructor:"), data, size, objc.ID(_block2))
}
func (o DTTapBulkDataReceiverObject) SendFrameMessage(message objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendFrameMessage:"), message)
}
func (o DTTapBulkDataReceiverObject) SendHeartbeatTime(time uint64) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendHeartbeatTime:"), time)
}
