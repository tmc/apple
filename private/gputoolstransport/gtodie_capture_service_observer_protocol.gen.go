// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTODIECaptureServiceObserver protocol.
type GTODIECaptureServiceObserver interface {
	objectivec.IObject

	// NotifyError protocol.
	NotifyError(error_ objectivec.IObject)

	// NotifyInference protocol.
	NotifyInference(inference objectivec.IObject)
}

// GTODIECaptureServiceObserverObject wraps an existing Objective-C object that conforms to the GTODIECaptureServiceObserver protocol.
type GTODIECaptureServiceObserverObject struct {
	objectivec.Object
}

func (o GTODIECaptureServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTODIECaptureServiceObserverObjectFromID constructs a [GTODIECaptureServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTODIECaptureServiceObserverObjectFromID(id objc.ID) GTODIECaptureServiceObserverObject {
	return GTODIECaptureServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTODIECaptureServiceObserverObject) NotifyError(error_ objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyError:"), error_)
}
func (o GTODIECaptureServiceObserverObject) NotifyInference(inference objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyInference:"), inference)
}
