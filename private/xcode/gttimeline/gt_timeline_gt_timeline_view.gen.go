// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/coregraphics"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GTTimelineGTTimelineView] class.
var (
	_GTTimelineGTTimelineViewClass     GTTimelineGTTimelineViewClass
	_GTTimelineGTTimelineViewClassOnce sync.Once
)

func getGTTimelineGTTimelineViewClass() GTTimelineGTTimelineViewClass {
	_GTTimelineGTTimelineViewClassOnce.Do(func() {
		_GTTimelineGTTimelineViewClass = GTTimelineGTTimelineViewClass{class: objc.GetClass("GTTimeline.GTTimelineView")}
	})
	return _GTTimelineGTTimelineViewClass
}

// GetGTTimelineGTTimelineViewClass returns the class object for GTTimeline.GTTimelineView.
func GetGTTimelineGTTimelineViewClass() GTTimelineGTTimelineViewClass {
	return getGTTimelineGTTimelineViewClass()
}

type GTTimelineGTTimelineViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GTTimelineGTTimelineViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GTTimelineGTTimelineViewClass) Alloc() GTTimelineGTTimelineView {
	rv := objc.SendIfResponds[GTTimelineGTTimelineView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [GTTimelineGTTimelineView.CurrentColorSpace]
type GTTimelineGTTimelineView struct {
	appkit.NSView
}

// GTTimelineGTTimelineViewFromID constructs a [GTTimelineGTTimelineView] from an objc.ID.
func GTTimelineGTTimelineViewFromID(id objc.ID) GTTimelineGTTimelineView {
	return GTTimelineGTTimelineView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GTTimelineGTTimelineView implements IGTTimelineGTTimelineView.
var _ IGTTimelineGTTimelineView = GTTimelineGTTimelineView{}

// An interface definition for the [GTTimelineGTTimelineView] class.
//
// # Methods
//
//   - [IGTTimelineGTTimelineView.CurrentColorSpace]
type IGTTimelineGTTimelineView interface {
	appkit.INSView

	// Topic: Methods

	CurrentColorSpace() coregraphics.CGColorSpaceRef
}

// Init initializes the instance.
func (g GTTimelineGTTimelineView) Init() GTTimelineGTTimelineView {
	rv := objc.SendIfResponds[GTTimelineGTTimelineView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GTTimelineGTTimelineView) Autorelease() GTTimelineGTTimelineView {
	rv := objc.SendIfResponds[GTTimelineGTTimelineView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGTTimelineGTTimelineView creates a new GTTimelineGTTimelineView instance.
func NewGTTimelineGTTimelineView() GTTimelineGTTimelineView {
	class := getGTTimelineGTTimelineViewClass()
	rv := objc.SendIfResponds[GTTimelineGTTimelineView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGTTimelineGTTimelineViewWithCoder(coder objectivec.IObject) GTTimelineGTTimelineView {
	instance := getGTTimelineGTTimelineViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GTTimelineGTTimelineViewFromID(rv)
}

func NewGTTimelineGTTimelineViewWithFrame(frame corefoundation.CGRect) GTTimelineGTTimelineView {
	instance := getGTTimelineGTTimelineViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GTTimelineGTTimelineViewFromID(rv)
}

func (g GTTimelineGTTimelineView) CurrentColorSpace() coregraphics.CGColorSpaceRef {
	rv := objc.SendIfResponds[coregraphics.CGColorSpaceRef](g.ID, objc.Sel("currentColorSpace"))
	return coregraphics.CGColorSpaceRef(rv)
}
