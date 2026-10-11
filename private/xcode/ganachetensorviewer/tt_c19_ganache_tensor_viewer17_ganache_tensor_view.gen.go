// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorView] class.
var (
	_GanacheTensorViewClass     GanacheTensorViewClass
	_GanacheTensorViewClassOnce sync.Once
)

func getGanacheTensorViewClass() GanacheTensorViewClass {
	_GanacheTensorViewClassOnce.Do(func() {
		_GanacheTensorViewClass = GanacheTensorViewClass{class: objc.GetClass("_TtC19GanacheTensorViewer17GanacheTensorView")}
	})
	return _GanacheTensorViewClass
}

// GetGanacheTensorViewClass returns the class object for _TtC19GanacheTensorViewer17GanacheTensorView.
func GetGanacheTensorViewClass() GanacheTensorViewClass {
	return getGanacheTensorViewClass()
}

type GanacheTensorViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewClass) Alloc() GanacheTensorView {
	rv := objc.SendIfResponds[GanacheTensorView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorView struct {
	appkit.NSView
}

// GanacheTensorViewFromID constructs a [GanacheTensorView] from an objc.ID.
func GanacheTensorViewFromID(id objc.ID) GanacheTensorView {
	return GanacheTensorView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheTensorView implements IGanacheTensorView.
var _ IGanacheTensorView = GanacheTensorView{}

// An interface definition for the [GanacheTensorView] class.
type IGanacheTensorView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheTensorView) Init() GanacheTensorView {
	rv := objc.SendIfResponds[GanacheTensorView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorView) Autorelease() GanacheTensorView {
	rv := objc.SendIfResponds[GanacheTensorView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorView creates a new GanacheTensorView instance.
func NewGanacheTensorView() GanacheTensorView {
	class := getGanacheTensorViewClass()
	rv := objc.SendIfResponds[GanacheTensorView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC19GanacheTensorViewer17GanacheTensorViewWithCoder(coder objectivec.IObject) GanacheTensorView {
	instance := getGanacheTensorViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheTensorViewFromID(rv)
}

func NewTtC19GanacheTensorViewer17GanacheTensorViewWithFrame(frame unsafe.Pointer) GanacheTensorView {
	instance := getGanacheTensorViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheTensorViewFromID(rv)
}
