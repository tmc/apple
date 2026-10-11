// Code generated from Apple documentation for gttimeline. DO NOT EDIT.

package gttimeline

import (
	"sync"
	"unsafe"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [FlippedDocumentView] class.
var (
	_FlippedDocumentViewClass     FlippedDocumentViewClass
	_FlippedDocumentViewClassOnce sync.Once
)

func getFlippedDocumentViewClass() FlippedDocumentViewClass {
	_FlippedDocumentViewClassOnce.Do(func() {
		_FlippedDocumentViewClass = FlippedDocumentViewClass{class: objc.GetClass("_TtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684419FlippedDocumentView")}
	})
	return _FlippedDocumentViewClass
}

// GetFlippedDocumentViewClass returns the class object for _TtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684419FlippedDocumentView.
func GetFlippedDocumentViewClass() FlippedDocumentViewClass {
	return getFlippedDocumentViewClass()
}

type FlippedDocumentViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (fc FlippedDocumentViewClass) Class() objc.Class {
	return fc.class
}

// Alloc allocates memory for a new instance of the class.
func (fc FlippedDocumentViewClass) Alloc() FlippedDocumentView {
	rv := objc.SendIfResponds[FlippedDocumentView](objc.ID(fc.class), objc.Sel("alloc"))
	return rv
}

// # Methods
//
//   - [FlippedDocumentView.Flipped]
type FlippedDocumentView struct {
	appkit.NSView
}

// FlippedDocumentViewFromID constructs a [FlippedDocumentView] from an objc.ID.
func FlippedDocumentViewFromID(id objc.ID) FlippedDocumentView {
	return FlippedDocumentView{NSView: appkit.NSViewFromID(id)}
}

// Ensure FlippedDocumentView implements IFlippedDocumentView.
var _ IFlippedDocumentView = FlippedDocumentView{}

// An interface definition for the [FlippedDocumentView] class.
//
// # Methods
//
//   - [IFlippedDocumentView.Flipped]
type IFlippedDocumentView interface {
	appkit.INSView

	// Topic: Methods

	Flipped() bool
}

// Init initializes the instance.
func (f FlippedDocumentView) Init() FlippedDocumentView {
	rv := objc.SendIfResponds[FlippedDocumentView](f.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (f FlippedDocumentView) Autorelease() FlippedDocumentView {
	rv := objc.SendIfResponds[FlippedDocumentView](f.ID, objc.Sel("autorelease"))
	return rv
}

// NewFlippedDocumentView creates a new FlippedDocumentView instance.
func NewFlippedDocumentView() FlippedDocumentView {
	class := getFlippedDocumentViewClass()
	rv := objc.SendIfResponds[FlippedDocumentView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewTtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684419FlippedDocumentViewWithCoder(coder objectivec.IObject) FlippedDocumentView {
	instance := getFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return FlippedDocumentViewFromID(rv)
}

func NewTtCC10GTTimeline21GTTimelineCoreElementP33_66FAD4364F5386B79C082E8628B2684419FlippedDocumentViewWithFrame(frame unsafe.Pointer) FlippedDocumentView {
	instance := getFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return FlippedDocumentViewFromID(rv)
}

func (f FlippedDocumentView) Flipped() bool {
	rv := objc.SendIfResponds[bool](f.ID, objc.Sel("flipped"))
	return rv
}
