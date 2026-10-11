// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineAssistantFoldRenderer] class.
var (
	_GTTimelineAssistantFoldRendererClass     GTTimelineAssistantFoldRendererClass
	_GTTimelineAssistantFoldRendererClassOnce sync.Once
)

func getGTTimelineAssistantFoldRendererClass() GTTimelineAssistantFoldRendererClass {
	_GTTimelineAssistantFoldRendererClassOnce.Do(func() {
		_GTTimelineAssistantFoldRendererClass = GTTimelineAssistantFoldRendererClass{class: objc.GetClass("_TtC10GTTimeline31GTTimelineAssistantFoldRenderer")}
	})
	return _GTTimelineAssistantFoldRendererClass
}

// GetGTTimelineAssistantFoldRendererClass returns the class object for _TtC10GTTimeline31GTTimelineAssistantFoldRenderer.
func GetGTTimelineAssistantFoldRendererClass() GTTimelineAssistantFoldRendererClass {
	return getGTTimelineAssistantFoldRendererClass()
}

type GTTimelineAssistantFoldRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineAssistantFoldRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineAssistantFoldRendererClass) Alloc() GTTimelineAssistantFoldRenderer {
	rv := objc.SendIfResponds[GTTimelineAssistantFoldRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineAssistantFoldRenderer struct {
	objectivec.Object
}

// GTTimelineAssistantFoldRendererFromID constructs a [GTTimelineAssistantFoldRenderer] from an objc.ID.
func GTTimelineAssistantFoldRendererFromID(id objc.ID) GTTimelineAssistantFoldRenderer {
	return GTTimelineAssistantFoldRenderer{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineAssistantFoldRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineAssistantFoldRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineAssistantFoldRenderer] class.
type IGTTimelineAssistantFoldRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineAssistantFoldRenderer) Init() GTTimelineAssistantFoldRenderer {
	rv := objc.SendIfResponds[GTTimelineAssistantFoldRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineAssistantFoldRenderer) Autorelease() GTTimelineAssistantFoldRenderer {
	rv := objc.SendIfResponds[GTTimelineAssistantFoldRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineAssistantFoldRenderer creates a new GTTimelineAssistantFoldRenderer instance.
func NewGTTimelineAssistantFoldRenderer() GTTimelineAssistantFoldRenderer {
	class := getGTTimelineAssistantFoldRendererClass()
	rv := objc.SendIfResponds[GTTimelineAssistantFoldRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
