// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheGanachePocketView] class.
var (
	_GanacheGanachePocketViewClass     GanacheGanachePocketViewClass
	_GanacheGanachePocketViewClassOnce sync.Once
)

func getGanacheGanachePocketViewClass() GanacheGanachePocketViewClass {
	_GanacheGanachePocketViewClassOnce.Do(func() {
		_GanacheGanachePocketViewClass = GanacheGanachePocketViewClass{class: objc.GetClass("Ganache.GanachePocketView")}
	})
	return _GanacheGanachePocketViewClass
}

// GetGanacheGanachePocketViewClass returns the class object for Ganache.GanachePocketView.
func GetGanacheGanachePocketViewClass() GanacheGanachePocketViewClass {
	return getGanacheGanachePocketViewClass()
}

type GanacheGanachePocketViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheGanachePocketViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheGanachePocketViewClass) Alloc() GanacheGanachePocketView {
	rv := objc.SendIfResponds[GanacheGanachePocketView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheGanachePocketView struct {
	appkit.NSView
}

// GanacheGanachePocketViewFromID constructs a [GanacheGanachePocketView] from an objc.ID.
func GanacheGanachePocketViewFromID(id objc.ID) GanacheGanachePocketView {
	return GanacheGanachePocketView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheGanachePocketView implements IGanacheGanachePocketView.
var _ IGanacheGanachePocketView = GanacheGanachePocketView{}

// An interface definition for the [GanacheGanachePocketView] class.
type IGanacheGanachePocketView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheGanachePocketView) Init() GanacheGanachePocketView {
	rv := objc.SendIfResponds[GanacheGanachePocketView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheGanachePocketView) Autorelease() GanacheGanachePocketView {
	rv := objc.SendIfResponds[GanacheGanachePocketView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheGanachePocketView creates a new GanacheGanachePocketView instance.
func NewGanacheGanachePocketView() GanacheGanachePocketView {
	class := getGanacheGanachePocketViewClass()
	rv := objc.SendIfResponds[GanacheGanachePocketView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheGanachePocketViewWithCoder(coder objectivec.IObject) GanacheGanachePocketView {
	instance := getGanacheGanachePocketViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheGanachePocketViewFromID(rv)
}

func NewGanacheGanachePocketViewWithFrame(frame corefoundation.CGRect) GanacheGanachePocketView {
	instance := getGanacheGanachePocketViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheGanachePocketViewFromID(rv)
}
