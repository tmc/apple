// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunk] class.
var (
	_GTTimelineGTTimelineDataChunkClass     GTTimelineGTTimelineDataChunkClass
	_GTTimelineGTTimelineDataChunkClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkClass() GTTimelineGTTimelineDataChunkClass {
	_GTTimelineGTTimelineDataChunkClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkClass = GTTimelineGTTimelineDataChunkClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunk")}
	})
	return _GTTimelineGTTimelineDataChunkClass
}

// GetGTTimelineGTTimelineDataChunkClass returns the class object for GTTimeline.GTTimelineDataChunk.
func GetGTTimelineGTTimelineDataChunkClass() GTTimelineGTTimelineDataChunkClass {
	return getGTTimelineGTTimelineDataChunkClass()
}

type GTTimelineGTTimelineDataChunkClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkClass) Alloc() GTTimelineGTTimelineDataChunk {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunk](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineDataChunk struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkFromID constructs a [GTTimelineGTTimelineDataChunk] from an objc.ID.
func GTTimelineGTTimelineDataChunkFromID(id objc.ID) GTTimelineGTTimelineDataChunk {
	return GTTimelineGTTimelineDataChunk{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunk implements IGTTimelineGTTimelineDataChunk.
var _ IGTTimelineGTTimelineDataChunk = GTTimelineGTTimelineDataChunk{}

// An interface definition for the [GTTimelineGTTimelineDataChunk] class.
type IGTTimelineGTTimelineDataChunk interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunk) Autorelease() GTTimelineGTTimelineDataChunk {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunk](g.ID, objc.Sel("autorelease"))
	return rv
}
