// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTCoreAICaptureServiceObserver protocol.
type GTCoreAICaptureServiceObserver interface {
	objectivec.IObject

	// NotifyError protocol.
	NotifyError(error_ objectivec.IObject)

	// NotifyInference protocol.
	NotifyInference(inference objectivec.IObject)
}

// GTCoreAICaptureServiceObserverObject wraps an existing Objective-C object that conforms to the GTCoreAICaptureServiceObserver protocol.
type GTCoreAICaptureServiceObserverObject struct {
	objectivec.Object
}

func (o GTCoreAICaptureServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTCoreAICaptureServiceObserverObjectFromID constructs a [GTCoreAICaptureServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTCoreAICaptureServiceObserverObjectFromID(id objc.ID) GTCoreAICaptureServiceObserverObject {
	return GTCoreAICaptureServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTCoreAICaptureServiceObserverObject) NotifyError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError:"), error_)
}
func (o GTCoreAICaptureServiceObserverObject) NotifyInference(inference objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyInference:"), inference)
}
