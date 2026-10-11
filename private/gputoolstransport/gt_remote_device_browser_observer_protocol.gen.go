// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTRemoteDeviceBrowserObserver protocol.
type GTRemoteDeviceBrowserObserver interface {
	objectivec.IObject

	// NotifyDeviceListChanged protocol.
	NotifyDeviceListChanged(changed objectivec.IObject)
}

// GTRemoteDeviceBrowserObserverObject wraps an existing Objective-C object that conforms to the GTRemoteDeviceBrowserObserver protocol.
type GTRemoteDeviceBrowserObserverObject struct {
	objectivec.Object
}

func (o GTRemoteDeviceBrowserObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTRemoteDeviceBrowserObserverObjectFromID constructs a [GTRemoteDeviceBrowserObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTRemoteDeviceBrowserObserverObjectFromID(id objc.ID) GTRemoteDeviceBrowserObserverObject {
	return GTRemoteDeviceBrowserObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTRemoteDeviceBrowserObserverObject) NotifyDeviceListChanged(changed objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("notifyDeviceListChanged:"), changed)
}
