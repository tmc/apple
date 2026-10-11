// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDataChunkSpanVisualDefinition] class.
var (
	_GTTimelineDataChunkSpanVisualDefinitionClass     GTTimelineDataChunkSpanVisualDefinitionClass
	_GTTimelineDataChunkSpanVisualDefinitionClassOnce sync.Once
)

func getGTTimelineDataChunkSpanVisualDefinitionClass() GTTimelineDataChunkSpanVisualDefinitionClass {
	_GTTimelineDataChunkSpanVisualDefinitionClassOnce.Do(func() {
		_GTTimelineDataChunkSpanVisualDefinitionClass = GTTimelineDataChunkSpanVisualDefinitionClass{class: objc.GetClass("_TtC10GTTimeline39GTTimelineDataChunkSpanVisualDefinition")}
	})
	return _GTTimelineDataChunkSpanVisualDefinitionClass
}

// GetGTTimelineDataChunkSpanVisualDefinitionClass returns the class object for _TtC10GTTimeline39GTTimelineDataChunkSpanVisualDefinition.
func GetGTTimelineDataChunkSpanVisualDefinitionClass() GTTimelineDataChunkSpanVisualDefinitionClass {
	return getGTTimelineDataChunkSpanVisualDefinitionClass()
}

type GTTimelineDataChunkSpanVisualDefinitionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDataChunkSpanVisualDefinitionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDataChunkSpanVisualDefinitionClass) Alloc() GTTimelineDataChunkSpanVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanVisualDefinition](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineDataChunkSpanVisualDefinition struct {
	objectivec.Object
}

// GTTimelineDataChunkSpanVisualDefinitionFromID constructs a [GTTimelineDataChunkSpanVisualDefinition] from an objc.ID.
func GTTimelineDataChunkSpanVisualDefinitionFromID(id objc.ID) GTTimelineDataChunkSpanVisualDefinition {
	return GTTimelineDataChunkSpanVisualDefinition{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineDataChunkSpanVisualDefinition struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineDataChunkSpanVisualDefinition embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineDataChunkSpanVisualDefinition] class.
type IGTTimelineDataChunkSpanVisualDefinition interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineDataChunkSpanVisualDefinition) Init() GTTimelineDataChunkSpanVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanVisualDefinition](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDataChunkSpanVisualDefinition) Autorelease() GTTimelineDataChunkSpanVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanVisualDefinition](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDataChunkSpanVisualDefinition creates a new GTTimelineDataChunkSpanVisualDefinition instance.
func NewGTTimelineDataChunkSpanVisualDefinition() GTTimelineDataChunkSpanVisualDefinition {
	class := getGTTimelineDataChunkSpanVisualDefinitionClass()
	rv := objc.SendIfResponds[GTTimelineDataChunkSpanVisualDefinition](objc.ID(class.class), objc.Sel("new"))
	return rv
}
