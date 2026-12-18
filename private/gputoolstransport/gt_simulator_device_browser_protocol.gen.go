// Code generated from Apple documentation for gputoolstransport. DO NOT EDIT.

package gputoolstransport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// GTSimulatorDeviceBrowser protocol.
type GTSimulatorDeviceBrowser interface {
	objectivec.IObject

	// DevicePropertiesError protocol.
	DevicePropertiesError(properties objectivec.IObject) (objectivec.IObject, error)

	// IsSimulatorDevice protocol.
	IsSimulatorDevice(device objectivec.IObject) bool
}

// GTSimulatorDeviceBrowserObject wraps an existing Objective-C object that conforms to the GTSimulatorDeviceBrowser protocol.
type GTSimulatorDeviceBrowserObject struct {
	objectivec.Object
}

func (o GTSimulatorDeviceBrowserObject) BaseObject() objectivec.Object {
	return o.Object
}

// GTSimulatorDeviceBrowserObjectFromID constructs a [GTSimulatorDeviceBrowserObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func GTSimulatorDeviceBrowserObjectFromID(id objc.ID) GTSimulatorDeviceBrowserObject {
	return GTSimulatorDeviceBrowserObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o GTSimulatorDeviceBrowserObject) DevicePropertiesError(properties objectivec.IObject) (objectivec.IObject, error) {
	if !objc.RespondsToSelector(o.ID, objc.Sel("deviceProperties:error:")) {
		return nil, &objc.UnrecognizedSelectorError{Selector: "deviceProperties:error:"}
	}
	rv, err := objc.SendWithError[objc.ID](o.ID, objc.Sel("deviceProperties:error:"), properties)
	if err != nil {
		return nil, err
	}
	return objectivec.Object{ID: rv}, nil
}
func (o GTSimulatorDeviceBrowserObject) IsSimulatorDevice(device objectivec.IObject) bool {
	rv := objc.SendIfResponds[bool](o.ID, objc.Sel("isSimulatorDevice:"), device)
	return rv
}
