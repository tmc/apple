// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLDiagnosticsServiceXPCDispatcher protocol.
type GTMTLDiagnosticsServiceXPCDispatcher interface {
	objectivec.IObject

	// RaiseRuntimeIssue_ReplyConnection protocol.
	RaiseRuntimeIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject)
}

// GTMTLDiagnosticsServiceXPCDispatcherObject wraps an existing Objective-C object that conforms to the GTMTLDiagnosticsServiceXPCDispatcher protocol.
type GTMTLDiagnosticsServiceXPCDispatcherObject struct {
	objectivec.Object
}

func (o GTMTLDiagnosticsServiceXPCDispatcherObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLDiagnosticsServiceXPCDispatcherObjectFromID constructs a [GTMTLDiagnosticsServiceXPCDispatcherObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLDiagnosticsServiceXPCDispatcherObjectFromID(id objc.ID) GTMTLDiagnosticsServiceXPCDispatcherObject {
	return GTMTLDiagnosticsServiceXPCDispatcherObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLDiagnosticsServiceXPCDispatcherObject) RaiseRuntimeIssue_ReplyConnection(issue_ objectivec.IObject, connection objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("raiseRuntimeIssue_:replyConnection:"), issue_, connection)
}
