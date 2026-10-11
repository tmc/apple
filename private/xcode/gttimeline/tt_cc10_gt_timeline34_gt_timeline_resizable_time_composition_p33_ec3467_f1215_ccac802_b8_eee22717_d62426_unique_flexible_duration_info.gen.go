// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [UniqueFlexibleDurationInfo] class.
var (
	_UniqueFlexibleDurationInfoClass     UniqueFlexibleDurationInfoClass
	_UniqueFlexibleDurationInfoClassOnce sync.Once
)

func getUniqueFlexibleDurationInfoClass() UniqueFlexibleDurationInfoClass {
	_UniqueFlexibleDurationInfoClassOnce.Do(func() {
		_UniqueFlexibleDurationInfoClass = UniqueFlexibleDurationInfoClass{class: objc.GetClass("_TtCC10GTTimeline34GTTimelineResizableTimeCompositionP33_EC3467F1215CCAC802B8EEE22717D62426UniqueFlexibleDurationInfo")}
	})
	return _UniqueFlexibleDurationInfoClass
}

// GetUniqueFlexibleDurationInfoClass returns the class object for _TtCC10GTTimeline34GTTimelineResizableTimeCompositionP33_EC3467F1215CCAC802B8EEE22717D62426UniqueFlexibleDurationInfo.
func GetUniqueFlexibleDurationInfoClass() UniqueFlexibleDurationInfoClass {
	return getUniqueFlexibleDurationInfoClass()
}

type UniqueFlexibleDurationInfoClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (uc UniqueFlexibleDurationInfoClass) Class() objc.Class {
	return uc.class
}

// Alloc allocates memory for a new instance of the class.
func (uc UniqueFlexibleDurationInfoClass) Alloc() UniqueFlexibleDurationInfo {
	rv := objc.SendIfResponds[UniqueFlexibleDurationInfo](objc.ID(uc.class), objc.Sel("alloc"))
	return rv
}

type UniqueFlexibleDurationInfo struct {
	objectivec.Object
}

// UniqueFlexibleDurationInfoFromID constructs a [UniqueFlexibleDurationInfo] from an objc.ID.
func UniqueFlexibleDurationInfoFromID(id objc.ID) UniqueFlexibleDurationInfo {
	return UniqueFlexibleDurationInfo{objectivec.Object{ID: id}}
}

// NOTE: UniqueFlexibleDurationInfo struct embeds objectivec.Object (parent type unavailable) but
// IUniqueFlexibleDurationInfo embeds the parent interface; skip compile-time assertion.

// An interface definition for the [UniqueFlexibleDurationInfo] class.
type IUniqueFlexibleDurationInfo interface {
	objectivec.IObject
}

// Init initializes the instance.
func (u UniqueFlexibleDurationInfo) Init() UniqueFlexibleDurationInfo {
	rv := objc.SendIfResponds[UniqueFlexibleDurationInfo](u.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (u UniqueFlexibleDurationInfo) Autorelease() UniqueFlexibleDurationInfo {
	rv := objc.SendIfResponds[UniqueFlexibleDurationInfo](u.ID, objc.Sel("autorelease"))
	return rv
}

// NewUniqueFlexibleDurationInfo creates a new UniqueFlexibleDurationInfo instance.
func NewUniqueFlexibleDurationInfo() UniqueFlexibleDurationInfo {
	class := getUniqueFlexibleDurationInfoClass()
	rv := objc.SendIfResponds[UniqueFlexibleDurationInfo](objc.ID(class.class), objc.Sel("new"))
	return rv
}
