// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineEdge] class.
var (
	_GTTimelineGTTimelineEdgeClass     GTTimelineGTTimelineEdgeClass
	_GTTimelineGTTimelineEdgeClassOnce sync.Once
)

func getGTTimelineGTTimelineEdgeClass() GTTimelineGTTimelineEdgeClass {
	_GTTimelineGTTimelineEdgeClassOnce.Do(func() {
		_GTTimelineGTTimelineEdgeClass = GTTimelineGTTimelineEdgeClass{class: objc.GetClass("GTTimeline.GTTimelineEdge")}
	})
	return _GTTimelineGTTimelineEdgeClass
}

// GetGTTimelineGTTimelineEdgeClass returns the class object for GTTimeline.GTTimelineEdge.
func GetGTTimelineGTTimelineEdgeClass() GTTimelineGTTimelineEdgeClass {
	return getGTTimelineGTTimelineEdgeClass()
}

type GTTimelineGTTimelineEdgeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineEdgeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineEdgeClass) Alloc() GTTimelineGTTimelineEdge {
	rv := objc.SendIfResponds[GTTimelineGTTimelineEdge](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineEdge struct {
	objectivec.Object
}

// GTTimelineGTTimelineEdgeFromID constructs a [GTTimelineGTTimelineEdge] from an objc.ID.
func GTTimelineGTTimelineEdgeFromID(id objc.ID) GTTimelineGTTimelineEdge {
	return GTTimelineGTTimelineEdge{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineEdge implements IGTTimelineGTTimelineEdge.
var _ IGTTimelineGTTimelineEdge = GTTimelineGTTimelineEdge{}

// An interface definition for the [GTTimelineGTTimelineEdge] class.
type IGTTimelineGTTimelineEdge interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineEdge) Autorelease() GTTimelineGTTimelineEdge {
	rv := objc.SendIfResponds[GTTimelineGTTimelineEdge](g.ID, objc.Sel("autorelease"))
	return rv
}
