// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkSpanManager] class.
var (
	_GTTimelineDataChunkSpanManagerClass     GTTimelineDataChunkSpanManagerClass
	_GTTimelineDataChunkSpanManagerClassOnce sync.Once
)

func getGTTimelineDataChunkSpanManagerClass() GTTimelineDataChunkSpanManagerClass {
	_GTTimelineDataChunkSpanManagerClassOnce.Do(func() {
		_GTTimelineDataChunkSpanManagerClass = GTTimelineDataChunkSpanManagerClass{class: objc.GetClass("_TtC10GTTimeline30GTTimelineDataChunkSpanManager")}
	})
	return _GTTimelineDataChunkSpanManagerClass
}

// GetGTTimelineDataChunkSpanManagerClass returns the class object for _TtC10GTTimeline30GTTimelineDataChunkSpanManager.
func GetGTTimelineDataChunkSpanManagerClass() GTTimelineDataChunkSpanManagerClass {
	return getGTTimelineDataChunkSpanManagerClass()
}

type GTTimelineDataChunkSpanManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkSpanManagerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkSpanManagerClass) Alloc() GTTimelineDataChunkSpanManager {
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanManager](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineDataChunkSpanManager struct {
	objectivec.Object
}

// GTTimelineDataChunkSpanManagerFromID constructs a [GTTimelineDataChunkSpanManager] from an objc.ID.
func GTTimelineDataChunkSpanManagerFromID(id objc.ID) GTTimelineDataChunkSpanManager {
	return GTTimelineDataChunkSpanManager{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineDataChunkSpanManager struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineDataChunkSpanManager embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineDataChunkSpanManager] class.
type IGTTimelineDataChunkSpanManager interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineDataChunkSpanManager) Init() GTTimelineDataChunkSpanManager {
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanManager](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkSpanManager) Autorelease() GTTimelineDataChunkSpanManager {
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanManager](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkSpanManager creates a new GTTimelineDataChunkSpanManager instance.
func NewGTTimelineDataChunkSpanManager() GTTimelineDataChunkSpanManager {
	class := getGTTimelineDataChunkSpanManagerClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanManager](objc.ID(class.class), objc.Sel("new"))
	return rv
}
