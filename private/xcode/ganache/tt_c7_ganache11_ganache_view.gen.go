// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheView] class.
var (
	_GanacheViewClass     GanacheViewClass
	_GanacheViewClassOnce sync.Once
)

func getGanacheViewClass() GanacheViewClass {
	_GanacheViewClassOnce.Do(func() {
		_GanacheViewClass = GanacheViewClass{class: objc.GetClass("_TtC7Ganache11GanacheView")}
	})
	return _GanacheViewClass
}

// GetGanacheViewClass returns the class object for _TtC7Ganache11GanacheView.
func GetGanacheViewClass() GanacheViewClass {
	return getGanacheViewClass()
}

type GanacheViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheViewClass) Alloc() GanacheView {
	rv := objc.SendIfResponds[GanacheView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheView struct {
	GanacheBaseView
}

// GanacheViewFromID constructs a [GanacheView] from an objc.ID.
func GanacheViewFromID(id objc.ID) GanacheView {
	return GanacheView{GanacheBaseView: GanacheBaseViewFromID(id)}
}

// Ensure GanacheView implements IGanacheView.
var _ IGanacheView = GanacheView{}

// An interface definition for the [GanacheView] class.
type IGanacheView interface {
	IGanacheBaseView
}

// Init initializes the instance.
func (g GanacheView) Init() GanacheView {
	rv := objc.SendIfResponds[GanacheView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheView) Autorelease() GanacheView {
	rv := objc.SendIfResponds[GanacheView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheView creates a new GanacheView instance.
func NewGanacheView() GanacheView {
	class := getGanacheViewClass()
	rv := objc.SendIfResponds[GanacheView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC7Ganache11GanacheViewWithCoder(coder objectivec.IObject) GanacheView {
	instance := getGanacheViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheViewFromID(rv)
}

func NewTtC7Ganache11GanacheViewWithFrame(frame unsafe.Pointer) GanacheView {
	instance := getGanacheViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheViewFromID(rv)
}

func (g GanacheView) AcceptsFirstResponder() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("acceptsFirstResponder"))
	return rv
}
