// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineDynamicRunnerProperties] class.
var (
	_GTTimelineDynamicRunnerPropertiesClass     GTTimelineDynamicRunnerPropertiesClass
	_GTTimelineDynamicRunnerPropertiesClassOnce sync.Once
)

func getGTTimelineDynamicRunnerPropertiesClass() GTTimelineDynamicRunnerPropertiesClass {
	_GTTimelineDynamicRunnerPropertiesClassOnce.Do(func() {
		_GTTimelineDynamicRunnerPropertiesClass = GTTimelineDynamicRunnerPropertiesClass{class: objc.GetClass("_TtC10GTTimeline33GTTimelineDynamicRunnerProperties")}
	})
	return _GTTimelineDynamicRunnerPropertiesClass
}

// GetGTTimelineDynamicRunnerPropertiesClass returns the class object for _TtC10GTTimeline33GTTimelineDynamicRunnerProperties.
func GetGTTimelineDynamicRunnerPropertiesClass() GTTimelineDynamicRunnerPropertiesClass {
	return getGTTimelineDynamicRunnerPropertiesClass()
}

type GTTimelineDynamicRunnerPropertiesClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineDynamicRunnerPropertiesClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineDynamicRunnerPropertiesClass) Alloc() GTTimelineDynamicRunnerProperties {
	rv := objc.SendIfResponds[GTTimelineDynamicRunnerProperties](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineDynamicRunnerProperties struct {
	objectivec.Object
}

// GTTimelineDynamicRunnerPropertiesFromID constructs a [GTTimelineDynamicRunnerProperties] from an objc.ID.
func GTTimelineDynamicRunnerPropertiesFromID(id objc.ID) GTTimelineDynamicRunnerProperties {
	return GTTimelineDynamicRunnerProperties{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineDynamicRunnerProperties struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineDynamicRunnerProperties embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineDynamicRunnerProperties] class.
type IGTTimelineDynamicRunnerProperties interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineDynamicRunnerProperties) Init() GTTimelineDynamicRunnerProperties {
	rv := objc.SendIfResponds[GTTimelineDynamicRunnerProperties](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineDynamicRunnerProperties) Autorelease() GTTimelineDynamicRunnerProperties {
	rv := objc.SendIfResponds[GTTimelineDynamicRunnerProperties](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineDynamicRunnerProperties creates a new GTTimelineDynamicRunnerProperties instance.
func NewGTTimelineDynamicRunnerProperties() GTTimelineDynamicRunnerProperties {
	class := getGTTimelineDynamicRunnerPropertiesClass()
	rv := objc.SendIfResponds[GTTimelineDynamicRunnerProperties](objc.ID(class.class), objc.Sel("new"))
	return rv
}
