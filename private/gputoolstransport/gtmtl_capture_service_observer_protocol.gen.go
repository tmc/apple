// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTMTLCaptureServiceObserver protocol.
type GTMTLCaptureServiceObserver interface {
	objectivec.IObject

	// NotifyCaptureObjectsChanged protocol.
	NotifyCaptureObjectsChanged(changed objectivec.IObject)

	// NotifyCaptureProgress protocol.
	NotifyCaptureProgress(progress objectivec.IObject)

	// NotifyCaptureRequest protocol.
	NotifyCaptureRequest(request objectivec.IObject)

	// NotifyUnsupportedFenum protocol.
	NotifyUnsupportedFenum(fenum objectivec.IObject)
}

// GTMTLCaptureServiceObserverObject wraps an existing Objective-C object that conforms to the GTMTLCaptureServiceObserver protocol.
type GTMTLCaptureServiceObserverObject struct {
	objectivec.Object
}

func (o GTMTLCaptureServiceObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTMTLCaptureServiceObserverObjectFromID constructs a [GTMTLCaptureServiceObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTMTLCaptureServiceObserverObjectFromID(id objc.ID) GTMTLCaptureServiceObserverObject {
	return GTMTLCaptureServiceObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTMTLCaptureServiceObserverObject) NotifyCaptureObjectsChanged(changed objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCaptureObjectsChanged:"), changed)
}
func (o GTMTLCaptureServiceObserverObject) NotifyCaptureProgress(progress objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCaptureProgress:"), progress)
}
func (o GTMTLCaptureServiceObserverObject) NotifyCaptureRequest(request objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyCaptureRequest:"), request)
}
func (o GTMTLCaptureServiceObserverObject) NotifyUnsupportedFenum(fenum objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyUnsupportedFenum:"), fenum)
}
