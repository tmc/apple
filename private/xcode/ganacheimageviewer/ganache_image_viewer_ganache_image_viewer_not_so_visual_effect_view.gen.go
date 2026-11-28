// Code generated from Apple documentation for ganacheimageviewer. DO NOT EDIT.

package ganacheimageviewer

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheImageViewerGanacheImageViewerNotSoVisualEffectView] class.
var (
	_GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass     GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass
	_GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClassOnce sync.Once
)

func getGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass() GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass {
	_GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClassOnce.Do(func() {
		_GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass = GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass{class: objc.GetClass("GanacheImageViewer.GanacheImageViewerNotSoVisualEffectView")}
	})
	return _GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass
}

// GetGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass returns the class object for GanacheImageViewer.GanacheImageViewerNotSoVisualEffectView.
func GetGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass() GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass {
	return getGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass()
}

type GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass) Alloc() GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerNotSoVisualEffectView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GanacheImageViewerGanacheImageViewerNotSoVisualEffectView.AwakeFromNib]
type GanacheImageViewerGanacheImageViewerNotSoVisualEffectView struct {
	appkit.NSVisualEffectView
}

// GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewFromID constructs a [GanacheImageViewerGanacheImageViewerNotSoVisualEffectView] from an objc.ID.
func GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewFromID(id objc.ID) GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	return GanacheImageViewerGanacheImageViewerNotSoVisualEffectView{NSVisualEffectView: appkit.NSVisualEffectViewFromID(id)}
}

// Ensure GanacheImageViewerGanacheImageViewerNotSoVisualEffectView implements IGanacheImageViewerGanacheImageViewerNotSoVisualEffectView.
var _ IGanacheImageViewerGanacheImageViewerNotSoVisualEffectView = GanacheImageViewerGanacheImageViewerNotSoVisualEffectView{}

// An interface definition for the [GanacheImageViewerGanacheImageViewerNotSoVisualEffectView] class.
//
// # Methods
//
//   - [IGanacheImageViewerGanacheImageViewerNotSoVisualEffectView.AwakeFromNib]
type IGanacheImageViewerGanacheImageViewerNotSoVisualEffectView interface {
	appkit.INSVisualEffectView

	// Topic: Methods

	AwakeFromNib()
}

// Init initializes the instance.
func (g GanacheImageViewerGanacheImageViewerNotSoVisualEffectView) Init() GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerNotSoVisualEffectView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheImageViewerGanacheImageViewerNotSoVisualEffectView) Autorelease() GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerNotSoVisualEffectView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheImageViewerGanacheImageViewerNotSoVisualEffectView creates a new GanacheImageViewerGanacheImageViewerNotSoVisualEffectView instance.
func NewGanacheImageViewerGanacheImageViewerNotSoVisualEffectView() GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	class := getGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass()
	rv := objc.SendIfResponds[GanacheImageViewerGanacheImageViewerNotSoVisualEffectView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewWithCoder(coder objectivec.IObject) GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	instance := getGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewFromID(rv)
}

func NewGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewWithFrame(frame corefoundation.CGRect) GanacheImageViewerGanacheImageViewerNotSoVisualEffectView {
	instance := getGanacheImageViewerGanacheImageViewerNotSoVisualEffectViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheImageViewerGanacheImageViewerNotSoVisualEffectViewFromID(rv)
}

func (g GanacheImageViewerGanacheImageViewerNotSoVisualEffectView) AwakeFromNib() {
	objc.SendIfResponds[struct{}](g.ID, objc.Sel("awakeFromNib"))
}
