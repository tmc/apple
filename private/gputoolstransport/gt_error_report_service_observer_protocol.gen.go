// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTErrorReportServiceObserver protocol.
type GTErrorReportServiceObserver interface {
	objectivec.IObject

	// NotifyRejectedConnections protocol.
	NotifyRejectedConnections(connections objectivec.IObject)
}

// GTErrorReportServiceObserverObject wraps an existing Objective-C object that conforms to the GTErrorReportServiceObserver protocol.
type GTErrorReportServiceObserverObject struct {
	objectivec.Object
}

func (o GTErrorReportServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTErrorReportServiceObserverObjectFromID constructs a [GTErrorReportServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTErrorReportServiceObserverObjectFromID(id objc.ID) GTErrorReportServiceObserverObject {
	return GTErrorReportServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTErrorReportServiceObserverObject) NotifyRejectedConnections(connections objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyRejectedConnections:"), connections)
}
