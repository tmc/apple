// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineAssistantRenderer] class.
var (
	_GTTimelineAssistantRendererClass     GTTimelineAssistantRendererClass
	_GTTimelineAssistantRendererClassOnce sync.Once
)

func getGTTimelineAssistantRendererClass() GTTimelineAssistantRendererClass {
	_GTTimelineAssistantRendererClassOnce.Do(func() {
		_GTTimelineAssistantRendererClass = GTTimelineAssistantRendererClass{class: objc.GetClass("_TtC10GTTimeline27GTTimelineAssistantRenderer")}
	})
	return _GTTimelineAssistantRendererClass
}

// GetGTTimelineAssistantRendererClass returns the class object for _TtC10GTTimeline27GTTimelineAssistantRenderer.
func GetGTTimelineAssistantRendererClass() GTTimelineAssistantRendererClass {
	return getGTTimelineAssistantRendererClass()
}

type GTTimelineAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineAssistantRendererClass) Alloc() GTTimelineAssistantRenderer {
	rv := objc.SendIfResponds[GTTimelineAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineAssistantRenderer struct {
	objectivec.Object
}

// GTTimelineAssistantRendererFromID constructs a [GTTimelineAssistantRenderer] from an objc.ID.
func GTTimelineAssistantRendererFromID(id objc.ID) GTTimelineAssistantRenderer {
	return GTTimelineAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GTTimelineAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGTTimelineAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GTTimelineAssistantRenderer] class.
type IGTTimelineAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GTTimelineAssistantRenderer) Init() GTTimelineAssistantRenderer {
	rv := objc.SendIfResponds[GTTimelineAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineAssistantRenderer) Autorelease() GTTimelineAssistantRenderer {
	rv := objc.SendIfResponds[GTTimelineAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineAssistantRenderer creates a new GTTimelineAssistantRenderer instance.
func NewGTTimelineAssistantRenderer() GTTimelineAssistantRenderer {
	class := getGTTimelineAssistantRendererClass()
	rv := objc.SendIfResponds[GTTimelineAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
