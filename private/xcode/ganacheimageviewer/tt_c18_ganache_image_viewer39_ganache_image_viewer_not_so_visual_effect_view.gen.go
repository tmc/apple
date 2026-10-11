// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerNotSoVisualEffectView] class.
var (
	_GanacheImageViewerNotSoVisualEffectViewClass     GanacheImageViewerNotSoVisualEffectViewClass
	_GanacheImageViewerNotSoVisualEffectViewClassOnce sync.Once
)

func getGanacheImageViewerNotSoVisualEffectViewClass() GanacheImageViewerNotSoVisualEffectViewClass {
	_GanacheImageViewerNotSoVisualEffectViewClassOnce.Do(func() {
		_GanacheImageViewerNotSoVisualEffectViewClass = GanacheImageViewerNotSoVisualEffectViewClass{class: objc.GetClass("_TtC18GanacheImageViewer39GanacheImageViewerNotSoVisualEffectView")}
	})
	return _GanacheImageViewerNotSoVisualEffectViewClass
}

// GetGanacheImageViewerNotSoVisualEffectViewClass returns the class object for _TtC18GanacheImageViewer39GanacheImageViewerNotSoVisualEffectView.
func GetGanacheImageViewerNotSoVisualEffectViewClass() GanacheImageViewerNotSoVisualEffectViewClass {
	return getGanacheImageViewerNotSoVisualEffectViewClass()
}

type GanacheImageViewerNotSoVisualEffectViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerNotSoVisualEffectViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerNotSoVisualEffectViewClass) Alloc() GanacheImageViewerNotSoVisualEffectView {
	rv := objc.SendIfResponds[GanacheImageViewerNotSoVisualEffectView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerNotSoVisualEffectView.AwakeFromNib]
type GanacheImageViewerNotSoVisualEffectView struct {
	appkit.NSVisualEffectView
}

// GanacheImageViewerNotSoVisualEffectViewFromID constructs a [GanacheImageViewerNotSoVisualEffectView] from an objc.ID.
func GanacheImageViewerNotSoVisualEffectViewFromID(id objc.ID) GanacheImageViewerNotSoVisualEffectView {
	return GanacheImageViewerNotSoVisualEffectView{NSVisualEffectView: appkit.NSVisualEffectViewFromID(id)}
}

// Ensure GanacheImageViewerNotSoVisualEffectView implements IGanacheImageViewerNotSoVisualEffectView.
var _ IGanacheImageViewerNotSoVisualEffectView = GanacheImageViewerNotSoVisualEffectView{}

// An interface definition for the [GanacheImageViewerNotSoVisualEffectView] class.
//
// # Methods
//
//   - [IGanacheImageViewerNotSoVisualEffectView.AwakeFromNib]
type IGanacheImageViewerNotSoVisualEffectView interface {
	appkit.INSVisualEffectView

	// Topic: Methods

	AwakeFromNib()
}

// Init initializes the instance.
func (g GanacheImageViewerNotSoVisualEffectView) Init() GanacheImageViewerNotSoVisualEffectView {
	rv := objc.SendIfResponds[GanacheImageViewerNotSoVisualEffectView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerNotSoVisualEffectView) Autorelease() GanacheImageViewerNotSoVisualEffectView {
	rv := objc.SendIfResponds[GanacheImageViewerNotSoVisualEffectView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerNotSoVisualEffectView creates a new GanacheImageViewerNotSoVisualEffectView instance.
func NewGanacheImageViewerNotSoVisualEffectView() GanacheImageViewerNotSoVisualEffectView {
	class := getGanacheImageViewerNotSoVisualEffectViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerNotSoVisualEffectView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC18GanacheImageViewer39GanacheImageViewerNotSoVisualEffectViewWithCoder(coder objectivec.IObject) GanacheImageViewerNotSoVisualEffectView {
	instance := getGanacheImageViewerNotSoVisualEffectViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerNotSoVisualEffectViewFromID(rv)
}

func NewTtC18GanacheImageViewer39GanacheImageViewerNotSoVisualEffectViewWithFrame(frame unsafe.Pointer) GanacheImageViewerNotSoVisualEffectView {
	instance := getGanacheImageViewerNotSoVisualEffectViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerNotSoVisualEffectViewFromID(rv)
}

func (g GanacheImageViewerNotSoVisualEffectView) AwakeFromNib() {
	objc.SendIfResponds[objc.ID](g.ID, objc.Sel("awakeFromNib"))
}
