// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunk] class.
var (
	_GTTimelineDataChunkClass     GTTimelineDataChunkClass
	_GTTimelineDataChunkClassOnce sync.Once
)

func getGTTimelineDataChunkClass() GTTimelineDataChunkClass {
	_GTTimelineDataChunkClassOnce.Do(func() {
		_GTTimelineDataChunkClass = GTTimelineDataChunkClass{class: objc.GetClass("_TtC10GTTimeline19GTTimelineDataChunk")}
	})
	return _GTTimelineDataChunkClass
}

// GetGTTimelineDataChunkClass returns the class object for _TtC10GTTimeline19GTTimelineDataChunk.
func GetGTTimelineDataChunkClass() GTTimelineDataChunkClass {
	return getGTTimelineDataChunkClass()
}

type GTTimelineDataChunkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkClass) Alloc() GTTimelineDataChunk {
	rv := objc.SendIfResponds[GTTimelineDataChunk](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineDataChunk struct {
	objectivec.Object
}

// GTTimelineDataChunkFromID constructs a [GTTimelineDataChunk] from an objc.ID.
func GTTimelineDataChunkFromID(id objc.ID) GTTimelineDataChunk {
	return GTTimelineDataChunk{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineDataChunk struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineDataChunk embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineDataChunk] class.
type IGTTimelineDataChunk interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineDataChunk) Init() GTTimelineDataChunk {
	rv := objc.SendIfResponds[GTTimelineDataChunk](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunk) Autorelease() GTTimelineDataChunk {
	rv := objc.SendIfResponds[GTTimelineDataChunk](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunk creates a new GTTimelineDataChunk instance.
func NewGTTimelineDataChunk() GTTimelineDataChunk {
	class := getGTTimelineDataChunkClass()
	rv := objc.SendIfResponds[GTTimelineDataChunk](objc.ID(class.class), objc.Sel("new"))
	return rv
}
