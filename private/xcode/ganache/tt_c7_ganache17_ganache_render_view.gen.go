// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheRenderView] class.
var (
	_GanacheRenderViewClass     GanacheRenderViewClass
	_GanacheRenderViewClassOnce sync.Once
)

func getGanacheRenderViewClass() GanacheRenderViewClass {
	_GanacheRenderViewClassOnce.Do(func() {
		_GanacheRenderViewClass = GanacheRenderViewClass{class: objc.GetClass("_TtC7Ganache17GanacheRenderView")}
	})
	return _GanacheRenderViewClass
}

// GetGanacheRenderViewClass returns the class object for _TtC7Ganache17GanacheRenderView.
func GetGanacheRenderViewClass() GanacheRenderViewClass {
	return getGanacheRenderViewClass()
}

type GanacheRenderViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheRenderViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheRenderViewClass) Alloc() GanacheRenderView {
	rv := objc.SendIfResponds[GanacheRenderView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheRenderView.Opaque]
//   - [GanacheRenderView.SetOpaque]
type GanacheRenderView struct {
	GanacheBaseRenderView
}

// GanacheRenderViewFromID constructs a [GanacheRenderView] from an objc.ID.
func GanacheRenderViewFromID(id objc.ID) GanacheRenderView {
	return GanacheRenderView{GanacheBaseRenderView: GanacheBaseRenderViewFromID(id)}
}

// Ensure GanacheRenderView implements IGanacheRenderView.
var _ IGanacheRenderView = GanacheRenderView{}

// An interface definition for the [GanacheRenderView] class.
//
// # Methods
//
//   - [IGanacheRenderView.Opaque]
//   - [IGanacheRenderView.SetOpaque]
type IGanacheRenderView interface {
	IGanacheBaseRenderView

	// Topic: Methods

	Opaque() bool
	SetOpaque(value bool)
}

// Init initializes the instance.
func (g GanacheRenderView) Init() GanacheRenderView {
	rv := objc.SendIfResponds[GanacheRenderView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheRenderView) Autorelease() GanacheRenderView {
	rv := objc.SendIfResponds[GanacheRenderView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheRenderView creates a new GanacheRenderView instance.
func NewGanacheRenderView() GanacheRenderView {
	class := getGanacheRenderViewClass()
	rv := objc.SendIfResponds[GanacheRenderView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC7Ganache17GanacheRenderViewWithCoder(coder objectivec.IObject) GanacheRenderView {
	instance := getGanacheRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheRenderViewFromID(rv)
}

func NewTtC7Ganache17GanacheRenderViewWithFrame(frame unsafe.Pointer) GanacheRenderView {
	instance := getGanacheRenderViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheRenderViewFromID(rv)
}

func (g GanacheRenderView) Opaque() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("opaque"))
	return rv
}
func (g GanacheRenderView) SetOpaque(value bool) {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("setOpaque:"), value)
}
func (g GanacheRenderView) WantsUpdateLayer() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("wantsUpdateLayer"))
	return rv
}
