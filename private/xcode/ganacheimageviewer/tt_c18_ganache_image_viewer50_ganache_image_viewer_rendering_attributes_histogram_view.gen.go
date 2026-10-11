// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerRenderingAttributesHistogramView] class.
var (
	_GanacheImageViewerRenderingAttributesHistogramViewClass     GanacheImageViewerRenderingAttributesHistogramViewClass
	_GanacheImageViewerRenderingAttributesHistogramViewClassOnce sync.Once
)

func getGanacheImageViewerRenderingAttributesHistogramViewClass() GanacheImageViewerRenderingAttributesHistogramViewClass {
	_GanacheImageViewerRenderingAttributesHistogramViewClassOnce.Do(func() {
		_GanacheImageViewerRenderingAttributesHistogramViewClass = GanacheImageViewerRenderingAttributesHistogramViewClass{class: objc.GetClass("_TtC18GanacheImageViewer50GanacheImageViewerRenderingAttributesHistogramView")}
	})
	return _GanacheImageViewerRenderingAttributesHistogramViewClass
}

// GetGanacheImageViewerRenderingAttributesHistogramViewClass returns the class object for _TtC18GanacheImageViewer50GanacheImageViewerRenderingAttributesHistogramView.
func GetGanacheImageViewerRenderingAttributesHistogramViewClass() GanacheImageViewerRenderingAttributesHistogramViewClass {
	return getGanacheImageViewerRenderingAttributesHistogramViewClass()
}

type GanacheImageViewerRenderingAttributesHistogramViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerRenderingAttributesHistogramViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerRenderingAttributesHistogramViewClass) Alloc() GanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesHistogramView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerRenderingAttributesHistogramView struct {
	appkit.NSView
}

// GanacheImageViewerRenderingAttributesHistogramViewFromID constructs a [GanacheImageViewerRenderingAttributesHistogramView] from an objc.ID.
func GanacheImageViewerRenderingAttributesHistogramViewFromID(id objc.ID) GanacheImageViewerRenderingAttributesHistogramView {
	return GanacheImageViewerRenderingAttributesHistogramView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerRenderingAttributesHistogramView implements IGanacheImageViewerRenderingAttributesHistogramView.
var _ IGanacheImageViewerRenderingAttributesHistogramView = GanacheImageViewerRenderingAttributesHistogramView{}

// An interface definition for the [GanacheImageViewerRenderingAttributesHistogramView] class.
type IGanacheImageViewerRenderingAttributesHistogramView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheImageViewerRenderingAttributesHistogramView) Init() GanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesHistogramView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerRenderingAttributesHistogramView) Autorelease() GanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesHistogramView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerRenderingAttributesHistogramView creates a new GanacheImageViewerRenderingAttributesHistogramView instance.
func NewGanacheImageViewerRenderingAttributesHistogramView() GanacheImageViewerRenderingAttributesHistogramView {
	class := getGanacheImageViewerRenderingAttributesHistogramViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerRenderingAttributesHistogramView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer50GanacheImageViewerRenderingAttributesHistogramViewWithCoder(coder objectivec.IObject) GanacheImageViewerRenderingAttributesHistogramView {
	instance := getGanacheImageViewerRenderingAttributesHistogramViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerRenderingAttributesHistogramViewFromID(rv)
}

func NewTtC18GanacheImageViewer50GanacheImageViewerRenderingAttributesHistogramViewWithFrame(frame unsafe.Pointer) GanacheImageViewerRenderingAttributesHistogramView {
	instance := getGanacheImageViewerRenderingAttributesHistogramViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerRenderingAttributesHistogramViewFromID(rv)
}

func (g GanacheImageViewerRenderingAttributesHistogramView) MouseDownCanMoveWindow() bool {
	rv := objc.SendIfResponds[bool](g.ID, objc.Sel("mouseDownCanMoveWindow"))
	return rv
}
