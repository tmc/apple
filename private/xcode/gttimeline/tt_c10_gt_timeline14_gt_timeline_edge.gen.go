// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineEdge] class.
var (
	_GTTimelineEdgeClass     GTTimelineEdgeClass
	_GTTimelineEdgeClassOnce sync.Once
)

func getGTTimelineEdgeClass() GTTimelineEdgeClass {
	_GTTimelineEdgeClassOnce.Do(func() {
		_GTTimelineEdgeClass = GTTimelineEdgeClass{class: objc.GetClass("_TtC10GTTimeline14GTTimelineEdge")}
	})
	return _GTTimelineEdgeClass
}

// GetGTTimelineEdgeClass returns the class object for _TtC10GTTimeline14GTTimelineEdge.
func GetGTTimelineEdgeClass() GTTimelineEdgeClass {
	return getGTTimelineEdgeClass()
}

type GTTimelineEdgeClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineEdgeClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineEdgeClass) Alloc() GTTimelineEdge {
	rv := objc.SendIfResponds[GTTimelineEdge](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineEdge struct {
	objectivec.Object
}

// GTTimelineEdgeFromID constructs a [GTTimelineEdge] from an objc.ID.
func GTTimelineEdgeFromID(id objc.ID) GTTimelineEdge {
	return GTTimelineEdge{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineEdge struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineEdge embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineEdge] class.
type IGTTimelineEdge interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineEdge) Init() GTTimelineEdge {
	rv := objc.SendIfResponds[GTTimelineEdge](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineEdge) Autorelease() GTTimelineEdge {
	rv := objc.SendIfResponds[GTTimelineEdge](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineEdge creates a new GTTimelineEdge instance.
func NewGTTimelineEdge() GTTimelineEdge {
	class := getGTTimelineEdgeClass()
	rv := objc.SendIfResponds[GTTimelineEdge](objc.ID(class.class), objc.Sel("new"))
	return rv
}
