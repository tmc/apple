// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLTelemetryServiceObserver protocol.
type GTMTLTelemetryServiceObserver interface {
	objectivec.IObject

	// NotifyStatistics protocol.
	NotifyStatistics(statistics objectivec.IObject)
}

// GTMTLTelemetryServiceObserverObject wraps an existing Objective-C object that conforms to the GTMTLTelemetryServiceObserver protocol.
type GTMTLTelemetryServiceObserverObject struct {
	objectivec.Object
}

func (o GTMTLTelemetryServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLTelemetryServiceObserverObjectFromID constructs a [GTMTLTelemetryServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLTelemetryServiceObserverObjectFromID(id objc.ID) GTMTLTelemetryServiceObserverObject {
	return GTMTLTelemetryServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLTelemetryServiceObserverObject) NotifyStatistics(statistics objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyStatistics:"), statistics)
}
