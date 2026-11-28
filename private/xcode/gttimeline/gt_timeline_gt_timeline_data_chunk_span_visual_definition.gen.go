// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDataChunkSpanVisualDefinition] class.
var (
	_GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass     GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass
	_GTTimelineGTTimelineDataChunkSpanVisualDefinitionClassOnce sync.Once
)

func getGTTimelineGTTimelineDataChunkSpanVisualDefinitionClass() GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass {
	_GTTimelineGTTimelineDataChunkSpanVisualDefinitionClassOnce.Do(func() {
		_GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass = GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass{class: objc.GetClass("GTTimeline.GTTimelineDataChunkSpanVisualDefinition")}
	})
	return _GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass
}

// GetGTTimelineGTTimelineDataChunkSpanVisualDefinitionClass returns the class object for GTTimeline.GTTimelineDataChunkSpanVisualDefinition.
func GetGTTimelineGTTimelineDataChunkSpanVisualDefinitionClass() GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass {
	return getGTTimelineGTTimelineDataChunkSpanVisualDefinitionClass()
}

type GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDataChunkSpanVisualDefinitionClass) Alloc() GTTimelineGTTimelineDataChunkSpanVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkSpanVisualDefinition](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineDataChunkSpanVisualDefinition struct {
	objectivec.Object
}

// GTTimelineGTTimelineDataChunkSpanVisualDefinitionFromID constructs a [GTTimelineGTTimelineDataChunkSpanVisualDefinition] from an objc.ID.
func GTTimelineGTTimelineDataChunkSpanVisualDefinitionFromID(id objc.ID) GTTimelineGTTimelineDataChunkSpanVisualDefinition {
	return GTTimelineGTTimelineDataChunkSpanVisualDefinition{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDataChunkSpanVisualDefinition implements IGTTimelineGTTimelineDataChunkSpanVisualDefinition.
var _ IGTTimelineGTTimelineDataChunkSpanVisualDefinition = GTTimelineGTTimelineDataChunkSpanVisualDefinition{}

// An interface definition for the [GTTimelineGTTimelineDataChunkSpanVisualDefinition] class.
type IGTTimelineGTTimelineDataChunkSpanVisualDefinition interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDataChunkSpanVisualDefinition) Autorelease() GTTimelineGTTimelineDataChunkSpanVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDataChunkSpanVisualDefinition](g.ID, objc.Sel("autorelease"))
	return rv
}
