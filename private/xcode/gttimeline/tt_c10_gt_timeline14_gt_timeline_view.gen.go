// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineView] class.
var (
	_GTTimelineViewClass     GTTimelineViewClass
	_GTTimelineViewClassOnce sync.Once
)

func getGTTimelineViewClass() GTTimelineViewClass {
	_GTTimelineViewClassOnce.Do(func() {
		_GTTimelineViewClass = GTTimelineViewClass{class: objc.GetClass("_TtC10GTTimeline14GTTimelineView")}
	})
	return _GTTimelineViewClass
}

// GetGTTimelineViewClass returns the class object for _TtC10GTTimeline14GTTimelineView.
func GetGTTimelineViewClass() GTTimelineViewClass {
	return getGTTimelineViewClass()
}

type GTTimelineViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineViewClass) Alloc() GTTimelineView {
	rv := objc.SendIfResponds[GTTimelineView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineView.CurrentColorSpace]
type GTTimelineView struct {
	appkit.NSView
}

// GTTimelineViewFromID constructs a [GTTimelineView] from an objc.ID.
func GTTimelineViewFromID(id objc.ID) GTTimelineView {
	return GTTimelineView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GTTimelineView implements IGTTimelineView.
var _ IGTTimelineView = GTTimelineView{}

// An interface definition for the [GTTimelineView] class.
//
// # Methods
//
//   - [IGTTimelineView.CurrentColorSpace]
type IGTTimelineView interface {
	appkit.INSView

	// Topic: Methods

	CurrentColorSpace() *coregraphics.CGColorSpaceRef
}

// Init initializes the instance.
func (g GTTimelineView) Init() GTTimelineView {
	rv := objc.SendIfResponds[GTTimelineView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineView) Autorelease() GTTimelineView {
	rv := objc.SendIfResponds[GTTimelineView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineView creates a new GTTimelineView instance.
func NewGTTimelineView() GTTimelineView {
	class := getGTTimelineViewClass()
	rv := objc.SendIfResponds[GTTimelineView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtC10GTTimeline14GTTimelineViewWithCoder(coder objectivec.IObject) GTTimelineView {
	instance := getGTTimelineViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTimelineViewFromID(rv)
}

func NewTtC10GTTimeline14GTTimelineViewWithFrame(frame unsafe.Pointer) GTTimelineView {
	instance := getGTTimelineViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GTTimelineViewFromID(rv)
}

func (g GTTimelineView) CurrentColorSpace() *coregraphics.CGColorSpaceRef {
	rv := objc.SendIfResponds[unsafe.Pointer](g.ID, objc.Sel("currentColorSpace"))
	return (*coregraphics.CGColorSpaceRef)(rv)
}
