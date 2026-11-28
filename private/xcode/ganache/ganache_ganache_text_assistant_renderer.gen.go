// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheTextAssistantRenderer] class.
var (
	_GanacheGanacheTextAssistantRendererClass     GanacheGanacheTextAssistantRendererClass
	_GanacheGanacheTextAssistantRendererClassOnce sync.Once
)

func getGanacheGanacheTextAssistantRendererClass() GanacheGanacheTextAssistantRendererClass {
	_GanacheGanacheTextAssistantRendererClassOnce.Do(func() {
		_GanacheGanacheTextAssistantRendererClass = GanacheGanacheTextAssistantRendererClass{class: objc.GetClass("Ganache.GanacheTextAssistantRenderer")}
	})
	return _GanacheGanacheTextAssistantRendererClass
}

// GetGanacheGanacheTextAssistantRendererClass returns the class object for Ganache.GanacheTextAssistantRenderer.
func GetGanacheGanacheTextAssistantRendererClass() GanacheGanacheTextAssistantRendererClass {
	return getGanacheGanacheTextAssistantRendererClass()
}

type GanacheGanacheTextAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheTextAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheTextAssistantRendererClass) Alloc() GanacheGanacheTextAssistantRenderer {
	rv := objc.SendIfResponds[GanacheGanacheTextAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheTextAssistantRenderer struct {
	objectivec.Object
}

// GanacheGanacheTextAssistantRendererFromID constructs a [GanacheGanacheTextAssistantRenderer] from an objc.ID.
func GanacheGanacheTextAssistantRendererFromID(id objc.ID) GanacheGanacheTextAssistantRenderer {
	return GanacheGanacheTextAssistantRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheTextAssistantRenderer implements IGanacheGanacheTextAssistantRenderer.
var _ IGanacheGanacheTextAssistantRenderer = GanacheGanacheTextAssistantRenderer{}

// An interface definition for the [GanacheGanacheTextAssistantRenderer] class.
type IGanacheGanacheTextAssistantRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheTextAssistantRenderer) Autorelease() GanacheGanacheTextAssistantRenderer {
	rv := objc.SendIfResponds[GanacheGanacheTextAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
