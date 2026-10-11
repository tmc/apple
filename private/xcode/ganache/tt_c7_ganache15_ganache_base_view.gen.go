// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheBaseView] class.
var (
	_GanacheBaseViewClass     GanacheBaseViewClass
	_GanacheBaseViewClassOnce sync.Once
)

func getGanacheBaseViewClass() GanacheBaseViewClass {
	_GanacheBaseViewClassOnce.Do(func() {
		_GanacheBaseViewClass = GanacheBaseViewClass{class: objc.GetClass("_TtC7Ganache15GanacheBaseView")}
	})
	return _GanacheBaseViewClass
}

// GetGanacheBaseViewClass returns the class object for _TtC7Ganache15GanacheBaseView.
func GetGanacheBaseViewClass() GanacheBaseViewClass {
	return getGanacheBaseViewClass()
}

type GanacheBaseViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheBaseViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheBaseViewClass) Alloc() GanacheBaseView {
	rv := objc.SendIfResponds[GanacheBaseView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheBaseView.Dealloc]
type GanacheBaseView struct {
	appkit.NSView
}

// GanacheBaseViewFromID constructs a [GanacheBaseView] from an objc.ID.
func GanacheBaseViewFromID(id objc.ID) GanacheBaseView {
	return GanacheBaseView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheBaseView implements IGanacheBaseView.
var _ IGanacheBaseView = GanacheBaseView{}

// An interface definition for the [GanacheBaseView] class.
//
// # Methods
//
//   - [IGanacheBaseView.Dealloc]
type IGanacheBaseView interface {
	appkit.INSView

	// Topic: Methods

	Dealloc()
}

// Init initializes the instance.
func (g GanacheBaseView) Init() GanacheBaseView {
	rv := objc.SendIfResponds[GanacheBaseView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheBaseView) Autorelease() GanacheBaseView {
	rv := objc.SendIfResponds[GanacheBaseView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheBaseView creates a new GanacheBaseView instance.
func NewGanacheBaseView() GanacheBaseView {
	class := getGanacheBaseViewClass()
	rv := objc.SendIfResponds[GanacheBaseView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC7Ganache15GanacheBaseViewWithCoder(coder objectivec.IObject) GanacheBaseView {
	instance := getGanacheBaseViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheBaseViewFromID(rv)
}

func NewTtC7Ganache15GanacheBaseViewWithFrame(frame unsafe.Pointer) GanacheBaseView {
	instance := getGanacheBaseViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheBaseViewFromID(rv)
}

func (g GanacheBaseView) Dealloc() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("dealloc"))
}
