// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLDiagnosticsServiceObserver protocol.
type GTMTLDiagnosticsServiceObserver interface {
	objectivec.IObject

	// NotifyCommandBufferIssue protocol.
	NotifyCommandBufferIssue(issue objectivec.IObject)

	// NotifyDiagnosticsIssue protocol.
	NotifyDiagnosticsIssue(issue objectivec.IObject)
}

// GTMTLDiagnosticsServiceObserverObject wraps an existing Objective-C object that conforms to the GTMTLDiagnosticsServiceObserver protocol.
type GTMTLDiagnosticsServiceObserverObject struct {
	objectivec.Object
}

func (o GTMTLDiagnosticsServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLDiagnosticsServiceObserverObjectFromID constructs a [GTMTLDiagnosticsServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLDiagnosticsServiceObserverObjectFromID(id objc.ID) GTMTLDiagnosticsServiceObserverObject {
	return GTMTLDiagnosticsServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLDiagnosticsServiceObserverObject) NotifyCommandBufferIssue(issue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCommandBufferIssue:"), issue)
}
func (o GTMTLDiagnosticsServiceObserverObject) NotifyDiagnosticsIssue(issue objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyDiagnosticsIssue:"), issue)
}
