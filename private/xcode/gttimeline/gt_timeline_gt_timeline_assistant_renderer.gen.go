// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineAssistantRenderer] class.
var (
	_GTTimelineGTTimelineAssistantRendererClass     GTTimelineGTTimelineAssistantRendererClass
	_GTTimelineGTTimelineAssistantRendererClassOnce sync.Once
)

func getGTTimelineGTTimelineAssistantRendererClass() GTTimelineGTTimelineAssistantRendererClass {
	_GTTimelineGTTimelineAssistantRendererClassOnce.Do(func() {
		_GTTimelineGTTimelineAssistantRendererClass = GTTimelineGTTimelineAssistantRendererClass{class: objc.GetClass("GTTimeline.GTTimelineAssistantRenderer")}
	})
	return _GTTimelineGTTimelineAssistantRendererClass
}

// GetGTTimelineGTTimelineAssistantRendererClass returns the class object for GTTimeline.GTTimelineAssistantRenderer.
func GetGTTimelineGTTimelineAssistantRendererClass() GTTimelineGTTimelineAssistantRendererClass {
	return getGTTimelineGTTimelineAssistantRendererClass()
}

type GTTimelineGTTimelineAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineAssistantRendererClass) Alloc() GTTimelineGTTimelineAssistantRenderer {
	rv := objc.SendIfResponds[GTTimelineGTTimelineAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineAssistantRenderer struct {
	objectivec.Object
}

// GTTimelineGTTimelineAssistantRendererFromID constructs a [GTTimelineGTTimelineAssistantRenderer] from an objc.ID.
func GTTimelineGTTimelineAssistantRendererFromID(id objc.ID) GTTimelineGTTimelineAssistantRenderer {
	return GTTimelineGTTimelineAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineAssistantRenderer implements IGTTimelineGTTimelineAssistantRenderer.
var _ IGTTimelineGTTimelineAssistantRenderer = GTTimelineGTTimelineAssistantRenderer{}

// An interface definition for the [GTTimelineGTTimelineAssistantRenderer] class.
type IGTTimelineGTTimelineAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineAssistantRenderer) Autorelease() GTTimelineGTTimelineAssistantRenderer {
	rv := objc.SendIfResponds[GTTimelineGTTimelineAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
