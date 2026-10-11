// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTErrorReportService protocol.
type GTErrorReportService interface {
	objectivec.IObject

	// FetchRejectedConnections protocol.
	FetchRejectedConnections(connections unsafe.Pointer)
}

// GTErrorReportServiceObject wraps an existing Objective-C object that conforms to the GTErrorReportService protocol.
type GTErrorReportServiceObject struct {
	objectivec.Object
}

func (o GTErrorReportServiceObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTErrorReportServiceObjectFromID constructs a [GTErrorReportServiceObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTErrorReportServiceObjectFromID(id objc.ID) GTErrorReportServiceObject {
	return GTErrorReportServiceObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTErrorReportServiceObject) FetchRejectedConnections(connections unsafe.Pointer) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("fetchRejectedConnections:"), connections)
}
