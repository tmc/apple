// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineVisualDefinition] class.
var (
	_GTTimelineGTTimelineVisualDefinitionClass     GTTimelineGTTimelineVisualDefinitionClass
	_GTTimelineGTTimelineVisualDefinitionClassOnce sync.Once
)

func getGTTimelineGTTimelineVisualDefinitionClass() GTTimelineGTTimelineVisualDefinitionClass {
	_GTTimelineGTTimelineVisualDefinitionClassOnce.Do(func() {
		_GTTimelineGTTimelineVisualDefinitionClass = GTTimelineGTTimelineVisualDefinitionClass{class: objc.GetClass("GTTimeline.GTTimelineVisualDefinition")}
	})
	return _GTTimelineGTTimelineVisualDefinitionClass
}

// GetGTTimelineGTTimelineVisualDefinitionClass returns the class object for GTTimeline.GTTimelineVisualDefinition.
func GetGTTimelineGTTimelineVisualDefinitionClass() GTTimelineGTTimelineVisualDefinitionClass {
	return getGTTimelineGTTimelineVisualDefinitionClass()
}

type GTTimelineGTTimelineVisualDefinitionClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineVisualDefinitionClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineVisualDefinitionClass) Alloc() GTTimelineGTTimelineVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineGTTimelineVisualDefinition](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineVisualDefinition struct {
	objectivec.Object
}

// GTTimelineGTTimelineVisualDefinitionFromID constructs a [GTTimelineGTTimelineVisualDefinition] from an objc.ID.
func GTTimelineGTTimelineVisualDefinitionFromID(id objc.ID) GTTimelineGTTimelineVisualDefinition {
	return GTTimelineGTTimelineVisualDefinition{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineVisualDefinition implements IGTTimelineGTTimelineVisualDefinition.
var _ IGTTimelineGTTimelineVisualDefinition = GTTimelineGTTimelineVisualDefinition{}

// An interface definition for the [GTTimelineGTTimelineVisualDefinition] class.
type IGTTimelineGTTimelineVisualDefinition interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineVisualDefinition) Autorelease() GTTimelineGTTimelineVisualDefinition {
	rv := objc.SendIfResponds[GTTimelineGTTimelineVisualDefinition](g.ID, objc.Sel("autorelease"))
	return rv
}
