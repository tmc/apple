// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// WSDesktopCoordinateSpaceConverting protocol.
type WSDesktopCoordinateSpaceConverting interface {
	objectivec.IObject

	// ConvertReferenceLocationToScreenLocationForDisplayUUID protocol.
	ConvertReferenceLocationToScreenLocationForDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint

	// ConvertScreenLocationToDesktopLocationDisplayUUID protocol.
	ConvertScreenLocationToDesktopLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint
}

// WSDesktopCoordinateSpaceConvertingObject wraps an existing Objective-C object that conforms to the WSDesktopCoordinateSpaceConverting protocol.
type WSDesktopCoordinateSpaceConvertingObject struct {
	objectivec.Object
}

func (o WSDesktopCoordinateSpaceConvertingObject) BaseObject() objectivec.Object {
	return o.Object
}

// WSDesktopCoordinateSpaceConvertingObjectFromID constructs a [WSDesktopCoordinateSpaceConvertingObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func WSDesktopCoordinateSpaceConvertingObjectFromID(id objc.ID) WSDesktopCoordinateSpaceConvertingObject {
	return WSDesktopCoordinateSpaceConvertingObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o WSDesktopCoordinateSpaceConvertingObject) ConvertReferenceLocationToScreenLocationForDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](o.ID, objc.Sel("convertReferenceLocation:toScreenLocationForDisplayUUID:"), location, uuid)
	return rv
}
func (o WSDesktopCoordinateSpaceConvertingObject) ConvertScreenLocationToDesktopLocationDisplayUUID(location corefoundation.CGPoint, uuid objectivec.IObject) corefoundation.CGPoint {
	rv := objc.SendIfResponds[corefoundation.CGPoint](o.ID, objc.Sel("convertScreenLocationToDesktopLocation:displayUUID:"), location, uuid)
	return rv
}
