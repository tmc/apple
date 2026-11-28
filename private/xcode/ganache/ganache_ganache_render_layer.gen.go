// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
	"github.com/tmc/apple/quartzcore"
)

// The class instance for the [GanacheGanacheRenderLayer] class.
var (
	_GanacheGanacheRenderLayerClass     GanacheGanacheRenderLayerClass
	_GanacheGanacheRenderLayerClassOnce sync.Once
)

func getGanacheGanacheRenderLayerClass() GanacheGanacheRenderLayerClass {
	_GanacheGanacheRenderLayerClassOnce.Do(func() {
		_GanacheGanacheRenderLayerClass = GanacheGanacheRenderLayerClass{class: objc.GetClass("Ganache.GanacheRenderLayer")}
	})
	return _GanacheGanacheRenderLayerClass
}

// GetGanacheGanacheRenderLayerClass returns the class object for Ganache.GanacheRenderLayer.
func GetGanacheGanacheRenderLayerClass() GanacheGanacheRenderLayerClass {
	return getGanacheGanacheRenderLayerClass()
}

type GanacheGanacheRenderLayerClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheRenderLayerClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheRenderLayerClass) Alloc() GanacheGanacheRenderLayer {
	rv := objc.SendIfResponds[GanacheGanacheRenderLayer](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheRenderLayer struct {
	quartzcore.CAMetalLayer
}

// GanacheGanacheRenderLayerFromID constructs a [GanacheGanacheRenderLayer] from an objc.ID.
func GanacheGanacheRenderLayerFromID(id objc.ID) GanacheGanacheRenderLayer {
	return GanacheGanacheRenderLayer{CAMetalLayer: quartzcore.CAMetalLayerFromID(id)}
}

// Ensure GanacheGanacheRenderLayer implements IGanacheGanacheRenderLayer.
var _ IGanacheGanacheRenderLayer = GanacheGanacheRenderLayer{}

// An interface definition for the [GanacheGanacheRenderLayer] class.
type IGanacheGanacheRenderLayer interface {
	quartzcore.ICAMetalLayer
}

// Init initializes the instance.
func (g GanacheGanacheRenderLayer) Init() GanacheGanacheRenderLayer {
	rv := objc.SendIfResponds[GanacheGanacheRenderLayer](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheRenderLayer) Autorelease() GanacheGanacheRenderLayer {
	rv := objc.SendIfResponds[GanacheGanacheRenderLayer](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanacheRenderLayer creates a new GanacheGanacheRenderLayer instance.
func NewGanacheGanacheRenderLayer() GanacheGanacheRenderLayer {
	class := getGanacheGanacheRenderLayerClass()
	rv := objc.SendIfResponds[GanacheGanacheRenderLayer](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanacheRenderLayerWithCoder(coder objectivec.IObject) GanacheGanacheRenderLayer {
	instance := getGanacheGanacheRenderLayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanacheRenderLayerFromID(rv)
}

func NewGanacheGanacheRenderLayerWithLayer(layer objectivec.IObject) GanacheGanacheRenderLayer {
	instance := getGanacheGanacheRenderLayerClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithLayer:"), layer)
	return GanacheGanacheRenderLayerFromID(rv)
}
