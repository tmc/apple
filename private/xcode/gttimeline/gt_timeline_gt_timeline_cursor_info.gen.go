// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineCursorInfo] class.
var (
	_GTTimelineGTTimelineCursorInfoClass     GTTimelineGTTimelineCursorInfoClass
	_GTTimelineGTTimelineCursorInfoClassOnce sync.Once
)

func getGTTimelineGTTimelineCursorInfoClass() GTTimelineGTTimelineCursorInfoClass {
	_GTTimelineGTTimelineCursorInfoClassOnce.Do(func() {
		_GTTimelineGTTimelineCursorInfoClass = GTTimelineGTTimelineCursorInfoClass{class: objc.GetClass("GTTimeline.GTTimelineCursorInfo")}
	})
	return _GTTimelineGTTimelineCursorInfoClass
}

// GetGTTimelineGTTimelineCursorInfoClass returns the class object for GTTimeline.GTTimelineCursorInfo.
func GetGTTimelineGTTimelineCursorInfoClass() GTTimelineGTTimelineCursorInfoClass {
	return getGTTimelineGTTimelineCursorInfoClass()
}

type GTTimelineGTTimelineCursorInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineCursorInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineCursorInfoClass) Alloc() GTTimelineGTTimelineCursorInfo {
	rv := objc.SendIfResponds[GTTimelineGTTimelineCursorInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineCursorInfo struct {
	objectivec.Object
}

// GTTimelineGTTimelineCursorInfoFromID constructs a [GTTimelineGTTimelineCursorInfo] from an objc.ID.
func GTTimelineGTTimelineCursorInfoFromID(id objc.ID) GTTimelineGTTimelineCursorInfo {
	return GTTimelineGTTimelineCursorInfo{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineCursorInfo implements IGTTimelineGTTimelineCursorInfo.
var _ IGTTimelineGTTimelineCursorInfo = GTTimelineGTTimelineCursorInfo{}

// An interface definition for the [GTTimelineGTTimelineCursorInfo] class.
type IGTTimelineGTTimelineCursorInfo interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineCursorInfo) Autorelease() GTTimelineGTTimelineCursorInfo {
	rv := objc.SendIfResponds[GTTimelineGTTimelineCursorInfo](g.ID, objc.Sel("autorelease"))
	return rv
}
