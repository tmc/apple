// Code generated from Apple documentation for ganache. DO NOT EDIT.

package ganache

import (
	"sync"

	"github.com/tmc/apple/appkit"
	"github.com/tmc/apple/corefoundation"
	"github.com/tmc/apple/objc"
	"github.com/tmc/apple/objectivec"
)

// The class instance for the [GanacheResizableListElementFlippedDocumentView] class.
var (
	_GanacheResizableListElementFlippedDocumentViewClass     GanacheResizableListElementFlippedDocumentViewClass
	_GanacheResizableListElementFlippedDocumentViewClassOnce sync.Once
)

func getGanacheResizableListElementFlippedDocumentViewClass() GanacheResizableListElementFlippedDocumentViewClass {
	_GanacheResizableListElementFlippedDocumentViewClassOnce.Do(func() {
		_GanacheResizableListElementFlippedDocumentViewClass = GanacheResizableListElementFlippedDocumentViewClass{class: objc.GetClass("_TtCC7Ganache27GanacheResizableListElementP33_95CC318283C2BD7AD1A2B6445CDD18C019FlippedDocumentView")}
	})
	return _GanacheResizableListElementFlippedDocumentViewClass
}

// GetGanacheResizableListElementFlippedDocumentViewClass returns the class object for _TtCC7Ganache27GanacheResizableListElementP33_95CC318283C2BD7AD1A2B6445CDD18C019FlippedDocumentView.
func GetGanacheResizableListElementFlippedDocumentViewClass() GanacheResizableListElementFlippedDocumentViewClass {
	return getGanacheResizableListElementFlippedDocumentViewClass()
}

type GanacheResizableListElementFlippedDocumentViewClass struct {
	class objc.Class
}

// Class returns the underlying Objective-C class pointer.
func (gc GanacheResizableListElementFlippedDocumentViewClass) Class() objc.Class {
	return gc.class
}

// Alloc allocates memory for a new instance of the class.
func (gc GanacheResizableListElementFlippedDocumentViewClass) Alloc() GanacheResizableListElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheResizableListElementFlippedDocumentView](objc.ID(gc.class), objc.Sel("alloc"))
	return rv
}

type GanacheResizableListElementFlippedDocumentView struct {
	appkit.NSView
}

// GanacheResizableListElementFlippedDocumentViewFromID constructs a [GanacheResizableListElementFlippedDocumentView] from an objc.ID.
func GanacheResizableListElementFlippedDocumentViewFromID(id objc.ID) GanacheResizableListElementFlippedDocumentView {
	return GanacheResizableListElementFlippedDocumentView{NSView: appkit.NSViewFromID(id)}
}

// Ensure GanacheResizableListElementFlippedDocumentView implements IGanacheResizableListElementFlippedDocumentView.
var _ IGanacheResizableListElementFlippedDocumentView = GanacheResizableListElementFlippedDocumentView{}

// An interface definition for the [GanacheResizableListElementFlippedDocumentView] class.
type IGanacheResizableListElementFlippedDocumentView interface {
	appkit.INSView
}

// Init initializes the instance.
func (g GanacheResizableListElementFlippedDocumentView) Init() GanacheResizableListElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheResizableListElementFlippedDocumentView](g.ID, objc.Sel("init"))
	return rv
}

// Autorelease adds the receiver to the current autorelease pool.
func (g GanacheResizableListElementFlippedDocumentView) Autorelease() GanacheResizableListElementFlippedDocumentView {
	rv := objc.SendIfResponds[GanacheResizableListElementFlippedDocumentView](g.ID, objc.Sel("autorelease"))
	return rv
}

// NewGanacheResizableListElementFlippedDocumentView creates a new GanacheResizableListElementFlippedDocumentView instance.
func NewGanacheResizableListElementFlippedDocumentView() GanacheResizableListElementFlippedDocumentView {
	class := getGanacheResizableListElementFlippedDocumentViewClass()
	rv := objc.SendIfResponds[GanacheResizableListElementFlippedDocumentView](objc.ID(class.class), objc.Sel("new"))
	return rv
}

func NewGanacheResizableListElementFlippedDocumentViewWithCoder(coder objectivec.IObject) GanacheResizableListElementFlippedDocumentView {
	instance := getGanacheResizableListElementFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithCoder:"), coder)
	return GanacheResizableListElementFlippedDocumentViewFromID(rv)
}

func NewGanacheResizableListElementFlippedDocumentViewWithFrame(frame corefoundation.CGRect) GanacheResizableListElementFlippedDocumentView {
	instance := getGanacheResizableListElementFlippedDocumentViewClass().Alloc()
	rv := objc.SendIfResponds[objc.ID](instance.ID, objc.Sel("initWithFrame:"), frame)
	return GanacheResizableListElementFlippedDocumentViewFromID(rv)
}
