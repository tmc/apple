// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineAssistantFoldRenderer] class.
var (
	_GTTimelineGTTimelineAssistantFoldRendererClass     GTTimelineGTTimelineAssistantFoldRendererClass
	_GTTimelineGTTimelineAssistantFoldRendererClassOnce sync.Once
)

func getGTTimelineGTTimelineAssistantFoldRendererClass() GTTimelineGTTimelineAssistantFoldRendererClass {
	_GTTimelineGTTimelineAssistantFoldRendererClassOnce.Do(func() {
		_GTTimelineGTTimelineAssistantFoldRendererClass = GTTimelineGTTimelineAssistantFoldRendererClass{class: objc.GetClass("GTTimeline.GTTimelineAssistantFoldRenderer")}
	})
	return _GTTimelineGTTimelineAssistantFoldRendererClass
}

// GetGTTimelineGTTimelineAssistantFoldRendererClass returns the class object for GTTimeline.GTTimelineAssistantFoldRenderer.
func GetGTTimelineGTTimelineAssistantFoldRendererClass() GTTimelineGTTimelineAssistantFoldRendererClass {
	return getGTTimelineGTTimelineAssistantFoldRendererClass()
}

type GTTimelineGTTimelineAssistantFoldRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineAssistantFoldRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineAssistantFoldRendererClass) Alloc() GTTimelineGTTimelineAssistantFoldRenderer {
	rv := objc.SendIfResponds[GTTimelineGTTimelineAssistantFoldRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GTTimelineGTTimelineAssistantFoldRenderer struct {
	objectivec.Object
}

// GTTimelineGTTimelineAssistantFoldRendererFromID constructs a [GTTimelineGTTimelineAssistantFoldRenderer] from an objc.ID.
func GTTimelineGTTimelineAssistantFoldRendererFromID(id objc.ID) GTTimelineGTTimelineAssistantFoldRenderer {
	return GTTimelineGTTimelineAssistantFoldRenderer{objectivec.Object{ID: id}}
}

// Ensure GTTimelineGTTimelineAssistantFoldRenderer implements IGTTimelineGTTimelineAssistantFoldRenderer.
var _ IGTTimelineGTTimelineAssistantFoldRenderer = GTTimelineGTTimelineAssistantFoldRenderer{}

// An interface definition for the [GTTimelineGTTimelineAssistantFoldRenderer] class.
type IGTTimelineGTTimelineAssistantFoldRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineAssistantFoldRenderer) Autorelease() GTTimelineGTTimelineAssistantFoldRenderer {
	rv := objc.SendIfResponds[GTTimelineGTTimelineAssistantFoldRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
