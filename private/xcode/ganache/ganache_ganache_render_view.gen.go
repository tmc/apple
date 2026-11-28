// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheRenderView] class.
var (
	_GanacheGanacheRenderViewClass     GanacheGanacheRenderViewClass
	_GanacheGanacheRenderViewClassOnce sync.Once
)

func getGanacheGanacheRenderViewClass() GanacheGanacheRenderViewClass {
	_GanacheGanacheRenderViewClassOnce.Do(func() {
		_GanacheGanacheRenderViewClass = GanacheGanacheRenderViewClass{class: objc.GetClass("Ganache.GanacheRenderView")}
	})
	return _GanacheGanacheRenderViewClass
}

// GetGanacheGanacheRenderViewClass returns the class object for Ganache.GanacheRenderView.
func GetGanacheGanacheRenderViewClass() GanacheGanacheRenderViewClass {
	return getGanacheGanacheRenderViewClass()
}

type GanacheGanacheRenderViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheRenderViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheRenderViewClass) Alloc() GanacheGanacheRenderView {
	rv := objc.SendIfResponds[GanacheGanacheRenderView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheGanacheRenderView.SetOpaque]
type GanacheGanacheRenderView struct {
	GanacheGanacheBaseRenderView
}

// GanacheGanacheRenderViewFromID constructs a [GanacheGanacheRenderView] from an objc.ID.
func GanacheGanacheRenderViewFromID(id objc.ID) GanacheGanacheRenderView {
	return GanacheGanacheRenderView{GanacheGanacheBaseRenderView: GanacheGanacheBaseRenderViewFromID(id)}
}

// Ensure GanacheGanacheRenderView implements IGanacheGanacheRenderView.
var _ IGanacheGanacheRenderView = GanacheGanacheRenderView{}

// An interface definition for the [GanacheGanacheRenderView] class.
//
// # Methods
//
//   - [IGanacheGanacheRenderView.SetOpaque]
type IGanacheGanacheRenderView interface {
	IGanacheGanacheBaseRenderView

	// Topic: Methods

	SetOpaque(opaque bool)
}

// Init initializes the instance.
func (g GanacheGanacheRenderView) Init() GanacheGanacheRenderView {
	rv := objc.SendIfResponds[GanacheGanacheRenderView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheRenderView) Autorelease() GanacheGanacheRenderView {
	rv := objc.SendIfResponds[GanacheGanacheRenderView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanacheRenderView creates a new GanacheGanacheRenderView instance.
func NewGanacheGanacheRenderView() GanacheGanacheRenderView {
	class := getGanacheGanacheRenderViewClass()
	rv := objc.SendIfResponds[GanacheGanacheRenderView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanacheRenderViewWithCoder(coder objectivec.IObject) GanacheGanacheRenderView {
	instance := getGanacheGanacheRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanacheRenderViewFromID(rv)
}

func NewGanacheGanacheRenderViewWithFrame(frame corefoundation.CGRect) GanacheGanacheRenderView {
	instance := getGanacheGanacheRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheGanacheRenderViewFromID(rv)
}

func (g GanacheGanacheRenderView) SetOpaque(opaque bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOpaque:"), opaque)
}
