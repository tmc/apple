// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkSpanManager] class.
var (
	_GTTimelineGTTimelineDataChunkSpanManagerClass     GTTimelineGTTimelineDataChunkSpanManagerClass
	_GTTimelineGTTimelineDataChunkSpanManagerClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkSpanManagerClass() GTTimelineGTTimelineDataChunkSpanManagerClass {
	_GTTimelineGTTimelineDataChunkSpanManagerClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkSpanManagerClass = GTTimelineGTTimelineDataChunkSpanManagerClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkSpanManager")}
	})
	return _GTTimelineGTTimelineDataChunkSpanManagerClass
}

// GetGTTimelineGTTimelineDataChunkSpanManagerClass returns the class object for GTTimeline.GTTimelineDataChunkSpanManager.
func GetGTTimelineGTTimelineDataChunkSpanManagerClass() GTTimelineGTTimelineDataChunkSpanManagerClass {
	return getGTTimelineGTTimelineDataChunkSpanManagerClass()
}

type GTTimelineGTTimelineDataChunkSpanManagerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkSpanManagerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkSpanManagerClass) Alloc() GTTimelineGTTimelineDataChunkSpanManager {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkSpanManager](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineDataChunkSpanManager struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkSpanManagerFromID constructs a [GTTimelineGTTimelineDataChunkSpanManager] from an objc.ID.
func GTTimelineGTTimelineDataChunkSpanManagerFromID(id objc.ID) GTTimelineGTTimelineDataChunkSpanManager {
	return GTTimelineGTTimelineDataChunkSpanManager{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkSpanManager implements IGTTimelineGTTimelineDataChunkSpanManager.
var _ IGTTimelineGTTimelineDataChunkSpanManager = GTTimelineGTTimelineDataChunkSpanManager{}

// An interface definition for the [GTTimelineGTTimelineDataChunkSpanManager] class.
type IGTTimelineGTTimelineDataChunkSpanManager interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkSpanManager) Autorelease() GTTimelineGTTimelineDataChunkSpanManager {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkSpanManager](g.ID, objc.Sel("autorelease"))
	return rv
}
