// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView] class.
var (
	_GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass     GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass
	_GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass() GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass {
	_GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass = GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerRenderingAttributesHistogramView")}
	})
	return _GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass
}

// GetGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass returns the class object for GanacheImageViewer.GanacheImageViewerRenderingAttributesHistogramView.
func GetGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass() GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass {
	return getGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass()
}

type GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass) Alloc() GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView struct {
	appkit.NSView
}

// GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewFromID constructs a [GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView] from an objc.ID.
func GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewFromID(id objc.ID) GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	return GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView implements IGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView.
var _ IGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView = GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView] class.
type IGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView) Init() GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView) Autorelease() GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView creates a new GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView instance.
func NewGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView() GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	class := getGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	instance := getGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewWithFrame(frame corefoundation.CGRect) GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramView {
	instance := getGanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerGanacheImageViewerRenderingAttributesHistogramViewFromID(rv)
}
