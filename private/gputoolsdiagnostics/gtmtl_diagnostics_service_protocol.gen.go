// Code generated from Apple documentation for gputoolsdiagnostics. DO NOT EDIT.

package gputoolsdiagnostics

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLDiagnosticsService protocol.
type GTMTLDiagnosticsService interface {
	objectivec.IObject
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
