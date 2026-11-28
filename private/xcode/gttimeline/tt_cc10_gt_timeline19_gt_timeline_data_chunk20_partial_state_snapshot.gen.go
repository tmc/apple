// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [PartialStateSnapshot] class.
var (
	_PartialStateSnapshotClass     PartialStateSnapshotClass
	_PartialStateSnapshotClassOnce sync.Once
)

func getPartialStateSnapshotClass() PartialStateSnapshotClass {
	_PartialStateSnapshotClassOnce.Do(func() {
		_PartialStateSnapshotClass = PartialStateSnapshotClass{class: objc.GetClass("_TtCC10GTTimeline19GTTimelineDataChunk20PartialStateSnapshot")}
	})
	return _PartialStateSnapshotClass
}

// GetPartialStateSnapshotClass returns the class object for _TtCC10GTTimeline19GTTimelineDataChunk20PartialStateSnapshot.
func GetPartialStateSnapshotClass() PartialStateSnapshotClass {
	return getPartialStateSnapshotClass()
}

type PartialStateSnapshotClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (pc PartialStateSnapshotClass) Class() objc.Class {
	return pc.class
}

// Alloc allocates memory for a new instance of the class.
func (pc PartialStateSnapshotClass) Alloc() PartialStateSnapshot {
	rv := objc.SendIfResponds[PartialStateSnapshot](objc.ID(pc.class), objc.Sel("alloc"))
	return rv
}

type PartialStateSnapshot struct {
	objectivec.Object
}

// PartialStateSnapshotFromID constructs a [PartialStateSnapshot] from an objc.ID.
func PartialStateSnapshotFromID(id objc.ID) PartialStateSnapshot {
	return PartialStateSnapshot{objectivec.Object{ID: id}}
}

// Ensure PartialStateSnapshot implements IPartialStateSnapshot.
var _ IPartialStateSnapshot = PartialStateSnapshot{}

// An interface definition for the [PartialStateSnapshot] class.
type IPartialStateSnapshot interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (p PartialStateSnapshot) Autorelease() PartialStateSnapshot {
	rv := objc.SendIfResponds[PartialStateSnapshot](p.ID, objc.Sel("autorelease"))
	return rv
}
