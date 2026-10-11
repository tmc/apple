// Code generated from Apple documentation for signpostsupport. DO NOT EDIT.

package signpostsupport

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SignpostSupportLoggingSupportArchiveEvent protocol.
type SignpostSupportLoggingSupportArchiveEvent interface {
	objectivec.IObject

	// BeginWallTimeStringWithTimeZoneName protocol.
	BeginWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject

	// EndWallTimeStringWithTimeZoneName protocol.
	EndWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject
}

// SignpostSupportLoggingSupportArchiveEventObject wraps an existing Objective-C object that conforms to the SignpostSupportLoggingSupportArchiveEvent protocol.
type SignpostSupportLoggingSupportArchiveEventObject struct {
	objectivec.Object
}

func (o SignpostSupportLoggingSupportArchiveEventObject) BaseObject() objectivec.Object {
	return o.Object
}

// SignpostSupportLoggingSupportArchiveEventObjectFromID constructs a [SignpostSupportLoggingSupportArchiveEventObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SignpostSupportLoggingSupportArchiveEventObjectFromID(id objc.ID) SignpostSupportLoggingSupportArchiveEventObject {
	return SignpostSupportLoggingSupportArchiveEventObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SignpostSupportLoggingSupportArchiveEventObject) BeginWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("beginWallTimeStringWithTimeZoneName:"), name)
	return objectivec.Object{ID: rv}
}
func (o SignpostSupportLoggingSupportArchiveEventObject) EndWallTimeStringWithTimeZoneName(name objectivec.IObject) objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("endWallTimeStringWithTimeZoneName:"), name)
	return objectivec.Object{ID: rv}
}
