// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GTTimelineDataChunkFetchOperation] class.
var (
	_GTTimelineDataChunkFetchOperationClass     GTTimelineDataChunkFetchOperationClass
	_GTTimelineDataChunkFetchOperationClassOnce sync.Once
)

func getGTTimelineDataChunkFetchOperationClass() GTTimelineDataChunkFetchOperationClass {
	_GTTimelineDataChunkFetchOperationClassOnce.Do(func() {
		_GTTimelineDataChunkFetchOperationClass = GTTimelineDataChunkFetchOperationClass{class: objc.GetClass("_TtC10GTTimeline33GTTimelineDataChunkFetchOperation")}
	})
	return _GTTimelineDataChunkFetchOperationClass
}

// GetGTTimelineDataChunkFetchOperationClass returns the class object for _TtC10GTTimeline33GTTimelineDataChunkFetchOperation.
func GetGTTimelineDataChunkFetchOperationClass() GTTimelineDataChunkFetchOperationClass {
	return getGTTimelineDataChunkFetchOperationClass()
}

type GTTimelineDataChunkFetchOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkFetchOperationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkFetchOperationClass) Alloc() GTTimelineDataChunkFetchOperation {
	rv := objc.SendIfResponds[GTTimelineDataChunkFetchOperation](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineDataChunkFetchOperation struct {
	foundation.NSOperation
}

// GTTimelineDataChunkFetchOperationFromID constructs a [GTTimelineDataChunkFetchOperation] from an objc.ID.
func GTTimelineDataChunkFetchOperationFromID(id objc.ID) GTTimelineDataChunkFetchOperation {
	return GTTimelineDataChunkFetchOperation{NSOperation: foundation.NSOperationFromID(id)}
}

// Ensure GTTimelineDataChunkFetchOperation implements IGTTimelineDataChunkFetchOperation.
var _ IGTTimelineDataChunkFetchOperation = GTTimelineDataChunkFetchOperation{}

// An interface definition for the [GTTimelineDataChunkFetchOperation] class.
type IGTTimelineDataChunkFetchOperation interface {
	foundation.INSOperation
}

// Init initializes the instance.
func (g GTTimelineDataChunkFetchOperation) Init() GTTimelineDataChunkFetchOperation {
	rv := objc.SendIfResponds[GTTimelineDataChunkFetchOperation](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkFetchOperation) Autorelease() GTTimelineDataChunkFetchOperation {
	rv := objc.SendIfResponds[GTTimelineDataChunkFetchOperation](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkFetchOperation creates a new GTTimelineDataChunkFetchOperation instance.
func NewGTTimelineDataChunkFetchOperation() GTTimelineDataChunkFetchOperation {
	class := getGTTimelineDataChunkFetchOperationClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkFetchOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}
