// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTRemoteDeviceBrowser protocol.
type GTRemoteDeviceBrowser interface {
	objectivec.IObject

	// AllDevices protocol.
	AllDevices() objectivec.IObject
}

// GTRemoteDeviceBrowserObject wraps an existing Objective-C object that conforms to the GTRemoteDeviceBrowser protocol.
type GTRemoteDeviceBrowserObject struct {
	objectivec.Object
}

func (o GTRemoteDeviceBrowserObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTRemoteDeviceBrowserObjectFromID constructs a [GTRemoteDeviceBrowserObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTRemoteDeviceBrowserObjectFromID(id objc.ID) GTRemoteDeviceBrowserObject {
	return GTRemoteDeviceBrowserObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTRemoteDeviceBrowserObject) AllDevices() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("allDevices"))
	return objectivec.Object{ID: rv}
}
