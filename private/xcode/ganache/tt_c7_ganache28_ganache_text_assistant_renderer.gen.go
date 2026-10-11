// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTextAssistantRenderer] class.
var (
	_GanacheTextAssistantRendererClass     GanacheTextAssistantRendererClass
	_GanacheTextAssistantRendererClassOnce sync.Once
)

func getGanacheTextAssistantRendererClass() GanacheTextAssistantRendererClass {
	_GanacheTextAssistantRendererClassOnce.Do(func() {
		_GanacheTextAssistantRendererClass = GanacheTextAssistantRendererClass{class: objc.GetClass("_TtC7Ganache28GanacheTextAssistantRenderer")}
	})
	return _GanacheTextAssistantRendererClass
}

// GetGanacheTextAssistantRendererClass returns the class object for _TtC7Ganache28GanacheTextAssistantRenderer.
func GetGanacheTextAssistantRendererClass() GanacheTextAssistantRendererClass {
	return getGanacheTextAssistantRendererClass()
}

type GanacheTextAssistantRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTextAssistantRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTextAssistantRendererClass) Alloc() GanacheTextAssistantRenderer {
	rv := objc.SendIfResponds[GanacheTextAssistantRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTextAssistantRenderer struct {
	objectivec.Object
}

// GanacheTextAssistantRendererFromID constructs a [GanacheTextAssistantRenderer] from an objc.ID.
func GanacheTextAssistantRendererFromID(id objc.ID) GanacheTextAssistantRenderer {
	return GanacheTextAssistantRenderer{objectivec.Object{ID: id}}
}

// NOTE: GanacheTextAssistantRenderer struct embeds objectivec.Object (parent type unavailable) but
// IGanacheTextAssistantRenderer embeds the parent interface; skip compile-time assertion.

// An interface definition for the [GanacheTextAssistantRenderer] class.
type IGanacheTextAssistantRenderer interface {
	objectivec.IObject
}

// Init initializes the instance.
func (g GanacheTextAssistantRenderer) Init() GanacheTextAssistantRenderer {
	rv := objc.SendIfResponds[GanacheTextAssistantRenderer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTextAssistantRenderer) Autorelease() GanacheTextAssistantRenderer {
	rv := objc.SendIfResponds[GanacheTextAssistantRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTextAssistantRenderer creates a new GanacheTextAssistantRenderer instance.
func NewGanacheTextAssistantRenderer() GanacheTextAssistantRenderer {
	class := getGanacheTextAssistantRendererClass()
	rv := objc.SendIfResponds[GanacheTextAssistantRenderer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
