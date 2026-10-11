// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBaseRenderView] class.
var (
	_GanacheBaseRenderViewClass     GanacheBaseRenderViewClass
	_GanacheBaseRenderViewClassOnce sync.Once
)

func getGanacheBaseRenderViewClass() GanacheBaseRenderViewClass {
	_GanacheBaseRenderViewClassOnce.Do(func() {
		_GanacheBaseRenderViewClass = GanacheBaseRenderViewClass{class: objc.GetClass("_TtC7Ganache21GanacheBaseRenderView")}
	})
	return _GanacheBaseRenderViewClass
}

// GetGanacheBaseRenderViewClass returns the class object for _TtC7Ganache21GanacheBaseRenderView.
func GetGanacheBaseRenderViewClass() GanacheBaseRenderViewClass {
	return getGanacheBaseRenderViewClass()
}

type GanacheBaseRenderViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBaseRenderViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBaseRenderViewClass) Alloc() GanacheBaseRenderView {
	rv := objc.SendIfResponds[GanacheBaseRenderView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheBaseRenderView struct {
	appkit.NSView
}

// GanacheBaseRenderViewFromID constructs a [GanacheBaseRenderView] from an objc.ID.
func GanacheBaseRenderViewFromID(id objc.ID) GanacheBaseRenderView {
	return GanacheBaseRenderView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheBaseRenderView implements IGanacheBaseRenderView.
var _ IGanacheBaseRenderView = GanacheBaseRenderView{}

// An interface definition for the [GanacheBaseRenderView] class.
type IGanacheBaseRenderView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheBaseRenderView) Init() GanacheBaseRenderView {
	rv := objc.SendIfResponds[GanacheBaseRenderView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBaseRenderView) Autorelease() GanacheBaseRenderView {
	rv := objc.SendIfResponds[GanacheBaseRenderView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBaseRenderView creates a new GanacheBaseRenderView instance.
func NewGanacheBaseRenderView() GanacheBaseRenderView {
	class := getGanacheBaseRenderViewClass()
	rv := objc.SendIfResponds[GanacheBaseRenderView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC7Ganache21GanacheBaseRenderViewWithCoder(coder objectivec.IObject) GanacheBaseRenderView {
	instance := getGanacheBaseRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheBaseRenderViewFromID(rv)
}

func NewTtC7Ganache21GanacheBaseRenderViewWithFrame(frame unsafe.Pointer) GanacheBaseRenderView {
	instance := getGanacheBaseRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheBaseRenderViewFromID(rv)
}
