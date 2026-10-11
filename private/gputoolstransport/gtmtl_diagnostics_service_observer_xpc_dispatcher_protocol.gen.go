// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLDiagnosticsServiceObserverXPCDispatcher protocol.
type GTMTLDiagnosticsServiceObserverXPCDispatcher interface {
	objectivec.IObject

	// NotifyCommandBufferIssue_ReplyConnection protocol.
	NotifyCommandBufferIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject)

	// NotifyDiagnosticsIssue_ReplyConnection protocol.
	NotifyDiagnosticsIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLDiagnosticsServiceObserverXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLDiagnosticsServiceObserverXPCDispatcher protocol.
type GTMTLDiagnosticsServiceObserverXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLDiagnosticsServiceObserverXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLDiagnosticsServiceObserverXPCDispatcherObjectFromID constructs a [GTMTLDiagnosticsServiceObserverXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLDiagnosticsServiceObserverXPCDispatcherObjectFromID(id objc.ID) GTMTLDiagnosticsServiceObserverXPCDispatcherObject {
	return GTMTLDiagnosticsServiceObserverXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLDiagnosticsServiceObserverXPCDispatcherObject) NotifyCommandBufferIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCommandBufferIssue_:replyConnection:"), issue_, connection)
}
func (o GTMTLDiagnosticsServiceObserverXPCDispatcherObject) NotifyDiagnosticsIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyDiagnosticsIssue_:replyConnection:"), issue_, connection)
}
