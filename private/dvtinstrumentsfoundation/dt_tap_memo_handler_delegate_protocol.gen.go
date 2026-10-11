// Code generated from Apple documentation for dvtinstrumentsfoundation. DO NOT EDIT.

package dvtinstrumentsfoundation

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// DTTapMemoHandlerDelegate protocol.
type DTTapMemoHandlerDelegate interface {
	objectivec.IObject

	// PeekAtMemo protocol.
	PeekAtMemo(memo objectivec.IObject) objectivec.IObject

	// SendDataMemoToBulkReceiver protocol.
	SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject)

	// SendDataMemoToClientUsingConfig protocol.
	SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)

	// SendHeartbeatMemoToClientUsingConfig protocol.
	SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject)
}

// DTTapMemoHandlerDelegateObject wraps an existing Objective-C object that conforms to the DTTapMemoHandlerDelegate protocol.
type DTTapMemoHandlerDelegateObject struct {
	objectivec.Object
}

func (o DTTapMemoHandlerDelegateObject) BaseObject() objectivec.Object {
	return o.Object
}

// DTTapMemoHandlerDelegateObjectFromID constructs a [DTTapMemoHandlerDelegateObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func DTTapMemoHandlerDelegateObjectFromID(id objc.ID) DTTapMemoHandlerDelegateObject {
	return DTTapMemoHandlerDelegateObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o DTTapMemoHandlerDelegateObject) PeekAtMemo(memo objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("peekAtMemo:"), memo)
	return objectivec.Object{ID: rv}
}
func (o DTTapMemoHandlerDelegateObject) SendDataMemoToBulkReceiver(memo objectivec.IObject, receiver objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendDataMemo:toBulkReceiver:"), memo, receiver)
}
func (o DTTapMemoHandlerDelegateObject) SendDataMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendDataMemo:toClientUsingConfig:"), memo, config)
}
func (o DTTapMemoHandlerDelegateObject) SendHeartbeatMemoToClientUsingConfig(memo objectivec.IObject, config objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("sendHeartbeatMemo:toClientUsingConfig:"), memo, config)
}
