// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/foundation"
	"github.com/tmc/apple/objc"
)

// The class instance for the [GTTimelineGTTimelineDataChunkFetchOperation] class.
var (
	_GTTimelineGTTimelineDataChunkFetchOperationClass     GTTimelineGTTimelineDataChunkFetchOperationClass
	_GTTimelineGTTimelineDataChunkFetchOperationClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkFetchOperationClass() GTTimelineGTTimelineDataChunkFetchOperationClass {
	_GTTimelineGTTimelineDataChunkFetchOperationClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkFetchOperationClass = GTTimelineGTTimelineDataChunkFetchOperationClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkFetchOperation")}
	})
	return _GTTimelineGTTimelineDataChunkFetchOperationClass
}

// GetGTTimelineGTTimelineDataChunkFetchOperationClass returns the class object for GTTimeline.GTTimelineDataChunkFetchOperation.
func GetGTTimelineGTTimelineDataChunkFetchOperationClass() GTTimelineGTTimelineDataChunkFetchOperationClass {
	return getGTTimelineGTTimelineDataChunkFetchOperationClass()
}

type GTTimelineGTTimelineDataChunkFetchOperationClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkFetchOperationClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkFetchOperationClass) Alloc() GTTimelineGTTimelineDataChunkFetchOperation {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkFetchOperation](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineDataChunkFetchOperation struct {
	foundation.Operation
}

// GTTimelineGTTimelineDataChunkFetchOperationFromID constructs a [GTTimelineGTTimelineDataChunkFetchOperation] from an objc.ID.
func GTTimelineGTTimelineDataChunkFetchOperationFromID(id objc.ID) GTTimelineGTTimelineDataChunkFetchOperation {
	return GTTimelineGTTimelineDataChunkFetchOperation{Operation: foundation.OperationFromID(id)}
}

// Ensure GTTimelineGTTimelineDataChunkFetchOperation implements IGTTimelineGTTimelineDataChunkFetchOperation.
var _ IGTTimelineGTTimelineDataChunkFetchOperation = GTTimelineGTTimelineDataChunkFetchOperation{}

// An interface definition for the [GTTimelineGTTimelineDataChunkFetchOperation] class.
type IGTTimelineGTTimelineDataChunkFetchOperation interface {
	foundation.IOperation
}

// Init initializes the instance.
func (g GTTimelineGTTimelineDataChunkFetchOperation) Init() GTTimelineGTTimelineDataChunkFetchOperation {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkFetchOperation](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkFetchOperation) Autorelease() GTTimelineGTTimelineDataChunkFetchOperation {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkFetchOperation](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineDataChunkFetchOperation creates a new GTTimelineGTTimelineDataChunkFetchOperation instance.
func NewGTTimelineGTTimelineDataChunkFetchOperation() GTTimelineGTTimelineDataChunkFetchOperation {
	class := getGTTimelineGTTimelineDataChunkFetchOperationClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkFetchOperation](objc.ID(class.class), objc.Sel("new"))
	return rv
}
