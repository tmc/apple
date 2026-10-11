// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineTracksListDelegate] class.
var (
	_GTTimelineTracksListDelegateClass     GTTimelineTracksListDelegateClass
	_GTTimelineTracksListDelegateClassOnce sync.Once
)

func getGTTimelineTracksListDelegateClass() GTTimelineTracksListDelegateClass {
	_GTTimelineTracksListDelegateClassOnce.Do(func() {
		_GTTimelineTracksListDelegateClass = GTTimelineTracksListDelegateClass{class: objc.GetClass("_TtC10GTTimeline28GTTimelineTracksListDelegate")}
	})
	return _GTTimelineTracksListDelegateClass
}

// GetGTTimelineTracksListDelegateClass returns the class object for _TtC10GTTimeline28GTTimelineTracksListDelegate.
func GetGTTimelineTracksListDelegateClass() GTTimelineTracksListDelegateClass {
	return getGTTimelineTracksListDelegateClass()
}

type GTTimelineTracksListDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineTracksListDelegateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineTracksListDelegateClass) Alloc() GTTimelineTracksListDelegate {
	rv := objc.SendIfResponds[GTTimelineTracksListDelegate](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineTracksListDelegate struct {
	objectivec.Object
}

// GTTimelineTracksListDelegateFromID constructs a [GTTimelineTracksListDelegate] from an objc.ID.
func GTTimelineTracksListDelegateFromID(id objc.ID) GTTimelineTracksListDelegate {
	return GTTimelineTracksListDelegate{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineTracksListDelegate struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineTracksListDelegate embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineTracksListDelegate] class.
type IGTTimelineTracksListDelegate interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineTracksListDelegate) Init() GTTimelineTracksListDelegate {
	rv := objc.SendIfResponds[GTTimelineTracksListDelegate](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineTracksListDelegate) Autorelease() GTTimelineTracksListDelegate {
	rv := objc.SendIfResponds[GTTimelineTracksListDelegate](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineTracksListDelegate creates a new GTTimelineTracksListDelegate instance.
func NewGTTimelineTracksListDelegate() GTTimelineTracksListDelegate {
	class := getGTTimelineTracksListDelegateClass()
	rv := objc.SendIfResponds[GTTimelineTracksListDelegate](objc.ID(class.class), objc.Sel("new"))
	return rv
}
