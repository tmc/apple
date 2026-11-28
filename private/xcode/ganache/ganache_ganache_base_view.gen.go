// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanacheBaseView] class.
var (
	_GanacheGanacheBaseViewClass     GanacheGanacheBaseViewClass
	_GanacheGanacheBaseViewClassOnce sync.Once
)

func getGanacheGanacheBaseViewClass() GanacheGanacheBaseViewClass {
	_GanacheGanacheBaseViewClassOnce.Do(func() {
		_GanacheGanacheBaseViewClass = GanacheGanacheBaseViewClass{class: objc.GetClass("Ganache.GanacheBaseView")}
	})
	return _GanacheGanacheBaseViewClass
}

// GetGanacheGanacheBaseViewClass returns the class object for Ganache.GanacheBaseView.
func GetGanacheGanacheBaseViewClass() GanacheGanacheBaseViewClass {
	return getGanacheGanacheBaseViewClass()
}

type GanacheGanacheBaseViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanacheBaseViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanacheBaseViewClass) Alloc() GanacheGanacheBaseView {
	rv := objc.SendIfResponds[GanacheGanacheBaseView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanacheBaseView struct {
	appkit.NSView
}

// GanacheGanacheBaseViewFromID constructs a [GanacheGanacheBaseView] from an objc.ID.
func GanacheGanacheBaseViewFromID(id objc.ID) GanacheGanacheBaseView {
	return GanacheGanacheBaseView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheGanacheBaseView implements IGanacheGanacheBaseView.
var _ IGanacheGanacheBaseView = GanacheGanacheBaseView{}

// An interface definition for the [GanacheGanacheBaseView] class.
type IGanacheGanacheBaseView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheGanacheBaseView) Init() GanacheGanacheBaseView {
	rv := objc.SendIfResponds[GanacheGanacheBaseView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanacheBaseView) Autorelease() GanacheGanacheBaseView {
	rv := objc.SendIfResponds[GanacheGanacheBaseView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanacheBaseView creates a new GanacheGanacheBaseView instance.
func NewGanacheGanacheBaseView() GanacheGanacheBaseView {
	class := getGanacheGanacheBaseViewClass()
	rv := objc.SendIfResponds[GanacheGanacheBaseView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanacheBaseViewWithCoder(coder objectivec.IObject) GanacheGanacheBaseView {
	instance := getGanacheGanacheBaseViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanacheBaseViewFromID(rv)
}

func NewGanacheGanacheBaseViewWithFrame(frame corefoundation.CGRect) GanacheGanacheBaseView {
	instance := getGanacheGanacheBaseViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheGanacheBaseViewFromID(rv)
}
