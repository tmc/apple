// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheRenderer] class.
var (
	_GanacheGanacheRendererClass     GanacheGanacheRendererClass
	_GanacheGanacheRendererClassOnce sync.Once
)

func getGanacheGanacheRendererClass() GanacheGanacheRendererClass {
	_GanacheGanacheRendererClassOnce.Do(func() {
		_GanacheGanacheRendererClass = GanacheGanacheRendererClass{class: objc.GetClass("Ganache.GanacheRenderer")}
	})
	return _GanacheGanacheRendererClass
}

// GetGanacheGanacheRendererClass returns the class object for Ganache.GanacheRenderer.
func GetGanacheGanacheRendererClass() GanacheGanacheRendererClass {
	return getGanacheGanacheRendererClass()
}

type GanacheGanacheRendererClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheRendererClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheRendererClass) Alloc() GanacheGanacheRenderer {
	rv := objc.SendIfResponds[GanacheGanacheRenderer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheRenderer struct {
	objectivec.Object
}

// GanacheGanacheRendererFromID constructs a [GanacheGanacheRenderer] from an objc.ID.
func GanacheGanacheRendererFromID(id objc.ID) GanacheGanacheRenderer {
	return GanacheGanacheRenderer{objectivec.Object{ID: id}}
}

// Ensure GanacheGanacheRenderer implements IGanacheGanacheRenderer.
var _ IGanacheGanacheRenderer = GanacheGanacheRenderer{}

// An interface definition for the [GanacheGanacheRenderer] class.
type IGanacheGanacheRenderer interface {
	objectivec.IObject
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheRenderer) Autorelease() GanacheGanacheRenderer {
	rv := objc.SendIfResponds[GanacheGanacheRenderer](g.ID, objc.Sel("autorelease"))
	return rv
}
