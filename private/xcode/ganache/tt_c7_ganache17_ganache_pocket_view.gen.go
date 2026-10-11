// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanachePocketView] class.
var (
	_GanachePocketViewClass     GanachePocketViewClass
	_GanachePocketViewClassOnce sync.Once
)

func getGanachePocketViewClass() GanachePocketViewClass {
	_GanachePocketViewClassOnce.Do(func() {
		_GanachePocketViewClass = GanachePocketViewClass{class: objc.GetClass("_TtC7Ganache17GanachePocketView")}
	})
	return _GanachePocketViewClass
}

// GetGanachePocketViewClass returns the class object for _TtC7Ganache17GanachePocketView.
func GetGanachePocketViewClass() GanachePocketViewClass {
	return getGanachePocketViewClass()
}

type GanachePocketViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanachePocketViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanachePocketViewClass) Alloc() GanachePocketView {
	rv := objc.SendIfResponds[GanachePocketView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanachePocketView struct {
	appkit.NSView
}

// GanachePocketViewFromID constructs a [GanachePocketView] from an objc.ID.
func GanachePocketViewFromID(id objc.ID) GanachePocketView {
	return GanachePocketView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanachePocketView implements IGanachePocketView.
var _ IGanachePocketView = GanachePocketView{}

// An interface definition for the [GanachePocketView] class.
type IGanachePocketView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanachePocketView) Init() GanachePocketView {
	rv := objc.SendIfResponds[GanachePocketView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanachePocketView) Autorelease() GanachePocketView {
	rv := objc.SendIfResponds[GanachePocketView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanachePocketView creates a new GanachePocketView instance.
func NewGanachePocketView() GanachePocketView {
	class := getGanachePocketViewClass()
	rv := objc.SendIfResponds[GanachePocketView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC7Ganache17GanachePocketViewWithCoder(coder objectivec.IObject) GanachePocketView {
	instance := getGanachePocketViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanachePocketViewFromID(rv)
}

func NewTtC7Ganache17GanachePocketViewWithFrame(frame unsafe.Pointer) GanachePocketView {
	instance := getGanachePocketViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanachePocketViewFromID(rv)
}
