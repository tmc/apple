// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLReplayServiceXPCDispatcher protocol.
type GTMTLReplayServiceXPCDispatcher interface {
	objectivec.IObject

	// Cancel_ReplyConnection protocol.
	Cancel_ReplyConnection(cancel_ objectivec.IObject, connection objectivec.IObject)

	// Decode_ReplyConnection protocol.
	Decode_ReplyConnection(decode_ objectivec.IObject, connection objectivec.IObject)

	// Display_ReplyConnection protocol.
	Display_ReplyConnection(display_ objectivec.IObject, connection objectivec.IObject)

	// FetchInto_ReplyConnection protocol.
	FetchInto_ReplyConnection(into_ objectivec.IObject, connection objectivec.IObject)

	// Fetch_ReplyConnection protocol.
	Fetch_ReplyConnection(fetch_ objectivec.IObject, connection objectivec.IObject)

	// Load_error_ReplyConnection protocol.
	Load_error_ReplyConnection(load_error_ objectivec.IObject, connection objectivec.IObject)

	// Pause_ReplyConnection protocol.
	Pause_ReplyConnection(pause_ objectivec.IObject, connection objectivec.IObject)

	// Profile_ReplyConnection protocol.
	Profile_ReplyConnection(profile_ objectivec.IObject, connection objectivec.IObject)

	// Query_ReplyConnection protocol.
	Query_ReplyConnection(query_ objectivec.IObject, connection objectivec.IObject)

	// Raytrace_ReplyConnection protocol.
	Raytrace_ReplyConnection(raytrace_ objectivec.IObject, connection objectivec.IObject)

	// Resume_ReplyConnection protocol.
	Resume_ReplyConnection(resume_ objectivec.IObject, connection objectivec.IObject)

	// Shaderdebug_ReplyConnection protocol.
	Shaderdebug_ReplyConnection(shaderdebug_ objectivec.IObject, connection objectivec.IObject)

	// TerminateProcessReplyConnection protocol.
	TerminateProcessReplyConnection(process objectivec.IObject, connection objectivec.IObject)

	// Update_ReplyConnection protocol.
	Update_ReplyConnection(update_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLReplayServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLReplayServiceXPCDispatcher protocol.
type GTMTLReplayServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLReplayServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLReplayServiceXPCDispatcherObjectFromID constructs a [GTMTLReplayServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLReplayServiceXPCDispatcherObjectFromID(id objc.ID) GTMTLReplayServiceXPCDispatcherObject {
	return GTMTLReplayServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLReplayServiceXPCDispatcherObject) Cancel_ReplyConnection(cancel_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("cancel_:replyConnection:"), cancel_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Decode_ReplyConnection(decode_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("decode_:replyConnection:"), decode_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Display_ReplyConnection(display_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("display_:replyConnection:"), display_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) FetchInto_ReplyConnection(into_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchInto_:replyConnection:"), into_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Fetch_ReplyConnection(fetch_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetch_:replyConnection:"), fetch_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Load_error_ReplyConnection(load_error_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("load_error_:replyConnection:"), load_error_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Pause_ReplyConnection(pause_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("pause_:replyConnection:"), pause_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Profile_ReplyConnection(profile_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("profile_:replyConnection:"), profile_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Query_ReplyConnection(query_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("query_:replyConnection:"), query_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Raytrace_ReplyConnection(raytrace_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("raytrace_:replyConnection:"), raytrace_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Resume_ReplyConnection(resume_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("resume_:replyConnection:"), resume_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Shaderdebug_ReplyConnection(shaderdebug_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("shaderdebug_:replyConnection:"), shaderdebug_, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) TerminateProcessReplyConnection(process objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("terminateProcess:replyConnection:"), process, connection)
}
func (o GTMTLReplayServiceXPCDispatcherObject) Update_ReplyConnection(update_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("update_:replyConnection:"), update_, connection)
}
