// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheTableElementFlippedDocumentView] class.
var (
	_GanacheTableElementFlippedDocumentViewClass     GanacheTableElementFlippedDocumentViewClass
	_GanacheTableElementFlippedDocumentViewClassOnce sync.Once
)

func getGanacheTableElementFlippedDocumentViewClass() GanacheTableElementFlippedDocumentViewClass {
	_GanacheTableElementFlippedDocumentViewClassOnce.Do(func() {
		_GanacheTableElementFlippedDocumentViewClass = GanacheTableElementFlippedDocumentViewClass{class: objc.GetClass("_TtCC7Ganache19GanacheTableElementP33_EBDC2A639A0045C6C2F55459FAFDAA8319FlippedDocumentView")}
	})
	return _GanacheTableElementFlippedDocumentViewClass
}

// GetGanacheTableElementFlippedDocumentViewClass returns the class object for _TtCC7Ganache19GanacheTableElementP33_EBDC2A639A0045C6C2F55459FAFDAA8319FlippedDocumentView.
func GetGanacheTableElementFlippedDocumentViewClass() GanacheTableElementFlippedDocumentViewClass {
	return getGanacheTableElementFlippedDocumentViewClass()
}

type GanacheTableElementFlippedDocumentViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheTableElementFlippedDocumentViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheTableElementFlippedDocumentViewClass) Alloc() GanacheTableElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheTableElementFlippedDocumentView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheTableElementFlippedDocumentView struct {
	appkit.NSView
}

// GanacheTableElementFlippedDocumentViewFromID constructs a [GanacheTableElementFlippedDocumentView] from an objc.ID.
func GanacheTableElementFlippedDocumentViewFromID(id objc.ID) GanacheTableElementFlippedDocumentView {
	return GanacheTableElementFlippedDocumentView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheTableElementFlippedDocumentView implements IGanacheTableElementFlippedDocumentView.
var _ IGanacheTableElementFlippedDocumentView = GanacheTableElementFlippedDocumentView{}

// An interface definition for the [GanacheTableElementFlippedDocumentView] class.
type IGanacheTableElementFlippedDocumentView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheTableElementFlippedDocumentView) Init() GanacheTableElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheTableElementFlippedDocumentView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheTableElementFlippedDocumentView) Autorelease() GanacheTableElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheTableElementFlippedDocumentView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheTableElementFlippedDocumentView creates a new GanacheTableElementFlippedDocumentView instance.
func NewGanacheTableElementFlippedDocumentView() GanacheTableElementFlippedDocumentView {
	class := getGanacheTableElementFlippedDocumentViewClass()
	rv := objc.SendIfResponds[GanacheTableElementFlippedDocumentView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheTableElementFlippedDocumentViewWithCoder(coder objectivec.IObject) GanacheTableElementFlippedDocumentView {
	instance := getGanacheTableElementFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheTableElementFlippedDocumentViewFromID(rv)
}

func NewGanacheTableElementFlippedDocumentViewWithFrame(frame corefoundation.CGRect) GanacheTableElementFlippedDocumentView {
	instance := getGanacheTableElementFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheTableElementFlippedDocumentViewFromID(rv)
}
