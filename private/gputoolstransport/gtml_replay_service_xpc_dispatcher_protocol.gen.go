// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMLReplayServiceXPCDispatcher protocol.
type GTMLReplayServiceXPCDispatcher interface {
	objectivec.IObject

	// FetchDeviceCapabilities_ReplyConnection protocol.
	FetchDeviceCapabilities_ReplyConnection(capabilities_ objectivec.IObject, connection objectivec.IObject)

	// FetchInputs_ReplyConnection protocol.
	FetchInputs_ReplyConnection(inputs_ objectivec.IObject, connection objectivec.IObject)

	// FetchIntermediates_ReplyConnection protocol.
	FetchIntermediates_ReplyConnection(intermediates_ objectivec.IObject, connection objectivec.IObject)

	// FetchViewerGraph_ReplyConnection protocol.
	FetchViewerGraph_ReplyConnection(graph_ objectivec.IObject, connection objectivec.IObject)

	// LoadCapture_ReplyConnection protocol.
	LoadCapture_ReplyConnection(capture_ objectivec.IObject, connection objectivec.IObject)

	// LoadInference_ReplyConnection protocol.
	LoadInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject)

	// LoadInputs_ReplyConnection protocol.
	LoadInputs_ReplyConnection(inputs_ objectivec.IObject, connection objectivec.IObject)

	// LoadModel_ReplyConnection protocol.
	LoadModel_ReplyConnection(model_ objectivec.IObject, connection objectivec.IObject)

	// TerminateProcessReplyConnection protocol.
	TerminateProcessReplyConnection(process objectivec.IObject, connection objectivec.IObject)
}

// GTMLReplayServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMLReplayServiceXPCDispatcher protocol.
type GTMLReplayServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMLReplayServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMLReplayServiceXPCDispatcherObjectFromID constructs a [GTMLReplayServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMLReplayServiceXPCDispatcherObjectFromID(id objc.ID) GTMLReplayServiceXPCDispatcherObject {
	return GTMLReplayServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMLReplayServiceXPCDispatcherObject) FetchDeviceCapabilities_ReplyConnection(capabilities_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchDeviceCapabilities_:replyConnection:"), capabilities_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) FetchInputs_ReplyConnection(inputs_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchInputs_:replyConnection:"), inputs_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) FetchIntermediates_ReplyConnection(intermediates_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchIntermediates_:replyConnection:"), intermediates_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) FetchViewerGraph_ReplyConnection(graph_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchViewerGraph_:replyConnection:"), graph_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) LoadCapture_ReplyConnection(capture_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("loadCapture_:replyConnection:"), capture_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) LoadInference_ReplyConnection(inference_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("loadInference_:replyConnection:"), inference_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) LoadInputs_ReplyConnection(inputs_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("loadInputs_:replyConnection:"), inputs_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) LoadModel_ReplyConnection(model_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("loadModel_:replyConnection:"), model_, connection)
}
func (o GTMLReplayServiceXPCDispatcherObject) TerminateProcessReplyConnection(process objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateProcess:replyConnection:"), process, connection)
}
