// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [GanacheRenderLayer] class.
var (
	_GanacheRenderLayerClass     GanacheRenderLayerClass
	_GanacheRenderLayerClassOnce sync.Once
)

func getGanacheRenderLayerClass() GanacheRenderLayerClass {
	_GanacheRenderLayerClassOnce.Do(func() {
		_GanacheRenderLayerClass = GanacheRenderLayerClass{class: objc.GetClass("_TtC7Ganache18GanacheRenderLayer")}
	})
	return _GanacheRenderLayerClass
}

// GetGanacheRenderLayerClass returns the class object for _TtC7Ganache18GanacheRenderLayer.
func GetGanacheRenderLayerClass() GanacheRenderLayerClass {
	return getGanacheRenderLayerClass()
}

type GanacheRenderLayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRenderLayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRenderLayerClass) Alloc() GanacheRenderLayer {
	rv := objc.SendIfResponds[GanacheRenderLayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheRenderLayer struct {
	quartzcore.CAMetalLayer
}

// GanacheRenderLayerFromID constructs a [GanacheRenderLayer] from an objc.ID.
func GanacheRenderLayerFromID(id objc.ID) GanacheRenderLayer {
	return GanacheRenderLayer{CAMetalLayer: quartzcore.CAMetalLayerFromID(id)}
}

// Ensure GanacheRenderLayer implements IGanacheRenderLayer.
var _ IGanacheRenderLayer = GanacheRenderLayer{}

// An interface definition for the [GanacheRenderLayer] class.
type IGanacheRenderLayer interface {
	quartzcore.ICAMetalLayer
}

// Init initializes the instance.
func (g GanacheRenderLayer) Init() GanacheRenderLayer {
	rv := objc.SendIfResponds[GanacheRenderLayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRenderLayer) Autorelease() GanacheRenderLayer {
	rv := objc.SendIfResponds[GanacheRenderLayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheRenderLayer creates a new GanacheRenderLayer instance.
func NewGanacheRenderLayer() GanacheRenderLayer {
	class := getGanacheRenderLayerClass()
	rv := objc.SendIfResponds[GanacheRenderLayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}
