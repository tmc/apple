// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineTracksListDelegate] class.
var (
	_GTTimelineGTTimelineTracksListDelegateClass     GTTimelineGTTimelineTracksListDelegateClass
	_GTTimelineGTTimelineTracksListDelegateClassOnce sync.Once
)

func getGTTimelineGTTimelineTracksListDelegateClass() GTTimelineGTTimelineTracksListDelegateClass {
	_GTTimelineGTTimelineTracksListDelegateClassOnce.Do(func() {
		_GTTimelineGTTimelineTracksListDelegateClass = GTTimelineGTTimelineTracksListDelegateClass{class: objc.GetClass("GTTimeline.GTTimelineTracksListDelegate")}
	})
	return _GTTimelineGTTimelineTracksListDelegateClass
}

// GetGTTimelineGTTimelineTracksListDelegateClass returns the class object for GTTimeline.GTTimelineTracksListDelegate.
func GetGTTimelineGTTimelineTracksListDelegateClass() GTTimelineGTTimelineTracksListDelegateClass {
	return getGTTimelineGTTimelineTracksListDelegateClass()
}

type GTTimelineGTTimelineTracksListDelegateClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineTracksListDelegateClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineTracksListDelegateClass) Alloc() GTTimelineGTTimelineTracksListDelegate {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTracksListDelegate](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineTracksListDelegate struct {
	objectivec.Object
}

// GTTimelineGTTimelineTracksListDelegateFromID constructs a [GTTimelineGTTimelineTracksListDelegate] from an objc.ID.
func GTTimelineGTTimelineTracksListDelegateFromID(id objc.ID) GTTimelineGTTimelineTracksListDelegate {
	return GTTimelineGTTimelineTracksListDelegate{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineTracksListDelegate implements IGTTimelineGTTimelineTracksListDelegate.
var _ IGTTimelineGTTimelineTracksListDelegate = GTTimelineGTTimelineTracksListDelegate{}

// An interface definition for the [GTTimelineGTTimelineTracksListDelegate] class.
type IGTTimelineGTTimelineTracksListDelegate interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineTracksListDelegate) Autorelease() GTTimelineGTTimelineTracksListDelegate {
	rv := objc.SendIfResponds[GTTimelineGTTimelineTracksListDelegate](g.ID, objc.Sel("autorelease"))
	return rv
}
