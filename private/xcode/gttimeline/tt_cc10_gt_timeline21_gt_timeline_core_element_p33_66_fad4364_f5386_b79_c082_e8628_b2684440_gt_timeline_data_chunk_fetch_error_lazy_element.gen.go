// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkFetchErrorLazyElement] class.
var (
	_GTTimelineDataChunkFetchErrorLazyElementClass     GTTimelineDataChunkFetchErrorLazyElementClass
	_GTTimelineDataChunkFetchErrorLazyElementClassOnce sync.Once
)

func getGTTimelineDataChunkFetchErrorLazyElementClass() GTTimelineDataChunkFetchErrorLazyElementClass {
	_GTTimelineDataChunkFetchErrorLazyElementClassOnce.Do(func() {
		_GTTimelineDataChunkFetchErrorLazyElementClass = GTTimelineDataChunkFetchErrorLazyElementClass{class: objc.GetClass("_TtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684440GTTimelineDataChunkFetchErrorLazyElement")}
	})
	return _GTTimelineDataChunkFetchErrorLazyElementClass
}

// GetGTTimelineDataChunkFetchErrorLazyElementClass returns the class object for _TtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684440GTTimelineDataChunkFetchErrorLazyElement.
func GetGTTimelineDataChunkFetchErrorLazyElementClass() GTTimelineDataChunkFetchErrorLazyElementClass {
	return getGTTimelineDataChunkFetchErrorLazyElementClass()
}

type GTTimelineDataChunkFetchErrorLazyElementClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkFetchErrorLazyElementClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkFetchErrorLazyElementClass) Alloc() GTTimelineDataChunkFetchErrorLazyElement {
	rv := objc.SendIfResponds[GTTimelineDataChunkFetchErrorLazyElement](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineDataChunkFetchErrorLazyElement struct {
	objectivec.Object
}

// GTTimelineDataChunkFetchErrorLazyElementFromID constructs a [GTTimelineDataChunkFetchErrorLazyElement] from an objc.ID.
func GTTimelineDataChunkFetchErrorLazyElementFromID(id objc.ID) GTTimelineDataChunkFetchErrorLazyElement {
	return GTTimelineDataChunkFetchErrorLazyElement{objectivec.Object{ID: id}}
}

// Ensure GTTimelineDataChunkFetchErrorLazyElement implements IGTTimelineDataChunkFetchErrorLazyElement.
var _ IGTTimelineDataChunkFetchErrorLazyElement = GTTimelineDataChunkFetchErrorLazyElement{}

// An interface definition for the [GTTimelineDataChunkFetchErrorLazyElement] class.
type IGTTimelineDataChunkFetchErrorLazyElement interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkFetchErrorLazyElement) Autorelease() GTTimelineDataChunkFetchErrorLazyElement {
	rv := objc.SendIfResponds[GTTimelineDataChunkFetchErrorLazyElement](g.ID, objc.Sel("autorelease"))
	return rv
}
