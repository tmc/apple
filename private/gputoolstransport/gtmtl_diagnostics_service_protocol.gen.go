// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLDiagnosticsService protocol.
type GTMTLDiagnosticsService interface {
	objectivec.IObject

	// RaiseRuntimeIssue protocol.
	RaiseRuntimeIssue(issue objectivec.IObject)
}

// GTMTLDiagnosticsServiceObject wraps an existing Objective-C object that conforms to the GTMTLDiagnosticsService protocol.
type GTMTLDiagnosticsServiceObject struct {
	objectivec.Object
}

func (o GTMTLDiagnosticsServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLDiagnosticsServiceObjectFromID constructs a [GTMTLDiagnosticsServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLDiagnosticsServiceObjectFromID(id objc.ID) GTMTLDiagnosticsServiceObject {
	return GTMTLDiagnosticsServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLDiagnosticsServiceObject) RaiseRuntimeIssue(issue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("raiseRuntimeIssue:"), issue)
}
