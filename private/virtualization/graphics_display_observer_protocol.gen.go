// Code generated from Apple documentation for Virtualization. DO NOT EDIT.

package virtualization

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGraphicsDisplayObserver protocol.
type VZGraphicsDisplayObserver interface {
	objectivec.IObject

	// DisplayDidBeginReconfiguration protocol.
	DisplayDidBeginReconfiguration(reconfiguration objectivec.IObject)

	// DisplayDidEndReconfiguration protocol.
	DisplayDidEndReconfiguration(reconfiguration objectivec.IObject)
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGraphicsDisplayObserverObject wraps an existing Objective-C object that conforms to the VZGraphicsDisplayObserver protocol.
type VZGraphicsDisplayObserverObject struct {
	objectivec.Object
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZGraphicsDisplayObserverObject) BaseObject() objectivec.Object {
	return o.Object
}

// SPI: undocumented; may change or disappear between OS releases.
//
// VZGraphicsDisplayObserverObjectFromID constructs a [VZGraphicsDisplayObserverObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func VZGraphicsDisplayObserverObjectFromID(id objc.ID) VZGraphicsDisplayObserverObject {
	return VZGraphicsDisplayObserverObject{
		Object: objectivec.ObjectFromID(id),
	}
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZGraphicsDisplayObserverObject) DisplayDidBeginReconfiguration(reconfiguration objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("displayDidBeginReconfiguration:"), reconfiguration)
}

// SPI: undocumented; may change or disappear between OS releases.
func (o VZGraphicsDisplayObserverObject) DisplayDidEndReconfiguration(reconfiguration objectivec.IObject) {
	objc.SendIfResponds[struct{}](o.ID, objc.Sel("displayDidEndReconfiguration:"), reconfiguration)
}
