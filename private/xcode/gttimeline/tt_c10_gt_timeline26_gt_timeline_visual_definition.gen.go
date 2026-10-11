// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineVisualDefinition] class.
var (
	_GTTimelineVisualDefinitionClass     GTTimelineVisualDefinitionClass
	_GTTimelineVisualDefinitionClassOnce sync.Once
)

func getGTTimelineVisualDefinitionClass() GTTimelineVisualDefinitionClass {
	_GTTimelineVisualDefinitionClassOnce.Do(func() {
		_GTTimelineVisualDefinitionClass = GTTimelineVisualDefinitionClass{class: objc.GetClass("_TtC10GTTimeline26GTTimelineVisualDefinition")}
	})
	return _GTTimelineVisualDefinitionClass
}

// GetGTTimelineVisualDefinitionClass returns the class object for _TtC10GTTimeline26GTTimelineVisualDefinition.
func GetGTTimelineVisualDefinitionClass() GTTimelineVisualDefinitionClass {
	return getGTTimelineVisualDefinitionClass()
}

type GTTimelineVisualDefinitionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineVisualDefinitionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineVisualDefinitionClass) Alloc() GTTimelineVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineVisualDefinition](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineVisualDefinition struct {
	objectivec.Object
}

// GTTimelineVisualDefinitionFromID constructs a [GTTimelineVisualDefinition] from an objc.ID.
func GTTimelineVisualDefinitionFromID(id objc.ID) GTTimelineVisualDefinition {
	return GTTimelineVisualDefinition{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineVisualDefinition struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineVisualDefinition embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineVisualDefinition] class.
type IGTTimelineVisualDefinition interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineVisualDefinition) Init() GTTimelineVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineVisualDefinition](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineVisualDefinition) Autorelease() GTTimelineVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineVisualDefinition](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineVisualDefinition creates a new GTTimelineVisualDefinition instance.
func NewGTTimelineVisualDefinition() GTTimelineVisualDefinition {
	class := getGTTimelineVisualDefinitionClass()
	rv := objc.SendIfResponds[GTTimelineVisualDefinition](objc.ID(class.class), objc.Sel("new"))
	return rv
}
