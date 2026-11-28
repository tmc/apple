// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheBaseRenderView] class.
var (
	_GanacheGanacheBaseRenderViewClass     GanacheGanacheBaseRenderViewClass
	_GanacheGanacheBaseRenderViewClassOnce sync.Once
)

func getGanacheGanacheBaseRenderViewClass() GanacheGanacheBaseRenderViewClass {
	_GanacheGanacheBaseRenderViewClassOnce.Do(func() {
		_GanacheGanacheBaseRenderViewClass = GanacheGanacheBaseRenderViewClass{class: objc.GetClass("Ganache.GanacheBaseRenderView")}
	})
	return _GanacheGanacheBaseRenderViewClass
}

// GetGanacheGanacheBaseRenderViewClass returns the class object for Ganache.GanacheBaseRenderView.
func GetGanacheGanacheBaseRenderViewClass() GanacheGanacheBaseRenderViewClass {
	return getGanacheGanacheBaseRenderViewClass()
}

type GanacheGanacheBaseRenderViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheBaseRenderViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheBaseRenderViewClass) Alloc() GanacheGanacheBaseRenderView {
	rv := objc.SendIfResponds[GanacheGanacheBaseRenderView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheBaseRenderView struct {
	appkit.NSView
}

// GanacheGanacheBaseRenderViewFromID constructs a [GanacheGanacheBaseRenderView] from an objc.ID.
func GanacheGanacheBaseRenderViewFromID(id objc.ID) GanacheGanacheBaseRenderView {
	return GanacheGanacheBaseRenderView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheGanacheBaseRenderView implements IGanacheGanacheBaseRenderView.
var _ IGanacheGanacheBaseRenderView = GanacheGanacheBaseRenderView{}

// An interface definition for the [GanacheGanacheBaseRenderView] class.
type IGanacheGanacheBaseRenderView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheGanacheBaseRenderView) Init() GanacheGanacheBaseRenderView {
	rv := objc.SendIfResponds[GanacheGanacheBaseRenderView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheBaseRenderView) Autorelease() GanacheGanacheBaseRenderView {
	rv := objc.SendIfResponds[GanacheGanacheBaseRenderView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanacheBaseRenderView creates a new GanacheGanacheBaseRenderView instance.
func NewGanacheGanacheBaseRenderView() GanacheGanacheBaseRenderView {
	class := getGanacheGanacheBaseRenderViewClass()
	rv := objc.SendIfResponds[GanacheGanacheBaseRenderView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanacheBaseRenderViewWithCoder(coder objectivec.IObject) GanacheGanacheBaseRenderView {
	instance := getGanacheGanacheBaseRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanacheBaseRenderViewFromID(rv)
}

func NewGanacheGanacheBaseRenderViewWithFrame(frame corefoundation.CGRect) GanacheGanacheBaseRenderView {
	instance := getGanacheGanacheBaseRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheGanacheBaseRenderViewFromID(rv)
}
