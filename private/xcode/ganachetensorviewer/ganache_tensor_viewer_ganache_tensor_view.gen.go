// Code generated from Apple documentation for ganachetensorviewer. DO NOT EDIT.

package ganachetensorviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTensorViewerGanacheTensorView] class.
var (
	_GanacheTensorViewerGanacheTensorViewClass     GanacheTensorViewerGanacheTensorViewClass
	_GanacheTensorViewerGanacheTensorViewClassOnce sync.Once
)

func getGanacheTensorViewerGanacheTensorViewClass() GanacheTensorViewerGanacheTensorViewClass {
	_GanacheTensorViewerGanacheTensorViewClassOnce.Do(func() {
		_GanacheTensorViewerGanacheTensorViewClass = GanacheTensorViewerGanacheTensorViewClass{class: objc.GetClass("GanacheTensorViewer.GanacheTensorView")}
	})
	return _GanacheTensorViewerGanacheTensorViewClass
}

// GetGanacheTensorViewerGanacheTensorViewClass returns the class object for GanacheTensorViewer.GanacheTensorView.
func GetGanacheTensorViewerGanacheTensorViewClass() GanacheTensorViewerGanacheTensorViewClass {
	return getGanacheTensorViewerGanacheTensorViewClass()
}

type GanacheTensorViewerGanacheTensorViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTensorViewerGanacheTensorViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTensorViewerGanacheTensorViewClass) Alloc() GanacheTensorViewerGanacheTensorView {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTensorViewerGanacheTensorView struct {
	appkit.NSView
}

// GanacheTensorViewerGanacheTensorViewFromID constructs a [GanacheTensorViewerGanacheTensorView] from an objc.ID.
func GanacheTensorViewerGanacheTensorViewFromID(id objc.ID) GanacheTensorViewerGanacheTensorView {
	return GanacheTensorViewerGanacheTensorView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheTensorViewerGanacheTensorView implements IGanacheTensorViewerGanacheTensorView.
var _ IGanacheTensorViewerGanacheTensorView = GanacheTensorViewerGanacheTensorView{}

// An interface definition for the [GanacheTensorViewerGanacheTensorView] class.
type IGanacheTensorViewerGanacheTensorView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheTensorViewerGanacheTensorView) Init() GanacheTensorViewerGanacheTensorView {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTensorViewerGanacheTensorView) Autorelease() GanacheTensorViewerGanacheTensorView {
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTensorViewerGanacheTensorView creates a new GanacheTensorViewerGanacheTensorView instance.
func NewGanacheTensorViewerGanacheTensorView() GanacheTensorViewerGanacheTensorView {
	class := getGanacheTensorViewerGanacheTensorViewClass()
	rv := objc.SendIfResponds[GanacheTensorViewerGanacheTensorView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheTensorViewerGanacheTensorViewWithCoder(coder objectivec.IObject) GanacheTensorViewerGanacheTensorView {
	instance := getGanacheTensorViewerGanacheTensorViewClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithCoder:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GanacheTensorViewerGanacheTensorView{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheTensorViewerGanacheTensorViewFromID(rv)
}

func NewGanacheTensorViewerGanacheTensorViewWithFrame(frame corefoundation.CGRect) GanacheTensorViewerGanacheTensorView {
	instance := getGanacheTensorViewerGanacheTensorViewClass().Alloc()
	if instance.ID != 0 && !objc.RespondsToSelector(instance.ID, objc.Sel("initWithFrame:")) {
		objc.SendIfResponds[struct{}](instance.ID, objc.Sel("release"))
		return GanacheTensorViewerGanacheTensorView{}
	}
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheTensorViewerGanacheTensorViewFromID(rv)
}
