// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineCursorInfo] class.
var (
	_GTTimelineCursorInfoClass     GTTimelineCursorInfoClass
	_GTTimelineCursorInfoClassOnce sync.Once
)

func getGTTimelineCursorInfoClass() GTTimelineCursorInfoClass {
	_GTTimelineCursorInfoClassOnce.Do(func() {
		_GTTimelineCursorInfoClass = GTTimelineCursorInfoClass{class: objc.GetClass("_TtC10GTTimeline20GTTimelineCursorInfo")}
	})
	return _GTTimelineCursorInfoClass
}

// GetGTTimelineCursorInfoClass returns the class object for _TtC10GTTimeline20GTTimelineCursorInfo.
func GetGTTimelineCursorInfoClass() GTTimelineCursorInfoClass {
	return getGTTimelineCursorInfoClass()
}

type GTTimelineCursorInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineCursorInfoClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineCursorInfoClass) Alloc() GTTimelineCursorInfo {
	rv := objc.SendIfResponds[GTTimelineCursorInfo](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineCursorInfo struct {
	objectivec.Object
}

// GTTimelineCursorInfoFromID constructs a [GTTimelineCursorInfo] from an objc.ID.
func GTTimelineCursorInfoFromID(id objc.ID) GTTimelineCursorInfo {
	return GTTimelineCursorInfo{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineCursorInfo struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineCursorInfo embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineCursorInfo] class.
type IGTTimelineCursorInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineCursorInfo) Init() GTTimelineCursorInfo {
	rv := objc.SendIfResponds[GTTimelineCursorInfo](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineCursorInfo) Autorelease() GTTimelineCursorInfo {
	rv := objc.SendIfResponds[GTTimelineCursorInfo](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineCursorInfo creates a new GTTimelineCursorInfo instance.
func NewGTTimelineCursorInfo() GTTimelineCursorInfo {
	class := getGTTimelineCursorInfoClass()
	rv := objc.SendIfResponds[GTTimelineCursorInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
