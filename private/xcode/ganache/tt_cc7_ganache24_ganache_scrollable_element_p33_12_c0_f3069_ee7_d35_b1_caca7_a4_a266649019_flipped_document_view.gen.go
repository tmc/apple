// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheScrollableElementFlippedDocumentView] class.
var (
	_GanacheScrollableElementFlippedDocumentViewClass     GanacheScrollableElementFlippedDocumentViewClass
	_GanacheScrollableElementFlippedDocumentViewClassOnce sync.Once
)

func getGanacheScrollableElementFlippedDocumentViewClass() GanacheScrollableElementFlippedDocumentViewClass {
	_GanacheScrollableElementFlippedDocumentViewClassOnce.Do(func() {
		_GanacheScrollableElementFlippedDocumentViewClass = GanacheScrollableElementFlippedDocumentViewClass{class: objc.GetClass("_TtCC7Ganache24GanacheScrollableElementP33_12C0F3069EE7D35B1CACA7A4A266649019FlippedDocumentView")}
	})
	return _GanacheScrollableElementFlippedDocumentViewClass
}

// GetGanacheScrollableElementFlippedDocumentViewClass returns the class object for _TtCC7Ganache24GanacheScrollableElementP33_12C0F3069EE7D35B1CACA7A4A266649019FlippedDocumentView.
func GetGanacheScrollableElementFlippedDocumentViewClass() GanacheScrollableElementFlippedDocumentViewClass {
	return getGanacheScrollableElementFlippedDocumentViewClass()
}

type GanacheScrollableElementFlippedDocumentViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheScrollableElementFlippedDocumentViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheScrollableElementFlippedDocumentViewClass) Alloc() GanacheScrollableElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheScrollableElementFlippedDocumentView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheScrollableElementFlippedDocumentView struct {
	appkit.NSView
}

// GanacheScrollableElementFlippedDocumentViewFromID constructs a [GanacheScrollableElementFlippedDocumentView] from an objc.ID.
func GanacheScrollableElementFlippedDocumentViewFromID(id objc.ID) GanacheScrollableElementFlippedDocumentView {
	return GanacheScrollableElementFlippedDocumentView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheScrollableElementFlippedDocumentView implements IGanacheScrollableElementFlippedDocumentView.
var _ IGanacheScrollableElementFlippedDocumentView = GanacheScrollableElementFlippedDocumentView{}

// An interface definition for the [GanacheScrollableElementFlippedDocumentView] class.
type IGanacheScrollableElementFlippedDocumentView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheScrollableElementFlippedDocumentView) Init() GanacheScrollableElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheScrollableElementFlippedDocumentView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheScrollableElementFlippedDocumentView) Autorelease() GanacheScrollableElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheScrollableElementFlippedDocumentView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheScrollableElementFlippedDocumentView creates a new GanacheScrollableElementFlippedDocumentView instance.
func NewGanacheScrollableElementFlippedDocumentView() GanacheScrollableElementFlippedDocumentView {
	class := getGanacheScrollableElementFlippedDocumentViewClass()
	rv := objc.SendIfResponds[GanacheScrollableElementFlippedDocumentView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheScrollableElementFlippedDocumentViewWithCoder(coder objectivec.IObject) GanacheScrollableElementFlippedDocumentView {
	instance := getGanacheScrollableElementFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheScrollableElementFlippedDocumentViewFromID(rv)
}

func NewGanacheScrollableElementFlippedDocumentViewWithFrame(frame corefoundation.CGRect) GanacheScrollableElementFlippedDocumentView {
	instance := getGanacheScrollableElementFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheScrollableElementFlippedDocumentViewFromID(rv)
}
