// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineDynamicRunnerProperties] class.
var (
	_GTTimelineGTTimelineDynamicRunnerPropertiesClass     GTTimelineGTTimelineDynamicRunnerPropertiesClass
	_GTTimelineGTTimelineDynamicRunnerPropertiesClassOnce sync.Once
)

func getGTTimelineGTTimelineDynamicRunnerPropertiesClass() GTTimelineGTTimelineDynamicRunnerPropertiesClass {
	_GTTimelineGTTimelineDynamicRunnerPropertiesClassOnce.Do(func() {
		_GTTimelineGTTimelineDynamicRunnerPropertiesClass = GTTimelineGTTimelineDynamicRunnerPropertiesClass{class: objc.GetClass("GTTimeline.GTTimelineDynamicRunnerProperties")}
	})
	return _GTTimelineGTTimelineDynamicRunnerPropertiesClass
}

// GetGTTimelineGTTimelineDynamicRunnerPropertiesClass returns the class object for GTTimeline.GTTimelineDynamicRunnerProperties.
func GetGTTimelineGTTimelineDynamicRunnerPropertiesClass() GTTimelineGTTimelineDynamicRunnerPropertiesClass {
	return getGTTimelineGTTimelineDynamicRunnerPropertiesClass()
}

type GTTimelineGTTimelineDynamicRunnerPropertiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineDynamicRunnerPropertiesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineDynamicRunnerPropertiesClass) Alloc() GTTimelineGTTimelineDynamicRunnerProperties {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDynamicRunnerProperties](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineDynamicRunnerProperties struct {
	objectivec.Object
}

// GTTimelineGTTimelineDynamicRunnerPropertiesFromID constructs a [GTTimelineGTTimelineDynamicRunnerProperties] from an objc.ID.
func GTTimelineGTTimelineDynamicRunnerPropertiesFromID(id objc.ID) GTTimelineGTTimelineDynamicRunnerProperties {
	return GTTimelineGTTimelineDynamicRunnerProperties{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineDynamicRunnerProperties implements IGTTimelineGTTimelineDynamicRunnerProperties.
var _ IGTTimelineGTTimelineDynamicRunnerProperties = GTTimelineGTTimelineDynamicRunnerProperties{}

// An interface definition for the [GTTimelineGTTimelineDynamicRunnerProperties] class.
type IGTTimelineGTTimelineDynamicRunnerProperties interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineDynamicRunnerProperties) Autorelease() GTTimelineGTTimelineDynamicRunnerProperties {
	rv := objc.SendIfResponds[GTTimelineGTTimelineDynamicRunnerProperties](g.ID, objc.Sel("autorelease"))
	return rv
}
