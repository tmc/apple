// Code generated from Apple documentation for skylight. DO NOT EDIT.

package skylight

import (
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// SLDataTimelineSessionProcessCollection protocol.
type SLDataTimelineSessionProcessCollection interface {
	objectivec.IObject

	// ForegroundAppPID protocol.
	ForegroundAppPID() int32

	// Processes protocol.
	Processes() objectivec.IObject

	// SessionSnapshotIndex protocol.
	SessionSnapshotIndex() uint64

	// SessionSnapshotTimestamp protocol.
	SessionSnapshotTimestamp() float64
}

// SLDataTimelineSessionProcessCollectionObject wraps an existing Objective-C object that conforms to the SLDataTimelineSessionProcessCollection protocol.
type SLDataTimelineSessionProcessCollectionObject struct {
	objectivec.Object
}

func (o SLDataTimelineSessionProcessCollectionObject) BaseObject() objectivec.Object {
	return o.Object
}

// SLDataTimelineSessionProcessCollectionObjectFromID constructs a [SLDataTimelineSessionProcessCollectionObject] from an objc.ID.
// The object is determined to conform to the protocol at runtime.
func SLDataTimelineSessionProcessCollectionObjectFromID(id objc.ID) SLDataTimelineSessionProcessCollectionObject {
	return SLDataTimelineSessionProcessCollectionObject{
		Object: objectivec.ObjectFromID(id),
	}
}

func (o SLDataTimelineSessionProcessCollectionObject) ForegroundAppPID() int32 {
	rv := objc.SendIfResponds[int32](o.ID, objc.Sel("foregroundAppPID"))
	return rv
}
func (o SLDataTimelineSessionProcessCollectionObject) Processes() objectivec.IObject {
	rv := objc.SendIfResponds[objc.ID](o.ID, objc.Sel("processes"))
	return objectivec.Object{ID: rv}
}
func (o SLDataTimelineSessionProcessCollectionObject) SessionSnapshotIndex() uint64 {
	rv := objc.SendIfResponds[uint64](o.ID, objc.Sel("sessionSnapshotIndex"))
	return rv
}
func (o SLDataTimelineSessionProcessCollectionObject) SessionSnapshotTimestamp() float64 {
	rv := objc.SendIfResponds[float64](o.ID, objc.Sel("sessionSnapshotTimestamp"))
	return rv
}
